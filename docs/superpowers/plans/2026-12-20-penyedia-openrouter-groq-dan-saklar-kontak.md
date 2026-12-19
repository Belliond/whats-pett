# Penyedia OpenRouter & Groq + Saklar Kontak Bersama — Rencana Implementasi

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans (metode native sudah dipilih pemilik: kerjakan sendiri di sesi ini). Langkah memakai kotak centang (`- [ ]`).

**Goal:** Menambah penyedia OpenRouter dan Groq di Asisten AI dengan slot kunci & model sendiri, menyatukan saklar kontak untuk semua penyedia tanpa bug JID, menambah tombol nyalakan/matikan semua, dan memperbaiki bug audit.

**Architecture:** Go (`balasan_ai.go`) tetap satu jalur `panggilAI` OpenAI-compatible untuk Harbor/OpenRouter/Groq (beda alamat dasar, model, slot kunci) plus jalur Gemini; kunci disimpan terenkripsi Keystore di Kotlin (`Rahasia`) dan dimuat ke memori Go. Saklar kontak tetap satu tabel `auto_balas`; daftar JSON mengembang ke semua bentuk JID orang (`jidGabungan`).

**Tech Stack:** Go (gomobile), Kotlin/Compose, Android Keystore.

**Spec:** `docs/superpowers/specs/2026-12-20-penyedia-openrouter-groq-dan-saklar-kontak-design.md`

## Global Constraints

- Branch kerja `main`; setiap perubahan diverifikasi (`go vet ./...`, `go test ./...`, `:app:testDebugUnitTest`) lalu commit + push.
- Jangan commit data pribadi (nomor HP asli, LID, JID grup, `alat/uji-baileys/`, `*.keystore`, `local.properties`, `*.apk`, `.opencode/`, `.mlai/`, `design/`, `pratinjau/`, `*.log`, `*.pid`).
- Nilai tetap dari spec: `openrouterAlamatAI = "https://openrouter.ai/api/v1"`, `groqAlamatAI = "https://api.groq.com/openai/v1"`, model bawaan `openrouter/auto` dan `llama-3.3-70b-versatile`, env `OPENROUTER_API_KEY` / `GROQ_API_KEY`, Keystore `kunci_openrouter` / `kunci_groq`, DB lama `ai_kunci_openrouter` / `ai_kunci_groq`, setting `ai_model_openrouter` / `ai_model_groq`.
- Pesan galat penyedia tak dikenal tetap `"penyedia AI tidak dikenal"`.

## Review Focus

- Kunci OpenRouter/Groq tidak boleh terbaca oleh penyedia lain (`kunciUntuk`) dan tidak boleh tertimpa saat menyimpan penyedia lain.
- Saklar yang dinyalakan pada JID LID harus tetap tampak nyala saat baris kontak berganti ke JID nomor (dan sebaliknya), serta untuk bentuk berperangkat.
- Tombol "Matikan semua" dari bentuk JID mana pun harus mematikan orang itu di semua bentuk JID; tombol berlaku untuk seluruh `baris`, bukan hanya hasil cari.
- Menyimpan setelan Gemini/OpenRouter/Groq tidak boleh gagal karena alamat Harbor lama yang tidak sah; Harbor tetap menolak URL http non-loopback.
- Penyimpanan setelan saat jembatan belum siap / `ctx == null` tidak boleh diam-diam kehilangan kunci.

---

### Task 1: Go — penyedia OpenRouter & Groq, slot kunci, `SimpanSetelanAI`

**Files:**
- Modify: `go/mobile/balasan_ai.go`, `go/mobile/bridge.go`
- Test: `go/mobile/balasan_ai_test.go`, `go/mobile/token_test.go`

