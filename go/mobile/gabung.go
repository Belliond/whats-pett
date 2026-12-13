// =========================================================
//  WhatsPett — menggabungkan percakapan yang sebenarnya satu orang
//
//  MASALAH
//
//  WhatsApp kini memakai dua bentuk alamat untuk orang yang sama:
//
//      nomor telepon : 6281000000005@s.whatsapp.net
//      LID           : 100000000000006@lid
//
//  Pesan lama (dan pesan yang dikirim dari HP primer) memakai bentuk
//  nomor; pesan baru makin sering memakai LID. Karena kunci tabel
//  `chat` adalah JID apa adanya, satu orang berakhir dengan DUA baris
//  percakapan, dan daftar chat menampilkan dia dua kali dengan
//  riwayat yang terbelah.
//
//  PENYEBAB DI KODE KITA
//
//  `simpanPasanganJID` sudah mencatat pasangan JID, tetapi HANYA
//  dengan menyalin NAMA ke baris `kontak` lain. Tidak ada satu pun
//  baris `chat`/`pesan` yang ikut disatukan, jadi daftar percakapan
//  tidak pernah tahu kedua JID itu orang yang sama.
//
//  SOLUSI
//
//  Tabel `pasangan_jid` (lihat skema) menyimpan pasangan LID↔nomor.
//  `daftarChat` lalu mengelompokkan baris `chat` berdasarkan orang,
//  bukan berdasarkan JID mentah:
//
//    - JID yang punya pasangan digabung jadi satu baris;
//    - baris yang ditampilkan memakai JID yang BENAR-BENAR dipakai
//      untuk mengirim (nomor telepon kalau ada, karena itu bentuk
//      yang paling luas dikenal server);
//    - pesan dari kedua JID digabung dan diurutkan menurut waktu.
//
//  PENTING: berkas ini tidak menyentuh kolom sekali_* maupun
//  cadangan_*/ditahan/dihapus. Penggabungan hanya MEMBACA baris yang
//  sudah ada; tidak ada pesan yang disalin, dihapus, atau diubah.
// =========================================================

package mobile

import (
	"context"
	"sort"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/types"
)

// Dua server JID yang terlibat. Nilainya sama dengan konstanta
// whatsmeow; ditulis di sini supaya berkas ini tidak perlu mengimpor
// paket types hanya untuk dua string.
const (
	serverPN  = "s.whatsapp.net"
	serverLID = "lid"
)

// orangDariJID mengembalikan identitas "orang" untuk sebuah JID.
//
// Untuk JID LID yang punya pasangan nomor, hasilnya adalah nomor
// teleponnya; selain itu JID itu sendiri (tanpa akhiran perangkat).
// Dipakai sebagai kunci pengelompokan, jadi dua bentuk JID milik satu
// orang menghasilkan kunci yang sama.
func (s *Store) orangDariJID(jid string) string {
	k := kunciKontak(jid)
	if pn := s.pasanganPN(k); pn != "" {
		return pn
	}
	return k
}

// pasanganPN mengembalikan nomor telepon pasangan sebuah LID, atau
// string kosong kalau tidak diketahui. `kunci` harus sudah lewat
// kunciKontak (tanpa akhiran perangkat).
func (s *Store) pasanganPN(kunci string) string {
	if !strings.HasSuffix(kunci, "@"+serverLID) {
		return ""
	}
	var pn string
	err := s.db.QueryRow(`select pn from pasangan_jid where lid = ?`, kunci).Scan(&pn)
	if err != nil {
		return ""
	}
	return pn
}

// pasanganLID mengembalikan LID pasangan sebuah nomor telepon.
func (s *Store) pasanganLID(kunci string) string {
	if !strings.HasSuffix(kunci, "@"+serverPN) {
		return ""
	}
	var lid string
	err := s.db.QueryRow(`
		select lid from pasangan_jid where pn = ?
		 order by dibuat desc limit 1`, kunci).Scan(&lid)
	if err != nil {
		return ""
	}
	return lid
}

