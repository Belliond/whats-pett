// =========================================================
//  Uji nama dari buku telepon HP
//
//  Latar belakang: WhatsApp menampilkan nama kontak dari BUKU
//  TELEPON perangkat, bukan dari push name WhatsApp. Aplikasi ini
//  dulu hanya memakai push name, sehingga nama di WhatsPett
//  berbeda dari WhatsApp asli ("Budi S." vs "Budi Santoso").
//
//  Uji di sini mengunci janji:
//
//   1. Nomor dinormalkan lintas format (+62, 0, spasi, tanda hubung).
//   2. Nama buku telepon menang atas nama WhatsApp.
//   3. Nama yang dipilih pengguna (kustom) tetap menang atas semuanya.
//   4. Kontak baru yang disimpan di buku telepon HP (dan belum pernah
//      mengobrol) ikut masuk buku alamat sebagai kontak tersimpan,
//      supaya bisa dipilih di daftar AI.
//   5. Nama tersamar dan nomor layanan pendek ditolak.
//   6. Nama percakapan ikut diperbarui.
// =========================================================

package mobile

import "testing"

// ---------------------------------------------------------
//  Normalisasi nomor
// ---------------------------------------------------------

func TestNormalNomor(t *testing.T) {
	kasus := map[string]string{
		"+62 812-3456-7890": "6281234567890",
		"0812-3456-7890":    "6281234567890",
		"6281234567890":     "6281234567890",
		"+6281234567890":    "6281234567890",
		"0812 3456 7890":    "6281234567890",
		"(0812) 3456-7890":  "6281234567890",
		"+1 415 555 0100":   "14155550100",
		"":                  "",
	}
	for masuk, mau := range kasus {
		if got := normalNomor(masuk); got != mau {
			t.Fatalf("normalNomor(%q) = %q, mau %q", masuk, got, mau)
		}
	}
}

// ---------------------------------------------------------
//  Impor
// ---------------------------------------------------------

