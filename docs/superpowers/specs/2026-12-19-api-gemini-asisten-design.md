# Rancangan: dukungan API Gemini untuk asisten AI

## Maksud

Pemilik ingin asisten AI "R bot" bisa memakai API Gemini (kunci dari Google
AI Studio), bukan hanya token Harbor lewat endpoint OpenAI-compatible.

## Tujuan

- Di Setelan → Asisten AI ada pilihan **Penyedia**: `Harbor / OpenAI-compatible`
  (perilaku sekarang) dan `Gemini`.
- Saat Gemini dipilih: cukup kunci Gemini + nama model; alamat API tidak perlu
  diketik (tetap ke Google).
- Kunci kedua penyedia disimpan terpisah dan terenkripsi (Android Keystore),
  jadi token Harbor tidak hilang saat pindah ke Gemini dan sebaliknya.
- Permintaan Gemini memakai API resmi `generateContent` dengan header
  `x-goog-api-key` (kunci tidak masuk URL).
- Perilaku asisten lain tetap: konteks 30 menit, perkenalan asisten, batal bila
  pemilik membalas duluan, pesan tertunda, jeda dipercepat, batas harian.

## Bukan tujuan

- Pindah otomatis Harbor → Gemini bila Harbor gagal (tetap manual lewat pilihan
  Penyedia).
- Penyedia selain OpenAI-compatible dan Gemini.
- Gambar/audio/multimodal — hanya teks seperti sekarang.

## Keadaan sekarang (hasil membaca kode)

- `go/mobile/balasan_ai.go`: `panggilAI` selalu memanggil
  `{url}/chat/completions` dengan `Authorization: Bearer <kunci>`; kunci
  OpenAI-compatible di `kunciAI()` (memori → `ai_kunci` → env
  `HARBOR_API_TOKEN`). `SetelanAI` menyimpan URL, model, nama, gaya, status,
  pemilik, dan `kunciTerpasang`.
- `Android`: `Rahasia` menyimpan satu kunci (`kunci_ai`) terenkripsi AES-GCM di
  Android Keystore; `Whatspett.simpanSetelanAI` mengenkripsi lalu memanggil
  `Bridge.SimpanSetelanAI`; `LembarAI.kt` menampilkan isian Alamat API, Nama
  model, dan Kunci API; `MainScreen.kt` memakai `kunciTerpasang` untuk
  `aiSiap`.

## Pendekatan

1. **Dipakai: pilihan Penyedia + endpoint Gemini asli.** Tambah field penyedia
   di setelan dan UI; untuk Gemini Go menyusun `contents`/`systemInstruction`
   dan membaca `candidates[].content.parts[].text`. Tidak bergantung pada
   lapisan kompatibilitas OpenAI milik Google, dan kunci tidak ikut di URL.
2. **Ditolak: hanya mengandalkan endpoint kompatibel-OpenAI Gemini**
   (`https://generativelanguage.googleapis.com/v1beta/openai/`). Sebenarnya
   jalan tanpa ubah kode, tapi pengguna harus mengetik URL sendiri dan kunci
   Harbor lama tertimpa (satu slot). Bisa tetap dipakai siapa pun yang mau
   mengetik URL manual — tidak dihalangi.
3. **Ditolak: fallback otomatis Harbor ↔ Gemini.** Tidak diminta; menambah
   kebingungan penyedia mana yang menjawab.

## Keputusan

- **D1 — `ai_penyedia`.** Nilai `openai` (bawaan, termasuk data lama tanpa
  kunci ini) atau `gemini`. Nilai lain ditolak saat menyimpan
  (`"penyedia AI tidak dikenal"`).
- **D2 — Dua slot kunci.** Kunci OpenAI-compatible tetap di `Rahasia.KUNCI_AI`
  (`kunci_ai`) beserta cadangan lama `ai_kunci`/env `HARBOR_API_TOKEN`; kunci
  Gemini di slot baru `Rahasia.KUNCI_GEMINI` (`kunci_gemini`), cadangan
  `ai_kunci_gemini` (DB) dan env `GEMINI_API_KEY`. Tidak ada migrasi: token
  Harbor yang sudah tersimpan tetap di slotnya.