// jidUtama mengembalikan JID baris chat yang DITAMPILKAN untuk orang
// pemilik `jid`: bentuk nomor telepon kalau pasangannya diketahui,
// selain itu `jid` apa adanya.
//
// Dipakai untuk menyeragamkan nama percakapan pada pemberitahuan
// perubahan: pesan baru bisa masuk lewat LID sementara percakapan
// yang sedang dibuka memakai nomor. Tanpa penyeragaman ini, layar
// tidak tahu bahwa keduanya percakapan yang sama dan pesan barunya
// tidak muncul sampai daftar chat dimuat ulang.
func (s *Store) jidUtama(jid string) string {
	if s == nil {
		return jid
	}
	k := kunciKontak(jid)
	if pn := s.pasanganPN(k); pn != "" {
		return pn
	}
	return jid
}

// simpanPasanganLID mencatat bahwa `lid` dan `pn` orang yang sama.
//
// Keduanya dinormalkan lebih dulu: akhiran perangkat (`:63`) dibuang
// dan server diseragamkan, karena yang dicatat adalah identitas
// ORANG, bukan identitas sesi perangkat.
//
// Urutan argumen TIDAK penting: pemanggil kadang menerima nomor lebih
// dulu (mis. `SenderAlt` berisi LID saat pengirim datang sebagai
// nomor). Pasangan yang tidak terdiri dari satu LID dan satu nomor
// diabaikan, bukan disimpan asal-asalan — pasangan yang salah akan
// menyatukan percakapan dua orang yang berbeda.
func (s *Store) simpanPasanganLID(a, b, sumber string) error {
	a, b = kunciKontak(a), kunciKontak(b)
	if a == "" || b == "" || a == b {
		return nil
	}
	var lid, pn string
	switch {
	case strings.HasSuffix(a, "@"+serverLID) && strings.HasSuffix(b, "@"+serverPN):
		lid, pn = a, b
	case strings.HasSuffix(b, "@"+serverLID) && strings.HasSuffix(a, "@"+serverPN):
		lid, pn = b, a
	default:
		return nil
	}
	_, err := s.db.Exec(`
		insert into pasangan_jid (lid, pn, sumber, dibuat)
		values (?, ?, ?, ?)
		on conflict(lid) do update set
			pn = excluded.pn, sumber = excluded.sumber, dibuat = excluded.dibuat`,
		lid, pn, sumber, sekar())
	return err
}

// petaPasangan mengembalikan seluruh pasangan LID→nomor sekaligus.
//
// Dibaca sekali lalu dipakai untuk mengelompokkan semua chat, supaya
// penggabungan tidak menjadi satu query per percakapan.
func (s *Store) petaPasangan() map[string]string {
	hasil := make(map[string]string)
	rows, err := s.db.Query(`select lid, pn from pasangan_jid`)
	if err != nil {
		return hasil
	}
	defer rows.Close()
	for rows.Next() {
		var lid, pn string
		if err := rows.Scan(&lid, &pn); err != nil {
			return hasil
		}
		hasil[kunciKontak(lid)] = kunciKontak(pn)
	}
	return hasil
}

