package mobile

import (
	"testing"

	"go.mau.fi/whatsmeow/types"
)

// Setelan lokal (tabel `setelan`) harus bolak-balik utuh, dan kunci
// yang belum pernah ditulis mengembalikan nilai bawaan.
func TestSetelanBolakBalik(t *testing.T) {
	st := storeUji(t)

	if got := st.bacaSetelan("ketikan", "none"); got != "none" {
		t.Fatalf("bawaan = %q, harap none", got)
	}
	if err := st.tulisSetelan("ketikan", "all"); err != nil {
		t.Fatalf("tulisSetelan: %v", err)
	}
	if got := st.bacaSetelan("ketikan", "none"); got != "all" {
		t.Fatalf("setelah tulis = %q, harap all", got)
	}
	// Menulis ulang kunci yang sama menimpa nilainya.
	if err := st.tulisSetelan("ketikan", "none"); err != nil {
		t.Fatalf("tulisSetelan ulang: %v", err)
	}
	if got := st.bacaSetelan("ketikan", "all"); got != "none" {
		t.Fatalf("setelah timpa = %q, harap none", got)
	}
}

// KirimKetik dengan setelan "none" harus berhenti SEBELUM menyentuh
// klien. Klien di sini nil, jadi kalau ia sampai memanggil server
// fungsinya akan gagal — bukan diam.
func TestKirimKetikDiamSaatNone(t *testing.T) {
	b := bridgeUji(t)

	if err := b.KirimKetik("628111@s.whatsapp.net", true); err != nil {
		t.Fatalf("setelan none harus diam, dapat %v", err)
	}

	// "all" membalik perilakunya: tanpa klien, ia mencoba kirim dan gagal.
	if err := b.store.tulisSetelan("ketikan", "all"); err != nil {
		t.Fatalf("tulisSetelan: %v", err)
	}
	if err := b.KirimKetik("628111@s.whatsapp.net", true); err == nil {
		t.Fatal("setelan all seharusnya mencoba kirim dan gagal tanpa klien")
	}
}

// SetPrivasi("ketikan", ...) hanya menyentuh store lokal, jadi tetap
// bisa diubah saat belum tertaut, dan nilai di luar "all" jadi "none".
func TestSetPrivasiKetikanLokal(t *testing.T) {
	b := bridgeUji(t)

	if err := b.SetPrivasi("ketikan", "all"); err != nil {
		t.Fatalf("SetPrivasi(ketikan, all): %v", err)
	}
	if got := b.store.bacaSetelan("ketikan", "none"); got != "all" {
		t.Fatalf("nilai = %q, harap all", got)
	}
	if err := b.SetPrivasi("ketikan", "ngawur"); err != nil {
		t.Fatalf("SetPrivasi(ketikan, ngawur): %v", err)
	}
	if got := b.store.bacaSetelan("ketikan", "all"); got != "none" {
		t.Fatalf("nilai = %q, harap none", got)
	}
}

// Baris "ketikan" harus muncul di daftar privasi UI, dengan judul dan
// pilihan yang benar.
func TestSusunPrivasiMemuatKetikan(t *testing.T) {
	var baris *SetelanPrivasi
	daftar := susunPrivasi(types.PrivacySettings{}, "all")
	for i := range daftar {
		if daftar[i].Kunci == "ketikan" {
			baris = &daftar[i]
		}
	}
	if baris == nil {
		t.Fatal("baris ketikan tidak ada di daftar privasi")
	}
	if baris.Judul != "Kirim indikator mengetik" {
		t.Fatalf("judul = %q", baris.Judul)
	}
	if baris.Nilai != "all" {
		t.Fatalf("nilai = %q, harap all", baris.Nilai)
	}
	if len(baris.Pilihan) != 2 || baris.Pilihan[0] != "all" || baris.Pilihan[1] != "none" {
		t.Fatalf("pilihan = %v", baris.Pilihan)
	}

	// Nilai apa pun selain "all" ditampilkan sebagai "none".
	for _, d := range susunPrivasi(types.PrivacySettings{}, "ngawur") {
		if d.Kunci == "ketikan" && d.Nilai != "none" {
			t.Fatalf("nilai = %q, harap none", d.Nilai)
		}
	}
}