- **D3 — Model per penyedia.** `ai_model` tetap untuk OpenAI-compatible;
  `ai_model_gemini` baru dengan bawaan `gemini-flash-latest` (alias Gemini
  yang berganti otomatis). Di dialog, satu isian "Nama model" menampilkan
  model milik penyedia yang sedang dipilih.
- **D4 — Permintaan Gemini.** `POST https://generativelanguage.googleapis.com/v1beta/models/{model}:generateContent`
  dengan header `x-goog-api-key`. Pesan `system` dipisah ke
  `systemInstruction`; `assistant` → `model`; giliran dengan peran sama yang
  berurutan digabung menjadi satu `Content` berisi beberapa `parts` (Gemini
  meminta peran bergantian). `temperature: 0.7`, `maxOutputTokens: 2048` —
  lebih besar dari 400 karena token "berpikir" model Gemini 3/4 ikut dihitung
  dalam batas output. Awalan `models/` pada nama model dibuang.
- **D5 — Membaca jawaban Gemini.** Ambil semua `parts[].text` pada
  `candidates[0]`, lewati bagian `thought: true`. Tanpa kandidat →
  `API memblokir prompt: <blockReason>` bila ada. Error HTTP sama gayanya
  (`API <kode>: <potongan isi>`); 429/5xx dicoba ulang dua kali dengan jeda
  seperti jalur OpenAI. Coba-ulang dijadikan satu pembantu `cobaUlangAI` yang
  dipakai kedua jalur.
- **D6 — Pemeriksaan kunci dan status memakai penyedia aktif.** Pembantu
  `kunciUntuk(s SetelanAI)` memilih `kunciAI()` atau `kunciGemini()`; dipakai
  `mungkinBalasAI`, `balasanDenganAI`, dan `panggilAI`. `SetelanAI` JSON
  bertambah `penyedia`, `modelGemini`, `kunciGeminiTerpasang`; `kunciTerpasang`
  tetap untuk OpenAI-compatible. Di Kotlin `SetelanAsistenAI` bertambah field
  yang sama, plus properti `kunciAktifTerpasang` untuk `aiSiap` dan ringkasan
  setelan.
- **D7 — UI.** `DialogAsistenAI` mendapat dua pil pilihan penyedia
  (`PilihanPil`, dibuat `internal` dari `MainScreen.kt`). Bila Gemini: isian
  Alamat API disembunyikan, tampil isian Nama model (terikat `modelGemini`)
  dan Kunci API Gemini dengan penanda sudah tersimpan. Bila OpenAI-compatible:
  isian lama tetap. Isian "Alamat API" yang tersembunyi tidak dihapus dari
  setelan, jadi pindah balik ke Harbor mengembalikan alamatnya.
- **D8 — Simpan setelan.** `Bridge.SimpanSetelanAI(url, model, nama, gaya,
  status, kunci, pemilik, penyedia, modelGemini string) error` (dua parameter
  baru di akhir). `Whatspett.simpanSetelanAI` menerima tambahan `penyedia`,
  `modelGemini`, `kunciGemini`; kunci Gemini (bila diisi) dienkripsi ke
  `Rahasia.KUNCI_GEMINI` lalu `b.setKunciGemini`; kunci lama tetap lewat
  `Rahasia.KUNCI_AI` + `b.setKunciAI`. Kegagalan enkripsi salah satu kunci
  membatalkan simpan dengan pesan yang sama. Saat aplikasi dibuka, kedua kunci
  Keystore dimuat ke memori Go.

## Bagian yang dikerjakan

- `go/mobile/balasan_ai.go`: konstanta Gemini, field `SetelanAI`, `setelanAI`,
  `SetKunciGemini`, `kunciGemini`, `kunciUntuk`, `SimpanSetelanAI`,
  `mungkinBalasAI`, `balasanDenganAI`; `panggilAI` bercabang ke jalur Gemini
  (`siapkanGemini`, `kirimGemini`, `panggilGemini`) dengan `cobaUlangAI` dan
  `kirimMentahAI` bersama.
- `go/mobile/bridge.go`: field `kunciGeminiMem`.
- `go/mobile/balasan_ai_test.go`, `go/mobile/token_test.go`: sesuaikan
  pemanggilan `SimpanSetelanAI`; uji baru Gemini.