// gabungChat menyatukan baris-baris chat yang berasal dari orang yang
// sama.
//
// Aturan pemilihan baris yang DIPERTAHANKAN (dipakai untuk mengirim,
// menyematkan, mengarsipkan, dsb):
//
//  1. Baris dengan JID nomor telepon menang atas baris LID, karena
//     server paling luas mengenali bentuk itu. Ini juga yang membuat
//     penggabungan stabil: JID hasil tidak berubah-ubah antar muat.
//  2. Kalau tidak ada bentuk nomor, dipakai JID yang pesannya paling
//     baru.
//
// Pesan TIDAK dipindahkan ke baris lain. `daftarChat` hanya memilih
// satu baris untuk ditampilkan; daftar pesan per percakapan tetap
// membaca JID masing-masing lewat `ambilPesanGabungan`.
func gabungChat(cs []Chat, peta map[string]string) []Chat {
	if len(peta) == 0 {
		return cs
	}

	// Kunci orang untuk tiap baris.
	kunci := make([]string, len(cs))
	for i := range cs {
		k := kunciKontak(cs[i].JID)
		if pn, ada := peta[k]; ada {
			k = pn
		}
		kunci[i] = k
	}

	// Kelompokkan indeks per orang.
	perOrang := make(map[string][]int, len(cs))
	urutan := make([]string, 0, len(cs))
	for i := range cs {
		k := kunci[i]
		if _, ada := perOrang[k]; !ada {
			urutan = append(urutan, k)
		}
		perOrang[k] = append(perOrang[k], i)
	}

	hasil := make([]Chat, 0, len(urutan))
	for _, k := range urutan {
		anggota := perOrang[k]
		if len(anggota) == 1 {
			hasil = append(hasil, cs[anggota[0]])
			continue
		}

		// Pilih baris utama: utamakan bentuk nomor telepon.
		//
		// Yang diperiksa adalah JID BARIS-nya (`cs[i].JID`), bukan
		// kunci orangnya. Kunci orang untuk kedua baris bernilai
		// sama (nomor telepon), jadi memakai kunci akan selalu
		// memilih anggota pertama — yang belum tentu baris nomor.
		utama := anggota[0]
		for _, i := range anggota {
			if strings.HasSuffix(kunciKontak(cs[i].JID), "@"+serverPN) {
				utama = i
				break
			}
		}
		// Kalau tidak ada bentuk nomor, ambil yang paling baru.
		if !strings.HasSuffix(kunciKontak(cs[utama].JID), "@"+serverPN) {
			for _, i := range anggota {
				if cs[i].Waktu > cs[utama].Waktu {
					utama = i
				}
			}
		}

		gabung := cs[utama]
		for _, i := range anggota {
			if i == utama {
				continue
			}
			// Cuplikan & waktu mengikuti pesan terbaru di antara
			// kedua baris.
			if cs[i].Waktu > gabung.Waktu {
				gabung.Terakhir = cs[i].Terakhir
				gabung.Waktu = cs[i].Waktu
			}
			// Nama: yang tidak kosong menang. Nama kustom (diketik
			// pengguna) selalu menang atas nama mana pun, karena ia
			// satu-satunya sumber yang dipilih sendiri pengguna.
			if cs[i].NamaKustom != "" {
				gabung.Nama = cs[i].Nama
				gabung.NamaKustom = cs[i].NamaKustom
			} else if gabung.NamaKustom == "" && gabung.Nama == "" && cs[i].Nama != "" {
				gabung.Nama = cs[i].Nama
			}
			// Penanda percakapan digabung supaya tidak ada yang
			// hilang saat disatukan.
			gabung.BelumDibaca += cs[i].BelumDibaca
			gabung.Diarsip = gabung.Diarsip || cs[i].Diarsip
			gabung.Dibisukan = gabung.Dibisukan || cs[i].Dibisukan
			gabung.Disematkan = gabung.Disematkan || cs[i].Disematkan
			if gabung.FotoBerkas == "" && cs[i].FotoBerkas != "" {
				gabung.FotoBerkas = cs[i].FotoBerkas
			}
			if gabung.Tentang == "" && cs[i].Tentang != "" {
				gabung.Tentang = cs[i].Tentang
			}
		}
		hasil = append(hasil, gabung)
	}

	// Urutan akhir harus tetap seperti permintaan SQL: disematkan
	// dulu, lalu yang paling baru.
	sort.SliceStable(hasil, func(i, j int) bool {
		if hasil[i].Disematkan != hasil[j].Disematkan {
			return hasil[i].Disematkan
		}
		return hasil[i].Waktu > hasil[j].Waktu
	})
	return hasil
}

