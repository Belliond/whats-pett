// =========================================================
//  Uji gerbang "berkas di luar folder aplikasi"
//
//  Latar belakang: `KirimMedia` bisa dipanggil dari server lokal dengan
//  jalur berkas apa pun. Tanpa gerbang ini, jalur dari luar folder
//  aplikasi (mis. /etc/hosts) akan ikut terkirim sebagai lampiran.
// =========================================================

package mobile

import (
	"path/filepath"
	"testing"
)

func TestBacaBerkasMediaHanyaDiFolderAplikasi(t *testing.T) {
	// Tiruan tata letak Android: <akar>/files (akun utama),
	// <akar>/files/akun001 (akun kedua), <akar>/cache.
	akar := t.TempDir()
	files := filepath.Join(akar, "files")

	for _, dataDir := range []string{files, filepath.Join(files, "akun001")} {
		b := &Bridge{dataDir: dataDir}

		boleh := []string{
			filepath.Join(dataDir, "media", "a.jpg"),
			filepath.Join(akar, "cache", "b.jpg"),
			filepath.Join(akar, "cache", "unduhan", "c.jpg"),
			filepath.Join(files, "stiker", "d.webp"),
			filepath.Join(files, "gif", "e.gif"),
			// Jalur ber-".." yang tetap mendarat di dalam folder.
			filepath.Join(dataDir, "media", "..", "f.jpg"),
		}
		for _, p := range boleh {
			if !b.diDalamFolderAplikasi(p) {
				t.Errorf("dataDir=%s: %s seharusnya diterima", dataDir, p)
			}
		}

		tolak := []string{
			"/etc/hosts",
			filepath.Join(dataDir, "..", "..", "etc", "hosts"),
			filepath.Join(akar, "files-lain", "x.jpg"),
			filepath.Join(filepath.Dir(akar), "kebocoran.jpg"),
			// Prefiks yang mirip tapi bukan induk yang sama.
			dataDir + "-lain/x.jpg",
		}
		for _, p := range tolak {
			if b.diDalamFolderAplikasi(p) {
				t.Errorf("dataDir=%s: %s seharusnya ditolak", dataDir, p)
			}
		}
	}
}