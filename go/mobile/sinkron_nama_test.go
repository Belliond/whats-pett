// =========================================================
//  Uji pemisahan nama buku alamat vs push name
//
//  Latar belakang: nama buku alamat (dari kanal app state
//  `critical_unblock_low`) dan push name dulu ditumpuk di SATU kolom,
//  sehingga judul percakapan tidak bisa membedakan "kontak yang
//  disimpan" dari "orang yang belum disimpan". Akibatnya kontak yang
//  disimpan di WhatsApp — tetapi tidak ada di buku telepon perangkat —
//  tampil sebagai nomor.
//
//  Uji di sini mengunci janji:
//
//   1. FullName/FirstName dianggap nama buku alamat.
//   2. PushName/BusinessName BUKAN nama buku alamat.
//   3. Nama buku alamat menjadi judul percakapan (termasuk lewat LID).
//   4. Push name saja TIDAK menjadi judul; percakapan tetap nomor.
//   5. Nomor tersamar ditolak di kedua jalur.
// =========================================================

package mobile

import "testing"

func TestNamaAlamatDariInfo(t *testing.T) {
	kasus := []struct {
		nama string
		info namaInfo
		mau  string
	}{
		{"full menang", namaInfo{FullName: "Maalik anak deni", FirstName: "x", PushName: "c"}, "Maalik anak deni"},
		{"first dipakai kalau full kosong", namaInfo{FirstName: "Budi", PushName: "b"}, "Budi"},
		{"push name saja bukan alamat", namaInfo{PushName: "c"}, ""},
		{"bisnis bukan alamat", namaInfo{BusinessName: "Toko"}, ""},
		{"tersamar ditolak", namaInfo{FullName: "+62∙∙∙∙∙∙∙∙∙23", PushName: "c"}, ""},
		{"tanda hubung ditolak", namaInfo{FullName: "-", FirstName: "Budi"}, "Budi"},
	}
	for _, k := range kasus {
		if got := namaAlamatDariInfo(k.info); got != k.mau {
			t.Fatalf("%s: dapat %q, mau %q", k.nama, got, k.mau)
		}
	}
}

func TestNamaWADariInfo(t *testing.T) {
	if got := namaWADariInfo(namaInfo{PushName: "c", BusinessName: "Toko"}); got != "c" {
		t.Fatalf("push name tidak dipakai: %q", got)
	}
	if got := namaWADariInfo(namaInfo{BusinessName: "Toko"}); got != "Toko" {
		t.Fatalf("nama bisnis tidak dipakai: %q", got)
	}
	if got := namaWADariInfo(namaInfo{FullName: "Maalik"}); got != "" {
		t.Fatalf("full name bocor ke jalur push name: %q", got)
	}
}

// Nama buku alamat WhatsApp menjadi judul percakapan walau nomornya
// tidak ada di buku telepon perangkat, dan push name tidak menimpanya.
func TestNamaBukuAlamatWAJadiJudulChat(t *testing.T) {
	b := bridgeUji(t)
	const pn = "6283194811784@s.whatsapp.net"
	const lid = "81668970963191@lid"
	if err := b.store.simpanPasanganLID(lid, pn, "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	if err := b.store.simpanChat(lid, "", "halo", 5); err != nil {
		t.Fatalf("simpanChat: %v", err)
	}
	if err := b.store.simpanNamaBukuTelepon(pn, "Maalik anak deni"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	// Push name orangnya datang belakangan; tidak boleh menimpa.
	if err := b.store.simpanKontak(Kontak{JID: pn, Nama: "c"}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}

	cs := b.store.segarkanNamaChatDaftar(mustChat(t, b))
	if len(cs) != 1 || cs[0].Nama != "Maalik anak deni" {
		t.Fatalf("judul chat bukan nama buku alamat: %+v", cs)
	}
}

// Tanpa nama buku alamat, percakapan 1:1 yang hanya punya push name
// tetap tampil sebagai nomor — sama seperti WhatsApp untuk orang yang
// belum disimpan.
func TestPushNameSajaTetapNomor(t *testing.T) {
	b := bridgeUji(t)
	const pn = "628984884665@s.whatsapp.net"
	if err := b.store.simpanChat(pn, "", "halo", 5); err != nil {
		t.Fatalf("simpanChat: %v", err)
	}
	if err := b.store.simpanKontak(Kontak{JID: pn, Nama: "GGS Service - Dinda"}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}

	cs := b.store.segarkanNamaChatDaftar(mustChat(t, b))
	if len(cs) != 1 {
		t.Fatalf("jumlah chat: %d", len(cs))
	}
	if cs[0].Nama != "" {
		t.Fatalf("push name dipakai sebagai judul: %q", cs[0].Nama)
	}
	if cs[0].Nomor != "628984884665" {
		t.Fatalf("nomor tidak dikirim untuk ditampilkan: %q", cs[0].Nomor)
	}
}
