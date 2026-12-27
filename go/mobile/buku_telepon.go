// =========================================================
//  WhatsPett — nama dari buku telepon HP
//
//  Mengapa ini ada: WhatsApp menampilkan nama kontak dari BUKU
//  TELEPON perangkat, bukan dari push name WhatsApp. Kalau HP
//  menyimpan "Budi Santoso" untuk nomor 6281000000001, WhatsApp
//  menampilkan itu — sedangkan push name orangnya "Budi S.".
//
//  Aplikasi ini tidak punya akses ke buku telepon (izin
//  READ_CONTACTS dan ContactsContract hanya bisa dipakai dari sisi
//  Android/Kotlin). Karena itu Kotlin membaca buku telepon, lalu
//  menyerahkan hasilnya ke sini lewat [Bridge.ImporBukuTelepon].
//
//  Aturan yang dijaga di berkas ini:
//
//   1. Nama buku telepon MENANG atas nama dari WhatsApp — itu yang
//      juga dilakukan WhatsApp sendiri. Nama kustom yang diketik
//      pengguna di WhatsPett tetap menang atas keduanya.
//   2. Hanya nomor yang sudah dikenal yang diisi. Buku telepon bisa
//      berisi ratusan nomor yang tidak pernah berhubungan lewat
//      WhatsApp; menyalin semuanya akan membanjiri buku alamat.
//   3. Nomor dicocokkan tanpa awalan negara, karena buku telepon
//      menyimpan "+62 812-3456-7890" sementara JID menyimpan
//      "6281234567890".
//
//  Berkas ini TIDAK menyentuh logika sekali-lihat maupun tahan-tarik.
// =========================================================

package mobile

import (
	"encoding/json"
	"strings"
)

// BarisBukuTelepon adalah satu nomor dari buku telepon HP.
type BarisBukuTelepon struct {
	Nama  string `json:"nama"`
	Nomor string `json:"nomor"`
}