- `android/.../bridge/Rahasia.kt`: `KUNCI_GEMINI`.
- `android/.../bridge/Whatspett.kt`: field `SetelanAsistenAI`, properti
  `kunciAktifTerpasang`, muat kedua kunci saat mulai, `simpanSetelanAI`.
- `android/.../ui/main/LembarAI.kt`: pilihan penyedia + isian bersyarat +
  ringkasan.
- `android/.../ui/main/MainScreen.kt`: panggilan `DialogAsistenAI`, `aiSiap`,
  visibility `PilihanPil`.

## Bukti yang harus ada sebelum dinyatakan selesai

- Uji Go baru: permintaan Gemini memakai `:generateContent` + header
  `x-goog-api-key` (bukan `Authorization`), system dipisah, `assistant` →
  `model`, giliran seperan berurutan digabung, jawaban beberapa `parts`
  digabung sambil melewati `thought`, galat 400 tidak dicoba ulang.
- Uji Go baru: penyedia Gemini memakai kunci Gemini tanpa menimpa kunci
  OpenAI-compatible; model Gemini bawaan `gemini-flash-latest`; penyedia tak
  dikenal ditolak sebelum menulis apa pun.
- `go vet ./...` dan `go test ./...` lulus.
- `:app:testDebugUnitTest` lulus; APK dibangun, dipasang di HP V2237.
- Uji tangan: isi kunci Gemini di Setelan → Asisten AI (pilih Gemini), simpan,
  kirim pesan dari HP kedua → asisten menjawab lewat Gemini; pindah balik ke
  Harbor masih memakai token lama tanpa mengetik ulang.

## Risiko

- Alias `gemini-flash-latest` dan nama model bisa berubah di sisi Google;
  nama model bisa diganti dari UI tanpa membangun ulang.
- Model berpikir (Gemini 3/4) mungkin tetap memakan waktu; `maxOutputTokens`
  2048 memberi ruang agar jawaban tidak terpotong habis oleh "pikiran".
- Tidak ada uji Compose otomatis; pilihan penyedia harus dibuktikan tangan di
  HP.

## Perbaikan 2026-12-20 — balasan Gemini kadang timeout

Gejala uji tangan: spanduk "balasan AI gagal ... generateContent: context
deadline exceeded" (batas 45 dtk per percobaan habis tiga kali).

Penyebab: model Gemini 3.x (mis. `gemini-3.8-flash`) memakai tingkat berpikir
`medium` secara bawaan; Google menyarankan `thinkingLevel: "low"` untuk chat
yang butuh latensi rendah. Selain itu `temperature` sudah diabaikan/ditolak
pada migrasi Gemini 3.8. `maxOutputTokens: 2048` juga ikut menghitung token
pikiran, jadi pikiran bisa menghabiskan kuota dan jawaban menjadi kosong.

Perubahan (`siapkanGemini`): buang `temperature`, tambah
`generationConfig.thinkingConfig.thinkingLevel = "low"`. Uji
`TestPanggilAIGeminiMemakaiGenerateContent` memaku badan permintaan (tidak ada
`temperature`, `maxOutputTokens` 2048, `thinkingLevel` `low`).

Susulan (02:48): APK 02:40 masih menampilkan `context deadline exceeded` untuk
`gemini-3.8-flash`, jadi thinking `low` belum cukup dan tahap yang tertahan
belum diketahui. `kirimMentahAI` kini mencatat tahap terakhir lewat
`httptrace` (DNS, sambung, TLS, menunggu jawaban) dan menambahkannya ke pesan
galat: `... [tahap: <tahap>, <detik> dtk]`. Spanduk berikutnya menunjukkan
apakah tertahan di jaringan HP atau di Google.

Hasil (03:07): spanduk berbunyi `API 429: {"error":{"code":429,"message":"You
exceeded your current quota..."}}`. Artinya kuota kunci API Gemini habis
(free tier `gemini-3.8-flash` sekitar 20 permintaan/hari per project, reset
tengah malam waktu Pasifik), bukan bug aplikasi. Tidak ada perubahan kode
untuk ini; pengguna perlu menunggu reset, mengaktifkan billing, ganti model
ke yang kuotanya tersedia, atau ganti penyedia.
