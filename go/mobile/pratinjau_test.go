package mobile

import "testing"

// Kartu pratinjau tautan disimpan dan dibaca kembali utuh, dan
// hilang dari tampilan saat pesannya dihapus.
func TestPratinjauTautan(t *testing.T) {
	st := storeUji(t)
	p := Pesan{
		ChatJID: "c", ID: "m1", Jenis: "teks", Teks: "https://contoh.id",
		Waktu: 1,
		Pratinjau: &Pratinjau{
			URL: "https://contoh.id", Judul: "Contoh", Deskripsi: "Halaman contoh",
		},
	}
	if _, err := st.simpanPesan(p, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}

	ps, err := st.ambilPesan("c", 10)
	if err != nil || len(ps) != 1 {
		t.Fatalf("ambilPesan: n=%d err=%v", len(ps), err)
	}
	if ps[0].Pratinjau == nil {
		t.Fatal("pratinjau hilang")
	}
	if ps[0].Pratinjau.Judul != "Contoh" || ps[0].Pratinjau.URL != "https://contoh.id" {
		t.Fatalf("pratinjau salah: %+v", ps[0].Pratinjau)
	}

	// Pesan yang ditarik tidak lagi menampilkan pratinjau.
	if _, err := st.hapusPesan("c", "m1", false); err != nil {
		t.Fatalf("hapusPesan: %v", err)
	}
	ps2, err := st.ambilPesan("c", 10)
	if err != nil || len(ps2) != 1 {
		t.Fatalf("ambilPesan setelah hapus: n=%d err=%v", len(ps2), err)
	}
	if ps2[0].Pratinjau != nil {
		t.Fatalf("pratinjau masih tampil setelah dihapus: %+v", ps2[0].Pratinjau)
	}
}

// Pesan biasa tidak membawa pratinjau.
func TestPratinjauKosong(t *testing.T) {
	if pratinjauTeks(nil) != nil {
		t.Fatal("nil seharusnya jadi NULL")
	}
	if pratinjauTeks(&Pratinjau{}) != nil {
		t.Fatal("pratinjau kosong seharusnya jadi NULL")
	}
}