**Interfaces:**
- Consumes: pola Gemini yang sudah ada (`penyediaGemini`, `SetKunciGemini`, `kunciUntuk`, `cobaUlangAI`, `kirimAI`).
- Produces:
  - `penyediaOpenRouter = "openrouter"`, `penyediaGroq = "groq"`, `aiModelOpenRouterBawaan = "openrouter/auto"`, `aiModelGroqBawaan = "llama-3.3-70b-versatile"`, var `openrouterAlamatAI`, `groqAlamatAI`.
  - `SetelanAI` field JSON `modelOpenRouter`, `modelGroq`, `kunciOpenRouterTerpasang`, `kunciGroqTerpasang`.
  - `Bridge.SetKunciOpenRouter(string)`, `KunciOpenRouterTersimpan() string`, `HapusKunciOpenRouterTersimpan() error`, `kunciOpenRouter() string`; pasangan sama untuk Groq (`SetKunciGroq`, `KunciGroqTersimpan`, `HapusKunciGroqTersimpan`, `kunciGroq`).
  - `Bridge.SimpanSetelanAI(url, model, nama, gaya, status, kunci, pemilik, penyedia, modelGemini, modelOpenRouter, modelGroq string) error`.
  - `Bridge.DaftarAutoBalasJSON() string` mengembang ke semua bentuk JID; `Bridge.AturAutoBalasBanyak(chatJids []string, on bool) error`.

- [ ] **Step 1: Tulis uji merah** di `balasan_ai_test.go`:
  - `TestPanggilAIOpenRouterDanGroqMemakaiAlamatDanModelSendiri`: dua server `httptest`; arahkan `openrouterAlamatAI`/`groqAlamatAI` (pulihkan via `defer`); `b.SetKunciOpenRouter("kunci-or")`, `b.SetKunciGroq("kunci-groq")`; panggil `panggilAI` dengan `SetelanAI{Penyedia: penyediaOpenRouter}` → path `/chat/completions`, header `Authorization: Bearer kunci-or`, badan `model == "openrouter/auto"`; lalu `SetelanAI{Penyedia: penyediaGroq, ModelGroq: "m-groq"}` → header `Bearer kunci-groq`, badan `model == "m-groq"`.
  - `TestPanggilAIOpenRouterTanpaKunciDitolak`: kunci kosong → galat memuat `kunci API belum diisi`, server tidak dipanggil.
  - `TestPenyediaOpenRouterGroqMemakaiKunciSendiri`: `t.Setenv` kosongkan `HARBOR_API_TOKEN`, `GEMINI_API_KEY`, `OPENROUTER_API_KEY`, `GROQ_API_KEY`; cek default setelan (`ModelOpenRouter == "openrouter/auto"`, `ModelGroq == "llama-3.3-70b-versatile"`, semua penanda kunci false); simpan kunci openai, lalu setelan Gemini/OpenRouter/Groq dengan kunci kosong → `kunciAI()` tetap, `kunciUntuk` tiap penyedia memilih slotnya masing-masing; `SetKunciOpenRouter`/`SetKunciGroq` → penanda true; penyedia `"aneh"` ditolak tanpa menulis status.
  - `TestSimpanSetelanAIPenyediaLainTidakTerhalangURLAHLama`: `SimpanSetelanAI("http://api.contoh.com/v1", ..., "gemini", ...)` sukses; dengan `"openai"` tetap galat dan `ai_url` tidak tertulis.
