# Rencana: dukungan API Gemini untuk asisten AI

Spec: `docs/superpowers/specs/2026-12-19-api-gemini-asisten-design.md`

Branch kerja: `main`. Setiap Task selesai → `go vet ./...` / `go test ./...`
(atau `:app:testDebugUnitTest` untuk Kotlin) → commit → push.

## Task 1 — Go: jalur Gemini di `balasan_ai.go`

Berkas: `go/mobile/balasan_ai.go`, `go/mobile/bridge.go`,
`go/mobile/balasan_ai_test.go`.

1. Tambah field di `Bridge` (`bridge.go`), di bawah `kunciMem`:
   `kunciGeminiMem string`.
2. Di `balasan_ai.go` tambah konstanta:
   `aiModelGeminiBawaan = "gemini-flash-latest"`, `penyediaAI = "openai"`,
   `penyediaGemini = "gemini"`. Tambah var `geminiAlamatAI = "https://generativelanguage.googleapis.com/v1beta"`
   (var supaya bisa diarahkan ke `httptest` di uji).
3. Pisahkan pengiriman HTTP mentah menjadi `kirimMentahAI(url string, header map[string]string, badan []byte) ([]byte, bool, error)`
   berisi kode `http.NewRequestWithContext` + `klienAI.Do` + baca isi +
   cek status 200 (galat `API %d: ...`, `ulang` untuk 429/5xx) yang sekarang
   ada di `kirimAI`. `kirimAI` memanggilnya dengan header
   `Authorization: Bearer <kunci>` lalu tetap mem-parse `choices`.
4. Tambah `cobaUlangAI(kirim func() (string, bool, error)) (string, error)`:
   loop 3 kali, jeda `coba*3` detik, berhenti bila `!ulang`. `panggilAI`
   memakai ini untuk jalur OpenAI.
5. Tambah jalur Gemini:
   - `siapkanGemini(pesan []map[string]string) ([]byte, error)`:
     `system` → `systemInstruction.parts[]`; `assistant` → `model`;
     peran lain → `user`; giliran seperan berurutan digabung jadi satu
     `Content` dengan beberapa `parts`; `generationConfig`:
     `temperature: 0.7`, `maxOutputTokens: 2048`. Pesan dengan content
     kosong dilewati.
   - `alamatGemini(model string) string`: buang awalan `models/`, kosong →
     `aiModelGeminiBawaan`, hasil `strings.TrimRight(geminiAlamatAI, "/") +
     "/models/" + url.PathEscape(model) + ":generateContent"`.
   - `kirimGemini(url, kunci string, badan []byte) (string, bool, error)`:
     header `x-goog-api-key: <kunci>` (TANPA `Authorization`), parse
     `candidates[0].content.parts[]` gabung `text`, lewati `thought: true`.
     Tanpa kandidat: bila `promptFeedback.blockReason` ada →
     `API memblokir prompt: <alasan>`; selain itu
     `API tidak mengembalikan pilihan jawaban`.
   - `panggilGemini(s SetelanAI, pesan []map[string]string) (string, error)`:
     kunci kosong → galat `kunci API Gemini belum diisi`; panggil
     `cobaUlangAI(func() { return b.kirimGemini(alamatGemini(s.ModelGemini), kunci, badan) })`.
   - `panggilAI`: bila `s.Penyedia == penyediaGemini` → `panggilGemini`.
6. Uji baru di `balasan_ai_test.go`:
   - `TestPanggilAIGeminiMemakaiGenerateContent`: arahkan `geminiAlamatAI`
     ke `srv.URL + "/v1beta"` (pulihkan dengan `defer`); periksa path
     `/v1beta/models/gemini-flash-latest:generateContent`, header
     `x-goog-api-key`, `Authorization` kosong, `systemInstruction` berisi
     teks sistem, `contents` memetakan `assistant` → `model` dan menggabung
     dua pesan `user` berurutan menjadi satu `Content` dengan dua `parts`;
     jawaban `parts` `[{thought:true,text:"pikir"},{text:"hai "},{text:"Arya"}]`
     → `"hai Arya"`.
   - `TestAlamatGeminiMembuangAwalanModels`: `alamatGemini("")` dan
     `alamatGemini("models/x")` berakhiran benar.
   - `TestPanggilGeminiGalat400TanpaUlang`: server balas 400, galat memuat
     `400`, panggilan = 1.
   - `TestPanggilGeminiPromptDiblokir`: 200 dengan
     `promptFeedback.blockReason: "SAFETY"` → galat memuat `SAFETY`.
