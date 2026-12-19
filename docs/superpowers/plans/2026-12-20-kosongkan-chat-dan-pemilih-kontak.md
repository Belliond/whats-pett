# Rencana: Kosongkan chat dari percakapan + perbaikan pemilih kontak AI

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans (native/inline, sesuai AGENTS.md: subagent hanya pencari bug). Steps use checkbox (`- [ ]`) syntax.

**Goal:** Menu ⋮ di percakapan bisa mengosongkan chat lewat konfirmasi, dan pemilih kontak di Setelan Asisten AI hanya menampilkan kontak yang disimpan (tanpa duplikat).

**Architecture:** Dua perubahan terpisah. UI `MainScreen.kt` memakai `BersihkanChat` yang sudah ada. `daftarKontak` di Go menambah penanda `tersimpan` per orang; dialog AI di Kotlin menyaring kontak berdasarkan penanda itu dan hanya menambah grup dari daftar chat.

**Tech Stack:** Kotlin/Jetpack Compose, Go (gomobile AAR), SQLite.

**Spec:** `docs/superpowers/specs/2026-12-20-kosongkan-chat-dari-percakapan-design.md`

## Global Constraints

- Bahasa UI Indonesia.
- Tidak ada yang dikirim ke WhatsApp untuk hapus/kosongkan chat.
- Tanpa perubahan perilaku tab Kontak (tetap memuat pengirim yang belum disimpan — hanya dialog AI yang disaring).
- Commit + push ke `main` tiap perubahan; verifikasi `go vet`/`go test` dan `:app:testDebugUnitTest`.

## Akar masalah bug pemilih kontak

1. Nomor tak tersimpan muncul karena `daftarKontak` sengaja menyertakan pengirim pesan yang belum ada di buku alamat, dan dialog AI juga menambah semua `chats` (termasuk nomor tak dikenal).
2. Nama muncul dua kali karena dialog menggabungkan baris `kontak` (JID nomor telepon, hasil penggabungan LID↔nomor) dengan baris `chats` (JID bentuk lain untuk orang yang sama) lalu hanya membuang JID yang persis sama (`distinctBy { it.first }`).

## Review Focus

- Chat grup tetap bisa dipilih di dialog AI (hanya ada di `chats`, bukan `kontak`).
- Kontak yang disimpan tapi namanya hanya diketik di WhatsPett (`kustom=1`) tetap dianggap tersimpan.
- Kontak yang diblokir/di-semati tanpa nama (baris `kontak` tanpa `nama_hp`/`kustom`) TIDAK dianggap tersimpan.
- Baris `kontak` yang lahir dari blokir/semat/ push name tidak ikut tampil.
- Membatalkan dialog kosongkan chat tidak mengubah apa pun.

---
### Task 1: Kosongkan chat dari menu ⋮ percakapan

**Files:**
- Modify: `android/app/src/main/kotlin/com/whatspett/ui/main/MainScreen.kt` (`Percakapan`, `KepalaPercakapan`, pemanggil `Percakapan` di `LayarUtama`).

**Interfaces:**
- Produces: `Percakapan(..., onBersihkanChat: (String) -> Unit)`; `KepalaPercakapan(..., onKosongkan: () -> Unit = {})`.

- [ ] **Step 1:** `Percakapan` menerima `onBersihkanChat`, state `kosongkanChat by remember { mutableStateOf(false) }`; `KepalaPercakapan` diberi `onKosongkan = { kosongkanChat = true }`.
- [ ] **Step 2:** `KepalaPercakapan` menambah parameter `onKosongkan: () -> Unit = {}` dan butir menu "Kosongkan chat" (`Icons.Filled.Delete`, teks `W_Bahaya`, setelah "Info kontak/grup") yang memanggil `onKosongkan()`.
- [ ] **Step 3:** Dialog konfirmasi bila `kosongkanChat`: judul "Kosongkan chat ini?", isi "Semua pesan dan media di percakapan ini akan dihapus dari perangkat ini. Chat tetap ada di daftar. Percakapan di HP primer tidak terpengaruh.", tombol "Kosongkan" (merah) memanggil `onBersihkanChat(jid)` dan "Batal".
- [ ] **Step 4:** Pemanggil `Percakapan` di `LayarUtama` meneruskan `onBersihkanChat = onBersihkanChat`.

### Task 2: Penanda `tersimpan` di `daftarKontak` (Go)

**Files:**
- Modify: `go/mobile/store_lain.go` (`Kontak`, `daftarKontak`).
- Test: `go/mobile/kontak_gabung_test.go`.

**Interfaces:**
- Produces: `Kontak.Tersimpan bool` (`json:"tersimpan,omitempty"`), true bila orang itu punya `nama_hp` tak kosong atau `kustom = 1`.

- [ ] **Step 1:** Tulis uji gagal `TestDaftarKontakMenandaiTersimpan`: kontak dengan `simpanNamaBukuTelepon` → `Tersimpan`; pengirim pesan tanpa baris kontak → tidak tersimpan; baris kontak dari blokir (nama kosong) → tidak tersimpan; baris `kustom` → `Tersimpan`; orang dengan baris LID tak tersimpan + nomor tersimpan → tetap satu baris `Tersimpan`. Jalankan `go test ./mobile -run TestDaftarKontakMenandaiTersimpan` → FAIL (field belum ada).
- [ ] **Step 2:** Tambah field dan isi di `tambah` (`kustom || strings.TrimSpace(namaHP) != ""`, digabung dengan OR saat baris orang sudah ada).
- [ ] **Step 3:** `go vet ./...` bersih; `go test ./...` lulus.

### Task 3: Dialog AI hanya kontak tersimpan + grup

**Files:**
- Modify: `android/app/src/main/kotlin/com/whatspett/bridge/Whatspett.kt` (`Kontak`), `android/app/src/main/kotlin/com/whatspett/ui/main/LembarAI.kt` (`DialogAsistenAI`).

**Interfaces:**
- Consumes: `Kontak.Tersimpan` (JSON `tersimpan`).

- [ ] **Step 1:** `data class Kontak` tambah `val tersimpan: Boolean = false`.
- [ ] **Step 2:** Di `DialogAsistenAI`, `dariKontak` menyaring `it.tersimpan`; `dariChat` hanya menyaring grup (`it.jid.endsWith("@g.us")`). `distinctBy { it.first }` tetap.
- [ ] **Step 3:** `bind-go.ps1` sukses; `gradlew :app:testDebugUnitTest` BUILD SUCCESSFUL.

### Task 4: Bangun APK & pasang

- [ ] **Step 1:** `alat\bangun-semua.ps1` → `OK ... WhatsPett.apk`.
- [ ] **Step 2:** `adb install -r WhatsPett.apk` → `Success`, buka aplikasi.
- [ ] **Step 3:** Commit + push; catat bukti di ledger `.superpowers/sdd/.../progress.md`.
