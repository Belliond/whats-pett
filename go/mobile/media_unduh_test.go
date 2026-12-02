package mobile

import (
	"os"
	"path/filepath"
	"testing"
)

// Uji untuk bug "stiker belum terunduh".
//
// Latar belakang: media yang masuk lewat riwayat sengaja TIDAK
// diunduh (satu potongan riwayat bisa berisi ratusan berkas). Yang
// jadi masalah, jalur itu juga membuang BAHAN untuk mengunduh:
// `direct_path`, `media_key`, dan kedua hash-nya. Akibatnya media
// dari riwayat tidak pernah bisa diunduh — bukan gagal, memang
// tidak ada bahannya. Gelembungnya menampilkan "Stiker belum
// terunduh" selamanya.
//
// Uji di bawah mengunci tiga hal:
//
//  1. bahan unduhan benar-benar tersimpan;
//  2. bahan itu tidak menimpa yang sudah ada (pesan langsung lebih
//     segar daripada riwayat);
//  3. media yang sudah berberkas tidak dianggap tertunda.

// bahanUji membuat bahan unduhan tiruan yang cukup panjang untuk
// menyerupai nilai sebenarnya.
func bahanUji() *mediaKunci {
	return &mediaKunci{
		Path:   "/v/t62.7118-24/abcdef_n",
		Kunci:  make([]byte, 32),
		SHA:    make([]byte, 32),
		EncSHA: make([]byte, 32),
	}
}

// Bahan unduhan harus tersimpan bersama keterangan media.
//
// Tanpa ini, media dari riwayat tidak akan pernah bisa diunduh.
func TestSimpanMediaInfoMenyimpanKunci(t *testing.T) {
	st := storeUji(t)
	_, _ = st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", Jenis: "stiker", Waktu: 1,
	}, false)

	k := bahanUji()
	if err := st.simpanMediaInfo("c", "m1", "image/webp", "stiker.webp", 22864, k); err != nil {
		t.Fatalf("simpanMediaInfo: %v", err)
	}

	got, jenis, mime, err := st.kunciMediaTersimpan("c", "m1")
	if err != nil {
		t.Fatalf("kunciMediaTersimpan: %v", err)
	}
	if jenis != "stiker" {
		t.Fatalf("jenis = %q, mau stiker", jenis)
	}
	if mime != "image/webp" {
		t.Fatalf("mime = %q, mau image/webp", mime)
	}
	if got.Path != k.Path {
		t.Fatalf("path = %q, mau %q", got.Path, k.Path)
	}
	if len(got.Kunci) != 32 {
		t.Fatalf("panjang kunci = %d, mau 32", len(got.Kunci))
	}
	if len(got.SHA) != 32 || len(got.EncSHA) != 32 {
		t.Fatalf("hash tidak tersimpan: sha=%d encSha=%d", len(got.SHA), len(got.EncSHA))
	}
	if got.kosong() {
		t.Fatal("kunci dilaporkan kosong padahal baru disimpan")
	}
}

// Kunci yang sudah ada TIDAK boleh ditimpa riwayat yang lebih tua.
//
// Pesan langsung membawa kunci paling segar; riwayat bisa membawa
// versi lama dengan jalur yang sudah kedaluwarsa.
func TestSimpanMediaInfoTidakMenimpaKunci(t *testing.T) {
	st := storeUji(t)
	_, _ = st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", Jenis: "gambar", Waktu: 1,
	}, false)

	segar := bahanUji()
	segar.Path = "/v/segar_n"
	if err := st.simpanMediaInfo("c", "m1", "image/jpeg", "a.jpg", 100, segar); err != nil {
		t.Fatalf("simpan pertama: %v", err)
	}

	lama := bahanUji()
	lama.Path = "/v/lama_n"
	if err := st.simpanMediaInfo("c", "m1", "", "", 0, lama); err != nil {
		t.Fatalf("simpan kedua: %v", err)
	}

	got, _, _, err := st.kunciMediaTersimpan("c", "m1")
	if err != nil {
		t.Fatalf("kunciMediaTersimpan: %v", err)
	}
	if got.Path != "/v/segar_n" {
		t.Fatalf("kunci tertimpa riwayat lama: path = %q", got.Path)
	}
}

