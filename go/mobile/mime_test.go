package mobile

import "testing"

// MIME yang salah membuat penerima gagal membuka berkas. Uji ini
// menjaga pasangan ekstensi->MIME dan MIME->ekstensi tetap konsisten,
// termasuk kasus yang dulu salah: "audio/mp4" yang juga memuat "mp4".
func TestMimeDariLengkap(t *testing.T) {
	kasus := map[string]string{
		"a.jpg":   "image/jpeg",
		"a.jpeg":  "image/jpeg",
		"a.png":   "image/png",
		"a.webp":  "image/webp",
		"a.gif":   "image/gif",
		"a.heic":  "image/heic",
		"a.mp4":   "video/mp4",
		"a.3gp":   "video/3gp",
		"a.mp3":   "audio/mpeg",
		"a.ogg":   "audio/ogg",
		"a.opus":  "audio/ogg",
		"a.m4a":   "audio/mp4",
		"a.aac":   "audio/aac",
		"a.wav":   "audio/wav",
		"a.amr":   "audio/amr",
		"a.flac":  "audio/flac",
		"a.pdf":   "application/pdf",
		"a.zip":   "application/zip",
		"a.docx":  "application/msword",
		"a.xlsx":  "application/vnd.ms-excel",
		"a.pptx":  "application/vnd.ms-powerpoint",
		"a.txt":   "text/plain",
		"a.csv":   "text/csv",
		"a.vcf":   "text/vcard",
		"A.JPG":   "image/jpeg", // ekstensi huruf besar
		"a.tidak": "application/octet-stream",
	}
	for nama, mau := range kasus {
		if got := mimeDari("dokumen", nama); got != mau {
			t.Errorf("mimeDari(%q) = %q, mau %q", nama, got, mau)
		}
	}
	// Tanpa ekstensi: jatuh ke tebakan jenis.
	if got := mimeDari("gambar", "tanpaekstensi"); got != "image/jpeg" {
		t.Errorf("mimeDari(gambar) = %q", got)
	}
	if got := mimeDari("stiker", "tanpaekstensi"); got != "image/webp" {
		t.Errorf("mimeDari(stiker) = %q", got)
	}
}

// Ekstensi berkas lokal harus cocok dengan MIME-nya. Kasus paling
// rawan: "audio/mp4" juga mengandung "mp4"; kalau urutannya salah,
// voice note m4a tersimpan sebagai .mp4.
func TestEkstensi(t *testing.T) {
	kasus := map[string]string{
		"image/jpeg":             "jpg",
		"image/png":              "png",
		"image/webp":             "webp",
		"image/heic":             "heic",
		"video/mp4":              "mp4",
		"audio/mp4":              "m4a",
		"audio/ogg":              "ogg",
		"audio/ogg; codecs=opus": "ogg",
		"audio/mpeg":             "mp3",
		"audio/wav":              "wav",
		"application/pdf":        "pdf",
		"text/vcard":             "vcf",
	}
	for mime, mau := range kasus {
		if got := ekstensi(mime, "dokumen"); got != mau {
			t.Errorf("ekstensi(%q) = %q, mau %q", mime, got, mau)
		}
	}
	// Jatuh ke jenis kalau MIME tak dikenal.
	if got := ekstensi("application/x-tidak-dikenal", "gambar"); got != "jpg" {
		t.Errorf("ekstensi tak dikenal = %q", got)
	}
}
