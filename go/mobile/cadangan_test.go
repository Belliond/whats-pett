// =========================================================
//  Uji pengaman kehilangan data (lihat cadangan.go)
//
//  Latar belakang: pada 29 Nov 2026 basis data di perangkat kosong
//  karena data aplikasi dihapus lewat Setelan Android. Uji di sini
//  memastikan aplikasi (a) melaporkan keadaan berkas dengan jujur,
//  dan (b) memulihkan riwayat dari cadangan secara otomatis.
// =========================================================

package mobile

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// isiContoh mengisi satu basis data dengan beberapa pesan supaya
// "berisi" bisa dibedakan dari "kosong".
func isiContoh(t *testing.T, st *Store, jumlah int) {
	t.Helper()
	for i := 0; i < jumlah; i++ {
		id := string(rune('a' + i))
		if _, err := st.simpanPesan(Pesan{
			ChatJID: "chat@uji", ID: id, Jenis: "teks", Teks: "isi " + id, Waktu: int64(i + 1),
		}, false); err != nil {
			t.Fatalf("simpanPesan: %v", err)
		}
	}
}

// cadangan harus bisa dibuat dan terbaca kembali sebagai basis data
// yang BERISI, bukan berkas kosong.
func TestCadanganMembuatSalinanBerisi(t *testing.T) {
	dir := t.TempDir()
	st, err := bukaStore(filepath.Join(dir, namaBasisData))
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	defer st.tutup()
	isiContoh(t, st, 3)

	b := &Bridge{store: st, dataDir: dir}
	berkas, err := b.cadangkanBasisData(time.Time{})
	if err != nil {
		t.Fatalf("cadangkanBasisData: %v", err)
	}

	if n, err := hitungPesanBerkas(berkas); err != nil {
		t.Fatalf("hitungPesanBerkas: %v", err)
	} else if n != 3 {
		t.Fatalf("cadangan berisi %d pesan, seharusnya 3", n)
	}
}

// Salinan lama harus dibuang saat jumlahnya melebihi batas, supaya
// folder cadangan tidak tumbuh tanpa henti.
func TestCadanganDibatasi(t *testing.T) {
	dir := t.TempDir()
	st, err := bukaStore(filepath.Join(dir, namaBasisData))
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	defer st.tutup()
	isiContoh(t, st, 1)

	b := &Bridge{store: st, dataDir: dir}
	for i := 0; i < maksCadangan+2; i++ {
		// Waktu berbeda supaya nama berkas tidak bentrok.
		saat := time.Date(2026, 11, 29, 10, i, 0, 0, time.UTC)
		if _, err := b.cadangkanBasisData(saat); err != nil {
			t.Fatalf("cadangan ke-%d: %v", i, err)
		}
	}

	daftar, err := daftarCadangan(dir)
	if err != nil {
		t.Fatalf("daftarCadangan: %v", err)
	}
	if len(daftar) != maksCadangan {
		t.Fatalf("tersisa %d cadangan, seharusnya %d", len(daftar), maksCadangan)
	}
}

// Saat basis data utama hilang sama sekali (persis kejadian 29 Nov
// 2026), pemulihan harus mengembalikan salinan yang berisi.
func TestPulihkanSaatBerkasHilang(t *testing.T) {
	dir := t.TempDir()
	utama := filepath.Join(dir, namaBasisData)

	st, err := bukaStore(utama)
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	isiContoh(t, st, 4)
	b := &Bridge{store: st, dataDir: dir}
	if _, err := b.cadangkanBasisData(time.Time{}); err != nil {
		t.Fatalf("cadangkanBasisData: %v", err)
	}
	st.tutup()

	// Tiru "Hapus data" dari Setelan Android.
	if err := os.Remove(utama); err != nil {
		t.Fatalf("hapus basis data: %v", err)
	}

	nama, err := pulihkanOtomatis(dir)
	if err != nil {
		t.Fatalf("pulihkanOtomatis: %v", err)
	}
	if nama == "" {
		t.Fatal("tidak ada cadangan yang dipulihkan")
	}

	n, err := hitungPesanBerkas(utama)
	if err != nil {
		t.Fatalf("hitungPesanBerkas: %v", err)
	}
	if n != 4 {
		t.Fatalf("setelah dipulihkan ada %d pesan, seharusnya 4", n)
	}
}

