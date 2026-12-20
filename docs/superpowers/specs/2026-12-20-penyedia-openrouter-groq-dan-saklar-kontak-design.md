# Rancangan: penyedia OpenRouter & Groq, saklar kontak bersama, perbaikan bug

Tanggal: 2026-12-20
Status: disetujui

## Maksud

Pemilik ingin asisten AI bisa memakai API OpenRouter dan Groq (keduanya
kompatibel OpenAI) selain Harbor dan Gemini. Daftar saklar kontak harus tetap
satu daftar bersama untuk semua penyedia, dan pemilik tidak perlu menyalakan
saklar satu per satu lagi — termasuk lewat tombol semua nyala/mati.

## Tujuan

- Pilihan Penyedia di Setelan → Asisten AI bertambah `OpenRouter` dan `Groq`.
- OpenRouter dan Groq masing-masing punya alamat tetap, isian nama model
  sendiri, dan slot kunci API sendiri (terenkripsi Keystore), tidak menimpa
  kunci Harbor/Gemini/penyedia lain.
- Saklar kontak tetap satu tabel `auto_balas` yang dipakai bersama keempat
  penyedia; pindah penyedia tidak mengubah saklar.
- Saklar tidak lagi tampak mati padahal aktif (bug JID LID vs nomor).
- Tombol "Nyalakan semua" / "Matikan semua" di daftar saklar.
- Bug lain di alur setelan AI yang ditemukan saat audit ikut diperbaiki.

## Bukan tujuan

- Fallback otomatis antar penyedia.
- Saklar terpisah per penyedia.
- Mengubah perilaku asisten (prompt, jeda, batas harian, konteks 30 menit).
- Header atribusi OpenRouter (`HTTP-Referer`/`X-Title`) — opsional, tidak perlu.

## Keadaan sekarang

- `ai_penyedia` hanya `openai` (Harbor/OpenAI-compatible) atau `gemini`.
- Kunci: `Rahasia.KUNCI_AI` (`kunci_ai`) / env `HARBOR_API_TOKEN`,
  `Rahasia.KUNCI_GEMINI` (`kunci_gemini`) / env `GEMINI_API_KEY`.
- `DialogAsistenAI` menampilkan pil Harbor/Gemini; isian Alamat API + model
  untuk Harbor, model + kunci untuk Gemini.
- `daftarAutoBalas` mengembalikan `chat_jid` mentah dari `auto_balas`.
  `DialogAsistenAI` memeriksa `jid in balasOtomatis`; baris kontak memakai JID
  hasil gabungan (`daftarKontak` lebih suka nomor). Bila saklar disimpan pada
  bentuk LID lalu baris berubah ke nomor, saklar tampak mati.
- `SimpanSetelanAI` memeriksa `periksaURLAI(url)` untuk semua penyedia,
  padahal URL hanya dipakai penyedia `openai`.

## Pendekatan

1. **Dipakai: tiga penyedia OpenAI-compatible berbagi `panggilAI` + jalur
   Gemini terpisah.** OpenRouter, Groq, dan Harbor memakai `/chat/completions`
   dengan `Authorization: Bearer`; hanya alamat dasar, nama model, dan slot
   kunci yang berbeda. Tidak ada kode klien HTTP baru.
2. Ditolak: meminta pengguna mengetik URL OpenRouter/Groq di penyedia Harbor.
   Kunci Harbor tertimpa dan tetap perlu aktifkan manual.
3. Ditolak: saklar kontak per penyedia. Justru bikin harus menyalakan ulang
   satu per satu.

## Keputusan

- **D1 — Nilai `ai_penyedia`.** `openai` (bawaan), `gemini`, `openrouter`,
  `groq`. Nilai lain ditolak `"penyedia AI tidak dikenal"` sebelum menulis.
- **D2 — Alamat tetap.** `openrouterAlamatAI = "https://openrouter.ai/api/v1"`,
  `groqAlamatAI = "https://api.groq.com/openai/v1"`; var supaya uji bisa
  mengarahkan ke `httptest`. Jalur `/chat/completions` sama dengan Harbor.
- **D3 — Model per penyedia.** `ai_model_openrouter` (bawaan
  `openrouter/auto`), `ai_model_groq` (bawaan `llama-3.3-70b-versatile`),
  keduanya bisa diedit di dialog. Field JSON `modelOpenRouter`, `modelGroq`.
- **D4 — Kunci per penyedia.** Slot Keystore `kunci_openrouter`,
  `kunci_groq`; env `OPENROUTER_API_KEY`, `GROQ_API_KEY`; cadangan DB lama
  `ai_kunci_openrouter`, `ai_kunci_groq` (pola sama dengan Gemini). Field JSON
  `kunciOpenRouterTerpasang`, `kunciGroqTerpasang`. `kunciUntuk` memilih kunci
  sesuai penyedia; `migrasiKunciAI` memuat keempat slot.