// Nama buku telepon harus MENANG atas push name WhatsApp, karena
// WhatsApp sendiri menampilkan nama dari buku telepon.
func TestBukuTeleponMenangAtasNamaWA(t *testing.T) {
	st := storeUji(t)
	jid := "6281000000001@s.whatsapp.net"

	// Push name dari WhatsApp.
	if err := st.simpanKontak(Kontak{JID: jid, Nama: "Budi S."}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}
	// Nama dari buku telepon HP.
	if err := st.simpanNamaBukuTelepon(jid, "Budi Santoso"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	if got := st.namaKontak(jid); got != "Budi Santoso" {
		t.Fatalf("nama buku telepon tidak menang: %q", got)
	}

	// Push name berikutnya TIDAK boleh menimpanya.
	if err := st.simpanKontak(Kontak{JID: jid, Nama: "Budi S."}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}
	if got := st.namaKontak(jid); got != "Budi Santoso" {
		t.Fatalf("nama buku telepon tertimpa push name: %q", got)
	}
}

// Nama yang diketik pengguna di WhatsPett tetap menang.
func TestBukuTeleponTidakTimpaKustom(t *testing.T) {
	st := storeUji(t)
	jid := "6281000000001@s.whatsapp.net"

	if err := st.setNamaKontak(jid, "Panggilan Sayang"); err != nil {
		t.Fatalf("setNamaKontak: %v", err)
	}
	if err := st.simpanNamaBukuTelepon(jid, "Budi Santoso"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	if got := st.namaKontak(jid); got != "Panggilan Sayang" {
		t.Fatalf("nama kustom tertimpa buku telepon: %q", got)
	}
}

// Nama tersamar tidak boleh masuk lewat jalur buku telepon.
func TestBukuTeleponTolakNamaTersamar(t *testing.T) {
	st := storeUji(t)
	jid := "6281000000001@s.whatsapp.net"
	if err := st.simpanKontak(Kontak{JID: jid, Nama: "Budi S."}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}
	if err := st.simpanNamaBukuTelepon(jid, nomorTersamar); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	if got := st.namaKontak(jid); got != "Budi S." {
		t.Fatalf("nama tersamar masuk lewat buku telepon: %q", got)
	}
}

// Impor mencocokkan nomor lintas format ke JID yang sudah dikenal,
// DAN memasukkan kontak buku telepon yang belum dikenal sebagai baris
// kontak baru.
func TestImporBukuTeleponCocokkanNomor(t *testing.T) {
	b := bridgeUji(t)

	// Dua kontak yang sudah dikenal, ditulis dalam format JID.
	for jid, nama := range map[string]string{
		"6281000000001@s.whatsapp.net": "Budi S.",
		"6281000000006@s.whatsapp.net": "Timmy",
	} {
		if err := b.store.simpanKontak(Kontak{JID: jid, Nama: nama}); err != nil {
			t.Fatalf("simpanKontak: %v", err)
		}
	}

	// Buku telepon memakai format "+62 ..." dan "0...".
	daftar := `[
		{"nama":"Budi Santoso","nomor":"+62 810-0000-0001"},
		{"nama":"Timmy Wijaya","nomor":"0810-0000-0006"},
		{"nama":"Orang Asing","nomor":"+62 899-9999-9999"}
	]`
	if _, err := b.ImporBukuTelepon(daftar); err != nil {
		t.Fatalf("ImporBukuTelepon: %v", err)
	}

	if got := b.store.namaKontak("6281000000001@s.whatsapp.net"); got != "Budi Santoso" {
		t.Fatalf("nama tidak cocok: %q", got)
	}
	if got := b.store.namaKontak("6281000000006@s.whatsapp.net"); got != "Timmy Wijaya" {
		t.Fatalf("nama tidak cocok: %q", got)
	}
	// Nomor yang belum pernah mengobrol tetapi tersimpan di buku
	// telepon tetap harus muncul sebagai kontak tersimpan.
	if got := b.store.namaKontak("6289999999999@s.whatsapp.net"); got != "Orang Asing" {
		t.Fatalf("kontak baru buku telepon tidak dibuat: %q", got)
	}
}

// Kontak baru yang disimpan di buku telepon HP harus muncul di daftar
// kontak dengan penanda tersimpan, supaya bisa dipilih di daftar AI.
func TestImporBukuTeleponKontakBaruTersimpan(t *testing.T) {
	b := bridgeUji(t)
	daftar := `[{"nama":"Sari Baru","nomor":"0812-1111-2222"}]`
	for i := 0; i < 2; i++ {
		if _, err := b.ImporBukuTelepon(daftar); err != nil {
			t.Fatalf("ImporBukuTelepon: %v", err)
		}
	}

	ks, err := b.store.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	jumlah := 0
	for _, k := range ks {
		if k.JID != "6281211112222@s.whatsapp.net" {
			continue
		}
		jumlah++
		if k.Nama != "Sari Baru" {
			t.Fatalf("nama salah: %q", k.Nama)
		}
		if !k.Tersimpan {
			t.Fatalf("kontak baru harus bertanda tersimpan: %+v", k)
		}
	}
	if jumlah != 1 {
		t.Fatalf("harus tepat 1 baris kontak baru (tanpa duplikat), dapat %d: %+v", jumlah, ks)
	}
}

// Nomor layanan pendek bukan orang dan tidak boleh diproses.
func TestImporBukuTeleponLewatiNomorPendek(t *testing.T) {
	b := bridgeUji(t)
	if err := b.store.simpanKontak(Kontak{JID: "188@s.whatsapp.net", Nama: "lama"}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}
	daftar := `[{"nama":"Contact Center","nomor":"188"}]`
	if _, err := b.ImporBukuTelepon(daftar); err != nil {
		t.Fatalf("ImporBukuTelepon: %v", err)
	}
	if got := b.store.namaKontak("188@s.whatsapp.net"); got != "lama" {
		t.Fatalf("nomor pendek dipakai: %q", got)
	}
}

// Nama percakapan ikut diperbarui, karena daftar chat membaca dari
// tabel `chat`, bukan dari `kontak`.
func TestImporBukuTeleponPerbaruiNamaChat(t *testing.T) {
	b := bridgeUji(t)
	jid := "6281000000001@s.whatsapp.net"

	if err := b.store.simpanKontak(Kontak{JID: jid, Nama: "Budi S."}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}
	if err := b.store.simpanChat(jid, "Budi S.", "", 0); err != nil {
		t.Fatalf("simpanChat: %v", err)
	}

	daftar := `[{"nama":"Budi Santoso","nomor":"+6281000000001"}]`
	if _, err := b.ImporBukuTelepon(daftar); err != nil {
		t.Fatalf("ImporBukuTelepon: %v", err)
	}

	cs, err := b.store.daftarChat()
	if err != nil {
		t.Fatalf("daftarChat: %v", err)
	}
	ada := false
	for _, c := range cs {
		if c.JID == jid {
			ada = true
			if c.Nama != "Budi Santoso" {
				t.Fatalf("nama chat tidak diperbarui: %q", c.Nama)
			}
		}
	}
	if !ada {
		t.Fatal("chat tidak ditemukan")
	}
}

// Nama chat kustom tidak boleh ditimpa penyegaran.
func TestImporBukuTeleponTidakTimpaNamaChatKustom(t *testing.T) {
	b := bridgeUji(t)
	jid := "6281000000001@s.whatsapp.net"

	if err := b.store.simpanChat(jid, "Budi S.", "", 0); err != nil {
		t.Fatalf("simpanChat: %v", err)
	}
	if err := b.store.setNamaChatKustom(jid, "Nama Pilihanku"); err != nil {
		t.Fatalf("setNamaChatKustom: %v", err)
	}
	if err := b.store.simpanKontak(Kontak{JID: jid, Nama: "Budi S."}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}

	daftar := `[{"nama":"Budi Santoso","nomor":"+6281000000001"}]`
	if _, err := b.ImporBukuTelepon(daftar); err != nil {
		t.Fatalf("ImporBukuTelepon: %v", err)
	}

	cs, err := b.store.daftarChat()
	if err != nil {
		t.Fatalf("daftarChat: %v", err)
	}
	for _, c := range cs {
		if c.JID == jid && c.Nama != "Nama Pilihanku" {
			t.Fatalf("nama chat kustom tertimpa: %q", c.Nama)
		}
	}
}

// Daftar kosong atau rusak tidak boleh merusak apa pun.
func TestImporBukuTeleponDaftarRusak(t *testing.T) {
	b := bridgeUji(t)
	if _, err := b.ImporBukuTelepon("{bukan json}"); err == nil {
		t.Fatal("JSON rusak harus menghasilkan galat")
	}
	if _, err := b.ImporBukuTelepon("[]"); err != nil {
		t.Fatalf("daftar kosong: %v", err)
	}
}

// Nomor yang punya PERCAKAPAN tetapi belum punya baris `kontak` tetap
// harus mendapat nama. Dulu kandidat JID hanya diambil dari tabel
// `kontak`, jadi percakapan berbentuk nomor yang belum pernah dibuatkan
// baris kontak jatuh ke tampilan nomor ("+62 831-9481-1784") walau
// nomornya tersimpan di buku telepon HP.
func TestImporBukuTeleponIsiNomorPunyaChat(t *testing.T) {
	b := bridgeUji(t)
	jid := "6283194811784@s.whatsapp.net"
	if err := b.store.simpanChat(jid, "", "halo", 5); err != nil {
		t.Fatalf("simpanChat: %v", err)
	}

	daftar := `[{"nama":"Petrus","nomor":"+62 831-9481-1784"}]`
	if _, err := b.ImporBukuTelepon(daftar); err != nil {
		t.Fatalf("ImporBukuTelepon: %v", err)
	}

	if got := b.store.namaKontak(jid); got != "Petrus" {
		t.Fatalf("kontak tidak dibuat/diisi: %q", got)
	}
	cs := b.store.segarkanNamaChatDaftar(mustChat(t, b))
	if len(cs) != 1 || cs[0].Nama != "Petrus" {
		t.Fatalf("judul chat tidak memakai nama buku telepon: %+v", cs)
	}
}

// Orang yang datang sebagai LID hanya punya nomornya di `pasangan_jid`.
// Nomor itu juga harus jadi kandidat, supaya percakapan LID mendapat
// nama dari buku telepon.
func TestImporBukuTeleponLewatPasanganLID(t *testing.T) {
	b := bridgeUji(t)
	const lid = "14199665238156@lid"
	const pn = "6288276694644@s.whatsapp.net"
	if err := b.store.simpanPasanganLID(lid, pn, "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	if err := b.store.simpanChat(lid, "", "halo", 5); err != nil {
		t.Fatalf("simpanChat: %v", err)
	}

	daftar := `[{"nama":"Bot Saya","nomor":"+62 882-7669-4644"}]`
	if _, err := b.ImporBukuTelepon(daftar); err != nil {
		t.Fatalf("ImporBukuTelepon: %v", err)
	}

	if got := b.store.namaKontak(pn); got != "Bot Saya" {
		t.Fatalf("kontak pasangan tidak diisi: %q", got)
	}
	cs := b.store.segarkanNamaChatDaftar(mustChat(t, b))
	if len(cs) != 1 || cs[0].Nama != "Bot Saya" {
		t.Fatalf("judul chat LID tidak memakai nama buku telepon: %+v", cs)
	}
}

// mustChat membaca daftar chat mentah (tanpa penyegaran nama).
func mustChat(t *testing.T, b *Bridge) []Chat {
	t.Helper()
	cs, err := b.store.daftarChat()
	if err != nil {
		t.Fatalf("daftarChat: %v", err)
	}
	return cs
}