// Basis data yang sudah berisi TIDAK BOLEH ditimpa cadangan. Ini
// pengaman terpenting: salah menimpa berarti kehilangan data baru.
func TestPulihkanTidakMenimpaDataSah(t *testing.T) {
	dir := t.TempDir()
	utama := filepath.Join(dir, namaBasisData)

	st, err := bukaStore(utama)
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	isiContoh(t, st, 2)
	b := &Bridge{store: st, dataDir: dir}
	if _, err := b.cadangkanBasisData(time.Time{}); err != nil {
		t.Fatalf("cadangkanBasisData: %v", err)
	}
	// Tambah data setelah cadangan dibuat.
	isiContoh(t, st, 5)
	st.tutup()

	nama, err := pulihkanOtomatis(dir)
	if err != nil {
		t.Fatalf("pulihkanOtomatis: %v", err)
	}
	if nama != "" {
		t.Fatalf("basis data berisi malah dipulihkan dari %s", nama)
	}

	n, err := hitungPesanBerkas(utama)
	if err != nil {
		t.Fatalf("hitungPesanBerkas: %v", err)
	}
	if n != 5 {
		t.Fatalf("data sah berubah: ada %d pesan, seharusnya 5", n)
	}
}

// Basis data yang ada tapi kosong (tabelnya terhapus isinya) juga
// harus dipulihkan.
func TestPulihkanSaatBasisDataKosong(t *testing.T) {
	dir := t.TempDir()
	utama := filepath.Join(dir, namaBasisData)

	st, err := bukaStore(utama)
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	isiContoh(t, st, 2)
	b := &Bridge{store: st, dataDir: dir}
	if _, err := b.cadangkanBasisData(time.Time{}); err != nil {
		t.Fatalf("cadangkanBasisData: %v", err)
	}
	// Kosongkan seluruh tabel, tiru basis data yang terhapus isinya.
	if _, err := st.db.Exec(`delete from pesan`); err != nil {
		t.Fatalf("hapus pesan: %v", err)
	}
	if _, err := st.db.Exec(`delete from chat`); err != nil {
		t.Fatalf("hapus chat: %v", err)
	}
	st.tutup()

	nama, err := pulihkanOtomatis(dir)
	if err != nil {
		t.Fatalf("pulihkanOtomatis: %v", err)
	}
	if nama == "" {
		t.Fatal("basis data kosong tidak dipulihkan")
	}

	n, err := hitungPesanBerkas(utama)
	if err != nil {
		t.Fatalf("hitungPesanBerkas: %v", err)
	}
	if n != 2 {
		t.Fatalf("setelah dipulihkan ada %d pesan, seharusnya 2", n)
	}
}

// Tanpa cadangan sama sekali, pemulihan harus diam (bukan galat) dan
// basis data baru dibuat seperti biasa.
func TestPulihkanTanpaCadangan(t *testing.T) {
	dir := t.TempDir()
	nama, err := pulihkanOtomatis(dir)
	if err != nil {
		t.Fatalf("pulihkanOtomatis: %v", err)
	}
	if nama != "" {
		t.Fatalf("mengembalikan %q padahal tidak ada cadangan", nama)
	}
}

// Kalau masih ada berkas -wal yang berisi, basis data TIDAK BOLEH
// dianggap kosong: data terbaru bisa belum di-checkpoint dan hanya
// ada di WAL. Menimpa berkas utama dalam keadaan ini membuang data.
func TestPulihkanTidakMenyentuhSaatAdaWal(t *testing.T) {
	dir := t.TempDir()
	utama := filepath.Join(dir, namaBasisData)

	st, err := bukaStore(utama)
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	isiContoh(t, st, 2)
	b := &Bridge{store: st, dataDir: dir}
	if _, err := b.cadangkanBasisData(time.Time{}); err != nil {
		t.Fatalf("cadangkanBasisData: %v", err)
	}
	st.tutup()

	// Buat WAL tiruan yang tidak kosong. Isinya tidak perlu sah:
	// yang diuji adalah KEPUTUSAN untuk tidak memulihkan.
	if err := os.WriteFile(utama+"-wal", []byte("wal-berisi"), 0o600); err != nil {
		t.Fatalf("tulis wal: %v", err)
	}

	kosong, err := basisDataKosong(utama)
	if err != nil {
		t.Fatalf("basisDataKosong: %v", err)
	}
	if kosong {
		t.Fatal("basis data dianggap kosong padahal ada WAL berisi")
	}

	nama, err := pulihkanOtomatis(dir)
	if err != nil {
		t.Fatalf("pulihkanOtomatis: %v", err)
	}
	if nama != "" {
		t.Fatalf("memulihkan %q padahal masih ada WAL", nama)
	}
}

// Cadangan yang rusak tidak boleh dipulihkan: lebih baik tetap kosong
// dengan galat jelas daripada memasang berkas yang tidak bisa dibuka.
func TestPulihkanMelewatiCadanganRusak(t *testing.T) {
	dir := t.TempDir()
	folder := folderCadangan(dir)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatalf("buat folder: %v", err)
	}
	if err := os.WriteFile(filepath.Join(folder, "rusak.db"), []byte("bukan sqlite"), 0o600); err != nil {
		t.Fatalf("tulis berkas rusak: %v", err)
	}

	nama, err := pulihkanOtomatis(dir)
	if err != nil {
		t.Fatalf("pulihkanOtomatis: %v", err)
	}
	if nama != "" {
		t.Fatalf("cadangan rusak dipulihkan: %q", nama)
	}
}

