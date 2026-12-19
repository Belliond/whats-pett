// =========================================================
//  WhatsPett — penyimpanan untuk fitur WhatsApp yang lebih luas
//
//  Berkas ini sengaja DIPISAH dari store.go. Alasannya bukan
//  kerapian semata: fitur tahan-tarik dan sekali-lihat adalah
//  bagian yang paling dijaga di aplikasi ini, dan menaruh kode
//  baru di berkas yang sama membuat perubahan kecil berisiko
//  menyentuh logika yang sudah bekerja.
//
//  Tidak ada fungsi di sini yang menulis ke kolom `sekali_*`,
//  `cadangan_*`, `ditahan`, atau `dihapus`.
// =========================================================

package mobile

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// ---------------------------------------------------------
//  Kontak
// ---------------------------------------------------------

// Kontak adalah satu baris buku alamat.
type Kontak struct {
	JID        string `json:"jid"`
	Nama       string `json:"nama"`
	Tentang    string `json:"tentang,omitempty"`
	FotoBerkas string `json:"fotoBerkas,omitempty"`
	Diblokir   bool   `json:"diblokir"`
	DariSaya   bool   `json:"dariSaya,omitempty"`
	// Disematkan menaruh kontak di puncak daftar buku alamat.
	Disematkan bool `json:"disematkan"`
	// Tersimpan menandai orang yang benar-benar disimpan pengguna:
	// punya nama buku telepon HP atau nama kustom yang diketik
	// sendiri. Baris yang hanya berisi push name, blokir, atau
	// sematan TIDAK termasuk — pemilih kontak asisten AI memakai
	// penanda ini supaya nomor asing tidak ikut tampil.
	Tersimpan bool `json:"tersimpan,omitempty"`
}

// simpanKontak menyimpan/memperbarui satu kontak. Nama kustom
// (yang diubah pengguna) tidak ditimpa oleh nama dari WhatsApp.
//
// Nama yang datang sebagai nomor tersamar ("+62∙∙∙∙∙∙∙∙∙23") DIBUANG:
// itu bukan nama orang, dan kalau ditulis ke sini ia akan menimpa nama
// asli yang mungkin sudah dikenal — persis bug yang membuat ratusan
// kontak kehilangan namanya. Baris yang belum punya nama sama sekali
// tetap boleh diisi nomor tersamar supaya daftar tidak kosong, tapi
// hanya kalau tidak ada nama lain.
func (s *Store) simpanKontak(k Kontak) error {
	if namaTersamar(k.Nama) {
		// Jangan timpa apa pun; kalau barisnya belum ada, biarkan
		// tanpa nama daripada berisi deretan titik yang menyesatkan.
		k.Nama = ""
	}
	_, err := s.db.Exec(`
		insert into kontak (jid, nama, nama_whatsapp, tentang, foto_berkas, diblokir, diperbarui)
		values (?, ?, ?, ?, ?, ?, ?)
		on conflict(jid) do update set
			nama = case
				when kontak.kustom = 1 then kontak.nama
				-- Nama buku telepon MENANG atas nama WhatsApp:
				-- WhatsApp sendiri menampilkan nama dari buku
				-- telepon, jadi menimpanya dengan push name akan
				-- membuat tampilan berbeda dari WhatsApp asli.
				when coalesce(kontak.nama_hp, '') <> '' then kontak.nama
				when excluded.nama <> '' then excluded.nama
				else kontak.nama end,
			nama_whatsapp = case
				when excluded.nama <> '' then excluded.nama
				else kontak.nama_whatsapp end,
			tentang = case
				when excluded.tentang <> '' then excluded.tentang
				else kontak.tentang end,
			foto_berkas = case
				when excluded.foto_berkas <> '' then excluded.foto_berkas
				else kontak.foto_berkas end,
			-- Blokir hanya boleh DIPASANG lewat simpanKontak, tidak
			-- pernah dilepas. Pelepasan blokir adalah tindakan
			-- pengguna (setBlokirKontak); kalau sinkronisasi buku
			-- alamat boleh melepasnya, blokir bisa hilang sendiri
			-- tanpa pengguna tahu.
			diblokir = case
				when excluded.diblokir = 1 then 1
				else kontak.diblokir end,
			diperbarui = excluded.diperbarui`,
		k.JID, k.Nama, k.Nama, k.Tentang, k.FotoBerkas, b2i(k.Diblokir), sekar())
	return err
}

// setNamaKontak mengubah nama tampilan satu kontak secara lokal.
func (s *Store) setNamaKontak(jid, nama string) error {
	_, err := s.db.Exec(`
		insert into kontak (jid, nama, kustom, diperbarui) values (?, ?, 1, ?)
		on conflict(jid) do update set
			nama = excluded.nama, kustom = 1, diperbarui = excluded.diperbarui`,
		jid, nama, sekar())
	return err
}

// simpanNamaBukuTelepon menulis nama dari buku telepon HP.
//
// Nama buku telepon disimpan di kolom tersendiri (`nama_hp`) DAN
// ditampilkan lewat `nama`, karena WhatsApp sendiri memakai nama
// buku telepon. Memisahkannya penting: kalau hanya `nama` yang
// diisi, push name WhatsApp akan menimpanya pada pesan berikutnya.
//
// Baris `kustom = 1` (nama yang diketik pengguna di WhatsPett)
// tidak pernah disentuh.
func (s *Store) simpanNamaBukuTelepon(jid, nama string) error {
	nama = strings.TrimSpace(nama)
	if nama == "" || namaTersamar(nama) {
		return nil
	}
	_, err := s.db.Exec(`
		insert into kontak (jid, nama, nama_hp, diperbarui) values (?, ?, ?, ?)
		on conflict(jid) do update set
			nama_hp = excluded.nama_hp,
			nama = case
				when kontak.kustom = 1 then kontak.nama
				else excluded.nama end,
			diperbarui = excluded.diperbarui`,
		jid, nama, nama, sekar())
	return err
}

