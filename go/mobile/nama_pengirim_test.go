// =========================================================
//  Uji: nama di gelembung pesan harus sama dengan info grup
//
//  Latar belakang: nama pengirim di gelembung pesan disimpan dari
//  `v.Info.PushName` (username WhatsApp) saat pesan masuk, sedangkan
//  daftar anggota grup memakai buku alamat. Akibatnya orang yang sama
//  tampil dengan dua nama berbeda:
//
//      info grup             gelembung pesan
//      Budi Santoso    →   Budi S.
//      dr. Citra        →   Siti Aminah
//      Timmy → ㅇ
//
//  WhatsApp asli memakai nama BUKU ALAMAT di kedua tempat.
//
//  Uji di sini mengunci janji-janji berikut:
//
//   1. Nama buku telepon menang atas push name di gelembung pesan.
//   2. Nama kustom (pilihan pengguna) menang atas semuanya.
//   3. Nama yang hanya dikenal di bentuk JID lain tetap terbawa
//      lewat pasangan LID↔nomor.
//   4. Nama sampah ("." atau "?") tidak menimpa nama yang berguna.
//   5. Pesan sendiri tidak pernah diberi nama.
//
//  Yang TIDAK boleh berubah: kolom sekali_* dan cadangan_*/ditahan
//  tidak disentuh sama sekali. Uji tahan-tarik dan sekali lihat tetap
//  di bridge_test.go / fitur_test.go.
// =========================================================

package mobile

import "testing"

