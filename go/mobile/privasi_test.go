package mobile

import (
	"testing"

	"go.mau.fi/whatsmeow/types"
)

// Setiap baris privasi yang ditampilkan UI harus punya tipe whatsmeow
// yang dikenal, dan pilihan yang ditawarkan harus salah satu nilai sah.
func TestSusunPrivasi(t *testing.T) {
	s := types.PrivacySettings{
		LastSeen: "contacts", Profile: "all", Status: "none",
		GroupAdd: "contacts", ReadReceipts: "all", Online: "match_last_seen",
		Messages: "all", CallAdd: "known", Stickers: "contacts",
	}
	daftar := susunPrivasi(s, "none")
	if len(daftar) == 0 {
		t.Fatal("daftar privasi kosong")
	}
	sah := map[string]bool{
		"all": true, "contacts": true, "contact_blacklist": true,
		"contact_allowlist": true, "none": true, "match_last_seen": true,
		"known": true, "on_standard": true, "off": true,
	}
	for _, d := range daftar {
		if _, ok := tipePrivasi[d.Kunci]; !ok && !kunciSetelanLokal[d.Kunci] {
			t.Errorf("%s tidak punya tipe whatsmeow", d.Kunci)
		}
		if len(d.Pilihan) == 0 {
			t.Errorf("%s tidak punya pilihan", d.Kunci)
		}
		for _, p := range d.Pilihan {
			if !sah[p] {
				t.Errorf("%s: pilihan %q tidak sah", d.Kunci, p)
			}
		}
	}
	if len(tipePrivasi)+len(kunciSetelanLokal) != len(daftar) {
		t.Fatalf("peta tipe %d + lokal %d ≠ baris UI %d",
			len(tipePrivasi), len(kunciSetelanLokal), len(daftar))
	}
	if daftar[0].Kunci != "last" || daftar[0].Nilai != "contacts" {
		t.Fatalf("baris pertama salah: %+v", daftar[0])
	}
}