// setBlokirKontak menandai kontak diblokir/dibuka blokirnya.
func (s *Store) setBlokirKontak(jid string, blokir bool) error {
	_, err := s.db.Exec(`
		insert into kontak (jid, nama, diblokir, diperbarui) values (?, '', ?, ?)
		on conflict(jid) do update set
			diblokir = excluded.diblokir, diperbarui = excluded.diperbarui`,
		jid, b2i(blokir), sekar())
	return err
}

// setSematkanKontak menaruh kontak di puncak daftar buku alamat.
func (s *Store) setSematkanKontak(jid string, semat bool) error {
	_, err := s.db.Exec(`
		insert into kontak (jid, nama, disematkan, diperbarui) values (?, '', ?, ?)
		on conflict(jid) do update set
			disematkan = excluded.disematkan, diperbarui = excluded.diperbarui`,
		jid, b2i(semat), sekar())
	return err
}

// kunciKontak menormalkan JID untuk penggabungan daftar kontak.
//
// Satu orang bisa muncul dengan beberapa bentuk JID: nomor telepon
// (`6281@s.whatsapp.net`), LID (`1041@lid`), dan bentuk berperangkat
// (`1041:63@lid`). Akhiran `:63` hanyalah nomor perangkat, bukan
// orang lain — tanpa dinormalkan, satu orang tampil dua kali di
// daftar kontak.
func kunciKontak(jid string) string {
	if i := strings.IndexByte(jid, '@'); i >= 0 {
		user, server := jid[:i], jid[i:]
		if j := strings.IndexByte(user, ':'); j >= 0 {
			user = user[:j]
		}
		return user + server
	}
	if j := strings.IndexByte(jid, ':'); j >= 0 {
		return jid[:j]
	}
	return jid
}

