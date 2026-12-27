package mobile

import (
	"testing"

	"go.mau.fi/whatsmeow"
	wastore "go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
)

// Uji pemicu sambung ulang dari pemantau jaringan Android.
func TestJaringanKembaliTanpaKlienTidakPanik(t *testing.T) {
	b := &Bridge{}
	b.JaringanHilang()
	b.JaringanKembali()
}

func TestJaringanKembaliDilewatiSaatBelumTertaut(t *testing.T) {
	b := &Bridge{}
	b.setKlien(whatsmeow.NewClient(&wastore.Device{}, nil))
	// Perangkat kosong (belum tertaut): tidak boleh mencoba menyambung.
	b.JaringanKembali()
	b.JaringanHilang()
}

func TestJaringanKembaliDilewatiSaatBerhenti(t *testing.T) {
	b := &Bridge{stopped: true}
	b.setKlien(whatsmeow.NewClient(&wastore.Device{}, nil))
	b.JaringanKembali()
	b.JaringanHilang()
}

// Watchdog hanya mengurus sesi yang sudah tertaut dan belum
// tersambung penuh; klien kosong (belum tertaut) dilewati.
func TestPerluSambungUlangWatchdog(t *testing.T) {
	if perluSambungUlang(nil) {
		t.Fatal("klien nil tidak perlu disambung ulang")
	}
	kosong := whatsmeow.NewClient(&wastore.Device{}, nil)
	if perluSambungUlang(kosong) {
		t.Fatal("perangkat belum tertaut tidak boleh diurus watchdog")
	}
	jid := types.NewJID("628111", types.DefaultUserServer)
	tertaut := whatsmeow.NewClient(&wastore.Device{ID: &jid}, nil)
	if !perluSambungUlang(tertaut) {
		t.Fatal("klien tertaut yang belum tersambung harus dicoba ulang")
	}
}
