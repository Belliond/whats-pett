package mobile

import (
	"path/filepath"
	"testing"
)

// Log panggilan harus bertahan di SQLite: satu baris per call-id,
// status berubah dari "berdering" ke hasil akhirnya, dan daftar
// terurut dari yang terbaru.
func TestSimpanDanUbahPanggilan(t *testing.T) {
	st, err := bukaStore(filepath.Join(t.TempDir(), "panggilan.db"))
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	defer st.tutup()

	if err := st.simpanPanggilan(Panggilan{
		ID: "c1", JID: "628000000001@s.whatsapp.net", Nama: "Ani",
		Media: "video", Arah: "masuk", Status: "berdering", Waktu: 1000,
	}); err != nil {
		t.Fatalf("simpanPanggilan: %v", err)
	}
	if err := st.simpanPanggilan(Panggilan{
		ID: "c2", JID: "628000000002@s.whatsapp.net",
		Media: "suara", Arah: "masuk", Status: "berdering", Waktu: 2000,
	}); err != nil {
		t.Fatalf("simpanPanggilan kedua: %v", err)
	}
	if err := st.ubahPanggilan("c1", "terlewat", 0); err != nil {
		t.Fatalf("ubahPanggilan: %v", err)
	}

	daftar, err := st.daftarPanggilan(10)
	if err != nil {
		t.Fatalf("daftarPanggilan: %v", err)
	}
	if len(daftar) != 2 {
		t.Fatalf("jumlah baris = %d, mau 2", len(daftar))
	}
	if daftar[0].ID != "c2" {
		t.Errorf("baris pertama = %q, mau c2 (terbaru dulu)", daftar[0].ID)
	}
	if daftar[1].Status != "terlewat" {
		t.Errorf("status c1 = %q, mau terlewat", daftar[1].Status)
	}
	if daftar[1].Nama != "Ani" || daftar[1].Media != "video" {
		t.Errorf("isi c1 = %+v, nama/media berubah", daftar[1])
	}

	// Simpan ulang call-id yang sama tidak boleh menggandakan baris.
	if err := st.simpanPanggilan(Panggilan{
		ID: "c2", JID: "628000000002@s.whatsapp.net", Media: "suara",
		Arah: "masuk", Status: "berdering", Waktu: 2000,
	}); err != nil {
		t.Fatalf("simpan ulang: %v", err)
	}
	daftar, err = st.daftarPanggilan(10)
	if err != nil {
		t.Fatalf("daftarPanggilan kedua: %v", err)
	}
	if len(daftar) != 2 {
		t.Errorf("jumlah baris setelah simpan ulang = %d, mau 2", len(daftar))
	}
}
