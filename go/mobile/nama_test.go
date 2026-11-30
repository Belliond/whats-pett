// =========================================================
//  Uji nama kontak tidak boleh tertimpa nomor tersamar
//
//  Latar belakang: WhatsApp mengirim atribut `display_name` di
//  daftar anggota grup berisi NOMOR TERSAMAR ("+62∙∙∙∙∙∙∙∙∙23"),
//  bukan nama orang. whatsmeow menamai field itu `DisplayName`,
//  dan kode yang memperlakukannya sebagai nama akan menimpa nama
//  asli di buku alamat — berulang setiap info grup dimuat.
//
//  Uji di sini mengunci janji:
//
//   1. Nomor tersamar dikenali, nomor telepon biasa tidak.
//   2. Nama tersamar tidak pernah masuk buku alamat.
//   3. Nama asli tidak tertimpa nama tersamar.
//   4. Nama yang dipilih pengguna (kustom) tidak pernah disentuh.
//   5. Nama yang terlanjur rusak dibersihkan saat basis data dibuka.
// =========================================================

package mobile

import (
	"path/filepath"
	"testing"
)

// nomorTersamar adalah bentuk yang benar-benar dikirim WhatsApp:
// awalan negara, deretan titik samar (U+2022), lalu dua digit akhir.
const nomorTersamar = "+62\u2022\u2022\u2022\u2022\u2022\u2022\u2022\u2022\u202223"

// ---------------------------------------------------------
//  Pengenalan
// ---------------------------------------------------------

func TestNamaTersamarDikenali(t *testing.T) {
	ya := []string{
		nomorTersamar,
		"+62\u2022\u2022\u2022\u2022\u2022\u2022\u2022\u2022\u2022\u202200",
		"+1\u2022\u2022\u2022\u2022\u2022\u2022\u2022\u202280",
	}
	for _, s := range ya {
		if !namaTersamar(s) {
			t.Fatalf("harus dikenali tersamar: %q", s)
		}
	}
}

func TestNamaAsliBukanTersamar(t *testing.T) {
	tidak := []string{
		"",
		"Dewi",
		"Siti Aminah",
		".",
		"ol",
		"Pengguna",
		"+62 812-3456-7890", // nomor yang ditulis manusia
		"+6281234567890",    // nomor tanpa spasi
		"IF195",
		"Budi S.",
		"benedic karl winata",
		"StfuMart",
	}
	for _, s := range tidak {
		if namaTersamar(s) {
			t.Fatalf("salah dikenali tersamar: %q", s)
		}
	}
}

// ---------------------------------------------------------
//  Penyimpanan
// ---------------------------------------------------------

// Nama tersamar tidak boleh menimpa nama asli yang sudah ada.
func TestSimpanKontakTolakNamaTersamar(t *testing.T) {
	st := storeUji(t)
	if err := st.simpanKontak(Kontak{JID: "6281234@s.whatsapp.net", Nama: "Budi S."}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}

	// Inilah yang dulu terjadi setiap kali info grup dimuat.
	if err := st.simpanKontak(Kontak{JID: "6281234@s.whatsapp.net", Nama: nomorTersamar}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}

	if got := st.namaKontak("6281234@s.whatsapp.net"); got != "Budi S." {
		t.Fatalf("nama asli tertimpa nomor tersamar: %q", got)
	}
}

// Baris baru yang hanya punya nama tersamar tidak perlu dibuat
// berisi deretan titik: lebih baik tanpa nama.
func TestSimpanKontakNamaTersamarJadiKosong(t *testing.T) {
	st := storeUji(t)
	if err := st.simpanKontak(Kontak{JID: "6289999@s.whatsapp.net", Nama: nomorTersamar}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}
	if got := st.namaKontak("6289999@s.whatsapp.net"); got != "" {
		t.Fatalf("nama tersamar tersimpan: %q", got)
	}
}

