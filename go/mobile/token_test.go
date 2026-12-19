package mobile

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Token server lokal: tanpa token, tidak ada data yang boleh keluar.
func TestServerLokalWajibToken(t *testing.T) {
	b := bridgeUji(t)
	dipanggil := false
	h := b.jagaToken(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		dipanggil = true
		_, _ = w.Write([]byte("isi-rahasia"))
	}))

	tanpa := httptest.NewRecorder()
	h.ServeHTTP(tanpa, httptest.NewRequest(http.MethodGet, "/api/chats", nil))
	if tanpa.Code != http.StatusUnauthorized {
		t.Fatalf("tanpa token: kode %d, mau 401", tanpa.Code)
	}
	if dipanggil || strings.Contains(tanpa.Body.String(), "isi-rahasia") {
		t.Fatal("permintaan tanpa token menembus ke handler")
	}

	tok := b.TokenServer()
	if len(tok) != 32 {
		t.Fatalf("token %q tidak 32 huruf", tok)
	}

	// Token salah tetap ditolak.
	salah := httptest.NewRequest(http.MethodGet, "/api/chats", nil)
	salah.Header.Set("X-Token", "bukan-token")
	rrSalah := httptest.NewRecorder()
	h.ServeHTTP(rrSalah, salah)
	if rrSalah.Code != http.StatusUnauthorized {
		t.Fatalf("token salah: kode %d, mau 401", rrSalah.Code)
	}

	// Header diterima.
	req := httptest.NewRequest(http.MethodGet, "/api/chats", nil)
	req.Header.Set("X-Token", tok)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK || rr.Body.String() != "isi-rahasia" {
		t.Fatalf("header: kode %d, isi %q", rr.Code, rr.Body.String())
	}

	// Kunjungan ?t=... memasang cookie lalu mengalihkan agar token
	// tidak tertinggal di riwayat peramban.
	req = httptest.NewRequest(http.MethodGet, "/?t="+tok, nil)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("?t=: kode %d, mau 303", rr.Code)
	}
	ck := rr.Result().Cookies()
	if len(ck) == 0 {
		t.Fatal("?t= tidak memasang cookie")
	}
	req = httptest.NewRequest(http.MethodGet, "/api/chats", nil)
	req.AddCookie(ck[0])
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("cookie: kode %d, mau 200", rr.Code)
	}

	// Formulir token (POST) juga diterima.
	req = httptest.NewRequest(http.MethodPost, "/", strings.NewReader("token="+tok))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("form token: kode %d, mau 303", rr.Code)
	}
}

// Token harus bertahan antar-jalankan (berkas), bukan berubah tiap start.
func TestTokenServerBertahan(t *testing.T) {
	dir := t.TempDir()
	b1 := &Bridge{dataDir: dir}
	t1 := b1.TokenServer()
	if t1 == "" {
		t.Fatal("token kosong")
	}
	b2 := &Bridge{dataDir: dir}
	if b2.TokenServer() != t1 {
		t.Fatal("token berubah setelah bridge dibuat ulang")
	}
	info, err := os.Stat(filepath.Join(dir, berkasToken))
	if err != nil {
		t.Fatalf("berkas token: %v", err)
	}
	// Windows tidak menegakkan izin POSIX; di Android/Linux harus 0600.
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("izin berkas token %v, mau 0600", info.Mode().Perm())
	}
}

// Kunci API AI tidak boleh lagi tersimpan polos di basis data.
func TestKunciAITidakDisimpanPolos(t *testing.T) {
	b := bridgeUji(t)
	if err := b.SimpanSetelanAI("http://127.0.0.1:34131/v1", "m", "n", "g", "kerja", "kunci-rahasia", "p", "openai", "", "", ""); err != nil {
		t.Fatalf("SimpanSetelanAI: %v", err)
	}
	if polos := b.store.bacaSetelan("ai_kunci", ""); polos != "" {
		t.Fatalf("kunci polos tersimpan di setelan: %q", polos)
	}
	if b.kunciAI() != "kunci-rahasia" {
		t.Fatal("kunci memori tidak dipakai")
	}
	if !b.setelanAI().KunciTerpasang {
		t.Fatal("KunciTerpasang harus true setelah kunci diisi")
	}

	// Kunci kosong tidak boleh menghapus kunci yang sudah ada.
	if err := b.SimpanSetelanAI("http://127.0.0.1:34131/v1", "m", "n", "g", "kerja", "", "p", "openai", "", "", ""); err != nil {
		t.Fatal(err)
	}
	if b.kunciAI() != "kunci-rahasia" {
		t.Fatal("kunci hilang setelah menyimpan setelan tanpa kunci")
	}

	// Migrasi kunci lama yang sudah terlanjur polos.
	if err := b.store.tulisSetelan("ai_kunci", "kunci-lama"); err != nil {
		t.Fatal(err)
	}
	if b.KunciAITersimpan() != "kunci-lama" {
		t.Fatal("KunciAITersimpan tidak membaca kunci lama")
	}
	if err := b.HapusKunciAITersimpan(); err != nil {
		t.Fatal(err)
	}
	if b.KunciAITersimpan() != "" {
		t.Fatal("kunci lama masih ada setelah dihapus")
	}
}
