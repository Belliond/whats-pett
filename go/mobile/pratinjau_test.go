package mobile

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// Kartu pratinjau tautan disimpan dan dibaca kembali utuh, dan
// hilang dari tampilan saat pesannya dihapus.
func TestPratinjauTautan(t *testing.T) {
	st := storeUji(t)
	p := Pesan{
		ChatJID: "c", ID: "m1", Jenis: "teks", Teks: "https://contoh.id",
		Waktu: 1,
		Pratinjau: &Pratinjau{
			URL: "https://contoh.id", Judul: "Contoh", Deskripsi: "Halaman contoh",
		},
	}
	if _, err := st.simpanPesan(p, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}

	ps, err := st.ambilPesan("c", 10)
	if err != nil || len(ps) != 1 {
		t.Fatalf("ambilPesan: n=%d err=%v", len(ps), err)
	}
	if ps[0].Pratinjau == nil {
		t.Fatal("pratinjau hilang")
	}
	if ps[0].Pratinjau.Judul != "Contoh" || ps[0].Pratinjau.URL != "https://contoh.id" {
		t.Fatalf("pratinjau salah: %+v", ps[0].Pratinjau)
	}

	// Pesan yang ditarik tidak lagi menampilkan pratinjau.
	if _, err := st.hapusPesan("c", "m1", false); err != nil {
		t.Fatalf("hapusPesan: %v", err)
	}
	ps2, err := st.ambilPesan("c", 10)
	if err != nil || len(ps2) != 1 {
		t.Fatalf("ambilPesan setelah hapus: n=%d err=%v", len(ps2), err)
	}
	if ps2[0].Pratinjau != nil {
		t.Fatalf("pratinjau masih tampil setelah dihapus: %+v", ps2[0].Pratinjau)
	}
}

// Pesan biasa tidak membawa pratinjau.
func TestPratinjauKosong(t *testing.T) {
	if pratinjauTeks(nil) != nil {
		t.Fatal("nil seharusnya jadi NULL")
	}
	if pratinjauTeks(&Pratinjau{}) != nil {
		t.Fatal("pratinjau kosong seharusnya jadi NULL")
	}
}

// Banyak situs menulis <meta content="..." property="og:title">, bukan
// urutan sebaliknya. Keduanya harus terbaca; dulu hanya urutan
// property-dulu yang cocok sehingga kartunya kosong.
func TestPratinjauMetaUrutanAtribut(t *testing.T) {
	halaman := `<html><head>
		<meta content="Judul Terbalik" property="og:title">
		<meta content="Deskripsi Terbalik" property="og:description">
	</head></html>`
	if got := ambilMeta(polaOGJudul, halaman); got != "Judul Terbalik" {
		t.Fatalf("judul tidak terbaca: %q", got)
	}
	if got := ambilMeta(polaOGDeskripsi, halaman); got != "Deskripsi Terbalik" {
		t.Fatalf("deskripsi tidak terbaca: %q", got)
	}

	halaman = `<meta property="og:title" content="Judul Normal">`
	if got := ambilMeta(polaOGJudul, halaman); got != "Judul Normal" {
		t.Fatalf("urutan normal rusak: %q", got)
	}
}

// Potongan deskripsi tidak boleh membelah emoji: hasilnya harus tetap
// UTF-8 sah dan tidak melewati batas 200 byte.
func TestPratinjauPotongDiBatasRune(t *testing.T) {
	isi := `<meta property="og:description" content="` +
		strings.Repeat("a", 199) + "🎉" + strings.Repeat("b", 50) + `">`
	got := ambilMeta(polaOGDeskripsi, isi)
	if !utf8.ValidString(got) {
		t.Fatalf("teks rusak (UTF-8 tidak sah): %q", got)
	}
	if len(got) > 200 {
		t.Fatalf("deskripsi belum dipotong: %d byte", len(got))
	}
}

// Halaman tanpa og:title/<title> tidak boleh membuat ambilMeta panik:
// dulu `m[1:]` pada hasil FindStringSubmatch yang kosong memotong slice
// di luar batas dan mematikan proses lewat goroutine muatPratinjau.
func TestPratinjauHalamanTanpaJudul(t *testing.T) {
	halaman := `<html><head></head><body>tanpa judul</body></html>`
	for _, pola := range []*regexp.Regexp{polaOGJudul, polaJudul, polaOGDeskripsi, polaDeskripsi} {
		if got := ambilMeta(pola, halaman); got != "" {
			t.Fatalf("harus kosong, dapat %q", got)
		}
	}
}

// Tanda baca kalimat dibuang, tetapi kurung tutup milik tautan sendiri
// (mis. judul Wikipedia berkurung) dipertahankan.
func TestRapikanTautan(t *testing.T) {
	kasus := map[string]string{
		"https://contoh.id/berita.":                   "https://contoh.id/berita",
		"https://contoh.id/hal?x=1,":                  "https://contoh.id/hal?x=1",
		"https://id.wikipedia.org/wiki/Budi_(film)":   "https://id.wikipedia.org/wiki/Budi_(film)",
		"https://id.wikipedia.org/wiki/Budi_(film)).": "https://id.wikipedia.org/wiki/Budi_(film)",
		`https://contoh.id/"`:                         "https://contoh.id/",
		"https://contoh.id/a?b=(1)":                   "https://contoh.id/a?b=(1)",
	}
	for masuk, harap := range kasus {
		if got := rapikanTautan(masuk); got != harap {
			t.Errorf("rapikanTautan(%q) = %q, harap %q", masuk, got, harap)
		}
	}
}
