# Rancangan: balasan AI & stiker bersuara

Tanggal: 2026-12-13
Status: menunggu persetujuan

## Maksud

Enam keluhan pemakaian nyata pada asisten AI "R bot" dan satu pada stiker
bersuara. Semuanya soal perilaku yang terlihat di HP, bukan arsitektur baru.

## Tujuan

1. Asisten selalu menjawab dalam bahasa Indonesia.
2. Konteks obrolan hanya 30 menit terakhir.
3. Saklar balasan AI menampilkan seluruh kontak, bukan hanya chat yang ada.
4. Daftar saklar itu bisa dicari (nama/nomor).
5. Balasan AI yang belum terkirim dibatalkan bila pemilik sudah membalas.
6. Asisten tidak lagi berhenti menjawab hanya karena lawan bicara membalas cepat.
7. Stiker bersuara yang disimpan tetap bersuara saat dipakai lagi.

## Bukan tujuan

- Mengubah cara UI membalas chat biasa.
- Menambah pengaturan baru yang harus diisi pengguna.
- Menyentuh urusan gulir tersendat (pekerjaan terpisah, sudah dihentikan).

## Keadaan sekarang (hasil membaca kode)

- `go/mobile/balasan_ai.go`: aturan no. 5 menyuruh model "balas dalam bahasa
  lawan bicara". `konteksPesanAI = 15` pesan terakhir, tanpa batas waktu.
- Konteks SUDAH per orang (`ambilPesanGabungan`), jadi tidak ada kebocoran
  antar lawan bicara. Yang salah adalah umurnya: pesan semalam ikut terkirim
  paginya.
- Jeda antar balasan (`jedaMinAI`..`jedaMaksAI`, 15–90 dtk) dan penjaga
  "sedang jalan" (`aiJalan`) **membuang** pesan yang datang saat jeda. Pesan
  itu tidak pernah dicoba lagi — inilah sebab asisten diam saat lawan bicara
  membalas cepat.
- `DialogAsistenAI` (`LembarAI.kt`) menerima `chats: List<Chat>`, bukan kontak,
  dan tidak punya kotak cari.
- `simpanStiker` (`MainScreen.kt`) hanya menyalin berkas gambar. Audio stiker
  adalah berkas terpisah (`AudioStiker` di tabel `pesan`) dan ditinggal.
  Jalur kirim `jenis == "stiker"` tidak pernah melampirkan audio.

## Keputusan (dipilih pemilik)

- **D1 — Bahasa.** Aturan no. 5 diganti: selalu bahasa Indonesia, walau lawan
  bicara memakai bahasa lain; pesan masuk dalam bahasa apa pun tetap dipahami.
- **D2 — Konteks 30 menit.** Hanya pesan dengan `waktu >= sekarang - 30 menit`
  yang dikirim ke model, maksimal 15 pesan terbaru. Kalau hasil saring kosong
  (mis. pesan pemicu belum tersimpan), sertakan pesan terbaru apa adanya.
