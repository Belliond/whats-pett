// =========================================================
//  Uji: satu orang tidak boleh tampil dua kali di tab Kontak
//
//  Latar belakang: `kunciKontak` hanya membuang akhiran perangkat
//  (`1041:63@lid` → `1041@lid`). Bentuk nomor telepon dan bentuk LID
//  milik orang yang sama tetap dianggap dua kunci berbeda, sehingga
//  tabel `kontak` yang berisi keduanya membuat buku alamat
//  menampilkan orang itu DUA KALI.
//
//  Di perangkat ini kejadiannya nyata: 77 dari 324 kontak bernama
//  muncul ganda, mis. "sari" sebagai 6281000000004@s.whatsapp.net
//  dan 100000000000002@lid.
//
//  Uji di sini mengunci janji-janji berikut:
//
//   1. Baris LID dan baris nomor satu orang menjadi SATU baris.
//   2. Yang dipertahankan adalah JID nomor telepon.
//   3. Nama kustom (pilihan pengguna) tidak kalah saat digabung.
//   4. Blokir ikut bergabung (blokir berlaku untuk orangnya).
//   5. Pasangan yang tidak tercatat TIDAK digabung — dua orang
//      berbeda tidak boleh tersatukan hanya karena namanya mirip.
//
//  Yang TIDAK boleh berubah: kolom sekali_* dan cadangan_*/ditahan
//  tidak disentuh sama sekali oleh berkas ini.
// =========================================================

package mobile

import (
	"testing"
)

// namaPerJID memetakan JID → nama dari hasil daftarKontak.
func namaPerJID(ks []Kontak) map[string]string {
	m := make(map[string]string, len(ks))
	for _, k := range ks {
		m[k.JID] = k.Nama
	}
	return m
}

// Baris LID dan baris nomor telepon satu orang harus menjadi satu
// baris, dan JID nomor telepon yang dipertahankan.
func TestDaftarKontakGabungLIDdanNomor(t *testing.T) {
	st := storeUji(t)

	if err := st.simpanKontak(Kontak{JID: "100000000000002@lid", Nama: "sari"}); err != nil {
		t.Fatalf("simpanKontak LID: %v", err)
	}
	if err := st.simpanKontak(Kontak{JID: "6281000000004@s.whatsapp.net", Nama: "sari"}); err != nil {
		t.Fatalf("simpanKontak PN: %v", err)
	}
	if err := st.simpanPasanganLID("100000000000002@lid", "6281000000004@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}

	ks, err := st.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	if len(ks) != 1 {
		t.Fatalf("harus 1 baris (satu orang), dapat %d: %+v", len(ks), ks)
	}
	if ks[0].JID != "6281000000004@s.whatsapp.net" {
		t.Fatalf("JID yang dipertahankan harus nomor telepon, dapat %q", ks[0].JID)
	}
	if ks[0].Nama != "sari" {
		t.Fatalf("nama harus ikut, dapat %q", ks[0].Nama)
	}
}

// Nama yang hanya dikenal pada salah satu bentuk JID harus dipakai
// untuk baris gabungan. Pesan grup sering datang sebagai LID,
// sedangkan daftar anggota memakai nomor telepon.
func TestDaftarKontakNamaDariBentukLain(t *testing.T) {
	st := storeUji(t)

	// LID bernama, nomor telepon tanpa nama.
	if err := st.simpanKontak(Kontak{JID: "1041@lid", Nama: "Dewi"}); err != nil {
		t.Fatalf("simpanKontak LID: %v", err)
	}
	if err := st.simpanKontak(Kontak{JID: "6281234@s.whatsapp.net", Nama: ""}); err != nil {
		t.Fatalf("simpanKontak PN: %v", err)
	}
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}

	ks, err := st.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	if len(ks) != 1 {
		t.Fatalf("harus 1 baris, dapat %d: %+v", len(ks), ks)
	}
	if ks[0].Nama != "Dewi" {
		t.Fatalf("nama dari baris LID harus terbawa, dapat %q", ks[0].Nama)
	}
}

