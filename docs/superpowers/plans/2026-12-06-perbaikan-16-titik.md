# Rencana Implementasi: Perbaikan 16 Titik WhatsPett

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Menyamakan 16 titik perilaku/tampilan WhatsPett dengan WhatsApp asli dan rancangan pengguna, tanpa merusak fitur yang sudah OK.

**Architecture:** Perbaikan titik-per-titik pada kode yang sudah ada. Logika Go/helper murni diuji dengan tes unit; perubahan tata letak/warna dibuktikan dengan screenshot HP V2237. Tiap kelompok di-commit & push sendiri.

**Tech Stack:** Kotlin + Jetpack Compose, Go (gomobile bridge), Gradle, adb.

**Spec:** `docs/superpowers/specs/2026-12-06-perbaikan-16-titik-design.md`

## Global Constraints

- Judul chat hanya dari nama kustom atau buku telepon; tanpa keduanya → nomor telepon (`nomorRapi`).
- Tema bawaan tetap TERANG; aksen tetap "Biru Lembut" `#4C6FD0`. Tidak mengubah palet.
- Teks di atas lanskap = `W_OnLatar` (putih); teks di dalam kartu kaca = `W_Teks` (navy).
- Tidak ada nomor HP asli, JID, atau nama orang di commit.
- Setiap klaim selesai disertai keluaran perintah.
- Perintah: `Set-Location` setelah `. D:\Project\perkakas\env.ps1`; `gradlew.bat` di `android\`.

## Review Focus

1. Chat 1:1 belum disimpan → judul jadi **nomor**, bukan kosong.
2. Nama pengirim di gelembung grup tidak boleh hilang karena A1.
3. Gelembung berkutipan panjang: jam+centang di pojok kanan, tidak terpotong.
4. Notifikasi grup: judul = nama grup; aksi Senyapkan tidak menghapus notifikasi.
5. Back di tab CHAT tetap keluar app (tidak tertahan `BackHandler` baru).

---

## File Structure

| File | Peran |
|---|---|
| `go/mobile/nama_pengirim.go` | pemilihan nama (judul chat vs nama pengirim) |
| `go/mobile/bridge.go` | penyemaian judul chat saat pesan masuk |
| `go/mobile/judul_chat_test.go`, `nama_pengirim_test.go` | tes nama |
| `android/.../whatspett/Notifikasi.kt` | notifikasi pesan |
| `android/.../ui/main/MainScreen.kt` | gelembung, komposer, daftar chat, pengaturan, back |
| `android/.../ui/main/Status.kt` | pemutar status (balas & love) |
| `android/.../ui/main/Pembantu.kt` | `Avatar` (+onClick), `judulChat`, `nomorIndah` |
| `android/.../ui/status/Pembaruan.kt` | daftar Status (cincin avatar) |
| `android/.../ui/main/StikerImpor.kt` | baca `manifest.json` paket stiker |
| `android/.../ui/theme/Color.kt` | token warna (hijau status, kaca) |

---

### Task 1: A1 — Judul chat dari buku telepon, tanpa nama → nomor

**Files:**
- Modify: `go/mobile/nama_pengirim.go` (`namaTerkuat`, `petaNamaOrang`, `segarkanNamaChatDaftar`)
- Modify: `go/mobile/bridge.go` (~1154, ~1227, ~1880 `namaChatUntuk`)
- Test: `go/mobile/judul_chat_test.go`

**Interfaces:**
- Produces: `namaTerkuat(nama, namaWA, namaHP string, kustom, pakaiNamaWA bool) (string, int)`; `petaNamaOrang(peta map[string]string, pakaiNamaWA bool) map[string]string`; `segarkanNamaChatDaftar(cs []Chat) []Chat` (perilaku berubah: kosongkan judul 1:1 tanpa nama kuat).

- [ ] **Step 1: Tes merah** — tambah 2 kasus di `judul_chat_test.go`: (a) kontak ada di buku telepon → judul = nama buku telepon; (b) tidak ada nama kustom/buku telepon, `chat.nama` = push name → `segarkanNamaChatDaftar` menghasilkan `Nama == ""`.
- [ ] **Step 2: Jalankan** `go test ./mobile/ -run JudulChat -v` → FAIL (kasus b masih push name).
- [ ] **Step 3: Implementasi** — tambah parameter `pakaiNamaWA`; jalur judul pakai `false`; jalur `segarkanNamaPengirim` tetap `true`; kosongkan judul 1:1 tanpa nama kuat; `namaChatUntuk` tidak lagi mengembalikan push name untuk chat 1:1.
- [ ] **Step 4: Jalankan** `go test ./mobile/...` → PASS (semua, termasuk `nama_pengirim_test.go`).
- [ ] **Step 5: Commit** `git commit -m "A1: judul chat dari buku telepon, tanpa nama jadi nomor"`

---

### Task 2: A2 — Notifikasi ala WhatsApp + khas WhatsPett

**Files:**
- Modify: `android/app/src/main/kotlin/com/whatspett/Notifikasi.kt`
- Modify: `android/app/src/main/kotlin/com/whatspett/bridge/Whatspett.kt` (~2507–2517: kirim nama chat + berkas foto + jumlah belum dibaca)
- Modify: `android/app/src/main/kotlin/com/whatspett/ui/main/MainScreen.kt` (~916, ~2643: tombol uji notifikasi)

**Interfaces:**
- Produces: `Notifikasi.perlihatkan(ctx, chat, judul, isi, sekaliLihat, pengirim, grup, foto: String?, jumlah: Int)`.

- [ ] **Step 1: Implementasi** — anak: judul = nama chat, `setSubText("WhatsPett")`, `setLargeIcon` dari `foto`, `MessagingStyle` (setiap pesan `Person` pengirim), `setCategory(CATEGORY_MESSAGE)`, `setColor(aksen)`, `setNumber(jumlah)`; aksi **Balas**, **Tandai sudah dibaca**, **Senyapkan** (tulis `dibisukan`).
- [ ] **Step 2: Implementasi ringkasan** — judul "$N pesan baru", gaya `MessagingStyle`, tanpa awalan "Grup:", `setColor(aksen)`, ikon kecil logo WhatsPett.
- [ ] **Step 3: Verifikasi** `:app:compileReleaseKotlin` → BUILD SUCCESSFUL.
- [ ] **Step 4: Bukti** — kirim pesan dari HP lain ke HMNM, screenshot shade: judul = nama grup, avatar pengirim tampak, tiga aksi tampak.
- [ ] **Step 5: Commit** `git commit -m "A2: notifikasi ala WhatsApp + aksen WhatsPett"`

---

### Task 3: A13 — Landing chat ke pesan belum dibaca

**Files:**
- Modify: `android/app/src/main/kotlin/com/whatspett/ui/main/MainScreen.kt` (~4516, ~4760–4783)
- Test: `android/app/src/test/kotlin/com/whatspett/ui/main/IndeksBelumDibacaTest.kt`

- [ ] **Step 1: Reproduksi** — buka chat dengan pesan belum dibaca; screenshot posisi awal. Catat apakah `PemisahBelumDibaca` terlihat.
- [ ] **Step 2: Perbaiki** — gulir ulang setelah item terukur (`snapshotFlow`/`requestScrollToItem` atau `scrollToItem` kedua) supaya mendarat tepat di `indeksBelum`; tanpa belum dibaca → `lastIndex` + `scrollBy(100_000f)` (sudah ada).
- [ ] **Step 3: Jalankan** `:app:testDebugUnitTest --tests IndeksBelumDibacaTest` → PASS.
- [ ] **Step 4: Bukti** — screenshot dua chat (ada/tidak ada belum dibaca).
- [ ] **Step 5: Commit** `git commit -m "A13: landing chat di pesan belum dibaca, cadangan paling bawah"`

---

### Task 4: A3 — Jam + centang kutipan panjang di pojok kanan

**Files:**
- Modify: `MainScreen.kt` (`Kutipan` ~6734, cabang teks `Gelembung` ~6589)
- Test: `MainScreen.kt` helper `batasKutipanDp()` + tes unit kecil

**Interfaces:**
- Produces: `internal fun batasKutipanDp(): Dp` (batas lebar kutipan) dan tata letak meta yang didorong `Spacer(Modifier.weight(1f))`.

- [ ] **Step 1: Tes merah** — tes unit `batasKutipanDp() == 240.dp`.
- [ ] **Step 2: Jalankan** `:app:testDebugUnitTest --tests BatasKutipanTest` → FAIL.
- [ ] **Step 3: Implementasi** — batasi `Kutipan` dengan `widthIn(max = batasKutipanDp())`; susun isi gelembung sebagai kolom yang melebar dan dorong `BarisMeta` ke kanan bawah.
- [ ] **Step 4: Jalankan** tes → PASS; `:app:compileReleaseKotlin` → SUCCESSFUL.
- [ ] **Step 5: Bukti** — screenshot gelembung berkutipan panjang (teks jawaban pendek).
- [ ] **Step 6: Commit** `git commit -m "A3: jam dan centang tetap di pojok kanan gelembung berkutipan"`

---

### Task 5: A4 — Pratinjau gambar tidak pecah

**Files:**
- Modify: `MainScreen.kt` (`GambarMedia` ~7797, `BingkaiMedia` ~7846, `KartuPratinjau` ~7447)

- [ ] **Step 1: Implementasi** — ganti `muatGambar(berkas, 560)` → `muatGambar(berkas, 1080)` pada pratinjau chat (bukan pemutar layar penuh).
- [ ] **Step 2: Jalankan** `:app:compileReleaseKotlin` → SUCCESSFUL.
- [ ] **Step 3: Bukti** — screenshot gelembung foto sebelum/sesudah pada HP.
- [ ] **Step 4: Commit** `git commit -m "A4: pratinjau foto didekode 1080 px supaya tidak pecah"`

---

### Task 6: A5 + A6 — Pil nama stiker padat, jam sendiri, inset rentetan sama

**Files:**
- Modify: `MainScreen.kt` (cabang stiker `Gelembung` ~6551; `BentukGelembung` ~6197)
- Test: `BentukGelembung` — tes unit `insetEkorDp() == 9.dp` dipakai untuk kedua cabang

- [ ] **Step 1: Tes merah** — tes unit `insetEkorDp() == 9.dp`.
- [ ] **Step 2: Implementasi A6** — cabang `!ekor` memakai inset kiri `insetEkorDp()` yang sama dengan cabang berekor.
- [ ] **Step 3: Implementasi A5** — pil nama `Surface(color = W_KacaNaik.opaque)`/`W_PadatNaik`; pindahkan `BarisMeta` ke `Surface` kecil sendiri rata kanan-bawah.
- [ ] **Step 4: Jalankan** tes → PASS; `:app/compileReleaseKotlin` → SUCCESSFUL.
- [ ] **Step 5: Bukti** — screenshot stiker di grup + rentetan 3 gelembung dari satu pengirim.
- [ ] **Step 6: Commit** `git commit -m "A5/A6: pil nama stiker padat, jam bergelembung sendiri, inset rentetan rata"`

---

### Task 7: A8 — Komposer: teks & ikon emoji terlihat

**Files:**
- Modify: `MainScreen.kt` (`Komposer` ~8406, ~8416)

- [ ] **Step 1: Implementasi** — ikon emoji + placeholder `W_TeksRedup` → `W_TeksKedua`.
- [ ] **Step 2: Jalankan** `:app/compileReleaseKotlin` → SUCCESSFUL.
- [ ] **Step 3: Bukti** — screenshot komposer kosong dan berisi teks di HP.
- [ ] **Step 4: Commit** `git commit -m "A8: teks dan ikon komposer dibuat lebih gelap supaya terbaca"`

---

### Task 8: A9 — Lencana "Belum dibaca" berangka

**Files:**
- Modify: `MainScreen.kt` (~2290 `jumlah`, ~2314–2328 bulatan)

- [ ] **Step 1: Reproduksi** — screenshot pil "Belum dibaca" aktif; catat `belumTotal` dan warna yang dipakai.
- [ ] **Step 2: Perbaiki** — sesuai temuan (dugaan: warna teks bulatan tabrakan dengan latar → pakai warna gelap eksplisit; atau `jumlah` diambil dari sumber yang benar).
- [ ] **Step 3: Bukti** — screenshot pil dengan angka.
- [ ] **Step 4: Commit** `git commit -m "A9: angka pada lencana belum dibaca tampil kembali"`

---

### Task 9: A10 + A11 — Status: balas & love sesuai rancangan, cincin avatar

**Files:**
- Modify: `android/.../ui/main/Status.kt` (~986–1028)
- Modify: `android/.../ui/status/Pembaruan.kt` (`KartuStatus`, `BingkaiKartu` ~287–317)
- Modify: `android/.../ui/theme/Color.kt` (tambah `W_StatusBaru` hijau `#25D366`)

