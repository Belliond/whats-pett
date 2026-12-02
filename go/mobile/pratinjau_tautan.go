package mobile

import (
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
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
func pratinjauTautan(teks string) *Pratinjau {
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

	klien := &http.Client{Timeout: 6 * time.Second}
	resp, err := klien.Get(tautan)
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