- **D3 — Batal bila sudah dibalas (pilihan A).** Sebelum mengirim, baca pesan
  terbaru chat itu. Kalau pesan terbaru `dari_saya` dan lebih baru daripada
  pesan pemicu, balasan AI dibatalkan (tidak dikirim).
  Konsekuensi yang perlu diketahui: karena memilih A (bukan "AI berhenti
  sampai dinyalakan lagi"), kalau lawan bicara mengirim pesan BARU setelah
  Anda membalas, asisten menjawab lagi.
- **D4 — Jeda tidak membuang pesan.** Pesan yang datang saat AI sedang jalan
  atau saat jeda belum habis disimpan sebagai "tertunda", lalu dijawab setelah
  jeda habis. Satu chat tetap hanya punya satu balasan berjalan.
- **D5 — Senarai saklar AI.** Gabungan seluruh kontak + chat yang bukan kontak
  (grup, nomor tak dikenal), dengan kotak cari nama/nomor di atasnya.
- **D6 — Stiker bersuara.** Audio disimpan sebagai berkas damping di
  `filesDir/stiker/<nama-dasar>.<ext-audio>`; jalur kirim `stiker` di Go
  mencari berkas damping itu dan melampirkannya sebagai
  `StickerMessage.Audio`. Tanpa berkas damping, perilaku lama tidak berubah.

## Pilihan yang saya ambil sendiri (boleh dibantah)

- **Batas "sudah pernah dibalas" tidak ikut 30 menit.** ~~Kalau ikut, tiap 30
  menit asisten memperkenalkan lagi "saya sedang <status>" — mengulang
  kalimat yang membosankan. Dipakai jendela 24 jam lewat satu kueri hitung
  kecil (`adaBalasanSayaSejak`).~~ **Dibatalkan pemilik di Revisi 2:** jendelanya
  justru dibuat 30 menit, supaya asisten memperkenalkan diri lagi setelah
  obrolan mengendap.
- **Jeda 30 menit sebagai tetapan** `konteksJedaAI`, bukan isian UI.
- **Berkas damping ditandai dari nama**, bukan tabel baru: `<id>.<ext>` gambar
  dan `<id>.<ext>` audio dalam satu folder. Tidak ada migrasi basis data.
- **Tidak menambah tombol putar di panel stiker.** Suara dibuktikan saat
  stiker dikirim; menambah pemutar di panel tidak diminta.
- **Daftar saklar memakai `forEach` di dalam kolom yang sudah bisa digulir**,
  bukan `LazyColumn` (LazyColumn di dalam `verticalScroll` tidak boleh).

## Bagian yang dikerjakan

### Go — `balasan_ai.go`

- `konteksJedaAI = 30 * time.Minute`.
- `promptAI`: saring riwayat dengan `sejak`; cadangan satu pesan terbaru.
- `sudah` dihitung dari `adaBalasanSayaSejak(chat, batas 30 menit)` — lihat
  bagian **Revisi 2** di bawah; semula 24 jam.
- `balasanDenganAI(chat, p Pesan)`: `p` = pesan pemicu.
- `sudahDibalasSendiri(chat, p)`: benar bila pesan terbaru chat itu
  `dari_saya` dan (waktu, id) lebih besar daripada pemicu. Dipanggil sebelum
  panggilan API dan sekali lagi tepat sebelum kirim (selama jeda mengetik
  pemilik bisa keburu membalas).
- `mungkinBalasAI`: buang `return` yang membuang pesan; simpan di
  `aiTertunda[kunci]`, dan setelah balasan selesai jadwalkan percobaan ulang
  (`time.AfterFunc`) setelah sisa jeda. Ambil-dan-kosongkan saat dipakai.
- Kuota harian 40 dan penjaga satu-balasan-per-chat tetap.

### Go — `store.go` / `gabung.go`

- `adaBalasanSayaSejak(jid string, sejak int64) (bool, error)`: satu kueri
  `select 1 ... where chat_jid in (...) and dari_saya = 1 and waktu >= ? limit 1`
  memakai `jidGabungan`.

### Go — `kirim.go`

- Fungsi kecil `suaraDamping(berkas string) string`: cari berkas dengan nama
  dasar sama dan ekstensi audio (`.ogg .opus .m4a .mp3 .aac .wav .amr`) di
  folder yang sama.
- Pada cabang `stiker`: kalau ada berkas damping, unggah sebagai
  `whatsmeow.MediaAudio` lalu isi `Audio: &waE2E.StickerMessage_AudioMessage{...}`.
  Kegagalan unggah audio tidak menggagalkan stiker — stiker tetap terkirim,
  galatnya dicatat.

### Kotlin — `LembarAI.kt`

- Parameter `chats` diganti `kontak: List<Kontak>` + `chats: List<Chat>`
  (chat dipakai untuk grup/nomor tak dikenal yang tidak ada di kontak).
- Gabung, buang duplikat menurut JID, urutkan menurut nama.
- Kotak cari nama/nomor di atas daftar (pola sama dengan `TabKontak`).

### Kotlin — `MainScreen.kt`

- Pemanggil `DialogAsistenAI` mengirim `k.kontak`.
- `simpanStiker` menjadi `suspend`: unduh suara lewat
  `Whatspett.unduhSuaraStiker(p.chatJid, p.id)`, salin ke folder stiker dengan
  nama dasar yang sama. Dua pemanggilnya dibungkus `skop.launch`.
- `segarkanStiker` hanya mendaftar berkas gambar (`.webp .webm .mp4`), supaya
  berkas audio tidak tampil sebagai stiker rusak.

## Bukti yang harus ada sebelum dinyatakan selesai

- `go vet ./...` dan `go test ./...` lulus, termasuk uji baru:
  saringan 30 menit, batal-saat-sudah-dibalas, jeda-menunda-bukan-membuang,
  dan penemuan berkas damping audio.
- `:app:testDebugUnitTest` lulus.
- APK dibangun, dipasang di HP V2237, dan dicoba tangan: konteks pagi tidak lagi
  menyambung obrolan semalam, balasan AI batal saat dibalas duluan, AI tetap
  menjawab saat lawan bicara membalas cepat, daftar saklar memuat seluruh
  kontak dan bisa dicari, stiker bersuara yang disimpan masih bersuara setelah
  dikirim ulang.

## Risiko

- `StickerMessage.Audio` di sisi penerima belum tentu dirender klien WhatsApp
  resmi kalau bentuk `AudioMessage`-nya kurang lengkap; ini perlu dicoba di HP,
  bukan hanya lulus uji.
- Berkas damping menghapus kemungkinan dua stiker memakai nama dasar sama;
  nama dasar adalah ID pesan, jadi benturan hanya bisa terjadi bila dua pesan
  ber-ID sama di folder yang sama.

## Revisi 2 — perkenalan asisten setelah 30 menit mengendap

Diminta pemilik saat uji tangan: "saat chat pertama dengan orang, mau apa pun
chat yang dikirim lawan bicara, saya mau AI-nya mengenalkan diri dulu sebagai
asisten, bukan langsung membalas seolah-olah itu saya."

### Keadaan sekarang

- `promptAI` menghitung `sudah` = ada pesan `dari_saya` sejak **24 jam** lalu.
- Kalau `sudah` salah, aturan no. 1 cuma menyuruh "sampaikan dengan wajar bahwa
  <pemilik> sedang <status> dan kamu yang menemani ngobrol dulu". Kalimat itu
  tidak pernah menyebut dirinya asisten, jadi model gampang membalas sebagai
  pemilik.

### Keputusan (dipilih pemilik)

- **D7 — Jendelanya 30 menit, bukan 24 jam (pilihan B).** Setelah obrolan
  mengendap 30 menit, asisten memperkenalkan diri lagi. Konsekuensi yang
  dipilih pemilik: orang yang cuma mengobrol sekali lalu hilang berbulan-bulan
  akan diperkenalkan lagi, dan balasan manual pemilik juga me-reset jendela itu,
  karena pesan asisten dan pesan pemilik sama-sama tercatat `dari_saya`.

### Bagian yang berubah

- `balasan_ai.go`: konstanta `jedaPernahBalasAI` (24 jam) dihapus; `promptAI`
  memakai batas 30 menit yang sudah dihitungnya untuk konteks (`konteksJedaAI`),
  jadi satu jendela untuk dua hal.
- `balasan_ai.go`: aturan no. 1 pada kasus "belum ada balasan dalam 30 menit"
  dipertegas — balasan **wajib dibuka** dengan menyebut dirinya asisten milik
  pemilik, menyebut pemilik sedang <status>, dan menegaskan ia **bukan** pemilik;
  baru sesudah itu menanggapi isi pesan, apa pun isinya. Kasus "sudah ada
  balasan dalam 30 menit" tidak berubah.
- Berlaku sama di grup (panggilan saya; di grup pun orang bisa mengira itu
  pemiliknya).

### Bukti yang harus ada

- Uji Go baru: pesan pemilik 31 menit lalu dianggap percakapan baru, 10 menit
  lalu tidak.
- Uji Go baru: teks aturan pada percakapan baru memuat kata "asisten" dan
  "bukan"; pada percakapan yang sudah dibalas tidak muncul.
- Uji tangan di HP: orang yang baru pertama chat dibalas dengan perkenalan
  asisten lebih dulu, apa pun isi pesannya.

## Revisi 3 — jeda balasan dipercepat

Diminta pemilik saat uji tangan: "ainya ini terlalu lama balesnya, bisa kamu
cepetin dikit?"

### Keputusan (panggilan saya, boleh dibantah)

- **D8 — Jeda mengetik 3–6 dtk + 60 ms/karakter, dipotong 15 dtk** (semula
  5–11 dtk + 140 ms/karakter, potong 45 dtk). Balasan 150 karakter: dari
  sekitar 26 dtk jadi sekitar 12 dtk.
- **D9 — Jeda antar-balasan satu chat 8–25 dtk** (semula 15–90 dtk). Jeda ini
  menahan pesan susulan, jadi angka besarnya yang paling terasa seperti
  asisten diam.

Jeda tetap ada (tidak nol) karena balasan instan adalah pola bot yang paling
gampang dikenali; yang dipangkas cuma lamanya.

### Bukti yang harus ada

- `TestJedaAIMeniruManusia` memaku batas baru: jeda mengetik 3–15 dtk untuk
  teks kosong sampai 600 karakter, dan `jedaMinAI`/`jedaMaksAI` di dalam
  3–30 dtk.
- Uji tangan: balasan terasa jauh lebih cepat dari sebelumnya.