**Interfaces:**
- Produces: `val W_StatusBaru: Color get() = Color(0xFF25D366)`.

- [ ] **Step 1: Implementasi A10** — pil balas: `Surface` kaca putih (`W_KacaTipis`), ikon senyum garis (`Icons.Outlined.Mood`) + placeholder "Balas status..." `W_OnLatar`; tombol love = ikon hati **garis** `W_OnLatar`, setelah ditekan jadi hati **penuh** merah (`W_Bahaya`/merah).
- [ ] **Step 2: Implementasi A11** — avatar bulat 40 dp di dalam cincin 2,5 dp: `W_StatusBaru` bila `Kelompok.baru`, `W_KacaTepi` bila sudah dilihat; celah 2 dp (cincin lebih besar dari foto).
- [ ] **Step 3: Jalankan** `:app/compileReleaseKotlin` → SUCCESSFUL.
- [ ] **Step 4: Bukti** — screenshot pemutar status (tombol balas + love) dan daftar Status dengan cincin hijau/putih.
- [ ] **Step 5: Commit** `git commit -m "A10/A11: tombol balas & love status sesuai rancangan, cincin avatar hijau/putih"`

---

### Task 10: A12 — Menu tekan-lama daftar chat ala WhatsApp

**Files:**
- Modify: `MainScreen.kt` (`BarisChat` ~3122; `DaftarChat` ~2106–2232)

