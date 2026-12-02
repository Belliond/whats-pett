package mobile

import (
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

// polaURL menemukan tautan pertama di dalam teks biasa. Sengaja tidak
// memakai url.Parse seluruh kalimat: pengguna menulis "lihat
// https://contoh.id ya", dan hanya bagian tautannya yang diambil.
var polaURL = regexp.MustCompile(`https?://[^\s<>"]+`)

// polaOGJudul, polaOGDeskripsi, dan kawan-kawannya membaca judul dan
// deskripsi halaman. WhatsApp memakai keduanya sebagai isi kartu
// pratinjau, jadi urutannya sama: Open Graph dulu, <title> cadangan.
var (
	polaOGJudul     = regexp.MustCompile(`(?is)<meta[^>]+property=["']og:title["'][^>]*content=["']([^"']*)`)
	polaOGDeskripsi = regexp.MustCompile(`(?is)<meta[^>]+property=["']og:description["'][^>]*content=["']([^"']*)`)
	polaJudul       = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	polaDeskripsi   = regexp.MustCompile(`(?is)<meta[^>]+name=["']description["'][^>]*content=["']([^"']*)`)
)

// pratinjauTautan mengambil judul dan deskripsi halaman yang ditautkan
// di teks. Ini yang membuat pesan keluaran tampil sama seperti
// WhatsApp asli: pengirim yang mengambil kartunya, penerima hanya
// menerima hasilnya.
//
// Gagal mengambil halaman bukan kesalahan pengiriman: pesan tetap
// dikirim tanpa kartu (kembalian nil), persis seperti WhatsApp saat
// tautan tidak bisa dibuka.
//
// `tunggu` membatasi berapa lama pengiriman boleh tertahan. Jembatan
// Android menjalankan semua panggilan Go di satu coroutine, jadi
// menunggu 6 detik di sini ikut menahan muat pesan dan kiriman lain.
// Kalau hasilnya belum siap dalam batas itu, pesan dikirim tanpa
// kartu dan hasil yang menyusul tetap disimpan untuk pesan berikutnya.
func pratinjauTautan(teks string, tunggu time.Duration) *Pratinjau {
	m := polaURL.FindString(teks)
	if m == "" {
		return nil
	}
	tautan := strings.TrimRight(m, ".,;:!?)]}'\"")
	// Alamat gambar/berkas tidak punya kartu pratinjau.
	rendah := strings.ToLower(strings.SplitN(tautan, "?", 2)[0])
	for _, akhiran := range []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".mp4", ".mp3", ".pdf", ".zip", ".apk"} {
		if strings.HasSuffix(rendah, akhiran) {
			return nil
		}
	}

	selesai := muatPratinjau(tautan)
	select {
	case <-selesai:
	case <-time.After(tunggu):
	}
	return pratinjauTersimpan(tautan)
}

// cachePratinjau menyimpan hasil per URL. Nilai nil berarti halaman
// sudah dicoba dan tidak punya kartu (gagal/timeout), jadi tidak
// dicoba ulang dan pengiriman berikutnya tidak tertahan.
var cachePratinjau sync.Map

// muatPratinjau memulai pengambilan satu URL, atau mengembalikan
// kanal yang sudah berjalan kalau URL itu sedang diambil. Hasilnya
// selalu diakhiri dengan menutup kanal.
func muatPratinjau(tautan string) <-chan struct{} {
	if _, ada := cachePratinjau.Load(tautan); ada {
		tutup := make(chan struct{})
		close(tutup)
		return tutup
	}
	kanal := make(chan struct{})
	asli, dimuat := sedangMuat.LoadOrStore(tautan, kanal)
	if dimuat {
		return asli.(chan struct{})
	}
	go func() {
		defer close(kanal)
		defer sedangMuat.Delete(tautan)
		cachePratinjau.Store(tautan, ambilPratinjau(tautan))
	}()
	return kanal
}

// sedangMuat mencegah dua pengiriman ke URL yang sama mengunduh
// halaman yang sama dua kali.
var sedangMuat sync.Map

func pratinjauTersimpan(tautan string) *Pratinjau {
	v, ada := cachePratinjau.Load(tautan)
	if !ada {
		return nil
	}
	p, _ := v.(*Pratinjau)
	return p
}

// klienPratinjau dipakai bersama supaya koneksi HTTP bisa dipakai
// ulang; klien baru per pengiriman memaksa jabat tangan TCP+TLS baru.
var klienPratinjau = &http.Client{Timeout: 6 * time.Second}

// ambilPratinjau mengunduh halaman dan membaca judul/deskripsinya.
func ambilPratinjau(tautan string) *Pratinjau {
	resp, err := klienPratinjau.Get(tautan)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return nil
	}
	// Batas 512 KB: cukup untuk <head>, dan tidak menghabiskan kuota
	// kalau tautannya menunjuk halaman besar.
	isi, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return nil
	}
	halaman := string(isi)

	judul := ambilMeta(polaOGJudul, halaman)
	if judul == "" {
		judul = ambilMeta(polaJudul, halaman)
	}
	deskripsi := ambilMeta(polaOGDeskripsi, halaman)
	if deskripsi == "" {
		deskripsi = ambilMeta(polaDeskripsi, halaman)
	}
	if judul == "" && deskripsi == "" {
		return nil
	}
	return &Pratinjau{URL: tautan, Judul: judul, Deskripsi: deskripsi}
}

func ambilMeta(pola *regexp.Regexp, isi string) string {
	m := pola.FindStringSubmatch(isi)
	if len(m) < 2 {
		return ""
	}
	nilai := strings.TrimSpace(html.UnescapeString(m[1]))
	nilai = strings.Join(strings.Fields(nilai), " ")
	if len(nilai) > 200 {
		nilai = nilai[:200]
	}
	return nilai
}