// Baris tanpa kunci harus dilaporkan kosong, bukan gagal.
//
// Ini yang membedakan "belum pernah tersimpan" (bisa dipulihkan
// dengan minta kirim ulang) dari "galat basis data".
func TestKunciMediaKosongTanpaBahan(t *testing.T) {
	st := storeUji(t)
	_, _ = st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", Jenis: "stiker", Waktu: 1,
	}, false)
	// Hanya keterangan, tanpa bahan unduhan — persis baris lama.
	if err := st.simpanMediaInfo("c", "m1", "image/webp", "s.webp", 100, nil); err != nil {
		t.Fatalf("simpanMediaInfo: %v", err)
	}

	k, jenis, _, err := st.kunciMediaTersimpan("c", "m1")
	if err != nil {
		t.Fatalf("kunciMediaTersimpan: %v", err)
	}
	if jenis != "stiker" {
		t.Fatalf("jenis = %q", jenis)
	}
	if !k.kosong() {
		t.Fatal("kunci seharusnya kosong")
	}
}

// Media yang sudah punya berkas tidak boleh dihitung tertunda.
func TestMediaTertundaTidakMenghitungYangSudahAda(t *testing.T) {
	st := storeUji(t)
	_, _ = st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", Jenis: "stiker", Waktu: 1,
	}, false)
	_, _ = st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m2", Jenis: "stiker", Waktu: 2,
	}, false)

	// m1 sudah punya berkas.
	if err := st.setMedia("c", "m1", "image/webp", "m1.webp", 10, false); err != nil {
		t.Fatalf("setMedia: %v", err)
	}
	// m2 baru keterangan.
	if err := st.simpanMediaInfo("c", "m2", "image/webp", "m2.webp", 20, bahanUji()); err != nil {
		t.Fatalf("simpanMediaInfo: %v", err)
	}

	b := &Bridge{store: st}
	hasil, err := b.MediaTertunda()
	if err != nil {
		t.Fatalf("MediaTertunda: %v", err)
	}
	if hasil == "" {
		t.Fatal("hasil kosong")
	}
	// m2 satu-satunya yang tertunda.
	if !mengandung(hasil, `"total":1`) {
		t.Fatalf("jumlah tertunda salah: %s", hasil)
	}
}

// jangkarRiwayat memilih pesan yang LEBIH BARU sebagai titik
// jangkar permintaan riwayat.
//
// `BuildHistorySyncRequest` meminta pesan SEBELUM titik jangkar,
// jadi memakai pesan itu sendiri akan membuat permintaannya
// dijawab kosong. Uji ini mengunci arah tersebut.
func TestJangkarRiwayatMemilihPesanLebihBaru(t *testing.T) {
	st := storeUji(t)
	for i, id := range []string{"m1", "m2", "m3"} {
		_, _ = st.simpanPesan(Pesan{
			ChatJID: "c", ID: id, Jenis: "stiker", Waktu: int64(i+1) * 1000,
		}, false)
	}

	got, ada := st.jangkarRiwayat("c", "m1")
	if !ada {
		t.Fatal("tidak menemukan jangkar untuk m1")
	}
	if got.ID != "m2" {
		t.Fatalf("jangkar m1 = %q, mau m2 (pesan tepat sesudahnya)", got.ID)
	}

	// Pesan terbaru tidak punya jangkar: tidak ada pesan sesudahnya.
	if _, ada := st.jangkarRiwayat("c", "m3"); ada {
		t.Fatal("m3 seharusnya tidak punya jangkar")
	}
}

// Pesan yang tidak ada tidak boleh menghasilkan jangkar.
func TestJangkarRiwayatPesanTidakAda(t *testing.T) {
	st := storeUji(t)
	if _, ada := st.jangkarRiwayat("c", "tidak-ada"); ada {
		t.Fatal("pesan yang tidak ada seharusnya tidak punya jangkar")
	}
}