7. Jalankan `go vet ./...`, `go test ./...` (dari `go/`), commit + push.

## Task 2 — Go: penyedia, dua kunci, `SimpanSetelanAI`

Berkas: `go/mobile/balasan_ai.go`, `go/mobile/balasan_ai_test.go`,
`go/mobile/token_test.go`.

1. `SetelanAI` tambah field JSON: `Penyedia string \`json:"penyedia"\``,
   `ModelGemini string \`json:"modelGemini"\``,
   `KunciGeminiTerpasang bool \`json:"kunciGeminiTerpasang"\``.
   `setelanAI()` membaca `ai_penyedia` (bawaan `penyediaAI`),
   `ai_model_gemini` (bawaan `aiModelGeminiBawaan`), mengisi
   `KunciTerpasang = b.kunciAI() != ""` dan
   `KunciGeminiTerpasang = b.kunciGemini() != ""`.
2. Tambah `SetKunciGemini`, `KunciGeminiTersimpan` (`ai_kunci_gemini`),
   `HapusKunciGeminiTersimpan`, `kunciGemini()` (memori → `ai_kunci_gemini`
   → env `GEMINI_API_KEY`), dan `kunciUntuk(s SetelanAI) string` (Gemini →
   `kunciGemini()`, selain itu `kunciAI()`).
3. `SimpanSetelanAI(url, model, nama, gaya, status, kunci, pemilik, penyedia, modelGemini string) error`:
   trim `penyedia`; kosong → `openai`; selain `openai`/`gemini` →
   `errors.New("penyedia AI tidak dikenal")` SEBELUM menulis apa pun;
   `periksaURLAI` tetap sebelum menulis; tulis `ai_penyedia` dan
   `ai_model_gemini` bersama setelan lain. `kunci` non-kosong tetap
   `SetKunciAI` + kosongkan `ai_kunci` seperti sekarang.
4. `mungkinBalasAI` dan `balasanDenganAI` memakai `b.kunciUntuk(s)` (ambil
   `s := b.setelanAI()` sekali di `mungkinBalasAI`).
5. Uji baru `TestPenyediaGeminiMemakaiKunciSendiri`:
   - store baru: `setelanAI()` → `Penyedia == "openai"`,
     `ModelGemini == "gemini-flash-latest"`, kedua penanda kunci false.
   - simpan dengan penyedia `openai` + kunci `kunci-openai`; lalu simpan
     penyedia `gemini`, `modelGemini: "gemini-2.5-flash"`, kunci kosong →
     `kunciAI()` tetap `kunci-openai`, `ModelGemini` baru,
     `KunciTerpasang` true, `KunciGeminiTerpasang` false,
     `kunciUntuk(setelanAI()) == ""`.
   - `SetKunciGemini("kunci-gemini")` → `KunciGeminiTerpasang` true,
     `kunciUntuk` = `kunci-gemini`; simpan balik penyedia `openai` →
     `kunciUntuk` = `kunci-openai` (token lama tidak tertimpa).
   - penyedia `"aneh"` ditolak dan tidak menulis apa pun (status lama tetap).
6. Sesuaikan semua pemanggilan `SimpanSetelanAI` di `balasan_ai_test.go`
   (baris 38, 355, 398, 610, 670) dan `token_test.go` (109, 123): tambah
   `, "openai", ""` (atau `, "", ""`).
7. `go vet ./...`, `go test ./...`, commit + push.

## Task 3 — Android: kunci Gemini di Keystore + jembatan

Berkas: `android/.../bridge/Rahasia.kt`, `android/.../bridge/Whatspett.kt`,
`android/.../ui/main/MainScreen.kt`.