// Nama kustom (dipilih pengguna) tidak pernah ditimpa, bahkan oleh
// nama asli dari WhatsApp — apalagi nomor tersamar.
func TestSimpanKontakTidakTimpaKustom(t *testing.T) {
	st := storeUji(t)
	if err := st.setNamaKontak("6281234@s.whatsapp.net", "Panggilan Sayang"); err != nil {
		t.Fatalf("setNamaKontak: %v", err)
	}
	_ = st.simpanKontak(Kontak{JID: "6281234@s.whatsapp.net", Nama: nomorTersamar})
	if got := st.namaKontak("6281234@s.whatsapp.net"); got != "Panggilan Sayang" {
		t.Fatalf("nama kustom tertimpa: %q", got)
	}
}

// ---------------------------------------------------------
//  Pembersihan nama yang terlanjur rusak
// ---------------------------------------------------------

// Nama tersamar yang sudah tersimpan sebelum perbaikan harus
// dibersihkan saat basis data dibuka, supaya tidak tampil selamanya.
func TestBersihkanNamaSamarSaatBuka(t *testing.T) {
	berkas := filepath.Join(t.TempDir(), "t.db")

	st, err := bukaStore(berkas)
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	// Tulis langsung, meniru keadaan basis data lama: baris yang
	// sudah berisi nomor tersamar.
	if _, err := st.db.Exec(`
		insert into kontak (jid, nama, nama_whatsapp, kustom, diperbarui)
		values ('6281234@s.whatsapp.net', ?, ?, 0, 0)`,
		nomorTersamar, nomorTersamar); err != nil {
		st.tutup()
		t.Fatalf("insert: %v", err)
	}
	st.tutup()

	// Buka ulang: pembersihan berjalan.
	st2, err := bukaStore(berkas)
	if err != nil {
		t.Fatalf("bukaStore ulang: %v", err)
	}
	t.Cleanup(st2.tutup)

	if got := st2.namaKontak("6281234@s.whatsapp.net"); got != "" {
		t.Fatalf("nama tersamar tidak dibersihkan: %q", got)
	}
}

// Pembersihan TIDAK boleh menyentuh nama yang dipilih pengguna,
// meskipun bentuknya kebetulan mirip nomor.
func TestBersihkanNamaSamarLewatiKustom(t *testing.T) {
	berkas := filepath.Join(t.TempDir(), "t.db")

	st, err := bukaStore(berkas)
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	if _, err := st.db.Exec(`
		insert into kontak (jid, nama, kustom, diperbarui)
		values ('6281234@s.whatsapp.net', ?, 1, 0)`, nomorTersamar); err != nil {
		st.tutup()
		t.Fatalf("insert: %v", err)
	}
	st.tutup()

	st2, err := bukaStore(berkas)
	if err != nil {
		t.Fatalf("bukaStore ulang: %v", err)
	}
	t.Cleanup(st2.tutup)

	if got := st2.namaKontak("6281234@s.whatsapp.net"); got != nomorTersamar {
		t.Fatalf("nama kustom ikut dibersihkan: %q", got)
	}
}

// Pembersihan tidak boleh merusak nama asli.
func TestBersihkanNamaSamarTidakSentuhNamaAsli(t *testing.T) {
	berkas := filepath.Join(t.TempDir(), "t.db")

	st, err := bukaStore(berkas)
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	for jid, nama := range map[string]string{
		"6281234@s.whatsapp.net": "Budi S.",
		"6285678@s.whatsapp.net": "Siti Aminah",
		"1041@lid":               "Dewi",
		"6289999@s.whatsapp.net": ".",
	} {
		if err := st.simpanKontak(Kontak{JID: jid, Nama: nama}); err != nil {
			st.tutup()
			t.Fatalf("simpanKontak: %v", err)
		}
	}
	st.tutup()

	st2, err := bukaStore(berkas)
	if err != nil {
		t.Fatalf("bukaStore ulang: %v", err)
	}
	t.Cleanup(st2.tutup)

	for jid, mau := range map[string]string{
		"6281234@s.whatsapp.net": "Budi S.",
		"6285678@s.whatsapp.net": "Siti Aminah",
		"1041@lid":               "Dewi",
		"6289999@s.whatsapp.net": ".",
	} {
		if got := st2.namaKontak(jid); got != mau {
			t.Fatalf("nama asli rusak: %s = %q, mau %q", jid, got, mau)
		}
	}
}