// Nama dari buku telepon HP harus menang atas push name yang
// menempel di pesan — inilah inti perbaikan "info grup beda dengan
// gelembung chat".
func TestNamaPengirimBukuTeleponMenang(t *testing.T) {
	st := storeUji(t)

	// Baris kontak: nama buku telepon tersimpan di nama_hp.
	if err := st.simpanNamaBukuTelepon("6281000000001@s.whatsapp.net", "Budi Santoso"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	// Pesan masuk membawa push name "Budi S." (username WhatsApp).
	pesanUji(t, st, "120363000000000001@g.us", "m1", "halo", 1, false)
	if _, err := st.db.Exec(
		`update pesan set pengirim = ?, pengirim_nama = ? where id = ?`,
		"6281000000001@s.whatsapp.net", "Budi S.", "m1"); err != nil {
		t.Fatalf("update pesan: %v", err)
	}

	ps, err := st.ambilPesan("120363000000000001@g.us", 10)
	if err != nil {
		t.Fatalf("ambilPesan: %v", err)
	}
	ps = st.segarkanNamaPengirim(ps)
	if len(ps) != 1 {
		t.Fatalf("harus 1 pesan, dapat %d", len(ps))
	}
	if ps[0].Nama != "Budi Santoso" {
		t.Fatalf("nama buku telepon harus menang, dapat %q", ps[0].Nama)
	}
}

// Nama kustom pilihan pengguna menang atas nama buku telepon.
func TestNamaPengirimKustomMenang(t *testing.T) {
	st := storeUji(t)

	if err := st.simpanNamaBukuTelepon("6281000000001@s.whatsapp.net", "Budi Santoso"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	if err := st.setNamaKontak("6281000000001@s.whatsapp.net", "Arya"); err != nil {
		t.Fatalf("setNamaKontak: %v", err)
	}
	pesanUji(t, st, "120363000000000001@g.us", "m1", "halo", 1, false)
	if _, err := st.db.Exec(
		`update pesan set pengirim = ?, pengirim_nama = ? where id = ?`,
		"6281000000001@s.whatsapp.net", "Budi S.", "m1"); err != nil {
		t.Fatalf("update pesan: %v", err)
	}

	ps, _ := st.ambilPesan("120363000000000001@g.us", 10)
	ps = st.segarkanNamaPengirim(ps)
	if len(ps) != 1 || ps[0].Nama != "Arya" {
		t.Fatalf("nama kustom harus menang: %+v", ps)
	}
}

// Pesan di grup dikirim dengan JID LID; nama buku telepon tersimpan
// pada baris nomor telepon. Lewat pasangan LID↔nomor, nama itu harus
// tetap terbawa ke gelembung pesan.
func TestNamaPengirimLewatPasanganLID(t *testing.T) {
	st := storeUji(t)

	if err := st.simpanNamaBukuTelepon("6281000000001@s.whatsapp.net", "Budi Santoso"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	if err := st.simpanPasanganLID("10000000000005@lid", "6281000000001@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	pesanUji(t, st, "120363000000000001@g.us", "m1", "halo", 1, false)
	if _, err := st.db.Exec(
		`update pesan set pengirim = ?, pengirim_nama = ? where id = ?`,
		"10000000000005@lid", "Budi S.", "m1"); err != nil {
		t.Fatalf("update pesan: %v", err)
	}

	ps, _ := st.ambilPesan("120363000000000001@g.us", 10)
	ps = st.segarkanNamaPengirim(ps)
	if len(ps) != 1 {
		t.Fatalf("harus 1 pesan, dapat %d", len(ps))
	}
	if ps[0].Nama != "Budi Santoso" {
		t.Fatalf("nama lewat pasangan LID harus terbawa, dapat %q", ps[0].Nama)
	}
}

// Nama sampah ("." atau "?") tidak boleh menimpa nama yang berguna.
func TestNamaPengirimSampahTidakMenimpa(t *testing.T) {
	st := storeUji(t)

	if err := st.simpanKontak(Kontak{JID: "100000000000004@lid", Nama: "."}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}
	pesanUji(t, st, "120363000000000001@g.us", "m1", "halo", 1, false)
	if _, err := st.db.Exec(
		`update pesan set pengirim = ?, pengirim_nama = ? where id = ?`,
		"100000000000004@lid", "Siti Aminah", "m1"); err != nil {
		t.Fatalf("update pesan: %v", err)
	}

	ps, _ := st.ambilPesan("120363000000000001@g.us", 10)
	ps = st.segarkanNamaPengirim(ps)
	if len(ps) != 1 {
		t.Fatalf("harus 1 pesan, dapat %d", len(ps))
	}
	if ps[0].Nama != "Siti Aminah" {
		t.Fatalf("nama sampah tidak boleh menimpa nama berguna, dapat %q", ps[0].Nama)
	}
}

// Pesan sendiri tidak pernah diberi nama pengirim.
func TestNamaPengirimPesanSendiriTidakDisentuh(t *testing.T) {
	st := storeUji(t)

	if err := st.simpanNamaBukuTelepon("6281000000002@s.whatsapp.net", "pengguna"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	pesanUji(t, st, "120363000000000001@g.us", "m1", "halo", 1, true)

	ps, _ := st.ambilPesan("120363000000000001@g.us", 10)
	ps = st.segarkanNamaPengirim(ps)
	if len(ps) != 1 {
		t.Fatalf("harus 1 pesan, dapat %d", len(ps))
	}
	if ps[0].Nama != "" {
		t.Fatalf("pesan sendiri tidak boleh diberi nama, dapat %q", ps[0].Nama)
	}
}

// Perbaikan nama TIDAK boleh menyentuh kolom sekali-lihat dan
// tahanan: itu janji lama yang tidak boleh rusak.
func TestNamaPengirimTidakMenyentuhSekaliLihatDanTahanan(t *testing.T) {
	st := storeUji(t)

	if err := st.simpanNamaBukuTelepon("6281000000001@s.whatsapp.net", "Budi Santoso"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	pesanUji(t, st, "120393999999999999@g.us", "m1", "rahasia", 1, false)
	if _, err := st.db.Exec(`
		update pesan set pengirim = ?, pengirim_nama = ?,
		       sekali_lihat = 1, sekali_isi = 1, sekali_dibuka = 0,
		       ditahan = 1, cadangan_teks = ?, dihapus = 1
		 where id = ?`,
		"6281000000001@s.whatsapp.net", "Budi S.", "isi cadangan", "m1"); err != nil {
		t.Fatalf("update pesan: %v", err)
	}

	ps, _ := st.ambilPesan("120393999999999999@g.us", 10)
	ps = st.segarkanNamaPengirim(ps)

	// Baca ulang dari basis data: kolom penanda harus utuh.
	var sekaliLihat, sekaliIsi, sekaliDibuka, ditahan, dihapus int
	var cadangan string
	if err := st.db.QueryRow(`
		select sekali_lihat, sekali_isi, sekali_dibuka, ditahan, dihapus,
		       coalesce(cadangan_teks, '')
		  from pesan where id = ?`, "m1").
		Scan(&sekaliLihat, &sekaliIsi, &sekaliDibuka, &ditahan, &dihapus, &cadangan); err != nil {
		t.Fatalf("baca ulang: %v", err)
	}
	if sekaliLihat != 1 || sekaliIsi != 1 || sekaliDibuka != 0 || ditahan != 1 || dihapus != 1 {
		t.Fatalf("kolom penanda berubah: sekali=%d isi=%d dibuka=%d ditahan=%d dihapus=%d",
			sekaliLihat, sekaliIsi, sekaliDibuka, ditahan, dihapus)
	}
	if cadangan != "isi cadangan" {
		t.Fatalf("cadangan berubah: %q", cadangan)
	}
}

// Tanpa catatan kontak sama sekali, nama dari pesan dibiarkan apa
// adanya — jangan sampai nama yang sudah ada jadi kosong.
func TestNamaPengirimTanpaKontakTetap(t *testing.T) {
	st := storeUji(t)

	pesanUji(t, st, "120363000000000001@g.us", "m1", "halo", 1, false)
	if _, err := st.db.Exec(
		`update pesan set pengirim = ?, pengirim_nama = ? where id = ?`,
		"999999999999@lid", "Nama Dari Pesan", "m1"); err != nil {
		t.Fatalf("update pesan: %v", err)
	}

	ps, _ := st.ambilPesan("120363000000000001@g.us", 10)
	ps = st.segarkanNamaPengirim(ps)
	if len(ps) != 1 || ps[0].Nama != "Nama Dari Pesan" {
		t.Fatalf("nama lama harus dipertahankan: %+v", ps)
	}
}

// Nomor pengirim hanya diisi saat nama yang tampil masih push name:
// orangnya belum ada di buku telepon. Nomor diambil dari pasangan
// LID↔nomor karena pengirim grup datang sebagai LID.
func TestNomorPengirimSaatBukanKontak(t *testing.T) {
	st := storeUji(t)

	if err := st.simpanPasanganLID(
		"10000000000005@lid", "6281000000001@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	pesanUji(t, st, "120363000000000001@g.us", "m1", "halo", 1, false)
	if _, err := st.db.Exec(
		`update pesan set pengirim = ?, pengirim_nama = ? where id = ?`,
		"10000000000005@lid", "dp149", "m1"); err != nil {
		t.Fatalf("update pesan: %v", err)
	}

	ps, _ := st.ambilPesan("120363000000000001@g.us", 10)
	ps = st.segarkanNamaPengirim(ps)
	if len(ps) != 1 {
		t.Fatalf("harus 1 pesan, dapat %d", len(ps))
	}
	if ps[0].Nama != "dp149" {
		t.Fatalf("nama push harus dipertahankan, dapat %q", ps[0].Nama)
	}
	if ps[0].NomorPengirim != "6281000000001" {
		t.Fatalf("nomor LID harus diterjemahkan, dapat %q", ps[0].NomorPengirim)
	}
}

// Kalau orangnya ada di buku telepon, nomornya tidak perlu ditampilkan.
func TestNomorPengirimKosongSaatKontak(t *testing.T) {
	st := storeUji(t)

	if err := st.simpanNamaBukuTelepon(
		"6281000000001@s.whatsapp.net", "Budi Santoso"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	pesanUji(t, st, "120363000000000001@g.us", "m1", "halo", 1, false)
	if _, err := st.db.Exec(
		`update pesan set pengirim = ?, pengirim_nama = ? where id = ?`,
		"6281000000001@s.whatsapp.net", "Budi S.", "m1"); err != nil {
		t.Fatalf("update pesan: %v", err)
	}

	ps, _ := st.ambilPesan("120363000000000001@g.us", 10)
	ps = st.segarkanNamaPengirim(ps)
	if len(ps) != 1 || ps[0].NomorPengirim != "" {
		t.Fatalf("nomor tidak boleh tampil untuk kontak: %+v", ps)
	}
}

// Pengirim yang sudah berupa nomor telepon (bukan LID) tetap dapat
// nomornya walau tidak ada di buku telepon dan belum punya pasangan.
func TestNomorPengirimDariJIDNomor(t *testing.T) {
	st := storeUji(t)

	pesanUji(t, st, "120363000000000001@g.us", "m1", "halo", 1, false)
	if _, err := st.db.Exec(
		`update pesan set pengirim = ?, pengirim_nama = ? where id = ?`,
		"6281999999999@s.whatsapp.net", "Orang", "m1"); err != nil {
		t.Fatalf("update pesan: %v", err)
	}

	ps, _ := st.ambilPesan("120363000000000001@g.us", 10)
	ps = st.segarkanNamaPengirim(ps)
	if len(ps) != 1 || ps[0].NomorPengirim != "6281999999999" {
		t.Fatalf("nomor dari JID harus diisi: %+v", ps)
	}
}