- [ ] **Step 2: Jalankan uji merah** (`cd go; go test ./mobile -run 'OpenRouter|Groq|TidakTerhalang' -count=1`) — pastikan gagal karena simbol belum ada.
- [ ] **Step 3: Implementasi** di `balasan_ai.go` + `bridge.go`:
  - Tambah field `kunciOpenRouterMem`, `kunciGroqMem` di samping `kunciGeminiMem`.
  - Tambah konstanta/var di atas; `setelanAI` membaca `ai_model_openrouter`/`ai_model_groq` dengan bawaan, mengisi penanda kunci dari `kunciOpenRouter() != ""` dan `kunciGroq() != ""`.
  - Tambah fungsi kunci mengikuti pola Gemini (memori → DB lama → env `OPENROUTER_API_KEY`/`GROQ_API_KEY`).
  - `kunciUntuk` switch 4 penyedia.
  - `SimpanSetelanAI`: terima 11 parameter; validasi penyedia ∈ {openai, gemini, openrouter, groq}; `periksaURLAI(url)` HANYA bila penyedia `openai`; tulis `ai_model_openrouter` dan `ai_model_groq`.
  - `panggilAI`: cabang `openrouter`/`groq` memanggil pembantu `panggilChatAI(base, model, modelBawaan, kunci, pesan)` (ekstrak dari kode openai yang ada: trim `/`, tambah `/chat/completions`, `periksaURLAI`, marshal `model/messages/temperature 0.7/max_tokens 400/stream false`, `cobaUlangAI(kirimAI)`); cabang openrouter/groq menolak kunci kosong `"kunci API belum diisi"`; cabang openai tetap memakai `s.URL`/`s.Model`/`kunciAI()`.
  - `DaftarAutoBalasJSON`: untuk tiap `chat_jid` dari `daftarAutoBalas()`, tambahkan semua hasil `jidGabungan` tanpa duplikat.
  - `AturAutoBalasBanyak`: loop `b.store.aturAutoBalas(j, on)`, kembalikan galat pertama.
  - Perbarui semua pemanggilan `SimpanSetelanAI` di `balasan_ai_test.go` dan `token_test.go` dengan dua argumen `""` tambahan.
- [ ] **Step 4: Uji hijau** — `cd go; go vet ./...; go test ./...` lulus.
- [ ] **Step 5: Commit** — `git add -A; git commit -m "feat: penyedia OpenRouter & Groq dengan kunci dan model sendiri"; git push origin main`.

### Task 2: Go — saklar kontak gabungan & banyak sekaligus

**Files:**
- Modify: `go/mobile/balasan_ai.go` (bagian `DaftarAutoBalasJSON`, `AturAutoBalasBanyak` sudah dibuat Task 1)
- Test: `go/mobile/balasan_ai_test.go`

**Interfaces:**
- Consumes: `Bridge.DaftarAutoBalasJSON() string`, `Bridge.AturAutoBalasBanyak([]string, bool) error`, `Store.simpanPasanganLID`, `Store.aturAutoBalas`, `Store.autoBalasAktif`.
- Produces: tidak ada simbol baru.

- [ ] **Step 1: Tulis uji merah**:
  - `TestDaftarAutoBalasJSONMemuatSemuaBentukJID`: `simpanPasanganLID(lid, pn, "pesan")`, `aturAutoBalas(pn, true)` → `DaftarAutoBalasJSON` memuat `pn` DAN `lid`; `aturAutoBalas(lid, false)` → JSON kosong `[]`.
  - `TestAturAutoBalasBanyak`: dua JID orang berbeda; `AturAutoBalasBanyak([]string{a, b}, true)` → `autoBalasAktif` keduanya true; `AturAutoBalasBanyak([]string{lid}, false)` mematikan `pn` pasangannya; `AturAutoBalasBanyak([]string{a, b}, false)` → semua false.
- [ ] **Step 2: Jalankan uji merah** lalu pastikan gagal sebelum implementasi Task 1 (atau bila sudah diimplementasikan Task 1, buktikan uji lama `TestAutoBalasMenyeberangLIDdanNomor` tetap hijau dan uji baru lulus).
- [ ] **Step 3: Implementasi** bila ada yang kurang (ekspansi `jidGabungan` di `DaftarAutoBalasJSON`, loop di `AturAutoBalasBanyak`).
- [ ] **Step 4: Uji hijau** — `cd go; go vet ./...; go test ./...`.
- [ ] **Step 5: Commit** — `git add -A; git commit -m "perbaikan: saklar kontak gabungan JID dan atur banyak sekaligus"; git push origin main`.

### Task 3: Kotlin — jembatan kunci OpenRouter/Groq & saklar banyak

**Files:**
- Modify: `android/app/src/main/kotlin/com/whatspett/bridge/Rahasia.kt`, `android/app/src/main/kotlin/com/whatspett/bridge/Whatspett.kt`

