// =========================================================
//  WhatsPett — cadangan basis data & diagnosa berkas
//
//  MENGAPA BERKAS INI ADA
//
//  Pada 29 Nov 2026 basis data di perangkat tiba-tiba kosong:
//  /diagnosa melaporkan jumlahChat=0 dan jumlahPesan=0 padahal
//  sebelumnya berisi 805 pesan, dan sesi transplant ikut hilang.
//  Setelah ditelusuri lewat `logcat -b events`, penyebabnya BUKAN
//  kode aplikasi:
//
//      11:32:01 am_clear_app_data_caller: [27281,1000,com.whatspett.app]
//      (pid 27281 = com.android.settings, layar "Hapus data" terbuka)
//
//  Artinya data dihapus lewat Setelan Android. Aplikasi tidak bisa
//  mencegahnya, TAPI bisa membuat kejadian itu:
//
//    1. TERLIHAT  — /diagnosa sekarang melaporkan path, ukuran, dan
//                   keberadaan berkas basis data, bukan hanya
//                   hitungan baris yang bisa membingungkan.
//    2. TERTOLONG — salinan berkala disimpan di <dataDir>/cadangan.
//                   Kalau basis data utama kosong padahal cadangan
//                   berisi, salinan itu dipulihkan otomatis saat
//                   aplikasi mulai.
//
//  PENTING: berkas ini TIDAK menyentuh kolom sekali_*, cadangan_*,
//  ditahan, atau dihapus. Ia hanya menyalin/mengganti SELURUH berkas
//  basis data, jadi perilaku tahan-tarik dan sekali-lihat tetap sama
//  persis seperti sebelumnya.
// =========================================================

package mobile

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// maksCadangan membatasi jumlah salinan yang disimpan. Tiap salinan
// sebesar basis data, jadi jangan dibuat tak terbatas.
const maksCadangan = 5

// penandaPulih adalah berkas penanda permintaan "pulihkan manual".
// Isinya nama cadangan yang harus dipulihkan saat aplikasi dibuka
// ulang. Memulihkan basis data yang SEDANG terbuka tidak aman, jadi
// permintaan dititipkan lewat berkas ini.
const penandaPulih = "pulihkan.txt"

// jedaCadangan: jarak minimum antar salinan otomatis.
const jedaCadangan = 6 * time.Hour

// namaBasisData adalah nama berkas utama. Dipakai juga oleh
// bridge.go; ditaruh di sini supaya jalur tidak ditulis dua kali.
const namaBasisData = "whatspett.db"

// berkasBasisData mengembalikan jalur basis data utama.
func (b *Bridge) berkasBasisData() string {
	return filepath.Join(b.dataDir, namaBasisData)
}

// folderCadangan mengembalikan folder tempat salinan disimpan.
func folderCadangan(dataDir string) string {
	return filepath.Join(dataDir, "cadangan")
}

// ukuranBerkas mengembalikan ukuran satu berkas, atau -1 kalau tidak
// ada. Angka -1 dipakai supaya "tidak ada" bisa dibedakan dari
// "kosong" (0 byte) di /diagnosa.
func ukuranBerkas(berkas string) int64 {
	st, err := os.Stat(berkas)
	if err != nil {
		return -1
	}
	return st.Size()
}

// infoBasisData melaporkan keadaan berkas basis data APA ADANYA.
//
// Inilah yang membuat kehilangan data tidak lagi ambigu: dulu
// /diagnosa hanya memberi angka 0, sehingga "tabel kosong" dan
// "berkas tidak ditemukan" tampak sama. Sekarang keduanya berbeda.
func (b *Bridge) infoBasisData() map[string]any {
	utama := b.berkasBasisData()
	info := map[string]any{
		"berkas":      utama,
		"ukuran":      ukuranBerkas(utama),
		"ukuranWal":   ukuranBerkas(utama + "-wal"),
		"ukuranShm":   ukuranBerkas(utama + "-shm"),
		"jumlahChat":  b.store.hitungBaris("chat"),
		"jumlahPesan": b.store.hitungBaris("pesan"),
	}

	daftar, _ := daftarCadangan(b.dataDir)
	info["jumlahCadangan"] = len(daftar)
	if len(daftar) > 0 {
		info["cadanganTerbaru"] = daftar[0].Nama
		info["cadanganTerbaruWaktu"] = daftar[0].Waktu.UnixMilli()
		info["cadanganTerbaruUkuran"] = daftar[0].Ukuran
	}

	// Petunjuk jujur: kalau berkasnya tidak ada sama sekali, berarti
	// data memang dihapus dari luar aplikasi (mis. Setelan Android).
	if ukuranBerkas(utama) < 0 {
		info["catatan"] = "berkas basis data tidak ditemukan — data kemungkinan dihapus dari luar aplikasi (Setelan Android / pm clear)"
	}
	return info
}

