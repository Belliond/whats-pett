package mobile

import (
	"testing"

	"go.mau.fi/whatsmeow"
	wastore "go.mau.fi/whatsmeow/store"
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