**Interfaces:**
- Consumes: `Bridge.setKunciOpenRouter`, `Bridge.setKunciGroq`, `Bridge.kunciOpenRouterTersimpan`, `Bridge.kunciGroqTersimpan`, `Bridge.hapusKunciOpenRouterTersimpan`, `Bridge.hapusKunciGroqTersimpan`, `Bridge.simpanSetelanAI(..., modelOpenRouter, modelGroq)` (dari Task 1 setelah `bind-go.ps1`), `Bridge.aturAutoBalasBanyak(List<String>, Boolean)`.
- Produces:
  - `Rahasia.KUNCI_OPENROUTER = "kunci_openrouter"`, `Rahasia.KUNCI_GROQ = "kunci_groq"`.
  - `SetelanAsistenAI(modelOpenRouter, modelGroq, kunciOpenRouterTerpasang, kunciGroqTerpasang)` + `kunciAktifTerpasang` 4 penyedia.
  - `Whatspett.simpanSetelanAI(url, model, nama, gaya, status, kunci, pemilik, penyedia, modelGemini, modelOpenRouter, modelGroq, kunciGemini, kunciOpenRouter, kunciGroq)`.
  - `Whatspett.aturBalasOtomatisBanyak(jids: List<String>, on: Boolean)`.

- [ ] **Step 1:** Jalankan `powershell.exe -File alat\bind-go.ps1` setelah Task 1 selesai (AAR baru).
- [ ] **Step 2: Implementasi** `Rahasia.kt` (dua konstanta) dan `Whatspett.kt`:
  - Tambah field `SetelanAsistenAI` dengan default; `kunciAktifTerpasang` `when(penyedia)`.
  - `migrasiKunciAI`: tambah dua `pindah(...)` untuk `KUNCI_OPENROUTER` dan `KUNCI_GROQ` (pasangan lama/hapus/pasang: `kunciOpenRouterTersimpan`/`hapusKunciOpenRouterTersimpan`/`setKunciOpenRouter`, dan Groq).
  - `simpanSetelanAI` signature baru; trim empat kunci; enkripsi tiap kunci non-kosong via `Rahasia.simpan` (semua dicoba; gagal satu → galat `"Kunci API tidak bisa disimpan aman di perangkat ini"` dan batal); panggil `b.setKunciOpenRouter`/`b.setKunciGroq` bila diisi; panggil `b.simpanSetelanAI(..., if (ctx == null) kunciBaru else "", pemilik, penyedia, modelGemini, modelOpenRouter, modelGroq)`.
  - Tambah `aturBalasOtomatisBanyak(jids, on)`: optimistis `_keadaan.value.copy(balasOtomatis = ...)`; panggil `b.aturAutoBalasBanyak(jids, on)`; gagal → kembalikan `lama` + galat; akhir `muatBalasOtomatis()`.
- [ ] **Step 3: Verifikasi kompilasi** — `cd android; .\gradlew.bat :app:compileDebugKotlin --console=plain` (dengan `$env:GRADLE_OPTS='-Dorg.gradle.daemon=false'`, `-g $env:WHATSPETT_GRADLE_HOME`, setelah `. alat\env.ps1`); harus gagal hanya di `LembarAI.kt`/`MainScreen.kt` yang belum disesuaikan Task 4 — catat galatnya.
- [ ] **Step 4: Commit** — `git add -A; git commit -m "feat: jembatan kunci OpenRouter/Groq dan atur saklar banyak"; git push origin main`.

### Task 4: Kotlin UI — empat penyedia, saklar semua

**Files:**
- Modify: `android/app/src/main/kotlin/com/whatspett/ui/main/LembarAI.kt`, `android/app/src/main/kotlin/com/whatspett/ui/main/MainScreen.kt`

**Interfaces:**
- Consumes: `SetelanAsistenAI` baru, `Whatspett.simpanSetelanAI` (Task 3), `Whatspett.aturBalasOtomatisBanyak` (Task 3).
- Produces: `DialogAsistenAI` dengan parameter `onBalasOtomatisBanyak: (List<String>, Boolean) -> Unit = { _, _ -> }` dan `onSimpan` berurutan: `(url, model, nama, gaya, status, kunci, pemilik, penyedia, modelGemini, modelOpenRouter, modelGroq, kunciGemini, kunciOpenRouter, kunciGroq)`.