- [ ] **Step 1: Implementasi** — `BarisChat` menerima `menu: @Composable () -> Unit` (atau daftar aksi) dan menampilkan `DropdownMenu` berjangkar pada kartu baris.
- [ ] **Step 2: Implementasi isi menu** — Tandai belum dibaca/sudah dibaca, Sematkan/Lepas, Bisukan/Lanjutkan notifikasi, Arsipkan, Kunci chat, Beri label, Bersihkan chat, Hapus chat; 1:1 → Blokir; grup → Keluar dari grup; plus "Pilih" untuk masuk mode centang.
- [ ] **Step 3: Jalankan** `:app/compileReleaseKotlin` → SUCCESSFUL.
- [ ] **Step 4: Bukti** — screenshot menu muncul di baris yang ditekan (1:1 dan grup).
- [ ] **Step 5: Commit** `git commit -m "A12: menu tekan-lama daftar chat di barisnya, fitur dilengkapi"`

---

### Task 11: A14 + A15 — Kartu profil dari avatar & kepala Pengaturan

**Files:**
- Modify: `MainScreen.kt` (`BarisChat`/`Avatar` ~3153, `LayarSetelan` ~2528–2612)
- Modify: `Pembantu.kt` (`Avatar` ~51: tambah `onClick: (() -> Unit)? = null`)

