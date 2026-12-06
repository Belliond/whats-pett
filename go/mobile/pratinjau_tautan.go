package mobile

import (
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// polaURL menemukan tautan pertama di dalam teks biasa. Sengaja tidak
// memakai url.Parse seluruh kalimat: pengguna menulis "lihat
// https://contoh.id ya", dan hanya bagian tautannya yang diambil.
var polaURL = regexp.MustCompile(`https?://[^\s<>"]+`)

// polaOGJudul, polaOGDeskripsi, dan kawan-kawannya membaca judul dan
// deskripsi halaman. WhatsApp memakai keduanya sebagai isi kartu
// pratinjau, jadi urutannya sama: Open Graph dulu, <title> cadangan.
//
// Urutan atribut di dalam <meta> tidak baku: sebagian situs menulis
// property dulu baru content, sebagian sebaliknya. Keduanya harus
// terbaca, kalau tidak kartunya kosong padahal halamannya punya judul.
var (
	polaOGJudul     = polaMeta("property", "og:title")
	polaOGDeskripsi = polaMeta("property", "og:description")
	polaJudul       = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	polaDeskripsi   = polaMeta("name", "description")
)

// polaMeta membuat pola yang menerima kedua urutan atribut:
// `<meta property="og:title" content="...">` dan
// `<meta content="..." property="og:title">`.
func polaMeta(atribut, nilai string) *regexp.Regexp {
	n := regexp.QuoteMeta(nilai)
	return regexp.MustCompile(
		`(?is)<meta[^>]*` + atribut + `=["']` + n + `["'][^>]*content=["']([^"']*)` +
			`|<meta[^>]*content=["']([^"']*)[^>]*` + atribut + `=["']` + n + `["']`)
}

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
	tautan := rapikanTautan(m)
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

// rapikanTautan membuang tanda baca kalimat yang ikut tertangkap.
//
// Kurung tutup hanya dibuang kalau kurung bukanya tidak ikut
// tertangkap, supaya tautan seperti
// "https://id.wikipedia.org/wiki/Budi_(film)" tetap utuh.
func rapikanTautan(s string) string {
	pasangan := map[byte]byte{')': '(', ']': '[', '}': '{'}
	for len(s) > 0 {
		c := s[len(s)-1]
		switch c {
		case '.', ',', ';', ':', '!', '?', '\'', '"':
			s = s[:len(s)-1]
		case ')', ']', '}':
			buka := pasangan[c]
			if strings.Count(s, string(buka)) >= strings.Count(s, string(c)) {
				return s
			}
			s = s[:len(s)-1]
		default:
			return s
		}
	}
	return s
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
		// Halaman asing tidak boleh mematikan proses hanya karena
		// pemotongan teks atau regex gagal pada isi yang aneh.
		defer func() {
			if r := recover(); r != nil {
				cachePratinjau.Store(tautan, (*Pratinjau)(nil))
			}
		}()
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
	req, err := http.NewRequest(http.MethodGet, tautan, nil)
	if err != nil {
		return nil
	}
	// Banyak situs menolak permintaan tanpa User-Agent yang wajar,
	// jadi kartunya tidak pernah muncul walaupun halamannya normal.
	req.Header.Set("User-Agent", "Mozilla/5.0 (Linux; Android 14; WhatsPett) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Mobile Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "id,en;q=0.8")

	resp, err := klienPratinjau.Do(req)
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
	for _, g := range m[1:] {
		nilai := strings.TrimSpace(html.UnescapeString(g))
		nilai = strings.Join(strings.Fields(nilai), " ")
		if nilai == "" {
			continue
		}
		// Potong di batas huruf, bukan di tengah byte: memotong byte
		// bisa membelah emoji dan membuat teksnya rusak.
		if len(nilai) > 200 {
			nilai = strings.TrimSpace(nilai[:batasRune(nilai, 200)])
		}
		return nilai
	}
	return ""
}

// batasRune menggeser batas potong ke kiri sampai berada di awal huruf.
func batasRune(s string, n int) int {
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return n
}
