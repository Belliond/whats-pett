# Panduan Agen — whats-pett

## Wajib: commit & push setiap perubahan

Setiap kali ada perubahan berkas/kode, setelah verifikasi selesai (build/test bila relevan):

1. `git add -A`
2. `git commit -m "<ringkasan singkat>"`
3. `git push origin main`

Jangan menunggu diminta. Branch kerja: `main`.

## Cara kerja: hati-hati, bukan jalan pintas

Mode **ponytail dimatikan**. Jangan menebak, jangan memangkas langkah verifikasi.

Sebelum menyentuh kode:

1. Baca kode yang akan diubah **dan semua pemanggilnya** (grep nama fungsi/parameternya).
2. **Bug / perilaku rusak** → skill `systematic-debugging` atau `diagnosing-bugs`: bikin bukti yang bisa merah dulu, baru perbaiki.
3. **Fitur / perilaku baru** → skill `brainstorming` dulu; bila lebih dari satu langkah, lanjut `writing-plans`.
4. **Sebelum bilang "selesai"** → skill `verification-before-completion`: jalankan `go vet`/`go test`/`gradlew`, lalu kutip outputnya. Belum terverifikasi = katakan belum.

Pertanyaan soal isi codebase → `graphify query "<pertanyaan>"` dulu (graf ada di `graphify-out/`); grep hanya kalau graf tidak menjawab.

Skill mattpocock ada di `C:\skills\mattpocock-skills-zh-CN\skills\` — router: `engineering/ask-matt`; yang sering dipakai di repo ini: `diagnosing-bugs`, `tdd`, `code-review`, `implement`, `grill-with-docs`.

## Repo publik — jangan bocorkan data pribadi

- Repo: https://github.com/Belliond/whats-pett (PUBLIC)
- Jangan pernah commit: `alat/uji-baileys/` (termasuk `auth/creds.json`), `*.keystore`, `local.properties`, `*.apk`, `*.aar`, `.opencode/`, `.mlai/`, `design/`, `pratinjau/`, `*.log`, `*.pid`.
- Sebelum commit, pastikan tidak ada nomor HP asli, LID, JID grup, atau nama orang. Ganti dengan placeholder.