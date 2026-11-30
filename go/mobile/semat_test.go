package mobile

import "testing"

// Sematkan pesan: satu sematan per percakapan, yang lama tertimpa,
// dan isinya bisa diambil kembali lewat ambilSatuPesan.
func TestSematPesan(t *testing.T) {
	st := storeUji(t)

	for _, p := range []Pesan{
		{ChatJID: "g", ID: "m1", Jenis: "teks", Teks: "satu", Waktu: 1},
		{ChatJID: "g", ID: "m2", Jenis: "teks", Teks: "dua", Waktu: 2},
	} {
		if _, err := st.simpanPesan(p, false); err != nil {
			t.Fatalf("simpanPesan: %v", err)
		}
	}

	if st.idSemat("g") != "" {
		t.Fatal("percakapan baru seharusnya belum punya sematan")
	}
	if err := st.simpanSemat("g", "m1"); err != nil {
		t.Fatalf("simpanSemat: %v", err)
	}
	if got := st.idSemat("g"); got != "m1" {
		t.Fatalf("id semat = %q, harap m1", got)
	}

	// Sematan kedua menimpa yang pertama (satu per percakapan).
	if err := st.simpanSemat("g", "m2"); err != nil {
		t.Fatalf("simpanSemat: %v", err)
	}
	if got := st.idSemat("g"); got != "m2" {
		t.Fatalf("id semat = %q, harap m2", got)
	}

	p, err := st.ambilSatuPesan("g", st.idSemat("g"))
	if err != nil {
		t.Fatalf("ambilSatuPesan: %v", err)
	}
	if p.Teks != "dua" {
		t.Fatalf("isi tersemat salah: %+v", p)
	}

	if err := st.hapusSemat("g"); err != nil {
		t.Fatalf("hapusSemat: %v", err)
	}
	if st.idSemat("g") != "" {
		t.Fatal("semat seharusnya sudah dilepas")
	}
}