**Interfaces:**
- Produces: `Avatar(nama, jid, ukuran, foto, onClick: (() -> Unit)? = null)`.

- [ ] **Step 1: Implementasi A14** — tap avatar membuka kartu sembulan berjangkar: avatar 64 dp, nama, nomor/`nomorRapi`, tombol **Pesan** / **Telepon** / **Info** (`LembarInfoKontak`); grup → `LembarInfoGrup`.
- [ ] **Step 2: Implementasi A15** — kepala Pengaturan: avatar 110 dp di tengah, nama `titleLarge` di bawah, `nomorIndah(k.saya)` di bawah nama, "Tentang" + status di bawahnya.
- [ ] **Step 3: Jalankan** `:app/compileReleaseKotlin` → SUCCESSFUL.
- [ ] **Step 4: Bukti** — screenshot kartu dari avatar (1:1 + grup) dan kepala Pengaturan.
- [ ] **Step 5: Commit** `git commit -m "A14/A15: kartu profil dari avatar daftar chat, kepala Pengaturan di tengah"`

---

### Task 12: A16 — Back dari Kontak → daftar chat

**Files:**
- Modify: `MainScreen.kt` (`Beranda` ~854, `BackHandler` ~951)
- Test: helper murni `sasaranBack(tab: Int, modeCari: Boolean, modeBintang: Boolean, chatTerbuka: Boolean, layarSetelan: Boolean): Int` — tes unit

