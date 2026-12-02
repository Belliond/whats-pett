package mobile

import "testing"

// Sematkan pesan: satu percakapan bisa menyimpan sampai tiga sematan,
// yang keempat mendorong sematan tertua keluar.
func TestSematPesan(t *testing.T) {
	st := storeUji(t)

	for _, p := range []Pesan{
		{ChatJID: "g", ID: "m1", Jenis: "teks", Teks: "satu", Waktu: 1},
		{ChatJID: "g", ID: "m2", Jenis: "teks", Teks: "dua", Waktu: 2},
		{ChatJID: "g", ID: "m3", Jenis: "teks", Teks: "tiga", Waktu: 3},
		{ChatJID: "g", ID: "m4", Jenis: "teks", Teks: "empat", Waktu: 4},
	} {
		if _, err := st.simpanPesan(p, false); err != nil {
			t.Fatalf("simpanPesan: %v", err)
		}
	}

	if got := st.daftarSemat("g"); len(got) != 0 {
		t.Fatalf("percakapan baru seharusnya belum punya sematan: %v", got)
	}
	if err := st.simpanSemat("g", "m1"); err != nil {
		t.Fatalf("simpanSemat: %v", err)
	}
	if got := st.daftarSemat("g"); len(got) != 1 || got[0] != "m1" {
		t.Fatalf("semat = %v, harap [m1]", got)
	}

	// Sematan kedua dan ketiga ditambahkan, bukan menimpa.
	if err := st.simpanSemat("g", "m2"); err != nil {
		t.Fatalf("simpanSemat: %v", err)
	}
	if err := st.simpanSemat("g", "m3"); err != nil {
		t.Fatalf("simpanSemat: %v", err)
	}
	got := st.daftarSemat("g")
	if len(got) != 3 || got[0] != "m3" || got[2] != "m1" {
		t.Fatalf("semat = %v, harap [m3 m2 m1] (terbaru dulu)", got)
	}

	// Sematan keempat mendorong yang tertua (m1) keluar.
	if err := st.simpanSemat("g", "m4"); err != nil {
		t.Fatalf("simpanSemat: %v", err)
	}
	got = st.daftarSemat("g")
	if len(got) != 3 {
		t.Fatalf("harap 3 sematan, dapat %v", got)
	}
	for _, id := range got {
		if id == "m1" {
			t.Fatalf("m1 seharusnya terdorong keluar: %v", got)
		}
	}

	p, err := st.ambilSatuPesan("g", got[0])
	if err != nil {
		t.Fatalf("ambilSatuPesan: %v", err)
	}
	if p.Teks != "empat" {
		t.Fatalf("isi tersemat salah: %+v", p)
	}

	// Lepas satu sematan saja.
	if err := st.hapusSemat("g", "m4"); err != nil {
		t.Fatalf("hapusSemat: %v", err)
	}
	if got := st.daftarSemat("g"); len(got) != 2 {
		t.Fatalf("harap 2 sematan tersisa, dapat %v", got)
	}

	// id kosong melepas semuanya.
	if err := st.hapusSemat("g", ""); err != nil {
		t.Fatalf("hapusSemat: %v", err)
	}
	if got := st.daftarSemat("g"); len(got) != 0 {
		t.Fatalf("semat seharusnya sudah dilepas: %v", got)
	}
}
