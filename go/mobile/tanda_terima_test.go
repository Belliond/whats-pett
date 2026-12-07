package mobile

import "testing"

// "Dibaca oleh" di grup: hanya pesan sendiri, dan status hanya naik.
func TestTandaTerimaPesanSendiri(t *testing.T) {
	st := storeUji(t)

	if _, err := st.simpanPesan(Pesan{
		ChatJID: "g", ID: "m1", DariSaya: true, Jenis: "teks", Teks: "hai", Waktu: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "g", ID: "m2", DariSaya: false, Pengirim: "orang", Jenis: "teks", Teks: "yo", Waktu: 2,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}

	if !st.pesanMilikSaya("g", "m1") {
		t.Fatal("m1 seharusnya milik sendiri")
	}
	if st.pesanMilikSaya("g", "m2") {
		t.Fatal("m2 bukan milik sendiri")
	}

	if err := st.simpanTandaTerima("g", "m1", "a", 2); err != nil {
		t.Fatalf("simpanTandaTerima: %v", err)
	}
	if err := st.simpanTandaTerima("g", "m1", "b", 3); err != nil {
		t.Fatalf("simpanTandaTerima: %v", err)
	}
	// Status tidak boleh turun.
	if err := st.simpanTandaTerima("g", "m1", "b", 2); err != nil {
		t.Fatalf("simpanTandaTerima: %v", err)
	}

	terima, err := st.daftarTandaTerima("g", "m1")
	if err != nil {
		t.Fatalf("daftarTandaTerima: %v", err)
	}
	if len(terima) != 2 {
		t.Fatalf("harap 2 penerima, dapat %d", len(terima))
	}
	if terima[0].JID != "a" || terima[0].Status != 2 {
		t.Fatalf("baris pertama salah: %+v", terima[0])
	}
	if terima[1].JID != "b" || terima[1].Status != 3 {
		t.Fatalf("status b harus tetap 3: %+v", terima[1])
	}
}

// Penonton status: tiap laporan "dibaca" menambah `kali`, laporan
// "terkirim" tidak. "dilihat N×" bergantung pada ini.
func TestKaliPenontonStatus(t *testing.T) {
	st := storeUji(t)

	for i := 0; i < 3; i++ {
		if err := st.simpanTandaTerima(chatStatus, "s1", "a", 3); err != nil {
			t.Fatalf("simpanTandaTerima a: %v", err)
		}
	}
	if err := st.simpanTandaTerima(chatStatus, "s1", "b", 2); err != nil {
		t.Fatalf("simpanTandaTerima b: %v", err)
	}

	terima, err := st.daftarTandaTerima(chatStatus, "s1")
	if err != nil {
		t.Fatalf("daftarTandaTerima: %v", err)
	}
	kali := map[string]int{}
	for _, t := range terima {
		kali[t.JID] = t.Kali
	}
	if kali["a"] != 3 {
		t.Fatalf("a seharusnya dilihat 3×, dapat %d", kali["a"])
	}
	if kali["b"] != 0 {
		t.Fatalf("laporan terkirim tidak boleh dihitung, dapat %d", kali["b"])
	}

	// Baris lama: kolom kali ditambahkan belakangan sehingga penonton
	// yang sudah "dibaca" bisa bernilai 0. Minimal tampil 1×.
	if _, err := st.db.Exec(`update tanda_terima set kali = 0 where jid = 'a'`); err != nil {
		t.Fatalf("reset kali: %v", err)
	}
	terima, err = st.daftarTandaTerima(chatStatus, "s1")
	if err != nil {
		t.Fatalf("daftarTandaTerima: %v", err)
	}
	for _, tt := range terima {
		if tt.JID == "a" && tt.Kali != 1 {
			t.Fatalf("baris lama berstatus dibaca minimal 1×, dapat %d", tt.Kali)
		}
	}
}

// Baris "dibaca" dari sebelum kolom `kali` ada bernilai 0 padahal
// statusnya 3. Satu laporan berikutnya harus menaikkannya ke 2 —
// bukan tetap 1, karena tontonan ulang orang itu jadi tidak terlihat
// (persis keluhan "sudah dilihat berkali-kali, tetap tertulis 1×").
func TestKaliNaikDariBarisLama(t *testing.T) {
	st := storeUji(t)

	if err := st.simpanTandaTerima(chatStatus, "s2", "a", 3); err != nil {
		t.Fatalf("simpanTandaTerima: %v", err)
	}
	// Tiru baris lama: sudah dibaca, hitungan belum pernah dicatat.
	if _, err := st.db.Exec(
		`update tanda_terima set kali = 0 where pesan_id = 's2' and jid = 'a'`); err != nil {
		t.Fatalf("reset kali: %v", err)
	}
	if err := st.simpanTandaTerima(chatStatus, "s2", "a", 3); err != nil {
		t.Fatalf("simpanTandaTerima kedua: %v", err)
	}

	terima, err := st.daftarTandaTerima(chatStatus, "s2")
	if err != nil {
		t.Fatalf("daftarTandaTerima: %v", err)
	}
	if len(terima) != 1 {
		t.Fatalf("harap 1 baris, dapat %d", len(terima))
	}
	if terima[0].Kali != 2 {
		t.Fatalf("tontonan ulang baris lama harus jadi 2×, dapat %d", terima[0].Kali)
	}
}