// CadanganInfo adalah satu salinan basis data di folder cadangan.
type CadanganInfo struct {
	Nama   string `json:"nama"`
	Ukuran int64  `json:"ukuran"`
	Waktu  time.Time
}

// daftarCadangan mengembalikan salinan yang ada, terbaru lebih dulu.
func daftarCadangan(dataDir string) ([]CadanganInfo, error) {
	dir := folderCadangan(dataDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	hasil := make([]CadanganInfo, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".db") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		hasil = append(hasil, CadanganInfo{
			Nama:   e.Name(),
			Ukuran: info.Size(),
			Waktu:  info.ModTime(),
		})
	}

	sort.Slice(hasil, func(i, j int) bool { return hasil[i].Waktu.After(hasil[j].Waktu) })
	return hasil, nil
}

// cadangkanBasisData menyalin basis data ke folder cadangan memakai
// VACUUM INTO. Cara ini dipakai, bukan menyalin berkas langsung,
// karena VACUUM INTO menghasilkan salinan yang KONSISTEN walaupun
// ada penulisan berjalan (mode WAL).
//
// `sekarang` boleh diisi nol untuk memakai waktu sistem; parameter
// ini hanya untuk pengujian.
func (b *Bridge) cadangkanBasisData(sekarang time.Time) (string, error) {
	if b.store == nil {
		return "", fmt.Errorf("basis data belum siap")
	}
	if sekarang.IsZero() {
		sekarang = time.Now()
	}

	dir := folderCadangan(b.dataDir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("gagal buat folder cadangan: %w", err)
	}

	nama := "whatspett-" + sekarang.Format("20060102-150405") + ".db"
	tujuan := filepath.Join(dir, nama)

	// VACUUM INTO menolak menimpa berkas yang sudah ada. Kalau nama
	// bentrok (dua cadangan di detik yang sama), beri akhiran.
	for i := 2; ; i++ {
		if _, err := os.Stat(tujuan); os.IsNotExist(err) {
			break
		}
		tujuan = filepath.Join(dir, fmt.Sprintf("whatspett-%s-%d.db",
			sekarang.Format("20060102-150405"), i))
	}

	if _, err := b.store.db.Exec(`vacuum into ?`, tujuan); err != nil {
		return "", fmt.Errorf("gagal menyalin basis data: %w", err)
	}
	b.rapikanCadangan(dir)
	return tujuan, nil
}

// rapikanCadangan membuang salinan tertua kalau jumlahnya melebihi
// batas. Kegagalan menghapus tidak dianggap fatal: lebih baik
// menyisakan berkas lama daripada membatalkan cadangan yang baru.
func (b *Bridge) rapikanCadangan(dir string) {
	daftar, err := daftarCadangan(b.dataDir)
	if err != nil || len(daftar) <= maksCadangan {
		return
	}
	for _, c := range daftar[maksCadangan:] {
		_ = os.Remove(filepath.Join(dir, c.Nama))
	}
}

// cadangkanKalauPerlu membuat salinan hanya bila sudah lewat
// jedaCadangan sejak salinan terakhir. Dipanggil saat aplikasi mulai
// supaya tidak menyalin berkas besar setiap kali dibuka.
func (b *Bridge) cadangkanKalauPerlu() {
	n, err := b.store.jumlahPesan()
	if err != nil || n == 0 {
		return
	}

	daftar, _ := daftarCadangan(b.dataDir)
	if len(daftar) > 0 && time.Since(daftar[0].Waktu) < jedaCadangan {
		return
	}

	berkas, err := b.cadangkanBasisData(time.Time{})
	if err != nil {
		b.catatGalat("cadangan gagal: " + pesanGalat(err))
		return
	}
	b.catat("cadangan dibuat: " + filepath.Base(berkas))
}

