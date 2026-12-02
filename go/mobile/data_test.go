package mobile

import (
	"strings"
	"testing"
)

// Ekspor chat: seluruh pesan ikut, urut lama->baru, dengan nama
// pengirim dan keterangan untuk pesan bukan teks.
func TestEksporChat(t *testing.T) {
	st := storeUji(t)
	b := &Bridge{store: st, dataDir: t.TempDir()}

	for _, p := range []Pesan{
		{ChatJID: "g", ID: "m1", DariSaya: true, Jenis: "teks", Teks: "hai", Waktu: 0},
		{ChatJID: "g", ID: "m2", Pengirim: "orang", Nama: "Orang", Jenis: "teks", Teks: "yo", Waktu: 60000},
		{ChatJID: "g", ID: "m3", Pengirim: "orang", Nama: "Orang", Jenis: "gambar", Waktu: 120000},
	} {
		if _, err := st.simpanPesan(p, false); err != nil {
			t.Fatalf("simpanPesan: %v", err)
		}
	}

	hasil, err := b.EksporChat("g")
	if err != nil {
		t.Fatalf("EksporChat: %v", err)
	}
	if !strings.Contains(hasil, "Saya: hai") {
		t.Fatalf("pesan sendiri tidak muncul: %q", hasil)
	}
	if !strings.Contains(hasil, "Orang: yo") {
		t.Fatalf("pesan orang lain tidak muncul: %q", hasil)
	}
	if !strings.Contains(hasil, "Orang: [gambar]") {
		t.Fatalf("keterangan media tidak muncul: %q", hasil)
	}
	if strings.Index(hasil, "hai") > strings.Index(hasil, "yo") {
		t.Fatal("urutan ekspor harus lama->baru")
	}
}