- **D5 — UI.** Empat pil penyedia: `Harbor / OpenAI-compatible`, `Gemini`,
  `OpenRouter`, `Groq`. Untuk OpenRouter dan Groq: Alamat API disembunyikan
  (tidak dihapus dari setelan), tampil Nama model milik penyedia itu dan Kunci
  API dengan penanda sudah tersimpan. Teks catatan bawah menyebut penyedia
  aktif. `SetelanAsistenAI.kunciAktifTerpasang` mencakup keempatnya.
- **D6 — Saklar bersama + bug JID.** `daftarAutoBalas` mengembalikan semua
  bentuk JID per orang (`jidGabungan` tiap baris tersimpan, tanpa duplikat),
  jadi `jid in balasOtomatis` benar untuk baris nomor, LID, maupun berperangkat.
  Penyimpanan tetap `aturAutoBalas` (satu baris per orang, mematikan dari
  bentuk mana pun mematikan semuanya).
- **D7 — Tombol semua.** Di bawah kotak cari daftar saklar ada dua tombol
  teks: "Nyalakan semua" dan "Matikan semua". Berlaku untuk seluruh baris
  daftar (`baris`, bukan hasil saring pencarian). Bridge Go baru
  `AturAutoBalasBanyak(jids []string, on bool) error` memanggil
  `aturAutoBalas` per JID lalu UI memuat ulang sekali; Kotlin
  `aturBalasOtomatisBanyak` memperbarui keadaan lebih dulu (optimistis) dan
  memanggil `muatBalasOtomatis()` sekali.
- **D8 — Perbaikan bug audit.**
  1. `SimpanSetelanAI` hanya memeriksa `periksaURLAI(url)` bila penyedia
     `openai`; penyedia lain menyimpan setelan walau alamat Harbor lama tidak
     sah (dan `panggilAI` tetap memeriksa saat alamat benar-benar dipakai).
  2. `DaftarAutoBalasJSON` memakai penggabungan dari D6.
  3. Selain itu, temuan audit dicatat di bagian "Temuan audit" saat
     pengerjaan; setiap perbaikan disertai uji merah lebih dulu.

## Bagian yang dikerjakan

- `go/mobile/balasan_ai.go`: konstanta penyedia/model/alamat; field
  `SetelanAI`; akses kunci OpenRouter/Groq; `kunciUntuk`; `panggilAI`
  (cabang openrouter/groq); `SimpanSetelanAI` (parameter model baru + validasi
  URL bersyarat); `daftarAutoBalas` (gabungan JID); `AturAutoBalasBanyak`.
- `go/mobile/bridge.go`: field `kunciOpenRouterMem`, `kunciGroqMem`.
- `go/mobile/balasan_ai_test.go`, `token_test.go`: sesuaikan tanda tangan
  `SimpanSetelanAI`; uji baru OpenRouter/Groq, kunci terpisah, saklar gabungan,
  update banyak sekaligus, URL tidak menghalangi penyedia non-Harbor.
- `android/.../bridge/Rahasia.kt`: `KUNCI_OPENROUTER`, `KUNCI_GROQ`.
- `android/.../bridge/Whatspett.kt`: field `SetelanAsistenAI` baru,
  `kunciAktifTerpasang`, `migrasiKunciAI` empat slot, `simpanSetelanAI`
  (parameter baru + enkripsi empat kunci), `aturBalasOtomatisBanyak`.
- `android/.../ui/main/LembarAI.kt`: empat pil, isian per penyedia, tombol
  semua nyala/mati, parameter `onBalasOtomatisBanyak`.
- `android/.../ui/main/MainScreen.kt`: panggilan `DialogAsistenAI` dan
  `simpanSetelanAI` disesuaikan.

## Temuan audit (2026-12-20)

Audit subagent read-only atas alur asisten AI; diperbaiki:

1. **Tinggi — balasan tertunda dibatalkan balasan AI sendiri.**
   `sudahDibalasSendiri` menganggap pesan `dari_saya` terbaru yang bukan
   pemicu sebagai balasan pemilik. Setelah AI mengirim balasan, pesan
   tertunda berikutnya melihat balasan AI itu lalu dibatalkan. Perbaikan:
   `kirimBalasanAI` mencatat ID balasan ke `Bridge.aiTerkirim` per orang
   (`catatBalasanAI`), dan `sudahDibalasSendiri` mengabaikan ID itu.
   Uji: `TestSudahDibalasSendiriMengabaikanBalasanAsisten`.
2. **Sedang — hanya pesan tertunda terakhir yang tersimpan.**
   `aiTertunda` diubah menjadi antrean `map[string][]Pesan` (FIFO);
   `jawabTertunda` mengambil pesan paling lama. Uji:
   `TestMungkinBalasAIMengantrekanBeberapaPesan`.