// pulihkanOtomatis mengembalikan basis data dari cadangan terbaru
// yang BERISI, kalau basis data utama kosong.
//
// Syaratnya sengaja dibuat ketat supaya tidak pernah menimpa data
// yang sah:
//   - berkas utama tidak ada, ATAU berisi 0 chat DAN 0 pesan;
//   - ada cadangan yang benar-benar bisa dibuka dan berisi pesan.
//
// Dipanggil SEBELUM basis data utama dibuka, jadi tidak ada koneksi
// yang perlu ditutup.
func pulihkanOtomatis(dataDir string) (string, error) {
	utama := filepath.Join(dataDir, namaBasisData)

	if kosong, err := basisDataKosong(utama); err != nil {
		return "", err
	} else if !kosong {
		return "", nil
	}

	daftar, err := daftarCadangan(dataDir)
	if err != nil || len(daftar) == 0 {
		return "", nil
	}

	for _, c := range daftar {
		sumber := filepath.Join(folderCadangan(dataDir), c.Nama)
		n, err := hitungPesanBerkas(sumber)
		if err != nil || n == 0 {
			continue
		}

		// Salin dulu ke berkas sementara, baru ganti. Dengan begitu
		// kegagalan di tengah jalan tidak meninggalkan basis data
		// setengah tertulis.
		sementara := utama + ".pulih"
		if err := salinBerkas(sumber, sementara); err != nil {
			continue
		}
		if err := os.Rename(sementara, utama); err != nil {
			_ = os.Remove(sementara)
			continue
		}
		// Berkas WAL/SHM lama tidak boleh tertinggal: isinya milik
		// basis data yang sudah diganti dan akan membingungkan SQLite.
		_ = os.Remove(utama + "-wal")
		_ = os.Remove(utama + "-shm")
		return c.Nama, nil
	}
	return "", nil
}

// DaftarCadangan mengembalikan salinan yang tersedia sebagai JSON
// untuk pilihan pemulihan manual di sisi Kotlin.
func (b *Bridge) DaftarCadangan() (string, error) {
	daftar, err := daftarCadangan(b.dataDir)
	if err != nil {
		return "", err
	}
	hasil := make([]map[string]any, 0, len(daftar))
	for _, c := range daftar {
		hasil = append(hasil, map[string]any{
			"nama":   c.Nama,
			"ukuran": c.Ukuran,
			"waktu":  c.Waktu.UnixMilli(),
		})
	}
	return jadian(hasil)
}

// MintaPulihkan menandai bahwa cadangan bernama `nama` harus
// dipulihkan saat aplikasi dibuka ulang.
//
// Pemulihan TIDAK dikerjakan sekarang: basis data sedang terbuka, dan
// menimpa berkasnya di bawah koneksi yang hidup bisa merusaknya.
// Permintaan dititipkan lewat berkas penanda yang dibaca Start
// (lihat pulihkanPaksa). Karena itu pengguna harus menutup dan
// membuka ulang aplikasi sebelum hasilnya terlihat.
func (b *Bridge) MintaPulihkan(nama string) error {
	daftar, err := daftarCadangan(b.dataDir)
	if err != nil {
		return err
	}
	for _, c := range daftar {
		if c.Nama == nama {
			return os.WriteFile(filepath.Join(b.dataDir, penandaPulih), []byte(nama), 0o600)
		}
	}
	return fmt.Errorf("cadangan %q tidak ditemukan", nama)
}

