package mobile

import (
	"os"
	"path/filepath"
	"testing"
)

// tulisBerkas menaruh berkas kosong di folder uji.
func tulisBerkas(t *testing.T, dir, nama string) string {
	t.Helper()
	jalur := filepath.Join(dir, nama)
	if err := os.WriteFile(jalur, []byte(nama), 0o644); err != nil {
		t.Fatalf("tulis %s: %v", nama, err)
	}
	return jalur
}

func TestSuaraDampingMenemukanBerkasAudio(t *testing.T) {
	dir := t.TempDir()
	gambar := tulisBerkas(t, dir, "abc.webp")
	tulisBerkas(t, dir, "abc.ogg")

	if got := suaraDamping(gambar); got != filepath.Join(dir, "abc.ogg") {
		t.Fatalf("suaraDamping = %q, mau abc.ogg", got)
	}
}

// Stiker bergerak (.webm/.mp4) bukan suara: hanya ekstensi audio yang
// boleh dianggap berkas damping.
func TestSuaraDampingHanyaEkstensiAudio(t *testing.T) {
	dir := t.TempDir()
	gambar := tulisBerkas(t, dir, "abc.webp")
	tulisBerkas(t, dir, "abc.mp4")

	if got := suaraDamping(gambar); got != "" {
		t.Fatalf("stiker bergerak dianggap bersuara: %q", got)
	}
}

func TestSuaraDampingStikerBergerak(t *testing.T) {
	dir := t.TempDir()
	gerak := tulisBerkas(t, dir, "abc.webm")
	tulisBerkas(t, dir, "abc.m4a")

	if got := suaraDamping(gerak); got != filepath.Join(dir, "abc.m4a") {
		t.Fatalf("suaraDamping = %q, mau abc.m4a", got)
	}
}

func TestSuaraDampingTanpaBerkasDamping(t *testing.T) {
	dir := t.TempDir()
	gambar := tulisBerkas(t, dir, "abc.webp")

	if got := suaraDamping(gambar); got != "" {
		t.Fatalf("suaraDamping = %q, mau kosong", got)
	}
}