// Nama kustom pilihan pengguna tidak boleh kalah saat dua baris
// digabung, bahkan kalau baris yang menang bentuknya lain.
func TestDaftarKontakGabungPertahankanNamaKustom(t *testing.T) {
	st := storeUji(t)

	// Nama kustom ada di baris LID; baris nomor telepon bernama lain.
	if err := st.simpanKontak(Kontak{JID: "1041@lid", Nama: "Panggilan Sayang"}); err != nil {
		t.Fatalf("simpanKontak LID: %v", err)
	}
	if err := st.setNamaKontak("1041@lid", "Panggilan Sayang"); err != nil {
		t.Fatalf("setNamaKontak: %v", err)
	}
	if err := st.simpanKontak(Kontak{JID: "6281234@s.whatsapp.net", Nama: "Dewi"}); err != nil {
		t.Fatalf("simpanKontak PN: %v", err)
	}
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}

	ks, err := st.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	if len(ks) != 1 {
		t.Fatalf("harus 1 baris, dapat %d: %+v", len(ks), ks)
	}
	if ks[0].Nama != "Panggilan Sayang" {
		t.Fatalf("nama kustom harus menang, dapat %q", ks[0].Nama)
	}
	if ks[0].JID != "6281234@s.whatsapp.net" {
		t.Fatalf("JID tetap nomor telepon, dapat %q", ks[0].JID)
	}
}

// Blokir berlaku untuk orangnya: kalau salah satu bentuk JID
// diblokir, baris gabungan harus tetap diblokir.
func TestDaftarKontakGabungBlokirIkut(t *testing.T) {
	st := storeUji(t)

	_ = st.simpanKontak(Kontak{JID: "1041@lid", Nama: "Dewi"})
	_ = st.simpanKontak(Kontak{JID: "6281234@s.whatsapp.net", Nama: "Dewi"})
	if err := st.setBlokirKontak("6281234@s.whatsapp.net", true); err != nil {
		t.Fatalf("setBlokirKontak: %v", err)
	}
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}

	ks, err := st.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	if len(ks) != 1 {
		t.Fatalf("harus 1 baris, dapat %d: %+v", len(ks), ks)
	}
	if !ks[0].Diblokir {
		t.Fatalf("blokir harus ikut ke baris gabungan: %+v", ks[0])
	}
}