3. **Sedang — kunci tersimpan walau setelan ditolak Go.**
   Kotlin kini memanggil `simpanSetelanAI` Go lebih dulu (validasi penyedia
   dan alamat Harbor), baru menulis Keystore dan memori setelah diterima.
4. **Sedang — dialog bisa menyimpan nilai bawaan sebelum setelan dimuat.**
   `muatSetelanAI(onSelesai)` memanggil callback di main thread;
   `MainScreen` membuka dialog setelah pemuatan selesai.
5. **Rendah — alamat Harbor kosong diterima.** `SimpanSetelanAI` menolak
   `url` kosong untuk penyedia `openai` (`"alamat API belum diisi"`). Uji:
   `TestSimpanSetelanAIHarborTanpaAlamatDitolak`.
6. **Rendah — sakelar di Info kontak mati saat asisten belum siap walau
   chat masih aktif.** `enabled = siap || aktif`.
7. **Rendah — gagal membaca daftar auto-balas dianggap semua mati.**
   `muatBalasOtomatis` mempertahankan daftar lama dan mengisi `galat`.

Tidak diubah (keputusan): "Nyalakan semua"/"Matikan semua" berlaku untuk
seluruh `baris` (bukan hasil pencarian) sesuai D7.

Tindak lanjut review akhir:

- `LayarSetelan` kini menampilkan `k.galat` (`BarisGalat`), jadi penolakan
  simpan setelan AI terlihat.
- "Matikan semua" juga mengirim `balasOtomatis` (chat yang dinyalakan dari
  Info kontak untuk nomor tak tersimpan) sehingga benar-benar mematikan semua.
- `DaftarAutoBalasJSON` mengembalikan `"null"` saat baca DB gagal, supaya
  Kotlin mempertahankan daftar lama alih-alih menampilkan "semua mati".
- Antrean `aiTertunda` dibatasi 3 pesan terbaru per orang
  (`batasTertundaAI`), dan `jawabTertunda` menunggu jeda tanpa mengubah
  urutan antrean. Uji: `TestTambahTertundaDibatasi`.
- `jembatan == null` (saat ganti akun) kini mengisi `galat` alih-alih diam.
- "Nyalakan semua" meminta konfirmasi `AlertDialog` (dampak ke semua grup).
- Dialog Asisten AI dibuka seketika (`aturAI = true`), tidak lagi menunggu
  antrean serial `muatKontak` (yang bisa lambat karena lookup LID ke server).
  `Keadaan.aiDimuat` menjaga tombol Simpan tetap mati sampai setelan termuat.

Catatan implementasi: `AturAutoBalasBanyak` menerima array JSON
(`string`), bukan `[]string`, karena gomobile tidak mengekspor metode
berargumen slice ke Java/Kotlin.

## Bukti yang harus ada sebelum dinyatakan selesai

- Uji Go baru: OpenRouter memanggil `{openrouterAlamatAI}/chat/completions`
  dengan `Authorization: Bearer <kunci openrouter>` dan model dari
  `ai_model_openrouter` (bawaan `openrouter/auto`); Groq sama dengan alamat
  Groq dan model bawaan `llama-3.3-70b-versatile`.
- Uji Go baru: empat kunci tersimpan terpisah (`KunciTerpasang`,
  `KunciGeminiTerpasang`, `KunciOpenRouterTerpasang`, `KunciGroqTerpasang`)
  dan `kunciUntuk` memilih yang benar; penyedia tak dikenal ditolak.
- Uji Go baru: `daftarAutoBalas` memuat pasangan LID & nomor untuk saklar yang
  disimpan dari salah satunya; `AturAutoBalasBanyak` menyalakan/mematikan
  banyak JID sekaligus dan menghormati pasangan JID.
- Uji Go baru: `SimpanSetelanAI` dengan penyedia `gemini`/`openrouter` tidak
  gagal karena URL Harbor http lama; penyedia `openai` tetap menolak.
- `go vet ./...`, `go test ./...`, `:app:testDebugUnitTest` lulus; APK dibangun
  dan dipasang di HP V2237.
- Uji tangan (pemilik): isi kunci OpenRouter, pilih OpenRouter, simpan; kontak
  yang sudah menyala di Harbor tetap menyala; kirim pesan → dijawab; ulangi
  untuk Groq; tombol "Nyalakan semua" menyalakan semua saklar.

## Risiko

- Nama model bawaan OpenRouter/Groq bisa berubah/dipensiunkan; bisa diedit di
  dialog tanpa membangun ulang.
- `openrouter/auto` memilih model otomatis; bila model pilihan sedang gangguan,
  ganti nama model di setelan.
- Tidak ada uji Compose otomatis; pil penyedia dan tombol semua dibuktikan
  tangan di HP.