// jidGabungan mengembalikan SEMUA JID yang termasuk satu orang.
//
// Dipakai saat membaca pesan: percakapan yang tampil dengan JID nomor
// tetap harus menampilkan pesan yang tersimpan di bawah LID-nya.
func (s *Store) jidGabungan(jid string) []string {
	k := kunciKontak(jid)
	hasil := []string{jid}

	if pn := s.pasanganPN(k); pn != "" {
		hasil = append(hasil, pn)
	}
	if lid := s.pasanganLID(k); lid != "" {
		hasil = append(hasil, lid)
	}

	// JID berperangkat (`:63`) juga harus ikut terbaca.
	for _, dasar := range append([]string(nil), hasil...) {
		rows, err := s.db.Query(`
			select distinct chat_jid from pesan
			 where chat_jid like ? escape '\' and chat_jid <> ?`,
			escLike(dasar[:strings.IndexByte(dasar+"@", '@')])+"%", dasar)
		if err != nil {
			continue
		}
		for rows.Next() {
			var j string
			if rows.Scan(&j) == nil && kunciKontak(j) == kunciKontak(dasar) {
				hasil = append(hasil, j)
			}
		}
		rows.Close()
	}

	// Buang duplikat.
	terlihat := make(map[string]bool, len(hasil))
	bersih := hasil[:0]
	for _, j := range hasil {
		if j == "" || terlihat[j] {
			continue
		}
		terlihat[j] = true
		bersih = append(bersih, j)
	}
	return bersih
}

// escLike meng-escape karakter khusus LIKE supaya JID tidak
// ditafsirkan sebagai pola.
func escLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

// ---------------------------------------------------------
//  Membaca pesan dari semua JID milik satu orang
// ---------------------------------------------------------

// ambilPesanGabungan membaca pesan dari SEMUA JID yang termasuk satu
// orang, lalu mengurutkannya menurut waktu.
//
// `ChatJID` tiap pesan TIDAK ditimpa: nilainya tetap JID asli tempat
// baris itu tersimpan. Ini penting karena semua aksi per pesan
// (bintang, reaksi, hapus, sekali lihat, polling) mencari baris
// dengan kunci `(chat_jid, id)`; memakai JID percakapan yang
// ditampilkan akan gagal menemukan baris milik LID.
func (s *Store) ambilPesanGabungan(jid string, batas int) ([]Pesan, error) {
	return s.ambilPesanDariJids(s.jidGabungan(jid), batas)
}

// adaBalasanSayaSejak melaporkan apakah ada pesan dari pemilik akun
// (dari_saya = 1) di chat ini sejak `sejak` (milidetik epoch).
func (s *Store) adaBalasanSayaSejak(jid string, sejak int64) (bool, error) {
	jids := s.jidGabungan(jid)
	if len(jids) == 0 {
		return false, nil
	}
	args := make([]any, 0, len(jids)+1)
	for _, j := range jids {
		args = append(args, j)
	}
	args = append(args, sejak)
	var n int
	err := s.db.QueryRow(`select count(*) from pesan
		 where chat_jid in (`+tandaTanya(len(jids))+`) and dari_saya = 1 and waktu >= ?`,
		args...).Scan(&n)
	return n > 0, err
}

func (s *Store) ambilPesanDariJids(jids []string, batas int) ([]Pesan, error) {
	return s.ambilPesanDariJidsSebelum(jids, batas, nil)
}

// kursorSebelum menandai pesan tertua yang sudah tampil. Pesan yang
// lebih lama diambil dengan syarat (waktu, id) lebih kecil dari ini.
type kursorSebelum struct {
	Waktu int64
	ID    string
}