// Nama buku telepon HP harus menang atas push name saat dua baris
// orang yang sama digabung. Tanpa aturan prioritas, urutan baris dari
// SQL yang menentukan nama hasil — dan push name dari baris LID bisa
// menimpa nama buku telepon ("Budi Santoso" menjadi "Budi S.").
func TestDaftarKontakNamaHPMenangAtasPushName(t *testing.T) {
	st := storeUji(t)

	// Baris nomor: nama dari buku telepon HP.
	if err := st.simpanKontak(Kontak{JID: "6281000000001@s.whatsapp.net", Nama: "Budi Santoso"}); err != nil {
		t.Fatalf("simpanKontak PN: %v", err)
	}
	if err := st.simpanNamaBukuTelepon("6281000000001@s.whatsapp.net", "Budi Santoso"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	// Baris LID: push name.
	if err := st.simpanKontak(Kontak{JID: "1041@lid", Nama: "Budi S."}); err != nil {
		t.Fatalf("simpanKontak LID: %v", err)
	}
	if err := st.simpanPasanganLID("1041@lid", "6281000000001@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}

	ks, err := st.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	if len(ks) != 1 {
		t.Fatalf("harus 1 baris, dapat %d: %+v", len(ks), ks)
	}
	if ks[0].Nama != "Budi Santoso" {
		t.Fatalf("nama buku telepon harus menang, dapat %q", ks[0].Nama)
	}
}

// Nama kustom menang atas nama buku telepon, sesuai urutan prioritas
// yang didokumentasikan di README.
func TestDaftarKontakKustomMenangAtasNamaHP(t *testing.T) {
	st := storeUji(t)

	_ = st.simpanNamaBukuTelepon("6281234@s.whatsapp.net", "Budi Santoso")
	if err := st.setNamaKontak("6281234@s.whatsapp.net", "Arya"); err != nil {
		t.Fatalf("setNamaKontak: %v", err)
	}

	ks, err := st.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	if len(ks) != 1 || ks[0].Nama != "Arya" {
		t.Fatalf("nama kustom harus menang: %+v", ks)
	}
}

// Nama sampah ("." atau "?") tidak boleh menang atas nama sungguhan
// saat dua baris digabung, meski letaknya di baris yang bentuknya
// dipertahankan.
func TestDaftarKontakNamaSampahTidakMenang(t *testing.T) {
	st := storeUji(t)

	_ = st.simpanKontak(Kontak{JID: "6281000000005@s.whatsapp.net", Nama: "gita"})
	_ = st.simpanKontak(Kontak{JID: "1041@lid", Nama: "."})
	if err := st.simpanPasanganLID("1041@lid", "6281000000005@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}

	ks, err := st.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	if len(ks) != 1 {
		t.Fatalf("harus 1 baris, dapat %d: %+v", len(ks), ks)
	}
	if ks[0].Nama != "gita" {
		t.Fatalf("nama sampah tidak boleh menang, dapat %q", ks[0].Nama)
	}
}

// Tanpa catatan pasangan, dua JID tetap dua baris. Ini penting:
// menggabungkan berdasarkan nama saja akan menyatukan dua orang
// berbeda yang kebetulan bernama sama.
func TestDaftarKontakTanpaPasanganTidakDigabung(t *testing.T) {
	st := storeUji(t)

	_ = st.simpanKontak(Kontak{JID: "1041@lid", Nama: "dodi"})
	_ = st.simpanKontak(Kontak{JID: "6281000000008@s.whatsapp.net", Nama: "dodi"})
	_ = st.simpanKontak(Kontak{JID: "6281000000007@s.whatsapp.net", Nama: "dodi"})

	ks, err := st.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	if len(ks) != 3 {
		t.Fatalf("tanpa pasangan harus tetap 3 baris, dapat %d: %+v", len(ks), ks)
	}
}

// Nama yang menempel di pesan harus tetap terpakai, termasuk saat
// pesan itu tersimpan di bawah LID sedangkan baris kontaknya
// memakai nomor telepon.
func TestDaftarKontakNamaPesanLewatPasangan(t *testing.T) {
	st := storeUji(t)

	_ = st.simpanKontak(Kontak{JID: "6281234@s.whatsapp.net", Nama: ""})
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	pesanUji(t, st, "1041@lid", "m1", "halo", 1, false)
	if _, err := st.db.Exec(
		`update pesan set pengirim = ?, pengirim_nama = ? where id = ?`,
		"1041@lid", "Dewi", "m1"); err != nil {
		t.Fatalf("update pesan: %v", err)
	}

	ks, err := st.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	if len(ks) != 1 {
		t.Fatalf("harus 1 baris, dapat %d: %+v", len(ks), ks)
	}
	if ks[0].Nama != "Dewi" {
		t.Fatalf("nama dari pesan harus terbawa lewat pasangan, dapat %q", ks[0].Nama)
	}
}

// Bentuk berperangkat (`1041:63@lid`) tetap satu baris dengan bentuk
// dasarnya — perilaku lama yang tidak boleh rusak.
func TestDaftarKontakGabungBentukBerperangkat(t *testing.T) {
	st := storeUji(t)

	_ = st.simpanKontak(Kontak{JID: "1041@lid", Nama: "Dewi"})
	_ = st.simpanKontak(Kontak{JID: "1041:63@lid", Nama: ""})

	ks, err := st.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	if len(ks) != 1 {
		t.Fatalf("harus 1 baris, dapat %d: %+v", len(ks), ks)
	}
	if ks[0].JID != "1041@lid" {
		t.Fatalf("bentuk tanpa akhiran perangkat yang dipertahankan, dapat %q", ks[0].JID)
	}
	if ks[0].Nama != "Dewi" {
		t.Fatalf("nama harus ikut, dapat %q", ks[0].Nama)
	}
}

// JID grup dan broadcast bukan orang: tidak boleh muncul sebagai
// kontak meski pernah mengirim pesan.
func TestDaftarKontakLewatiGrupDanBroadcast(t *testing.T) {
	st := storeUji(t)

	pesanUji(t, st, "120363000000000001@g.us", "m1", "halo", 1, false)
	if _, err := st.db.Exec(
		`update pesan set pengirim = ?, pengirim_nama = ? where id = ?`,
		"120363000000000001@g.us", "Grup", "m1"); err != nil {
		t.Fatalf("update pesan: %v", err)
	}

	ks, err := st.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	for _, k := range ks {
		if k.JID == "120363000000000001@g.us" {
			t.Fatalf("grup tidak boleh jadi kontak: %+v", ks)
		}
	}
}

// tersimpanPerJID memetakan JID → penanda tersimpan dari daftarKontak.
func tersimpanPerJID(ks []Kontak) map[string]bool {
	m := make(map[string]bool, len(ks))
	for _, k := range ks {
		m[k.JID] = k.Tersimpan
	}
	return m
}

// Penanda `Tersimpan` dipakai pemilih kontak asisten AI: hanya orang
// yang benar-benar disimpan pengguna yang boleh tampil di sana.
func TestDaftarKontakMenandaiTersimpan(t *testing.T) {
	st := storeUji(t)

	// Disimpan lewat buku telepon HP.
	hp := "6281111111111@s.whatsapp.net"
	if err := st.simpanNamaBukuTelepon(hp, "Budi Santoso"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	// Dinamai sendiri oleh pengguna di WhatsPett.
	kustom := "6282222222222@s.whatsapp.net"
	if err := st.setNamaKontak(kustom, "Panggilan Sayang"); err != nil {
		t.Fatalf("setNamaKontak: %v", err)
	}
	// Hanya push name dari WhatsApp: belum tentu disimpan pengguna.
	push := "6283333333333@s.whatsapp.net"
	if err := st.simpanKontak(Kontak{JID: push, Nama: "Nama WhatsApp"}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}
	// Baris yang lahir dari blokir (nama kosong).
	diblokir := "6284444444444@s.whatsapp.net"
	if err := st.setBlokirKontak(diblokir, true); err != nil {
		t.Fatalf("setBlokirKontak: %v", err)
	}
	// Pengirim pesan yang belum pernah disimpan.
	pengirim := "6285555555555@s.whatsapp.net"
	pesanUji(t, st, pengirim, "m1", "halo", 1, false)
	if _, err := st.db.Exec(
		`update pesan set pengirim = ?, pengirim_nama = ? where id = ?`,
		pengirim, "Orang Asing", "m1"); err != nil {
		t.Fatalf("update pesan: %v", err)
	}
	// Satu orang: baris LID tanpa nama buku telepon + baris nomor
	// yang tersimpan.
	lid := "100000000000009@lid"
	pn := "6286666666666@s.whatsapp.net"
	_ = st.simpanKontak(Kontak{JID: lid, Nama: "sari"})
	if err := st.simpanNamaBukuTelepon(pn, "Sari Wulandari"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon PN: %v", err)
	}
	if err := st.simpanPasanganLID(lid, pn, "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}

	ks, err := st.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	tersimpan := tersimpanPerJID(ks)
	for _, j := range []string{hp, kustom} {
		if !tersimpan[j] {
			t.Fatalf("%s harus tersimpan: %+v", j, ks)
		}
	}
	for _, j := range []string{push, diblokir, pengirim} {
		if tersimpan[j] {
			t.Fatalf("%s tidak boleh tersimpan: %+v", j, ks)
		}
	}
	if len(ks) != 6 {
		t.Fatalf("harus 6 baris (pasangan LID→nomor digabung), dapat %d: %+v", len(ks), ks)
	}
	if !tersimpan[pn] {
		t.Fatalf("baris gabungan %s harus tersimpan: %+v", pn, ks)
	}
	if tersimpan[lid] {
		t.Fatalf("baris LID sudah digabung ke nomor, tidak boleh berdiri sendiri: %+v", ks)
	}
}