- [ ] **Step 1: Implementasi `LembarAI.kt`:**
  - State lokal baru `modelOpenRouter`, `modelGroq`, `kunciOpenRouter`, `kunciGroq` (`remember(ai)`).
  - Pil penyedia jadi dua baris: `Harbor / OpenAI` + `Gemini`; `OpenRouter` + `Groq`. Penanda `val gemini = penyedia == "gemini"`, `val openRouter = penyedia == "openrouter"`, `val groq = penyedia == "groq"`.
  - Isian: `gemini` → Nama model `modelGemini` (petunjuk `gemini-flash-latest`) + kunci Gemini; `openRouter` → Nama model `modelOpenRouter` (petunjuk `openrouter/auto`) + kunci OpenRouter (petunjuk `kunci dari openrouter.ai/keys`, label sudah tersimpan bila `ai.kunciOpenRouterTerpasang`); `groq` → Nama model `modelGroq` (petunjuk `llama-3.3-70b-versatile`) + kunci Groq (petunjuk `kunci dari console.groq.com/keys`, label sudah tersimpan bila `ai.kunciGroqTerpasang`); selain itu perilaku lama (Alamat API + Nama model + Kunci API).
  - Teks catatan bawah: sebut `Google Gemini` / `OpenRouter` / `Groq` / `penyedia AI di alamat di atas`.
  - Setelah `IsianAI("Cari kontak", ...)`, tambah baris dua `TextButton`: `"Nyalakan semua"` memanggil `onBalasOtomatisBanyak(baris.map { it.first }, true)`, `"Matikan semua"` dengan `false`.
  - `onSimpan` meneruskan 14 argumen sesuai urutan di Interfaces.
- [ ] **Step 2: Implementasi `MainScreen.kt`:** perbarui panggilan `DialogAsistenAI` (onSimpan 14 argumen → `Whatspett.simpanSetelanAI(...)`; tambah `onBalasOtomatisBanyak = { jids, on -> Whatspett.aturBalasOtomatisBanyak(jids, on) }`).
- [ ] **Step 3: Uji Kotlin** — `cd android; .\gradlew.bat -g $env:WHATSPETT_GRADLE_HOME :app:testDebugUnitTest --console=plain` → `BUILD SUCCESSFUL`.
- [ ] **Step 4: Commit** — `git add -A; git commit -m "feat: pilihan penyedia OpenRouter/Groq dan tombol saklar semua di dialog asisten AI"; git push origin main`.

### Task 5: Audit bug, APK, uji tangan

**Files:**
- Modify: sesuai temuan audit (masing-masing dengan uji merah di berkas ujinya).

- [ ] **Step 1:** Baca laporan subagent audit bug alur AI (bila sudah masuk); untuk tiap temuan nyata tulis uji merah lalu perbaiki di akar masalah; `go vet ./...`, `go test ./...`.
- [ ] **Step 2: Bangun APK** — `$env:GRADLE_OPTS='-Dorg.gradle.daemon=false'; powershell.exe -NoProfile -ExecutionPolicy Bypass -File alat\build-apk.ps1` → `OK: ...WhatsPett.apk (45.x MB)`.
- [ ] **Step 3: Pasang di HP V2237** — `adb -s 10DD380CY60004X install -r .\WhatsPett.apk` → `Success`; `am start -n com.whatspett.app/com.whatspett.MainActivity`; catat `lastUpdateTime`.
- [ ] **Step 4:** Perbarui spec (bagian "Temuan audit" dan hasil) + ledger `.superpowers/sdd/.../progress.md`; commit + push.
- [ ] **Step 5:** Laporkan ke pemilik untuk uji tangan (isi kunci OpenRouter/Groq, pindah penyedia, tombol semua nyala/mati).