// pulihkanPaksa memulihkan cadangan yang DIMINTA pengguna.
//
// Berbeda dari pulihkanOtomatis yang hanya jalan saat basis data
// kosong, permintaan ini selalu dijalankan — pengguna memang ingin
// mengganti isinya. Berkas penanda dihapus apa pun hasilnya supaya
// permintaan tidak terulang. Dipanggil SEBELUM basis data dibuka.
func pulihkanPaksa(dataDir string) (string, error) {
	penanda := filepath.Join(dataDir, penandaPulih)
	isi, err := os.ReadFile(penanda)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	nama := strings.TrimSpace(string(isi))
	_ = os.Remove(penanda)
	if nama == "" {
		return "", nil
	}

	// Nama harus berkas polos di folder cadangan: cegah "../" keluar
	// dari folder itu.
	if filepath.Base(nama) != nama {
		return "", fmt.Errorf("nama cadangan tidak sah: %q", nama)
	}
	sumber := filepath.Join(folderCadangan(dataDir), nama)
	if _, err := os.Stat(sumber); err != nil {
		return "", fmt.Errorf("cadangan %q tidak ada: %w", nama, err)
	}

	utama := filepath.Join(dataDir, namaBasisData)
	sementara := utama + ".pulih"
	if err := salinBerkas(sumber, sementara); err != nil {
		return "", err
	}
	if err := os.Rename(sementara, utama); err != nil {
		_ = os.Remove(sementara)
		return "", err
	}
	_ = os.Remove(utama + "-wal")
	_ = os.Remove(utama + "-shm")
	return nama, nil
}

// basisDataKosong melaporkan apakah berkas basis data tidak ada atau
// tidak berisi satu pun chat/pesan. Berkas yang rusak dianggap TIDAK
// kosong: lebih baik gagal terbuka dengan galat jelas daripada
// ditimpa diam-diam.
func basisDataKosong(berkas string) (bool, error) {
	if _, err := os.Stat(berkas); err != nil {
		if os.IsNotExist(err) {
			return true, nil
		}
		return false, err
	}

	// PENTING: kalau ada berkas -wal yang berisi, data terbaru mungkin
	// BELUM di-checkpoint ke berkas utama. Membuka berkas utama secara
	// hanya-baca bisa gagal membaca WAL (butuh berkas -shm yang
	// writable), sehingga tabel tampak kosong padahal isinya ada.
	// Dalam keadaan itu JANGAN pernah memulihkan: menimpa berkas
	// utama berarti membuang data yang masih tersimpan di WAL.
	//
	// Biarkan bukaStore yang membukanya secara normal; SQLite akan
	// menerapkan WAL sendiri.
	if ukuranBerkas(berkas+"-wal") > 0 {
		return false, nil
	}

	nChat, err := hitungBarisBerkas(berkas, "chat")
	if err != nil {
		return false, nil
	}
	nPesan, err := hitungBarisBerkas(berkas, "pesan")
	if err != nil {
		return false, nil
	}
	return nChat == 0 && nPesan == 0, nil
}

// hitungPesanBerkas menghitung baris `pesan` pada berkas mana pun
// tanpa mengganggu basis data yang sedang terbuka.
func hitungPesanBerkas(berkas string) (int, error) {
	return hitungBarisBerkas(berkas, "pesan")
}

// hitungBarisBerkas membuka berkas SQLite hanya-baca lalu menghitung
// satu tabel. Tabel yang tidak ada dianggap 0 baris.
func hitungBarisBerkas(berkas, tabel string) (int, error) {
	st, err := bukaStoreBaca(berkas)
	if err != nil {
		return 0, err
	}
	defer st.tutup()
	return st.hitungBaris(tabel), nil
}

// bukaStoreBaca membuka berkas SQLite dalam mode HANYA-BACA.
//
// Berbeda dari bukaStore, fungsi ini TIDAK menjalankan skema atau
// migrasi apa pun. Itu penting: berkas yang sedang diperiksa bisa
// berupa cadangan lama, dan menjalankan migrasi di atasnya akan
// mengubahnya — padahal kita hanya ingin membaca jumlah baris.
func bukaStoreBaca(berkas string) (*Store, error) {
	dsn := "file:" + berkas + "?mode=ro&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// salinBerkas menyalin isi satu berkas.
func salinBerkas(dari, ke string) error {
	data, err := os.ReadFile(dari)
	if err != nil {
		return err
	}
	return os.WriteFile(ke, data, 0o600)
}