1. `Rahasia`: tambah `const val KUNCI_GEMINI = "kunci_gemini"`.
2. `SetelanAsistenAI`: tambah `penyedia: String = "openai"`,
   `modelGemini: String = ""`, `kunciGeminiTerpasang: Boolean = false`, dan
   properti `val kunciAktifTerpasang: Boolean get() = if (penyedia == "gemini") kunciGeminiTerpasang else kunciTerpasang`.
3. `migrasiKunciAI`: generalisasi dengan fungsi lokal `pindah(nama, lama, hapus, pasang)`
   (baca Keystore; bila kunci polos lama ada dan Keystore kosong, simpan ke
   Keystore; buang kunci polos; pasang ke memori Go bila ada), dipanggil
   untuk `KUNCI_AI`/`kunciAITersimpan`/`hapusKunciAITersimpan`/`setKunciAI`
   dan `KUNCI_GEMINI`/`kunciGeminiTersimpan`/`hapusKunciGeminiTersimpan`/`setKunciGemini`.
4. `simpanSetelanAI(url, model, nama, gaya, status, kunci, pemilik, penyedia, modelGemini, kunciGemini)`:
   trim kedua kunci; bila `ctx != null` enkripsi masing-masing kunci yang
   tidak kosong ke slot `Rahasia`-nya; gagal salah satu → galat
   `"Kunci API tidak bisa disimpan aman di perangkat ini"` dan berhenti;
   panggil `b.setKunciAI` / `b.setKunciGemini` bila diisi; panggil
   `b.simpanSetelanAI(..., penyedia, modelGemini)` (kunci lewat param hanya
   saat `ctx == null`, seperti sekarang).
5. `MainScreen.kt`: dua tempat `aiSiap` (baris ~1512 dan ~6133) memakai
   `k.ai.kunciAktifTerpasang && k.ai.status.isNotBlank()`; `onSimpan` di
   pemanggil `DialogAsistenAI` (~3014) meneruskan tiga parameter baru;
   `PilihanPil` (~4649) diubah `private` → `internal`.

## Task 4 — Android: dialog Setelan → Asisten AI

Berkas: `android/.../ui/main/LembarAI.kt`.

1. `DialogAsistenAI`: parameter `onSimpan` bertambah `penyedia: String,
   modelGemini: String, kunciGemini: String`.
2. State baru: `penyedia` (bawaan `"openai"` bila kosong), `modelGemini`,
   `kunciGemini`, dan `val gemini = penyedia == "gemini"`.
3. Setelah isian Status: label "Penyedia" + `Row` berisi dua `PilihanPil`
   ("Harbor / OpenAI" dan "Gemini").
4. Isian bersyarat: bila Gemini → sembunyikan "Alamat API", "Nama model"
   terikat `modelGemini` (petunjuk `gemini-flash-latest`); bila tidak →
   "Alamat API" + "Nama model" seperti lama. Isian Kunci API di tempat
   lama: Gemini → label/penanda `ai.kunciGeminiTerpasang`, nilai
   `kunciGemini`, petunjuk `kunci dari aistudio.google.com/apikey` /
   `kosongkan bila tidak diganti`; selain itu → perilaku lama dengan `kunci`.
5. Teks kaki: bila Gemini → "Isi obrolan pada chat yang aktif akan dikirim ke
   Google Gemini. Kunci disimpan hanya di HP ini."; selain itu teks lama.
6. Tombol Simpan meneruskan `penyedia`, `modelGemini.trim()`,
   `kunciGemini.trim()`.
7. `RingkasAsistenAI`: ganti `ai.kunciTerpasang` → `ai.kunciAktifTerpasang`.

## Task 5 — Bangun, uji, dan bukti

1. `go vet ./...`, `go test ./...` (dari `go/`).
2. Gradle `:app:testDebugUnitTest` (workdir `android`).
3. `alat\bangun-semua.ps1` → `WhatsPett.apk`; `adb install -r`; buka aplikasi.
4. Uji tangan di HP V2237: isi kunci Gemini di Setelan → Asisten AI (pilih
   Gemini), simpan, kirim pesan dari HP kedua → asisten menjawab lewat
   Gemini; pindah balik ke Harbor → token lama masih terpakai.
5. Commit + push. Catat hasil uji tangan (tanpa data pribadi) di bagian
   "Hasil uji tangan" pada spec.
