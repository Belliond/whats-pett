// =========================================================
//  WhatsPett — token server lokal
//
//  Server di 127.0.0.1:8770 bisa dibaca SEMUA aplikasi di
//  perangkat yang sama (loopback tidak dipisah per aplikasi).
//  Tanpa token, aplikasi lain cukup membuka /api/chats untuk
//  membaca seluruh percakapan. Karena itu setiap permintaan
//  harus membawa token acak per-instal.
//
//  Token dibuat sekali, disimpan di dataDir (0600), dan
//  ditampilkan di Setelan aplikasi. Halaman lokal memintanya
//  sekali lewat formulir, lalu menyimpannya sebagai cookie.
// =========================================================

package mobile

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	berkasToken = "server.token"
	namaCookie  = "wp_token"
)

// TokenServer mengembalikan token untuk UI (Setelan → token server).
// Token ini setara kata sandi: jangan ditampilkan di tempat umum.
func (b *Bridge) TokenServer() string { return b.tokenServer() }

func (b *Bridge) tokenServer() string {
	b.tokenMu.Lock()
	defer b.tokenMu.Unlock()
	if b.token != "" {
		return b.token
	}

	jalur := filepath.Join(b.dataDir, berkasToken)
	if data, err := os.ReadFile(jalur); err == nil {
		if t := strings.TrimSpace(string(data)); len(t) >= 16 {
			b.token = t
			return t
		}
	}

	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		// Tanpa token acak, server tetap bisa jalan dengan token
		// kosong — tetapi itu berarti tanpa perlindungan. Lebih
		// baik tidak menyalakan server sama sekali.
		b.catatGalat("gagal membuat token server: " + err.Error())
		return ""
	}
	t := hex.EncodeToString(buf)
	if err := os.WriteFile(jalur, []byte(t+"\n"), 0o600); err != nil {
		b.catatGalat("gagal menyimpan token server: " + err.Error())
	}
	b.token = t
	return t
}

func (b *Bridge) cocokToken(kandidat string) bool {
	asli := b.tokenServer()
	if asli == "" || kandidat == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(asli), []byte(kandidat)) == 1
}

// izinToken memeriksa token dari query, header, atau cookie.
func (b *Bridge) izinToken(r *http.Request) bool {
	if b.cocokToken(r.URL.Query().Get("t")) {
		return true
	}
	if b.cocokToken(r.Header.Get("X-Token")) {
		return true
	}
	if a := r.Header.Get("Authorization"); strings.HasPrefix(a, "Bearer ") {
		if b.cocokToken(strings.TrimPrefix(a, "Bearer ")) {
			return true
		}
	}
	if c, err := r.Cookie(namaCookie); err == nil && b.cocokToken(c.Value) {
		return true
	}
	return false
}

func (b *Bridge) pasangCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     namaCookie,
		Value:    b.tokenServer(),
		Path:     "/",
		MaxAge:   30 * 24 * 60 * 60,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
}

// jagaToken membungkus mux: tanpa token, yang tampil hanya
// formulir kecil untuk menempelkan token dari HP. Dengan begitu
// alur "buka http://localhost:8770" tetap satu langkah, tetapi
// aplikasi lain di perangkat tidak bisa ikut membacanya.
func (b *Bridge) jagaToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Kunjungan dengan ?t=... (mis. dari alat/qr-live.ps1):
		// simpan cookie supaya gambar QR dan fetch berikutnya ikut
		// terautentikasi, lalu buang token dari URL.
		if t := r.URL.Query().Get("t"); b.cocokToken(t) {
			b.pasangCookie(w)
			if r.Method == http.MethodGet && r.URL.Path == "/" {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
		}
		if b.izinToken(r) {
			next.ServeHTTP(w, r)
			return
		}

		if r.Method == http.MethodPost {
			_ = r.ParseForm()
			if b.cocokToken(strings.TrimSpace(r.FormValue("token"))) {
				b.pasangCookie(w)
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, halamanToken)
	})
}

const halamanToken = `<!doctype html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>WhatsPett — token</title>
<style>
  :root { color-scheme: dark; }
  body {
    margin: 0; min-height: 100vh; display: flex; flex-direction: column;
    align-items: center; justify-content: center; gap: 12px;
    background: #0b141a; color: #e9edef;
    font-family: system-ui, -apple-system, "Segoe UI", sans-serif;
  }
  h1 { margin: 0; font-size: 20px; color: #00a884; }
  p { max-width: 340px; margin: 0; font-size: 13px; line-height: 1.55; color: #8696a0; text-align: center; }
  form { display: flex; flex-direction: column; gap: 8px; width: 300px; }
  input {
    padding: 10px 12px; font-size: 14px; font-family: ui-monospace, monospace;
    border-radius: 8px; border: 1px solid #2a3942; background: #202c33; color: #e9edef;
  }
  button {
    padding: 10px 12px; font-size: 14px; font-weight: 600; border-radius: 8px;
    border: 0; background: #00a884; color: #0b141a; cursor: pointer;
  }
</style>
</head>
<body>
  <h1>WhatsPett</h1>
  <p>Tempel <b>token server</b> dari aplikasi: menu <b>⋮</b> →
  <b>Token server lokal</b>. Token hanya perlu dimasukkan sekali di
  peramban ini.</p>
  <form method="post" action="/">
    <input name="token" autofocus autocomplete="off" placeholder="token 32 huruf">
    <button type="submit">Buka</button>
  </form>
</body>
</html>`