// kunciMediaTersimpan harus menemukan baris yang tersimpan di JID
// pasangan (LID), bukan hanya di JID percakapan yang tampil.
//
// UI mengirim JID percakapan yang tampil, sedangkan satu orang bisa
// punya pesan di beberapa JID hasil penggabungan. Dulu pencariannya
// hanya memakai JID yang dikirim, sehingga media yang ada di
// pasangannya dilaporkan "tidak ditemukan" — gelembungnya tetap
// "belum terunduh" walau kuncinya tersimpan.
func TestKunciMediaMenelusuriJIDGabungan(t *testing.T) {
	st := storeUji(t)
	pn := "628111@s.whatsapp.net"
	lid := "999111@lid"

	if err := st.simpanPasanganLID(pn, lid, "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	// Baris pesannya sengaja disimpan di JID LID.
	_, _ = st.simpanPesan(Pesan{
		ChatJID: lid, ID: "m1", Jenis: "stiker", Waktu: 1,
	}, false)
	if err := st.simpanMediaInfo(lid, "m1", "image/webp", "s.webp", 100, bahanUji()); err != nil {
		t.Fatalf("simpanMediaInfo: %v", err)
	}

	// Dibaca lewat JID nomor telepon, seperti yang dikirim UI.
	k, jenis, _, err := st.kunciMediaTersimpan(pn, "m1")
	if err != nil {
		t.Fatalf("kunciMediaTersimpan lewat JID pasangan: %v", err)
	}
	if jenis != "stiker" {
		t.Fatalf("jenis = %q, mau stiker", jenis)
	}
	if k.kosong() {
		t.Fatal("kunci tidak ditemukan padahal tersimpan di JID pasangan")
	}
}

// pengirimPesan juga harus menelusuri JID gabungan: tanpa pengirim
// yang benar, permintaan kirim ulang tidak bisa diarahkan.
func TestPengirimPesanMenelusuriJIDGabungan(t *testing.T) {
	st := storeUji(t)
	pn := "628222@s.whatsapp.net"
	lid := "999222@lid"

	if err := st.simpanPasanganLID(pn, lid, "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	_, _ = st.simpanPesan(Pesan{
		ChatJID: lid, ID: "m2", Jenis: "gambar", Pengirim: "628333@s.whatsapp.net", Waktu: 1,
	}, false)

	if got := st.pengirimPesan(pn, "m2"); got != "628333@s.whatsapp.net" {
		t.Fatalf("pengirim = %q, mau 628333@s.whatsapp.net", got)
	}
}

func mengandung(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// kunciDari harus mengembalikan nil untuk pesan tanpa media.
func TestKunciDariPesanTanpaMedia(t *testing.T) {
	if k := kunciDari(nil); k != nil {
		t.Fatalf("kunciDari(nil) = %+v, mau nil", k)
	}
	if k := kunciDari("bukan media"); k != nil {
		t.Fatalf("kunciDari(string) = %+v, mau nil", k)
	}
}

// jenisMediaWhatsmeow memetakan stiker ke MediaImage.
//
// Di protokol WhatsApp stiker memang diunggah/diunduh sebagai media
// gambar (MIME WebP). Salah memetakan di sini membuat server
// menolak permintaan unduhan.
func TestJenisMediaWhatsmeowStiker(t *testing.T) {
	if got := jenisMediaWhatsmeow("stiker"); got == "" {
		t.Fatal("stiker tidak dipetakan")
	}
	if jenisMediaWhatsmeow("stiker") != jenisMediaWhatsmeow("gambar") {
		t.Fatal("stiker harus memakai tipe media yang sama dengan gambar")
	}
	if got := jenisMediaWhatsmeow("entah"); got != "" {
		t.Fatalf("jenis tak dikenal = %q, mau kosong", got)
	}
}

// Suara stiker dicari lewat JID yang dikirim UI. Kalau barisnya
// tersimpan di JID pasangan (LID), dulu hasilnya "pesan tidak
// ditemukan"; sekarang harus ketemu dan mengembalikan berkas yang ada.
func TestUnduhSuaraStikerJIDPasangan(t *testing.T) {
	st := storeUji(t)
	b := &Bridge{store: st, dataDir: t.TempDir()}
	const lid = "1234567890@lid"
	const pn = "628111222333@s.whatsapp.net"
	if err := st.simpanPasanganLID(lid, pn, "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	if _, err := st.simpanPesan(Pesan{
		ChatJID: lid, ID: "m1", Jenis: "stiker", AudioMime: "audio/ogg", Waktu: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(b.dataDir, "media"), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	nama := "m1_suara.ogg"
	if err := os.WriteFile(filepath.Join(b.dataDir, "media", nama), []byte("audio"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := st.setAudioStiker(lid, "m1", "audio/ogg", nama); err != nil {
		t.Fatalf("setAudioStiker: %v", err)
	}

	got, err := b.UnduhSuaraStiker(pn, "m1")
	if err != nil {
		t.Fatalf("UnduhSuaraStiker lewat JID nomor: %v", err)
	}
	if got != nama {
		t.Fatalf("nama berkas = %q, mau %q", got, nama)
	}
}