func (s *Store) ambilPesanDariJidsSebelum(jids []string, batas int, sebelum *kursorSebelum) ([]Pesan, error) {
	if len(jids) == 0 {
		return nil, nil
	}
	if len(jids) == 1 && sebelum == nil {
		return s.ambilPesan(jids[0], batas)
	}

	args := make([]any, 0, len(jids)+4)
	for _, j := range jids {
		args = append(args, j)
	}
	syarat := ""
	if sebelum != nil {
		syarat = " and (p.waktu < ? or (p.waktu = ? and p.id < ?))"
		args = append(args, sebelum.Waktu, sebelum.Waktu, sebelum.ID)
	}
	args = append(args, batas)

	rows, err := s.db.Query(`select `+kolomTampil+`
		  from pesan p
		 where p.chat_jid in (`+tandaTanya(len(jids))+`)`+syarat+`
		 order by p.waktu desc, p.id desc limit ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Pesan, 0, 64)
	dilihat := make(map[string]bool, 64)
	for rows.Next() {
		p, err := bacaPesan(rows)
		if err != nil {
			return nil, err
		}
		// Satu pesan bisa tersimpan di bawah DUA bentuk JID (nomor
		// dan LID) yang digabung di sini. ID pesan unik di seluruh
		// WhatsApp, jadi baris dengan ID sama adalah pesan yang
		// sama: buang yang kembar supaya tidak tampil dua kali —
		// dan supaya kunci `LazyColumn` tetap unik.
		if p.ID != "" {
			if dilihat[p.ID] {
				continue
			}
			dilihat[p.ID] = true
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Balik supaya lama->baru.
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

// ambilPesanBermedia mengambil pesan yang isinya bisa ditelusuri ulang
// dari galeri sebuah percakapan: media (gambar, video, suara, dokumen,
// stiker) dan teks yang memuat tautan.
//
// Disaring di SQL, bukan di Kotlin, karena satu percakapan bisa berisi
// puluhan ribu pesan — memuat semuanya hanya untuk membuang yang bukan
// media akan membuang memori dan waktu.
func (s *Store) ambilPesanBermedia(jids []string, batas int) ([]Pesan, error) {
	if len(jids) == 0 {
		return nil, nil
	}
	args := make([]any, 0, len(jids)+1)
	for _, j := range jids {
		args = append(args, j)
	}
	args = append(args, batas)

	rows, err := s.db.Query(`select `+kolomTampil+`
		  from pesan p
		 where p.chat_jid in (`+tandaTanya(len(jids))+`)
		   and (p.jenis in ('gambar', 'video', 'audio', 'dokumen', 'stiker', 'gif', 'ptv')
		        or lower(coalesce(p.teks, '')) like '%http://%'
		        or lower(coalesce(p.teks, '')) like '%https://%'
		        or lower(coalesce(p.teks, '')) like '%www.%')
		 order by p.waktu desc, p.id desc limit ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Pesan, 0, 64)
	dilihat := make(map[string]bool, 64)
	for rows.Next() {
		p, err := bacaPesan(rows)
		if err != nil {
			return nil, err
		}
		if p.ID != "" {
			if dilihat[p.ID] {
				continue
			}
			dilihat[p.ID] = true
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// lengkapiPesanGabungan menempelkan reaksi dan polling dari semua JID
// milik satu orang.
func (s *Store) lengkapiPesanGabungan(jids []string, ps []Pesan) ([]Pesan, error) {
	if len(ps) == 0 {
		return ps, nil
	}
	if len(jids) <= 1 {
		chat := ""
		if len(jids) == 1 {
			chat = jids[0]
		}
		return s.lengkapiPesan(chat, ps)
	}

	reaksi := make(map[string][]Reaksi, len(ps))
	poll := make(map[string]*Poll, len(ps))
	for _, j := range jids {
		r, err := s.reaksiUntuk(j)
		if err != nil {
			return nil, err
		}
		for id, v := range r {
			if len(v) > 0 {
				reaksi[id] = v
			}
		}
		p, err := s.pollUntuk(j)
		if err != nil {
			return nil, err
		}
		for id, v := range p {
			if v != nil {
				poll[id] = v
			}
		}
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

// nolkanBelumDibacaGabungan menghapus lencana belum-dibaca pada
// SEMUA baris chat milik satu orang. Tanpa ini, membuka percakapan
// yang ditampilkan dengan JID nomor tidak membersihkan lencana yang
// menempel di baris LID-nya.
func (s *Store) nolkanBelumDibacaGabungan(jid string) {
	for _, j := range s.jidGabungan(jid) {
		_ = s.nolkanBelumDibaca(j)
	}
}

// tandaTanya menghasilkan "?,?,?" sejumlah n, untuk klausa IN.
func tandaTanya(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

// argsJidGabungan menyiapkan klausa `chat_jid in (?...)` yang mencakup
// SEMUA bentuk JID satu orang, beserta argumennya.
//
// Dipakai jalur TULIS (hapus/ubah): satu pesan bisa tersimpan di bawah
// dua JID sekaligus (nomor & LID), dan jalur baca memang menggabungkan
// keduanya. Kalau perubahan baris hanya mengenai satu JID, pesan yang
// "sudah dihapus" tetap tampil dari baris kembarannya.
func (s *Store) argsJidGabungan(jid string, ekstra ...any) (string, []any) {
	jids := s.jidGabungan(jid)
	args := make([]any, 0, len(jids)+len(ekstra))
	for _, j := range jids {
		args = append(args, j)
	}
	return tandaTanya(len(jids)), append(args, ekstra...)
}

// daftarJIDChat mengembalikan seluruh JID yang punya baris percakapan.
func (s *Store) daftarJIDChat() ([]string, error) {
	rows, err := s.db.Query(`select jid from chat`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var j string
		if err := rows.Scan(&j); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// selaraskanPasanganKontakSekali menjalankan selaraskanPasanganKontak
// di latar, sekali per proses.
//
// Tab Kontak dimuat berkali-kali oleh UI; tanpa penjaga ini setiap
// muat akan menanyakan peta LID untuk semua kontak. Dijalankan di
// latar supaya daftar tetap langsung tampil meski server lambat.
func (b *Bridge) selaraskanPasanganKontakSekali() {
	b.lengkapMu.Lock()
	if b.lengkap == nil {
		b.lengkap = make(map[string]bool)
	}
	if b.lengkap["#pasangan-kontak"] {
		b.lengkapMu.Unlock()
		return
	}
	b.lengkap["#pasangan-kontak"] = true
	b.lengkapMu.Unlock()

	go func() {
		b.safe(b.selaraskanPasanganKontak)
		b.lengkapMu.Lock()
		delete(b.lengkap, "#pasangan-kontak")
		b.lengkapMu.Unlock()
	}()
}

// daftarJIDKontak mengembalikan seluruh JID yang punya baris di buku
// alamat.
func (s *Store) daftarJIDKontak() ([]string, error) {
	rows, err := s.db.Query(`select jid from kontak`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var j string
		if err := rows.Scan(&j); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// selaraskanPasanganKontak melengkapi pasangan LID↔nomor untuk baris
// BUKU ALAMAT, bukan hanya percakapan.
//
// Mengapa perlu: `selaraskanPasangan` hanya menelusuri tabel `chat`.
// Akibatnya orang yang ada di buku alamat tapi belum pernah
// dipertukarkan pesannya tidak pernah punya catatan pasangan — dan
// `daftarKontak` tetap menampilkannya DUA KALI, sekali sebagai nomor
// telepon dan sekali sebagai LID. Di perangkat ini kejadiannya nyata:
// 77 dari 324 kontak bernama tampil ganda.
//
// Hanya pasangan yang BELUM diketahui yang ditanyakan, jadi setelah
// semua lengkap fungsi ini tidak menyentuh basis data lagi.
func (b *Bridge) selaraskanPasanganKontak() {
	if b.store == nil || b.cont == nil || b.cont.LIDMap == nil {
		return
	}
	jids, err := b.store.daftarJIDKontak()
	if err != nil || len(jids) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	for _, jid := range jids {
		if ctx.Err() != nil {
			return
		}
		k := kunciKontak(jid)
		j, err := types.ParseJID(k)
		if err != nil {
			continue
		}
		switch j.Server {
		case types.HiddenUserServer:
			if b.store.pasanganPN(k) != "" {
				continue
			}
			pn, err := b.cont.LIDMap.GetPNForLID(ctx, j.ToNonAD())
			if err != nil || pn.IsEmpty() {
				continue
			}
			_ = b.store.simpanPasanganLID(k, pn.String(), "kontak")
		case types.DefaultUserServer:
			if b.store.pasanganLID(k) != "" {
				continue
			}
			lid, err := b.cont.LIDMap.GetLIDForPN(ctx, j.ToNonAD())
			if err != nil || lid.IsEmpty() {
				continue
			}
			_ = b.store.simpanPasanganLID(lid.String(), k, "kontak")
		}
	}
}

// ---------------------------------------------------------
//  Melengkapi pasangan dari peta whatsmeow
// ---------------------------------------------------------

// selaraskanPasangan mencatat pasangan LID↔nomor untuk percakapan
// yang SUDAH ADA, memakai peta LID milik whatsmeow.
//
// Mengapa perlu: tabel `pasangan_jid` baru dibuat, sedangkan chat
// ganda sudah terlanjur tersimpan sebelum tabel itu ada. Tanpa
// langkah ini, penggabungan hanya terjadi setelah ada pesan baru yang
// membawa pasangannya — bisa berhari-hari, dan pengguna tetap melihat
// orang yang sama dua kali.
//
// Peta whatsmeow dipakai lebih dulu karena isinya berasal dari server
// (riwayat, daftar blokir, USync), bukan tebakan. Pencarian hanya
// dilakukan untuk percakapan yang pasangannya belum diketahui, jadi
// setelah semua lengkap fungsi ini tidak menyentuh basis data lagi.
func (b *Bridge) selaraskanPasangan() {
	if b.store == nil || b.cont == nil || b.cont.LIDMap == nil {
		return
	}
	jids, err := b.store.daftarJIDChat()
	if err != nil || len(jids) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for _, jid := range jids {
		k := kunciKontak(jid)
		j, err := types.ParseJID(k)
		if err != nil {
			continue
		}
		switch j.Server {
		case types.HiddenUserServer:
			// Sudah punya pasangan? Tidak perlu ditanya.
			if b.store.pasanganPN(k) != "" {
				continue
			}
			pn, err := b.cont.LIDMap.GetPNForLID(ctx, j.ToNonAD())
			if err != nil || pn.IsEmpty() {
				continue
			}
			_ = b.store.simpanPasanganLID(k, pn.String(), "peta")
		case types.DefaultUserServer:
			if b.store.pasanganLID(k) != "" {
				continue
			}
			lid, err := b.cont.LIDMap.GetLIDForPN(ctx, j.ToNonAD())
			if err != nil || lid.IsEmpty() {
				continue
			}
			_ = b.store.simpanPasanganLID(lid.String(), k, "peta")
		}
	}
}

// jidPesan mengembalikan JID tempat pesan `id` BENAR-BENAR tersimpan
// di antara semua JID milik satu orang.
//
// Percakapan bisa ditampilkan dengan JID nomor sementara pesannya
// tersimpan di bawah LID (atau sebaliknya). Semua aksi per pesan
// mencari baris dengan kunci `(chat_jid, id)`, jadi tanpa penerjemahan
// ini membintangi/menghapus/membuka pesan dari JID yang lain akan
// gagal dengan "pesan tidak ditemukan".
//
// Kalau pesannya memang tidak ada, `chat` dikembalikan apa adanya
// supaya pemanggil tetap mendapat galat yang jujur dari fungsi aslinya.
func (s *Store) jidPesan(chat, id string) string {
	if id == "" {
		return chat
	}
	jids := s.jidGabungan(chat)
	if len(jids) <= 1 {
		return chat
	}
	args := make([]any, 0, len(jids)+1)
	for _, j := range jids {
		args = append(args, j)
	}
	args = append(args, id)

	var ketemu string
	err := s.db.QueryRow(`
		select chat_jid from pesan
		 where chat_jid in (`+tandaTanya(len(jids))+`) and id = ?
		 limit 1`, args...).Scan(&ketemu)
	if err != nil || ketemu == "" {
		return chat
	}
	return ketemu
}
