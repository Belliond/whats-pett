# Panduan Agen — whats-pett

## Wajib: commit & push setiap perubahan

Setiap kali ada perubahan berkas/kode, setelah verifikasi selesai (build/test bila relevan):

1. `git add -A`
2. `git commit -m "<ringkasan singkat>"`
3. `git push origin main`

Jangan menunggu diminta. Branch kerja: `main`.

## Repo publik — jangan bocorkan data pribadi

- Repo: https://github.com/Belliond/whats-pett (PUBLIC)
- Jangan pernah commit: `alat/uji-baileys/` (termasuk `auth/creds.json`), `*.keystore`, `local.properties`, `*.apk`, `*.aar`, `.opencode/`, `.mlai/`, `design/`, `pratinjau/`, `*.log`, `*.pid`.
- Sebelum commit, pastikan tidak ada nomor HP asli, LID, JID grup, atau nama orang. Ganti dengan placeholder.