// normalNomor mereduksi nomor telepon menjadi digit saja, tanpa
// awalan negara.
//
// Buku telepon menyimpan "+62 812-3456-7890", "0812-3456-7890", dan
// "6281234567890" untuk nomor yang sama. JID WhatsApp selalu memakai
// bentuk terakhir (kode negara tanpa "+" dan tanpa nol di depan).
func normalNomor(nomor string) string {
	var b strings.Builder
	for _, r := range nomor {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	d := b.String()
	// "0812..." -> "62812..." (nomor Indonesia).
	if strings.HasPrefix(d, "0") {
		d = "62" + d[1:]
	}
	return d
}

// ImporBukuTelepon menyalin nama dari buku telepon HP ke tabel
// `kontak`.
//
// Masukan: JSON array `[{"nama":"...","nomor":"..."}]` yang dibaca
// Kotlin lewat ContactsContract. Nomor yang tidak dikenal tidak
// dibuatkan baris baru — hanya baris yang sudah ada yang diisi
// namanya.
//
// Aman dipanggil berulang: nama kustom tidak pernah ditimpa, dan
// nama yang sudah sama tidak berubah.
func (b *Bridge) ImporBukuTelepon(daftarJSON string) (string, error) {
	var daftar []BarisBukuTelepon
	if err := json.Unmarshal([]byte(daftarJSON), &daftar); err != nil {
		return "", errString("daftar buku telepon tidak bisa dibaca")
	}

	// Peta nomor -> nama. Satu nomor bisa muncul beberapa kali
	// (mis. nomor rumah dan nomor kantor pada kontak yang sama);
	// nama terpanjang dipakai karena biasanya paling lengkap.
	perNomor := make(map[string]string, len(daftar))
	for _, baris := range daftar {
		nama := strings.TrimSpace(baris.Nama)
		if nama == "" || namaTersamar(nama) {
			continue
		}
		nomor := normalNomor(baris.Nomor)
		if len(nomor) < 7 {
			// Nomor pendek (layanan singkat seperti "*808#",
			// "1500445") bukan orang dan tidak akan pernah
			// cocok dengan JID WhatsApp.
			continue
		}
		if lama, ada := perNomor[nomor]; !ada || len(nama) > len(lama) {
			perNomor[nomor] = nama
		}
	}

	// Cocokkan dengan JID yang SUDAH dikenal aplikasi. Membaca
	// seluruhnya sekaligus: jumlahnya ribuan, dan satu query jauh
	// lebih murah daripada satu query per nomor.
	//
	// Sumbernya bukan cuma tabel `kontak`: percakapan bisa ada di
	// tabel `chat` tanpa baris `kontak`, dan orang yang datang dengan
	// LID hanya punya nomornya di `pasangan_jid`. Dulu hanya `kontak`
	// yang dibaca, sehingga nomor yang tersimpan di buku telepon HP
	// tidak pernah mendapat nama dan daftar chat jatuh ke nomor
	// ("+62 831-9481-1784") padahal WhatsApp asli menampilkan namanya.
	rows, err := b.store.db.Query(`
		select jid from kontak
		union
		select jid from chat
		union
		select pn from pasangan_jid`)
	if err != nil {
		return "", err
	}
	var jidCocok []string
	var namaCocok []string
	cocok := make(map[string]bool)
	for rows.Next() {
		var jid string
		if err := rows.Scan(&jid); err != nil {
			rows.Close()
			return "", err
		}
		// Hanya JID nomor telepon yang bisa dicocokkan; LID tidak
		// memuat nomor sama sekali.
		if !strings.HasSuffix(jid, "@s.whatsapp.net") {
			continue
		}
		user := jid[:strings.IndexByte(jid, '@')]
		if i := strings.IndexByte(user, ':'); i >= 0 {
			user = user[:i]
		}
		nomor := normalNomor(user)
		nama, ada := perNomor[nomor]
		if !ada {
			continue
		}
		cocok[nomor] = true
		jidCocok = append(jidCocok, jid)
		namaCocok = append(namaCocok, nama)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", err
	}

	jumlah := 0
	for i, jid := range jidCocok {
		if err := b.store.simpanNamaBukuTelepon(jid, namaCocok[i]); err != nil {
			continue
		}
		jumlah++
	}
	// Kontak baru yang disimpan di buku telepon HP (dan belum pernah
	// mengobrol) belum punya baris JID sama sekali. Buat barisnya
	// supaya muncul di daftar kontak dan bisa dipilih di daftar AI.
	baru := 0
	for nomor, nama := range perNomor {
		if cocok[nomor] {
			continue
		}
		jid := nomor + "@s.whatsapp.net"
		if err := b.store.simpanNamaBukuTelepon(jid, nama); err != nil {
			continue
		}
		jumlah++
		baru++
	}

	// Nama percakapan ikut disegarkan: judul chat diambil dari tabel
	// `chat`, bukan dari `kontak`.
	b.segarkanNamaChat()

	out := map[string]any{
		"ok":         true,
		"jumlahHP":   len(perNomor),
		"jumlahIsi":  jumlah,
		"jumlahJID":  len(jidCocok),
		"jumlahBaru": baru,
	}
	return jadian(out)
}

// segarkanNamaChat menyalin nama buku telepon ke tabel `chat`.
//
// Daftar percakapan membaca judulnya dari tabel `chat`, bukan dari
// `kontak`. Tanpa langkah ini, nama baru hanya terlihat di buku
// alamat sementara judul chat tetap memakai nama lama.
//
// Hanya baris tanpa nama kustom yang disentuh: nama percakapan yang
// dipilih pengguna tidak pernah ditimpa.
func (b *Bridge) segarkanNamaChat() {
	_, err := b.store.db.Exec(`
		update chat set nama = (
			select coalesce(nullif(k.nama, ''), '')
			  from kontak k where k.jid = chat.jid
		)
		 where coalesce(nama_kustom, '') = ''
		   and exists (
			select 1 from kontak k
			 where k.jid = chat.jid
			   and coalesce(nullif(k.nama, ''), '') <> ''
			   and coalesce(nullif(k.nama, ''), '') <> coalesce(chat.nama, '')
		   )`)
	if err != nil {
		b.catatGalat("segarkan nama chat: " + err.Error())
	}
}