- [ ] **Step 1: Tes merah** — `sasaranBack(tab = KONTAK, ...) == CHAT`; `sasaranBack(tab = CHAT, ...) == null` (biarkan bawaan).
- [ ] **Step 2: Jalankan** `:app:testDebugUnitTest --tests SasaranBackTest` → FAIL.
- [ ] **Step 3: Implementasi** — `BackHandler` di `Beranda` dengan urutan prioritas: chat terbuka → cari → bintang → tab bukan CHAT.
- [ ] **Step 4: Jalankan** tes → PASS.
- [ ] **Step 5: Bukti** — di HP: Setelan → Kontak → Back → kembali ke daftar chat; di daftar chat → Back → keluar app.
- [ ] **Step 6: Commit** `git commit -m "A16: back dari Kontak kembali ke daftar chat"`

---

### Task 13: A7 — Lembar stiker ala WhatsApp + tap stiker sendiri

**Files:**
- Modify: `MainScreen.kt` (dialog ~5487 → lembar; `onKetuk` ~5135)
- Modify: `android/.../ui/main/StikerImpor.kt` (baca `manifest.json`)
- Test: `manifest.json` parser — tes unit (Go atau Kotlin) untuk nama penulis/paket

**Interfaces:**
- Produces: `StikerImpor.hasil` = `HasilImpor(nama: String, penulis: String, jumlah: Int)`; `LembarStiker(p: Pesan, onSimpan, onFavorit, onTutup)`.

- [ ] **Step 1: Tes merah** — tes unit parser `manifest.json` (contoh: `{"name":"Paket","publisher":"Budi"}` → nama/penulis terbaca) → FAIL.
- [ ] **Step 2: Implementasi parser** — baca `manifest.json` dari ZIP `.wastickers`.
- [ ] **Step 3: Implementasi lembar** — pratinjau stiker (pakai `StikerMedia`) + label "Audio" bila ada suara, lalu baris **Tambah ke favorit**, **Tambah ke paket stiker**, **Edit**; dibuka saat mengetuk stiker (termasuk stiker **sendiri**).
- [ ] **Step 4: Jalankan** tes → PASS; `:app/compileReleaseKotlin` → SUCCESSFUL.
- [ ] **Step 5: Bukti** — screenshot lembar stiker (stiker orang lain + stiker sendiri) dan lembar pratinjau paket setelah impor.
- [ ] **Step 6: Commit** `git commit -m "A7: lembar stiker ala WhatsApp, paket dari manifest.json, tap stiker sendiri"`

---

### Task 14: Verifikasi menyeluruh + commit terakhir

- [ ] **Step 1: Jalankan** `Set-Location android; .\gradlew.bat :app:testDebugUnitTest` → BUILD SUCCESSFUL (semua tes).
- [ ] **Step 2: Jalankan** `.\gradlew.bat :app:compileReleaseKotlin` → BUILD SUCCESSFUL.
- [ ] **Step 3: Jalankan** `Set-Location ..; alat\build-apk.ps1` → APK dibuat.
- [ ] **Step 4: Pasang** `adb install -r WhatsPett.apk` → Success.
- [ ] **Step 5: Screenshot tiap layar** (daftar chat, notifikasi, chat HMNM, stiker, komposer, Status, pemutar status, menu tekan lama, Pengaturan, Back dari Kontak) → periksa satu per satu.
- [ ] **Step 6: Commit** sisa perubahan, push ke `main`.