// infoBasisData harus membedakan "berkas tidak ada" dari "berkas
// kosong". Inilah yang membuat kehilangan data tidak lagi ambigu.
func TestInfoBasisDataJujur(t *testing.T) {
	dir := t.TempDir()
	utama := filepath.Join(dir, namaBasisData)

	st, err := bukaStore(utama)
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	b := &Bridge{store: st, dataDir: dir}

	info := b.infoBasisData()
	if ukuran, _ := info["ukuran"].(int64); ukuran <= 0 {
		t.Fatalf("ukuran basis data berisi dilaporkan %v", info["ukuran"])
	}
	if _, ada := info["catatan"]; ada {
		t.Fatal("basis data yang ada tidak boleh diberi catatan 'tidak ditemukan'")
	}
	st.tutup()

	// Setelah berkas dihapus, info harus menyebutnya dengan jelas.
	_ = os.Remove(utama)
	info2 := b.infoBasisData()
	if ukuran, _ := info2["ukuran"].(int64); ukuran != -1 {
		t.Fatalf("ukuran berkas hilang dilaporkan %v, seharusnya -1", info2["ukuran"])
	}
	if _, ada := info2["catatan"]; !ada {
		t.Fatal("berkas hilang harus disertai catatan penjelasan")
	}
}

// cadangkanKalauPerlu tidak boleh membuat salinan baru kalau salinan
// terakhir masih segar, tapi harus membuatnya kalau sudah lewat jeda.
func TestCadangkanKalauPerluMenghormatiJeda(t *testing.T) {
	dir := t.TempDir()
	st, err := bukaStore(filepath.Join(dir, namaBasisData))
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	defer st.tutup()
	isiContoh(t, st, 1)

	b := &Bridge{store: st, dataDir: dir}
	b.cadangkanKalauPerlu()
	awal, _ := daftarCadangan(dir)
	if len(awal) != 1 {
		t.Fatalf("cadangan pertama tidak dibuat (ada %d)", len(awal))
	}

	// Panggilan kedua: masih dalam jeda, tidak boleh menambah salinan.
	b.cadangkanKalauPerlu()
	lagi, _ := daftarCadangan(dir)
	if len(lagi) != 1 {
		t.Fatalf("cadangan dibuat ulang padahal belum lewat jeda (ada %d)", len(lagi))
	}
}

// Permintaan pulihkan manual harus MENIMPA basis data yang berisi —
// berbeda dari pulihkanOtomatis. Inilah gunanya: pengguna sadar ingin
// kembali ke salinan lama. Penanda juga harus terhapus supaya tidak
// terulang di pembukaan berikutnya.
func TestPulihkanManualMenimpaData(t *testing.T) {
	dir := t.TempDir()
	utama := filepath.Join(dir, namaBasisData)

	st, err := bukaStore(utama)
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	isiContoh(t, st, 2)
	b := &Bridge{store: st, dataDir: dir}
	berkas, err := b.cadangkanBasisData(time.Time{})
	if err != nil {
		t.Fatalf("cadangkanBasisData: %v", err)
	}
	nama := filepath.Base(berkas)

	// Data baru setelah cadangan: inilah yang akan hilang (memang
	// begitu maunya pengguna).
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "chat@uji", ID: "baru", Jenis: "teks", Teks: "setelah", Waktu: 99,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}
	st.tutup()

	if err := b.MintaPulihkan(nama); err != nil {
		t.Fatalf("MintaPulihkan: %v", err)
	}
	// Nama yang tidak ada harus ditolak, bukan diterima diam-diam.
	if err := b.MintaPulihkan("tidak-ada.db"); err == nil {
		t.Fatal("nama cadangan tidak dikenal diterima")
	}

	got, err := pulihkanPaksa(dir)
	if err != nil {
		t.Fatalf("pulihkanPaksa: %v", err)
	}
	if got != nama {
		t.Fatalf("memulihkan %q, seharusnya %q", got, nama)
	}

	n, err := hitungPesanBerkas(utama)
	if err != nil {
		t.Fatalf("hitungPesanBerkas: %v", err)
	}
	if n != 2 {
		t.Fatalf("setelah dipulihkan ada %d pesan, seharusnya 2", n)
	}

	// Penanda harus hilang: tanpa ini permintaan terulang tiap buka.
	if _, err := os.Stat(filepath.Join(dir, penandaPulih)); !os.IsNotExist(err) {
		t.Fatal("berkas penanda pulih belum dihapus")
	}
}

// Tanpa penanda, pulihkanPaksa harus diam.
func TestPulihkanPaksaTanpaPenanda(t *testing.T) {
	nama, err := pulihkanPaksa(t.TempDir())
	if err != nil {
		t.Fatalf("pulihkanPaksa: %v", err)
	}
	if nama != "" {
		t.Fatalf("memulihkan %q padahal tidak ada penanda", nama)
	}
}