// bersihkanNamaSamar membuang nama tersamar ("+62∙∙∙∙∙∙∙∙∙23") yang
// terlanjur masuk ke buku alamat sebelum bug ini diperbaiki.
//
// Tanpa pembersihan, nama-nama itu akan tetap tampil selamanya:
// `simpanKontak` yang sudah diperbaiki hanya mencegah penulisan BARU,
// sedangkan baris lama sudah berisi deretan titik. Baris yang namanya
// dikosongkan akan diisi lagi dari sumber yang sah (nama pengirim
// pesan, peta whatsmeow, atau nama yang diketik pengguna).
//
// Hanya baris NON-kustom yang disentuh: nama yang dipilih pengguna
// sendiri tidak pernah dibuang.
func (s *Store) bersihkanNamaSamar() error {
	rows, err := s.db.Query(`
		select jid, coalesce(nama, ''), coalesce(nama_whatsapp, '')
		  from kontak
		 where kustom = 0
		   and (coalesce(nama, '') <> '' or coalesce(nama_whatsapp, '') <> '')`)
	if err != nil {
		return err
	}

	type baris struct {
		jid, nama, wa string
	}
	var buang []baris
	for rows.Next() {
		var b baris
		if err := rows.Scan(&b.jid, &b.nama, &b.wa); err != nil {
			rows.Close()
			return err
		}
		if namaTersamar(b.nama) || namaTersamar(b.wa) {
			buang = append(buang, b)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, b := range buang {
		nama := b.nama
		if namaTersamar(nama) {
			nama = ""
		}
		wa := b.wa
		if namaTersamar(wa) {
			wa = ""
		}
		if _, err := s.db.Exec(`
			update kontak set nama = ?, nama_whatsapp = ?
			 where jid = ? and kustom = 0`, nama, wa, b.jid); err != nil {
			return err
		}
	}
	return nil
}

// namaTersamar melaporkan apakah `nama` sebenarnya BUKAN nama orang,
// melainkan nomor telepon yang disamarkan WhatsApp.
//
// Bentuknya seperti "+62∙∙∙∙∙∙∙∙∙23": awalan nomor negara, deretan
// titik samar, lalu dua digit terakhir. WhatsApp mengirimnya di
// atribut `display_name` daftar anggota grup yang memakai alamat LID.
//
// Mengapa perlu diperiksa: whatsmeow menamai field itu `DisplayName`,
// yang terdengar seperti nama tampilan, padahal dokumentasinya
// menyebutnya "obfuscated phone number". Kode yang memperlakukannya
// sebagai nama akan menimpa nama asli di buku alamat dengan deretan
// titik — dan itu terjadi berulang setiap info grup dimuat.
//
// Nama yang dipilih pengguna sendiri tidak pernah lewat sini: baris
// `kustom = 1` tidak pernah ditimpa (lihat simpanKontak).
func namaTersamar(nama string) bool {
	s := strings.TrimSpace(nama)
	if s == "" || s[0] != '+' {
		return false
	}
	// Hitung karakter yang mustahil ada di sebuah nomor telepon.
	// Nomor yang ditulis manusia ("+62 812-3456-7890") tetap lolos;
	// deretan titik samar tidak.
	aneh := 0
	for _, r := range s[1:] {
		switch {
		case r >= '0' && r <= '9':
		case r == ' ' || r == '-' || r == '(' || r == ')' || r == '.':
		default:
			aneh++
		}
	}
	return aneh >= 3
}

// namaBerguna melaporkan apakah `nama` bisa dipakai sebagai sebutan
// orang. Nama yang isinya hanya tanda baca ("." atau "?") bukan nama:
// ia muncul dari push name yang diisi asal-asalan oleh pemiliknya.
//
// Nama seperti ini tetap disimpan (bukan dibuang) karena itu memang
// yang dikirim WhatsApp; ia hanya tidak boleh MENANG atas sumber nama
// yang lebih kuat saat dua baris orang yang sama digabung.
func namaBerguna(nama string) bool {
	for _, r := range nama {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

// daftarKontak mengembalikan buku alamat.
//
// Isinya gabungan dua sumber:
//
//  1. tabel `kontak` — hasil buku alamat WhatsApp, penanda blokir,
//     dan nama yang disimpan pengguna sendiri;
//  2. pengirim pesan yang pernah masuk tapi belum ada di buku
//     alamat.
//
// Tanpa sumber kedua, tab Kontak akan kosong pada akun yang buku
// alamatnya belum pernah disinkronkan, padahal percakapannya sudah
// penuh. Nama untuk sumber kedua diambil dari nama tampilan yang
// menempel di pesannya.
//
// Baris `kontak` yang namanya kosong (mis. dibuat hanya karena
// kontak itu diblokir) tetap diisi nama dari pesan, supaya daftar
// tidak menampilkan deretan nomor tanpa nama.
//
// Satu orang yang muncul dengan beberapa JID (nomor telepon dan
// LID, atau bentuk berperangkat) digabung jadi satu baris. Yang
// dipertahankan adalah JID tanpa akhiran perangkat, karena itulah
// bentuk yang dipakai WhatsApp saat mengirim pesan.
func (s *Store) daftarKontak() ([]Kontak, error) {
	// Nama yang pernah terlihat di pesan, dipakai untuk melengkapi
	// baris yang namanya kosong.
	namaPesan := make(map[string]string)
	rowsPesan, err := s.db.Query(`
		select pengirim, max(coalesce(pengirim_nama, ''))
		  from pesan
		 where pengirim <> '' and dari_saya = 0
		 group by pengirim`)
	if err != nil {
		return nil, err
	}
	for rowsPesan.Next() {
		var jid, nama string
		if err := rowsPesan.Scan(&jid, &nama); err != nil {
			rowsPesan.Close()
			return nil, err
		}
		if nama != "" {
			k := kunciKontak(jid)
			if lama, ada := namaPesan[k]; !ada || len(nama) > len(lama) {
				namaPesan[k] = nama
			}
		}
	}
	rowsPesan.Close()
	if err := rowsPesan.Err(); err != nil {
		return nil, err
	}

	// Satu orang bisa tercatat DUA KALI di tabel `kontak`: sekali
	// dengan nomor telepon, sekali dengan LID. `kunciKontak` hanya
	// membuang akhiran perangkat, jadi kedua bentuk itu tetap
	// dianggap orang berbeda — akibatnya tab Kontak menampilkan
	// "sari" dua kali (6281000000004 dan 100000000000002).
	//
	// Peta pasangan LID↔nomor (tabel `pasangan_jid`) dipakai untuk
	// menyatukannya. Sumbernya sama dengan penggabungan chat di
	// gabung.go, jadi aturan kedua tempat itu konsisten.
	peta := s.petaPasangan()
	kunciOrang := func(jid string) string {
		k := kunciKontak(jid)
		if pn, ada := peta[k]; ada {
			return pn
		}
		return k
	}

	// Nama pengirim pesan ikut dipetakan ke kunci orang, supaya nama
	// yang menempel di sebuah LID tetap terpakai untuk baris nomor
	// telepon orang yang sama.
	namaOrang := make(map[string]string, len(namaPesan))
	for jid, nama := range namaPesan {
		k := kunciOrang(jid)
		if lama, ada := namaOrang[k]; !ada || len(nama) > len(lama) {
			namaOrang[k] = nama
		}
	}

	rows, err := s.db.Query(`
		select jid,
		       coalesce(nullif(nama, ''), coalesce(nama_whatsapp, ''), ''),
		       coalesce(tentang, ''), coalesce(foto_berkas, ''), diblokir, kustom,
		       coalesce(nama_hp, ''), coalesce(disematkan, 0)
		  from kontak`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// peringkatNama mengurutkan sumber nama dari paling kuat ke
	// paling lemah, mengikuti aturan yang sama dengan simpanKontak:
	//
	//	3. kustom      — diketik pengguna sendiri di WhatsPett
	//	2. nama_hp     — buku telepon HP (inilah yang dipakai WhatsApp)
	//	1. nama        — nama WhatsApp (full/first/push name)
	//	0. tidak berguna (kosong, "." , "?")
	//
	// Tanpa peringkat, urutan baris dari SQL yang menentukan nama
	// hasil gabungan — dan push name dari baris LID bisa menimpa
	// nama buku telepon ("Budi Santoso" menjadi "Budi S.").
	peringkatNama := func(k Kontak, kustom bool, namaHP string) (string, int) {
		switch {
		case kustom && strings.TrimSpace(k.Nama) != "":
			return k.Nama, 3
		case strings.TrimSpace(namaHP) != "":
			return namaHP, 2
		case strings.TrimSpace(k.Nama) != "" && namaBerguna(k.Nama):
			return k.Nama, 1
		case strings.TrimSpace(k.Nama) != "":
			return k.Nama, 0
		}
		return "", 0
	}

	// Gabungkan per orang; urutan kemunculan tidak penting karena
	// hasil akhirnya diurutkan.
	type baris struct {
		k         Kontak
		kustom    bool
		peringkat int
	}
	perOrang := make(map[string]*baris)
	urutan := make([]string, 0, 32)

	// bentukLebihBaik melaporkan apakah `baru` lebih layak dipakai
	// sebagai JID tampilan daripada `lama`: nomor telepon menang atas
	// LID (bentuk itulah yang dikenali server saat mengirim pesan),
	// dan bentuk tanpa akhiran perangkat menang atas yang berperangkat.
	bentukLebihBaik := func(lama, baru string) bool {
		lamaPN := strings.HasSuffix(kunciKontak(lama), "@"+serverPN)
		baruPN := strings.HasSuffix(kunciKontak(baru), "@"+serverPN)
		if lamaPN != baruPN {
			return baruPN
		}
		return strings.Contains(lama, ":") && !strings.Contains(baru, ":")
	}

	tambah := func(k Kontak, kustom bool, namaHP string) {
		key := kunciOrang(k.JID)
		nama, pangkat := peringkatNama(k, kustom, namaHP)
		k.Tersimpan = kustom || strings.TrimSpace(namaHP) != ""
		lama, ada := perOrang[key]
		if !ada {
			k.Nama = nama
			perOrang[key] = &baris{k: k, kustom: kustom, peringkat: pangkat}
			urutan = append(urutan, key)
			return
		}
		lama.k.Tersimpan = lama.k.Tersimpan || k.Tersimpan
		// Nama: sumber terkuat menang. Kalau sama kuat, nama yang
		// lebih panjang dipakai supaya "Budi Santoso" tidak
		// tergeser oleh "Arya".
		if pangkat > lama.peringkat ||
			(pangkat == lama.peringkat && len(nama) > len(lama.k.Nama)) {
			lama.k.Nama = nama
			lama.peringkat = pangkat
			lama.kustom = kustom
		}
		if lama.k.Tentang == "" && k.Tentang != "" {
			lama.k.Tentang = k.Tentang
		}
		if lama.k.FotoBerkas == "" && k.FotoBerkas != "" {
			lama.k.FotoBerkas = k.FotoBerkas
		}
		// Blokir berlaku untuk orangnya, bukan untuk salah satu
		// bentuk JID-nya.
		lama.k.Diblokir = lama.k.Diblokir || k.Diblokir
		lama.k.Disematkan = lama.k.Disematkan || k.Disematkan
		if bentukLebihBaik(lama.k.JID, k.JID) {
			lama.k.JID = k.JID
		}
	}

	for rows.Next() {
		var k Kontak
		var blokir, kustom, semat int
		var namaHP string
		if err := rows.Scan(&k.JID, &k.Nama, &k.Tentang, &k.FotoBerkas, &blokir, &kustom, &namaHP, &semat); err != nil {
			return nil, err
		}
		k.Diblokir = blokir == 1
		k.Disematkan = semat == 1
		tambah(k, kustom == 1, namaHP)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Pengirim pesan yang belum punya baris di tabel kontak.
	for jid, nama := range namaPesan {
		key := kunciOrang(jid)
		if _, ada := perOrang[key]; ada {
			continue
		}
		// JID grup/broadcast bukan orang; lewati.
		if strings.HasSuffix(key, "@g.us") || strings.HasSuffix(key, "@broadcast") {
			continue
		}
		tambah(Kontak{JID: jid, Nama: nama}, false, "")
	}

	out := make([]Kontak, 0, len(perOrang))
	for _, key := range urutan {
		b := perOrang[key]
		k := b.k
		if k.Nama == "" {
			k.Nama = namaOrang[key]
		}
		out = append(out, k)
	}

	sort.SliceStable(out, func(i, j int) bool {
		// Kontak yang disematkan di puncak daftar, apa pun namanya.
		if out[i].Disematkan != out[j].Disematkan {
			return out[i].Disematkan
		}
		// Baris tanpa nama ditaruh paling bawah: deretan angka
		// tidak berguna sebagai pembuka buku alamat.
		kosongI := strings.TrimSpace(out[i].Nama) == ""
		kosongJ := strings.TrimSpace(out[j].Nama) == ""
		if kosongI != kosongJ {
			return kosongJ
		}
		ni, nj := strings.ToLower(out[i].Nama), strings.ToLower(out[j].Nama)
		if ni == nj {
			return out[i].JID < out[j].JID
		}
		return ni < nj
	})
	return out, nil
}

// namaKontak mengembalikan nama tampilan satu JID, atau "" kalau
// belum dikenal.
//
// Sumber nama sama dengan daftar kontak: nama kustom (diketik
// pengguna) > `nama_hp` (buku telepon HP) > nama WhatsApp. Tanpa
// urutan itu, push name WhatsApp menimpa nama buku telepon dan nama
// di sini berbeda dari WhatsApp asli.
//
// JID dinormalkan dulu (`kunciKontak`) supaya bentuk berperangkat
// (`1041:63@lid`) memakai baris orangnya, bukan baris sendiri.
func (s *Store) namaKontak(jid string) string {
	k := kunciKontak(jid)
	if n := s.namaKontakSatu(k); n != "" || k == jid {
		return n
	}
	// Baris lama bisa tersimpan dengan akhiran perangkat apa adanya.
	return s.namaKontakSatu(jid)
}

// namaKontakSatu membaca satu baris `kontak` dan memilih nama
// terkuatnya.
func (s *Store) namaKontakSatu(jid string) string {
	var nama, namaWA, namaHP sql.NullString
	var kustom int
	_ = s.db.QueryRow(`
		select coalesce(nama, ''), coalesce(nama_whatsapp, ''),
		       coalesce(nama_hp, ''), coalesce(kustom, 0)
		  from kontak where jid = ?`, jid).Scan(&nama, &namaWA, &namaHP, &kustom)
	hasil, _ := namaTerkuat(nama.String, namaWA.String, namaHP.String, kustom == 1, true)
	return hasil
}

// namaChat mengembalikan nama percakapan yang sudah tersimpan untuk
// sebuah JID.
//
// Dipakai sebagai sumber TERAKHIR saat mengganti "@<nomor>" jadi nama:
// sebagian orang punya baris `chat` bernama (dari buku alamat) tanpa
// baris `kontak`, jadi tanpa fallback ini tag mereka tetap tampil
// sebagai deretan angka.
func (s *Store) namaChat(jid string) string {
	var nama sql.NullString
	_ = s.db.QueryRow(`select coalesce(nama, '') from chat where jid = ?`, jid).Scan(&nama)
	return nama.String
}

// ---------------------------------------------------------
//  Profil diri sendiri
// ---------------------------------------------------------

// Profil adalah identitas pemilik akun.
type Profil struct {
	JID        string `json:"jid"`
	Nama       string `json:"nama"`
	Tentang    string `json:"tentang,omitempty"`
	FotoBerkas string `json:"fotoBerkas,omitempty"`
}

// ---------------------------------------------------------
//  Reaksi pada daftar pesan
// ---------------------------------------------------------

// reaksiUntuk memuat reaksi untuk sekumpulan pesan dalam SATU
// query. Memanggil per pesan akan jadi N+1 query untuk percakapan
// berisi ratusan baris.
func (s *Store) reaksiUntuk(chat string) (map[string][]Reaksi, error) {
	rows, err := s.db.Query(`
		select r.pesan_id, r.pengirim, r.emoji,
		       coalesce(nullif(k.nama, ''), '')
		  from reaksi r
		  left join kontak k on k.jid = r.pengirim
		 where r.chat_jid = ?`, chat)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[string][]Reaksi)
	for rows.Next() {
		var id string
		var r Reaksi
		if err := rows.Scan(&id, &r.Pengirim, &r.Emoji, &r.Nama); err != nil {
			return nil, err
		}
		out[id] = append(out[id], r)
	}
	return out, rows.Err()
}

// ---------------------------------------------------------
//  Status pengiriman
// ---------------------------------------------------------

// setStatus menyimpan status pengiriman sebuah pesan. Status hanya
// boleh NAIK (terkirim -> diterima -> dibaca), karena laporan yang
// datang bisa tidak berurutan.
func (s *Store) setStatus(chat, id string, status int) error {
	_, err := s.naikkanStatus(chat, id, status)
	return err
}

// naikkanStatus sama dengan setStatus, tetapi juga melaporkan apakah
// ada baris yang benar-benar berubah.
//
// Laporan tanda terima datang berulang (tiap anggota grup mengirim
// laporan "dibaca" untuk pesan yang sama). Tanpa nilai balik ini,
// setiap laporan dianggap perubahan dan memicu muat ulang percakapan
// serta daftar chat, sehingga layar berkedip dan boros CPU.
func (s *Store) naikkanStatus(chat, id string, status int) (bool, error) {
	res, err := s.db.Exec(`
		update pesan set status = ?
		 where chat_jid = ? and id = ? and status < ?`,
		status, chat, id, status)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// TandaTerima adalah status baca satu anggota grup atas pesan kita.
type TandaTerima struct {
	JID    string `json:"jid"`
	Nama   string `json:"nama"`
	Status int    `json:"status"`
	Waktu  int64  `json:"waktu"`
	// Kali = berapa kali orang ini tercatat membuka pesan tersebut.
	// Untuk status, satu orang bisa membuka status yang sama berkali-kali;
	// WhatsApp hanya mengirim laporan "dibaca" berulang, jadi jumlahnya
	// dihitung dari berapa kali laporan itu datang.
	Kali int `json:"kali,omitempty"`
}

// pesanMilikSaya melaporkan apakah pesan itu dikirim dari akun ini.
// Hanya pesan sendiri yang masuk akal ditampilkan "dibaca oleh".
func (s *Store) pesanMilikSaya(chat, id string) bool {
	var dari int
	err := s.db.QueryRow(
		`select dari_saya from pesan where chat_jid = ? and id = ?`, chat, id).Scan(&dari)
	return err == nil && dari == 1
}

// simpanTandaTerima mencatat/menaikkan status baca satu peserta.
// Status hanya boleh naik: laporan "dibaca" bisa datang berulang.
//
// `kali` dinaikkan SETIAP laporan "dibaca" (status >= 3): WhatsApp
// mengirim satu laporan tiap kali orang yang sama membuka status, jadi
// jumlah laporan = berapa kali status itu dilihat. Laporan "terkirim"
// (status < 3) tidak menambah hitungan.
//
// PENTING: satu kejadian baca hanya boleh sampai ke sini SEKALI. Status
// diproses satu jalur saja di kejadian.go; dua jalur untuk laporan yang
// sama membuat hitungannya dobel.
func (s *Store) simpanTandaTerima(chat, id, jid string, status int) error {
	// Dasar hitungan = max(kali, sudah dibaca ? 1 : 0).
	//
	// Baris yang sudah "dibaca" SEBELUM kolom `kali` ada bernilai 0
	// padahal statusnya 3. Dulu dasar itu 0, jadi laporan berikutnya
	// menghasilkan 0+1 = 1 — sama dengan angka yang sudah tampil, dan
	// tontonan ulang orang itu tidak pernah terlihat naik. Dengan
	// dasar 1, laporan berikutnya menjadi 2.
	_, err := s.db.Exec(`
		insert into tanda_terima (chat_jid, pesan_id, jid, status, waktu, kali)
		values (?, ?, ?, ?, ?, case when ? >= 3 then 1 else 0 end)
		on conflict(chat_jid, pesan_id, jid) do update set
			kali   = max(tanda_terima.kali,
			             case when tanda_terima.status >= 3 then 1 else 0 end)
			         + case when excluded.status >= 3 then 1 else 0 end,
			status = max(tanda_terima.status, excluded.status),
			waktu  = excluded.waktu`,
		chat, id, jid, status, sekar(), status)
	return err
}

// daftarTandaTerima mengembalikan siapa saja yang sudah membaca,
// lengkap dengan namanya bila dikenal.
func (s *Store) daftarTandaTerima(chat, id string) ([]TandaTerima, error) {
	rows, err := s.db.Query(`
		select t.jid, coalesce(nullif(g.nama, ''), nullif(k.nama, ''), ''),
		       t.status, t.waktu,
		       -- Baris lama (sebelum kolom kali ada) bernilai 0 walau
		       -- sudah berstatus dibaca. Hitung minimal sekali baca.
		       max(coalesce(t.kali, 0), case when t.status >= 3 then 1 else 0 end)
		  from tanda_terima t
		  left join nama_pengirim g on g.jid = t.jid
		  left join kontak k on k.jid = t.jid
		 where t.chat_jid = ? and t.pesan_id = ?
		 order by t.waktu asc`, chat, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	hasil := make([]TandaTerima, 0, 8)
	for rows.Next() {
		var t TandaTerima
		if err := rows.Scan(&t.JID, &t.Nama, &t.Status, &t.Waktu, &t.Kali); err != nil {
			return nil, err
		}
		hasil = append(hasil, t)
	}
	return hasil, rows.Err()
}

// pindahkanSematLama menyalin isi tabel `semat` versi lama (satu
// sematan per percakapan) ke `semat_pesan`, SEKALI saja. Tanpa
// penanda, sematan yang sudah dilepas pengguna akan muncul lagi
// setiap aplikasi dibuka, karena tabel lama tidak pernah dihapus.
func (s *Store) pindahkanSematLama() error {
	const kunci = "semat_lama_dipindah"
	if s.bacaSetelan(kunci, "") == "1" {
		return nil
	}
	var n int
	err := s.db.QueryRow(
		`select count(*) from sqlite_master where type = 'table' and name = 'semat'`).Scan(&n)
	if err != nil {
		return err
	}
	if n > 0 {
		if _, err := s.db.Exec(`
			insert or ignore into semat_pesan (chat_jid, pesan_id, waktu)
			select chat_jid, pesan_id, waktu from semat where pesan_id <> ''`); err != nil {
			return err
		}
	}
	return s.tulisSetelan(kunci, "1")
}

// simpanSemat mencatat pesan yang tersemat di sebuah percakapan.
// WhatsApp mengizinkan sampai tiga sematan sekaligus, jadi yang
// keempat mendorong sematan tertua keluar.
//
// Batas tiga itu berlaku untuk SEMUA bentuk JID satu orang. Percakapan
// yang sama bisa tersimpan sebagai nomor dan LID; tanpa penggabungan,
// satu pesan bisa punya dua baris sematan dan sematan lama muncul lagi
// setelah yang baru dilepas.
func (s *Store) simpanSemat(chat, id string) error {
	jids := s.jidGabungan(chat)
	if len(jids) == 0 {
		jids = []string{chat}
	}
	in := tandaTanya(len(jids))
	args := make([]any, 0, len(jids))
	for _, j := range jids {
		args = append(args, j)
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Satu pesan hanya boleh punya satu baris sematan.
	if _, err := tx.Exec(
		`delete from semat_pesan where pesan_id = ? and chat_jid in (`+in+`)`,
		append([]any{id}, args...)...); err != nil {
		return err
	}
	if _, err := tx.Exec(`
		insert into semat_pesan (chat_jid, pesan_id, waktu) values (?, ?, ?)
		on conflict(chat_jid, pesan_id) do update set waktu = excluded.waktu`,
		chat, id, sekar()); err != nil {
		return err
	}
	// Sisakan tiga sematan terbaru lintas JID.
	if _, err := tx.Exec(`
		delete from semat_pesan
		 where chat_jid in (`+in+`) and pesan_id not in (
			select pesan_id from semat_pesan
			 where chat_jid in (`+in+`) order by waktu desc, rowid desc limit 3)`,
		append(append([]any{}, args...), args...)...); err != nil {
		return err
	}
	return tx.Commit()
}

// hapusSemat melepas satu sematan. id kosong melepas semuanya,
// misalnya saat pesan induknya dihapus.
//
// Sematan dicari di semua bentuk JID percakapan, karena semat yang
// dulu tersimpan di LID harus ikut lepas saat dilepas dari JID nomor.
func (s *Store) hapusSemat(chat, id string) error {
	jids := s.jidGabungan(chat)
	if len(jids) == 0 {
		jids = []string{chat}
	}
	in := tandaTanya(len(jids))
	args := make([]any, 0, len(jids)+1)
	for _, j := range jids {
		args = append(args, j)
	}
	if id == "" {
		_, err := s.db.Exec(`delete from semat_pesan where chat_jid in (`+in+`)`, args...)
		return err
	}
	_, err := s.db.Exec(
		`delete from semat_pesan where chat_jid in (`+in+`) and pesan_id = ?`,
		append(args, id)...)
	return err
}

// daftarSemat mengembalikan id pesan tersemat, yang terbaru dulu.
func (s *Store) daftarSemat(chat string) []string {
	rows, err := s.db.Query(
		`select pesan_id from semat_pesan where chat_jid = ?
		  order by waktu desc, rowid desc`, chat)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var hasil []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return hasil
		}
		hasil = append(hasil, id)
	}
	return hasil
}

// sematLengkap adalah satu sematan beserta JID tempat pesannya benar-
// benar tersimpan.
type sematLengkap struct {
	ChatJID string
	ID      string
}

// daftarSematGabungan menggabungkan sematan dari semua bentuk JID satu
// percakapan, terbaru dulu, tanpa duplikat, dan paling banyak tiga —
// sama seperti WhatsApp.
func (s *Store) daftarSematGabungan(jids []string) []sematLengkap {
	if len(jids) == 0 {
		return nil
	}
	args := make([]any, 0, len(jids))
	for _, j := range jids {
		args = append(args, j)
	}
	rows, err := s.db.Query(
		`select chat_jid, pesan_id from semat_pesan
		  where chat_jid in (`+tandaTanya(len(jids))+`)
		  order by waktu desc, rowid desc`, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	terlihat := map[string]bool{}
	hasil := make([]sematLengkap, 0, 3)
	for rows.Next() {
		var t sematLengkap
		if err := rows.Scan(&t.ChatJID, &t.ID); err != nil {
			return hasil
		}
		if terlihat[t.ID] {
			continue
		}
		terlihat[t.ID] = true
		hasil = append(hasil, t)
		if len(hasil) == 3 {
			break
		}
	}
	return hasil
}

// editPesan menyimpan isi baru sebuah pesan beserta waktunya.
// Baris yang ditahan/dihapus tidak diedit: isinya sudah disalin ke
// kolom cadangan dan tidak boleh tertimpa.
// editPesan mengganti teks pesan yang SUDAH ada.
//
// Hanya pesan sendiri yang boleh disunting: WhatsApp menolak
// suntingan atas pesan orang lain, dan menyuntingnya di lokal akan
// membuat tampilan berbeda dari yang dilihat semua orang.
// Pesan sekali lihat juga tidak pernah disunting — isinya memang
// tidak boleh berubah setelah dibuka.
func (s *Store) editPesan(chat, id, teks string, sebutan []Sebutan) (bool, error) {
	res, err := s.db.Exec(`
		update pesan set teks = ?, jenis = 'teks', edit_waktu = ?, sebutan = ?
		 where chat_jid = ? and id = ?
		   and dari_saya = 1
		   and ditahan = 0 and dihapus = 0
		   and sekali_lihat = 0`,
		teks, sekar(), sebutanTeks(sebutan), chat, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// ---------------------------------------------------------
//  Polling
// ---------------------------------------------------------

// simpanPoll menyimpan pertanyaan polling.
func (s *Store) simpanPoll(chat, id string, p Poll) error {
	pilihan, err := json.Marshal(p.Pilihan)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`
		insert into poll (chat_jid, pesan_id, nama, pilihan, pilih_banyak)
		values (?, ?, ?, ?, ?)
		on conflict(chat_jid, pesan_id) do update set
			nama = excluded.nama,
			pilihan = excluded.pilihan,
			pilih_banyak = excluded.pilih_banyak`,
		chat, id, p.Nama, string(pilihan), b2i(p.BisaBanyak))
	return err
}

// simpanPollSuara mencatat suara satu orang. `pilihan` kosong
// berarti suaranya dicabut.
func (s *Store) simpanPollSuara(chat, id, pemilih string, pilihan []int) error {
	if len(pilihan) == 0 {
		_, err := s.db.Exec(
			`delete from poll_vote where chat_jid = ? and pesan_id = ? and pemilih = ?`,
			chat, id, pemilih)
		return err
	}
	b, err := json.Marshal(pilihan)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`
		insert into poll_vote (chat_jid, pesan_id, pemilih, pilihan, waktu)
		values (?, ?, ?, ?, ?)
		on conflict(chat_jid, pesan_id, pemilih) do update set
			pilihan = excluded.pilihan, waktu = excluded.waktu`,
		chat, id, pemilih, string(b), sekar())
	return err
}

// pollUntuk memuat polling + suara untuk satu percakapan.
func (s *Store) pollUntuk(chat string) (map[string]*Poll, error) {
	rows, err := s.db.Query(`
		select pesan_id, nama, pilihan, pilih_banyak
		  from poll where chat_jid = ?`, chat)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[string]*Poll)
	for rows.Next() {
		var id, nama, pilihan string
		var banyak int
		if err := rows.Scan(&id, &nama, &pilihan, &banyak); err != nil {
			return nil, err
		}
		p := &Poll{Nama: nama, BisaBanyak: banyak == 1}
		_ = json.Unmarshal([]byte(pilihan), &p.Pilihan)
		out[id] = p
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	suara, err := s.db.Query(`
		select pesan_id, pemilih, pilihan
		  from poll_vote where chat_jid = ?`, chat)
	if err != nil {
		return nil, err
	}
	defer suara.Close()

	for suara.Next() {
		var id, pemilih, pilihan string
		if err := suara.Scan(&id, &pemilih, &pilihan); err != nil {
			return nil, err
		}
		p := out[id]
		if p == nil {
			continue
		}
		var idx []int
		if err := json.Unmarshal([]byte(pilihan), &idx); err != nil {
			continue
		}
		p.Suara = append(p.Suara, PollSuara{Pemilih: pemilih, Pilihan: idx})
	}
	return out, suara.Err()
}

// ---------------------------------------------------------
//  Anggota grup
// ---------------------------------------------------------

// simpanAnggota mengganti seluruh daftar anggota satu grup.
func (s *Store) simpanAnggota(chat string, anggota []AnggotaGrup) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`delete from anggota_grup where chat_jid = ?`, chat); err != nil {
		return err
	}
	for _, a := range anggota {
		if _, err := tx.Exec(`
			insert into anggota_grup (chat_jid, jid, admin) values (?, ?, ?)
			on conflict(chat_jid, jid) do update set admin = excluded.admin`,
			chat, a.JID, b2i(a.Admin)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// namaPesanUntuk mencari nama tampilan yang pernah menempel di
// pesan seseorang.
//
// `kunci` berbentuk `user@server` tanpa akhiran perangkat, karena
// pesan yang sama bisa tersimpan dengan JID berperangkat
// (`1041:63@lid`). Pencocokan karena itu memakai LIKE untuk bentuk
// berperangkat itu.
func (s *Store) namaPesanUntuk(kunci string) string {
	user, server := kunci, ""
	if i := strings.IndexByte(kunci, '@'); i >= 0 {
		user, server = kunci[:i], kunci[i:]
	}
	var nama sql.NullString
	_ = s.db.QueryRow(`
		select coalesce(pengirim_nama, '')
		  from pesan
		 where coalesce(pengirim_nama, '') <> ''
		   and (pengirim = ? or pengirim like ?)
		 order by waktu desc
		 limit 1`, kunci, user+":%"+server).Scan(&nama)
	return nama.String
}

// daftarAnggota mengembalikan anggota satu grup, admin di atas.
//
// Nama diambil dari buku alamat. Baris yang namanya masih kosong
// dicari lagi lewat nama pengirim pesannya — daftar anggota memakai
// nomor telepon, sedangkan pesan di grup sering membawa JID LID,
// jadi pencocokan langsung sering meleset.
func (s *Store) daftarAnggota(chat string) ([]AnggotaGrup, error) {
	rows, err := s.db.Query(`
		select a.jid,
		       coalesce(nullif(k.nama, ''), nullif(k.nama_whatsapp, ''), ''),
		       a.admin
		  from anggota_grup a
		  left join kontak k on k.jid = a.jid
		 where a.chat_jid = ?
		 order by a.admin desc, 2 collate nocase asc, a.jid asc`, chat)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]AnggotaGrup, 0, 16)
	for rows.Next() {
		var a AnggotaGrup
		var admin int
		if err := rows.Scan(&a.JID, &a.Nama, &admin); err != nil {
			return nil, err
		}
		a.Admin = admin == 1
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range out {
		if out[i].Nama != "" {
			continue
		}
		out[i].Nama = s.namaPesanUntuk(kunciKontak(out[i].JID))
	}
	return out, nil
}

// ---------------------------------------------------------
//  Foto profil percakapan
// ---------------------------------------------------------

// setFotoChat menyimpan nama berkas foto profil percakapan.
func (s *Store) setFotoChat(jid, berkas, fotoID string) error {
	_, err := s.db.Exec(`
		update chat set foto_berkas = ?, foto_id = ? where jid = ?`,
		berkas, fotoID, jid)
	return err
}

// setTentangChat menyimpan deskripsi grup.
func (s *Store) setTentangChat(jid, tentang string) error {
	_, err := s.db.Exec(`update chat set tentang = ? where jid = ?`, tentang, jid)
	return err
}

// setNamaChatKustom menetapkan nama percakapan pilihan pengguna.
func (s *Store) setNamaChatKustom(jid, nama string) error {
	_, err := s.db.Exec(`update chat set nama_kustom = ?, nama = ? where jid = ?`,
		nama, nama, jid)
	return err
}

// setNamaChat mengisi nama percakapan kalau masih kosong.
//
// Nama kustom (dipilih pengguna) tidak pernah ditimpa: hanya baris
// yang namanya benar-benar kosong yang diisi.
func (s *Store) setNamaChat(jid, nama string) error {
	nama = strings.TrimSpace(nama)
	if nama == "" {
		return nil
	}
	_, err := s.db.Exec(`
		update chat set nama = ?
		 where jid = ?
		   and coalesce(nama_kustom, '') = ''
		   and coalesce(nama, '') = ''`, nama, jid)
	return err
}

// chatTanpaNama mengembalikan JID percakapan yang namanya kosong.
//
// Saluran (@newsletter) dan status (@broadcast) sengaja dilewati:
// nama keduanya tidak bisa diambil lewat jalur yang tersedia
// (lihat batas di README), jadi menanyakannya hanya membuang
// waktu setiap kali daftar chat dimuat.
func (s *Store) chatTanpaNama() ([]string, error) {
	rows, err := s.db.Query(`
		select jid from chat
		 where coalesce(nama_kustom, '') = ''
		   and coalesce(nama, '') = ''
		   and jid not like '%@newsletter'
		   and jid not like '%@broadcast'
		 limit 50`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var jid string
		if err := rows.Scan(&jid); err != nil {
			return nil, err
		}
		out = append(out, jid)
	}
	return out, rows.Err()
}

// ---------------------------------------------------------
//  Pencarian
// ---------------------------------------------------------

// cariPesan mencari teks di seluruh percakapan.
//
// Pesan yang DITAHAN dicari di isi cadangannya (isinya memang
// masih ada di sana), dan pesan sekali-lihat TIDAK PERNAH ikut
// dicari — isinya tidak boleh bocor lewat pencarian.
func (s *Store) cariPesan(kueri string, batas int) ([]Pesan, error) {
	kueri = strings.TrimSpace(kueri)
	if kueri == "" {
		return []Pesan{}, nil
	}
	if batas <= 0 || batas > 500 {
		batas = 100
	}

	// `%` dan `_` adalah wildcard LIKE. Kalau diketik pengguna,
	// keduanya harus dicari sebagai huruf biasa — kalau tidak,
	// mencari "%" akan mengembalikan SELURUH pesan.
	pola := "%" + likeAman(kueri) + "%"

	rows, err := s.db.Query(`select `+kolomTampil+`
		  from pesan p
		 where p.sekali_lihat = 0
		   and (case when p.ditahan = 1
		             then coalesce(p.cadangan_teks, '')
		             else coalesce(p.teks, '') end) like ? escape '\'
		 order by p.waktu desc limit ?`, pola, batas)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Pesan, 0, 16)
	for rows.Next() {
		p, err := bacaPesan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// likeAman meloloskan karakter wildcard LIKE supaya dicari apa
// adanya.
func likeAman(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 8)
	for _, r := range s {
		switch r {
		case '\\', '%', '_':
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ---------------------------------------------------------
//  Statistik
// ---------------------------------------------------------

// jumlahBelumDibaca menjumlahkan pesan belum dibaca seluruh chat.
func (s *Store) jumlahBelumDibaca() (int, error) {
	var n int
	err := s.db.QueryRow(
		`select coalesce(sum(belum_dibaca), 0) from chat`).Scan(&n)
	return n, err
}

// ambilSatuPesan mengembalikan satu pesan berdasarkan id-nya.
//
// Dipakai saat meneruskan pesan: kita perlu isi aslinya, dan
// `kolomTampil` sudah menegakkan aturan tampilan (isi tahanan
// memakai cadangan, isi sekali-lihat tetap tersembunyi).
func (s *Store) ambilSatuPesan(chat, id string) (Pesan, error) {
	rows, err := s.db.Query(`select `+kolomTampil+`
		  from pesan p where p.chat_jid = ? and p.id = ? limit 1`, chat, id)
	if err != nil {
		return Pesan{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		return Pesan{}, fmt.Errorf("pesan %s tidak ada di %s", id, chat)
	}
	p, err := bacaPesan(rows)
	if err != nil {
		return Pesan{}, err
	}
	p.ChatJID = chat
	return p, rows.Err()
}

// hitungBaris mengembalikan jumlah baris satu tabel. Tabel yang
// belum ada (basis data lama) dianggap kosong, bukan galat: /diagnosa
// harus tetap bisa dibuka.
func (s *Store) hitungBaris(tabel string) int {
	var n int
	err := s.db.QueryRow(`select count(*) from ` + tabel).Scan(&n)
	if err != nil {
		return -1
	}
	return n
}

// lengkapiPesan menempelkan reaksi dan polling ke daftar pesan.
//
// Dikerjakan setelah baris dibaca, dengan satu query per jenis,
// supaya tidak menjadi N+1 query.
func (s *Store) lengkapiPesan(chat string, ps []Pesan) ([]Pesan, error) {
	if len(ps) == 0 {
		return ps, nil
	}

	reaksi, err := s.reaksiUntuk(chat)
	if err != nil {
		return nil, fmt.Errorf("reaksi: %w", err)
	}
	poll, err := s.pollUntuk(chat)
	if err != nil {
		return nil, fmt.Errorf("poll: %w", err)
	}

	for i := range ps {
		if r := reaksi[ps[i].ID]; len(r) > 0 {
			ps[i].Reaksi = r
		}
		if p := poll[ps[i].ID]; p != nil {
			ps[i].Poll = p
		}
	}
	return ps, nil
}
