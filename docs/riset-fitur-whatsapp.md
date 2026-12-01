# Riset: repo WhatsApp 2026 & backlog fitur

Dibuat 1 Des 2026. Tujuan: cari sumber referensi fitur yang matang tanpa
menyalin kode, lalu menyusun backlog untuk WhatsPett.

## Metode & keamanan

- Hanya membaca metadata, README, daftar berkas, dan skrip instalasi lewat
  GitHub API. Tidak ada repo yang di-clone, dijalankan, atau binernya diunduh.
- Audit heuristik: cek biner/script ter-commit, hook `postinstall`, dan isi
  skrip instalasi.
- Kesimpulan: tidak ditemukan indikator malware pada kandidat utama. Ini bukan
  jaminan 100%; kode tidak diaudit baris per baris. Semua dipakai sebagai
  **referensi fitur**, bukan sumber kode.

## Kandidat (semua aktif 2026)

| Repo | ★ | Bahasa | Lisensi | Catatan keamanan | Kegunaan |
|---|---:|---|---|---|---|
| `aldinokemal/go-whatsapp-web-multidevice` | 5.1k | Go | MIT | Tanpa biner/script; sejak 2022 | **Paling relevan**: Go + whatsmeow, fitur API lengkap |
| `tulir/whatsmeow` | 8.0k | Go | MPL-2.0 | Pustaka yang sudah dipakai | Acuan kemampuan protokol |
| `crmne/zapfast` | 5.4k | Rust | MIT | Tanpa biner; hanya skrip CI | Klien native, daftar fitur UX bagus (baru Agu 2026) |
| `Andiveli/wptui` | 204 | Rust | MIT | `install.sh` mengunduh rilis resminya sendiri | Pencarian, arsip, format pesan, notifikasi (baru Agu 2026) |
| `keshavbhatt/whatsie` | 3.5k | C++ | MIT | Tanpa biner | Integrasi desktop, app lock, privasi |
| `amanharwara/altus` | 714 | TS | GPL-3.0 | Tanpa biner | Multi-akun, tema, tray |
| `Auties00/Cobalt` | 936 | Java | MIT | Membawa native JNI (`libcobalt-native.*`) + Maven wrapper | Referensi fitur protokol paling lengkap |
| `rmyndharis/OpenWA` | 17.5k | TS | MIT | Baru Feb 2026; `postinstall` menjalankan `npm ci` + patch script (sudah diperiksa, wajar); berbasis Baileys + whatsapp-web.js + Puppeteer | Referensi API & dashboard, berat |
| `devlikeapro/waha` | 8.0k | TS | Apache-2.0 | Tanpa biner; sebagian fitur komersial | Referensi API |
| `evolution-foundation/evolution-api` | 10.2k | TS | NOASSERTION | Ada bagian telemetri (perlu dimatikan) | Referensi integrasi |

Klien Android native yang matang **tidak ditemukan** di GitHub (yang ada hanya
wrapper web/desktop atau pustaka protokol). Karena itu backlog disusun dari
klien desktop + pustaka protokol.

## Yang sudah ada di WhatsPett

Teks, media (gambar/video/audio/dokumen/stiker), lokasi, kartu kontak, PTT,
pemutar media, balas, teruskan, sunting, hapus untuk semua, reaksi, bintang,
arsip, bisu, hapus lokal, mode pilih, simpan stiker, centang berjenjang,
mengetik, online, polling, pencarian, sematkan, belum dibaca, foto profil,
grup (info/anggota/admin/pengaturan/keluar/gabung), profil, buku alamat, cek
nomor, blokir, view-once permanen, tahan-tarik, format teks WhatsApp, salin
pesan, tandai belum dibaca (lokal), simpan/bagikan media, sebutan/tag
grup tampil sebagai nama (bukan nomor).

## Backlog (prioritas)

### Batch 1 — cepat, risiko rendah
- Draf pesan per chat.
- Pembatas "belum dibaca" + lompat ke pesan belum dibaca pertama.
- Tombol gulir ke bawah.
- Layar pesan berbintang + filter pencarian (media/tautan/dokumen).
- Info pesan (status baca per penerima di grup).
- Format composer (`*tebal*`, `_miring_`, `~coret~`, `` `kode` ``).
- Pratinjau tautan (judul/deskripsi/thumbnail dari metadata WhatsApp).
- Sematkan pesan & "simpan di chat".

### Batch 2 — media & stiker
- Video bulat (round video) dan GIF.
- Caption untuk dokumen.
- Import paket stiker `.wastickers`.
- Buat stiker dari gambar (crop + 512×512 WebP).
- Pengaturan unduh otomatis media + manajemen penyimpanan.

### Batch 3 — grup & privasi
- Reset/cabut tautan undangan, permintaan bergabung.
- Pesan sistem grup (anggota masuk/keluar, ganti ikon).
- Komunitas.
- Kunci aplikasi (biometrik/PIN), kunci chat, blokir tangkapan layar.
- Pengaturan privasi (last seen, centang baca, foto profil, about, grup).
- Verifikasi dua langkah + kelola perangkat tertaut.

### Batch 4 — data & daya
- Ekspor chat (teks/ZIP + media).
- Backup/restore basis data lokal.
- Pesan terjadwal.
- Broadcast list & label.
- Multi-akun.
- Balas cepat & tandai dibaca dari notifikasi.

## Batas

- Panggilan suara/video: whatsmeow tidak punya call stack. Jangan dijadwalkan.
- Verifikasi dua langkah (2FA): whatsmeow tidak punya API
  `SetTwoStepVerification`/`GetTwoStepVerification`. Sama seperti panggilan:
  jangan dijanjikan.
- Status/Story unggah: jalur berisiko/tidak stabil di whatsmeow. Tunda.
- Saluran/Newsletter: tetap terbatas sampai pengurai "argo" membaik.

## Progres

- **Batch 1** — selesai: draf per chat, pembatas & lompat belum dibaca,
  tombol gulir ke bawah, saring hasil cari (media/tautan/dokumen), info
  pesan (dibaca oleh, per anggota grup), sematkan pesan. Draf disimpan di
  `SharedPreferences("draf_pesan")`; tanda terima di tabel `tanda_terima`;
  sematan di tabel `semat` (satu per chat). Sematkan memakai
  `PinInChatMessage` di ISI pesan — bukan `ProtocolMessage` — dengan tipe
  `PIN_FOR_ALL`, dan sematan dari perangkat lain ikut tercatat saat
  pesannya masuk. Ditunda: pratinjau tautan (butuh ambil OpenGraph di
  jaringan; risiko SSRF). Format composer tidak perlu ditambah: markup
  WhatsApp (`*tebal*`, `_miring_`, `~coret~`, ``` `kode` ```) memang
  diketik langsung.
- **Batch 2** — selesai: import `.wastickers` (ZIP → `*.webp`, aman dari
  zip slip), buat stiker dari gambar (potong persegi 512×512 WebP), dan
  manajemen penyimpanan (ukuran basis data/media/cadangan/cache + hapus
  cache). Caption dokumen sudah didukung oleh jalur kirim yang ada; media
  pesan baru sudah diunduh otomatis. Ditunda: video bulat/GIF (perlu
  perekaman + konversi dan uji render di perangkat).
- **Batch 3** — sebagian: blokir tangkapan layar (`FLAG_SECURE`) dan
  kunci aplikasi (PIN/pola perangkat lewat `KeyguardManager`, tanpa
  pustaka tambahan; menolak aktif bila layar belum dikunci). Ditunda
  sampai bisa diuji di perangkat: kunci chat, komunitas, permintaan
  gabung, pengaturan privasi, 2FA/perangkat tertaut (kerja Go).
- **Batch 4** — sebagian: ekspor chat ke teks + lembar bagikan. Cadangan
  basis data sudah otomatis (salinan tiap 6 jam, pulih otomatis saat
  basis data kosong — `go/mobile/cadangan.go`), tetapi **belum ada tombol
  pulihkan manual** karena berisiko menimpa data dan belum bisa diuji di
  perangkat. Ditunda: pesan terjadwal (butuh alarm/pekerjaan latar),
  broadcast/label, multi-akun, dan balas cepat dari notifikasi (belum ada
  notifikasi per pesan).
- **Batch 5** — selesai: hapus chat tunggal dan **hapus banyak chat**
  (mode pilih). Tekan lama baris → "Pilih", ketuk baris untuk memilih,
  lalu "Hapus" menghapus semuanya dalam satu transaksi Go. Lokal saja:
  pesan, media, reaksi, tanda terima, sematan, polling, dan cache anggota
  grup dibuang dari perangkat ini; HP primer tidak tersentuh.
- **Batch 6** — selesai: **kunci chat** (PIN/pola perangkat lewat
  `KeyguardManager`, disimpan lokal di `SharedPreferences("kunci_chat")`,
  menolak aktif tanpa kunci layar), **pengaturan privasi akun** (sembilan
  baris lewat `GetPrivacySettings`/`SetPrivacySetting`), **permintaan
  bergabung** (`GetGroupRequestParticipants` +
  `UpdateGroupRequestParticipants` setuju/tolak), dan **buat ulang tautan
  undangan** (`GetGroupInviteLink(..., reset=true)` dengan konfirmasi).
  Uji Go: `privasi_test.go` (`TestSusunPrivasi`) memastikan tiap baris UI
  punya tipe whatsmeow dan hanya menawarkan nilai sah. **Verifikasi dua
  langkah tidak mungkin**: whatsmeow tidak punya API
  `SetTwoStepVerification`/2FA, jadi didokumentasikan sebagai batas.
  Masih ditunda dengan alasan di "Batas": video bulat/GIF, komunitas,
  pesan terjadwal, pulihkan manual, broadcast/label, multi-akun, balas
  cepat notifikasi.
- **Batch 7** — selesai: **pesan sistem grup**. `events.GroupInfo` yang
  membawa `Join`/`Leave`/`Promote`/`Demote` dicatat sebagai pesan
  `jenis = "sistem"` ("Budi menambahkan Andi", "Andi keluar", "Andi
  jadi admin") dan tampil sebagai pil di tengah percakapan, bukan
  gelembung. ID pesan diturunkan dari waktu+aksi+orang sehingga event
  yang diputar ulang tidak menghasilkan baris kembar; cuplikan daftar
  chat ikut diperbarui. Uji: `sistem_test.go` (`TestSimpanSistemGrup` —
  isi, jenis, dan anti-kembar).
- **Batch 8** — selesai: **pratinjau tautan** (tampilan). WhatsApp
  mengirim judul/deskripsi/URL kaya di `ExtendedTextMessage`; metadata itu
  disimpan sebagai satu kolom JSON `pesan.pratinjau` dan dirender sebagai
  kartu di bawah teks (ketuk → peramban). **Tidak** mengambil halaman web
  sendiri, jadi tidak ada risiko SSRF. Kalau isi pesan hanya tautan dan
  kartunya membawa URL yang sama, teks mentah tidak diulang. Gambar mini
  belum dibuat (butuh jalur unduh thumbnail terpisah). Uji:
  `pratinjau_test.go` (`TestPratinjauTautan`, `TestPratinjauKosong`) +
  migrasi kolom lewat `TestMigrasiSemuaKolomTambahan`.
- **Perbaikan (uji perangkat 1 Des)** — membuka grup **HMNM** melempar
  `IllegalArgumentException: Key ... was already used` dari `LazyColumn`.
  Sebabnya: satu pesan yang tersimpan di bawah DUA bentuk JID (nomor &
  LID) muncul dua kali dari `ambilPesanDariJids`, dan kunci barisnya hanya
  `id`. Sekarang baris ber-ID sama dibuang (`gabung.go`) dan kunci baris
  memakai `chatJid|id`. Uji: `kembar_test.go`
  (`TestPesanGabunganTanpaKembar`). Diverifikasi di perangkat: HMNM
  terbuka, pesan tampil, tanpa `FATAL EXCEPTION`.
- **Batch 9** — selesai: empat celah UX yang menonjol di klien
  referensi (wptui, zapfast, whatsie) tetapi belum ada di WhatsPett.
  Tidak ada dependensi baru dan tidak ada perubahan skema basis data.
  - **Format teks WhatsApp** di gelembung (`*tebal*`, `_miring_`,
    `~coret~`, `` `kode` ``, blok ```kode```), termasuk keterangan foto,
    kutipan balasan, dan pesan yang ditarik (tetap miring). Penanda yang
    tidak berpasangan atau berisi spasi di tepi dibiarkan apa adanya.
    Parser murni Kotlin di `FormatTeks.kt`; uji `FormatTeksTest` (8
    kasus: biasa, tebal/miring, coret/kode, blok kode, tanpa pasangan,
    spasi pembatal, gaya bertingkat, teks bercampur).
  - **Salin pesan** — menu **⋮** di bilah mode pilih. Satu atau banyak
    pesan disalin ke papan klip (urut waktu, satu baris per pesan).
    Ikon `content_copy` digambar sendiri di `Ikon.kt` karena app hanya
    memakai `material-icons-core`.
  - **Tandai belum dibaca** — tekan lama baris chat. Penanda **lokal**
    (`SharedPreferences("belum_dibaca_lokal")`): masuk saring "Belum
    dibaca", tampil sebagai lencana, dan dicabut saat chat dibuka.
    Sinkronisasi ke HP primer **tidak** diklaim; docs wptui pun mencatat
    batas yang sama.
  - **Penampil media penuh**: tombol **Simpan ke galeri** (MediaStore,
    Android 10+; di bawahnya diarahkan ke Bagikan) dan **Bagikan**
    (salin ke cache lalu `FileProvider` + pemilih Android, tanpa izin
    penyimpanan).
  Masih ditunda dengan alasan lama: video bulat/GIF, komunitas, pesan
  terjadwal, pulihkan manual, broadcast/label, multi-akun, notifikasi
  per pesan.
- **Batch 10 — selesai:** delapan fitur yang tersisa dari daftar tunda,
  tanpa dependensi baru. Semua diuji bangun: `go test ./...`,
  `:app:compileDebugKotlin`, `:app:testDebugUnitTest`, APK rilis.
  - **Video bulat (PTV) & GIF** — `ptvMessage` dan `VideoMessage` dengan
    `gifPlayback` dipetakan ke jenis `ptv`/`gif` di `petakanPesan`; sisi
    kirim memakai `waE2E.VideoMessage` (`kirim.go`). Durasi diisi dari
    `MediaMetadataRetriever`. Uji: `TestPetakanVideoBulat`,
    `TestPetakanGif`.
  - **Pesan terjadwal** — `bridge/Jadwal.kt` (JSON di SharedPreferences)
    + pemeriksa di dalam proses (`Whatspett.mulaiJadwal`, tiap 30 detik).
    Batas jujur: hanya hidup selama proses aplikasi hidup; bukan
    `AlarmManager`. Menu percakapan → "Jadwalkan pesan".
  - **Pulihkan cadangan manual** — `DaftarCadangan`/`MintaPulihkan` di
    `cadangan.go`; permintaan dititipkan lewat berkas `pulihkan.txt` dan
    dikerjakan `pulihkanPaksa` **sebelum** basis data dibuka. Pengguna
    harus menutup-buka aplikasi. Uji: `TestPulihkanManualMenimpaData`,
    `TestPulihkanPaksaTanpaPenanda`.
  - **Siarkan & label chat** — "Siarkan" memakai bilah pilih di daftar
    chat (kirim berurutan ke tiap JID); label disimpan lokal di
    `SharedPreferences("label_chat")`, tampil sebagai badge dan ikut
    dicari.
  - **Multi-akun** — satu folder data per akun (`filesDir`, atau
    `filesDir/akunN`); pref `akun`/`aktif`. Menukar akun menghentikan lalu
    menyalakan ulang mesin (`gantiAkun`). `LayananTetap` memakai
    `dataDirAktif`.
  - **Notifikasi pesan baru** — `Notifikasi.kt` (kanal `pesan`, RemoteInput
    balas lewat `PenerimaBalas`, ketuk membuka chat lewat
    `MainActivity`+`mintaBukaChat`). Chat terbuka & bisu tidak
    dinotifikasi. Izin `POST_NOTIFICATIONS` diminta saat mulai.
  - **Komunitas (baca saja)** — `komunitas.go`:
    `GetJoinedGroups` disaring `g.IsParent`, lalu `GetSubGroups`.
    whatsmeow belum bisa membuat/mengelola komunitas.
  Semua benar-benar selesai; tidak ada yang ditunda kecuali fitur yang
  memang mustahil di whatsmeow (panggilan, 2FA, status/story).

## Batch 11 - tag grup keluar (@sebutan)

Riset dulu, bukan menebak. Yang ditemukan dari proyek lain:

- `whatsmeow-node` (dokumentasi "Mentioning users"): tag dikirim sebagai
  `extendedTextMessage` dengan `contextInfo.mentionedJID` **dan** teks
  yang memuat `@<bagian-JID>`; nama tampilan tidak dikenali WhatsApp.
- `WhatsApp-MCP`: sama — "include `@number` in the message text for each
  mentioned user", ditambah `contextInfo.mentionedJid`.
- `GOWA` (go-whatsapp-web-multidevice): API-nya menerima `@nomor` di
  teks, lalu mengisi `ExtendedTextMessage.ContextInfo.MentionedJID`.
  Bukti bahwa bentuk nomor telepon diterima server, termasuk grup LID.
- `wptui`: tidak punya pemilih tag; jadi tidak ada contoh UI untuk
  ditiru (dan tidak perlu ditiru).

Yang dipasang di WhatsPett:

- **Saran tag saat mengetik** - di grup saja. Ketik `@` (atau `@bu`),
  muncul sampai enam anggota yang cocok, admin ditandai; mengetik
  langsung menyisipkan `@<nama> `. Daftar anggota dibaca dari basis data
  (`DaftarTagGrup`, tanpa jaringan) supaya muncul seketika; kalau basis
  data belum pernah terisi, ditarik sekali dari server lalu dibaca ulang.
- **Pengiriman** — `KirimTeks` memetakan `@<nama>` → `@<bagian-JID>`
  dan mengisi `MentionedJID`. Nama terpanjang diproses lebih dulu supaya
  "@Budi Santoso" tidak terpotong "@Budi". Tag yang teksnya sudah
  dihapus pengguna tidak ikut dikirim; anggota tanpa nama dicocokkan
  lewat nomornya. Suntingan pesan juga membawa `mentionedJID`.
- **Tampilan** — teks tersimpan tetap `@<nama>` (enak dibaca); jalur
  masuk sudah lama mengganti `@<nomor>` jadi nama.
- Uji: `TestSebutanKeluarNamaJadiNomor` (nama terpanjang, nomor sebagai
  nama, chat non-grup tidak berubah).
- **Bug yang ketahuan saat uji di perangkat:** menyisipkan `@nama`
  membuat ketikan berikutnya terselip di posisi lama ("@petrus" + "tes"
  jadi "@pettesrus"). Penyebabnya `BasicTextField` berbasis `String`:
  IME menyimpan posisi kursor lama. Kotak ketik sekarang memakai
  `TextFieldValue` dengan kursor dipindah ke ujung setiap kali teks
  diganti dari luar (sisip tag, emoji, atau saat menyunting pesan).
  Jalan yang sama juga membetulkan kursor saat menyunting pesan lama.
- Batas yang jujur: saran hanya untuk token `@...` di **ujung** teks
  (bukan kursor di tengah). Sorotan biru + ketuk pada `@nama`
  ditambahkan kemudian - lihat Batch 12.

### Batch 12 - Tag grup: nama, biru, dan bisa diketuk

Riset ulang protokol (dokumentasi whatsmeow-node, uji aldinokemal, diskusi
tulir #676) memastikan WhatsApp hanya mengenali tag dari **teks
`@<bagian-JID>`** ditambah **`contextInfo.mentionedJID`**. Nama tampilan
tidak dikenali server, dan tidak ada field terpisah "teks tampilan".

Artinya mengganti teks jadi `@Nama` saat disimpan aman untuk tampilan,
tetapi membuat sorotan/ketuk mustahil: setelah reload tidak ada lagi
tautan ke JID orangnya. Karena itu daftar orang yang di-tag kini ikut
disimpan.

Yang dipasang:

- **Simpan daftar sebutan** - kolom `pesan.sebutan` berisi JSON
  `[{jid,nama}]`. Diisi dari `rapikanSebutan` (jalur masuk) dan
  `sebutanDalamText` (jalur kirim), jadi tag tetap dikenali setelah
  aplikasi dibuka ulang.
- **Penambal pesan lama** - pesan yang tersimpan sebelum kolom ini ada
  masih memuat `@<nomor>`. Saat mulai, latar (`perbaikiSebutanLama`)
  mencocokkan nomornya ke nama tersimpan (`kontak` -> nama pengirim ->
  baris `chat`) dan menulis ulang teksnya beserta `sebutan`. Baris yang
  telanjur diganti nama oleh versi lama (teksnya sudah `@<nama>`, tanpa
  nomor) dicocokkan namanya ke anggota grup, nama terpanjang lebih dulu
  supaya "@Budi Santoso" tidak diklaim "@Budi". Baris yang namanya belum
  dikenal dibiarkan dan dicoba lagi pada start berikutnya. Setelah
  menambal, `OnUpdate` dipancarkan per chat supaya percakapan yang
  sedang terbuka langsung memuat ulang barisnya.
- **Sorot biru + ketuk** - `formatWhatsApp` menambahkan `LinkAnnotation`
  di atas `@<nama>`: warnanya beda untuk gelembung masuk (gelap) dan
  keluar (terang) supaya tetap kontras. Mengetuknya membuka lembar
  kecil berisi identitas orangnya dan tombol "Kirim pesan" ke obrolan
  pribadi.
- **Suntingan** menyimpan ulang `sebutan`, jadi tag pada pesan yang
  disunting tetap tersorot.
- Uji: `TestSebutanDigantiNama` (pasangan `{jid,nama}` tersimpan, dedup),
  `TestSebutanLamaDiperbaiki` (nomor -> nama lewat baris `chat`), dan
  `TestSebutanDariNama` (nama -> anggota grup, terpanjang menang).
- Batas: sorotan hanya untuk `@<nama>` di teks utama dan keterangan
  media; tag di dalam kutipan belum disorot.

### Batch 13 - Saluran dipisah dari daftar chat

Masalahnya: pesan saluran (`@newsletter`) masuk tabel `chat` seperti
percakapan biasa, jadi barisnya ikut tampil di "Semua" — sering sebagai
deretan angka, karena nama saluran tidak bisa diambil lewat jalur
`chatTanpaNama`.

Cara WhatsApp: kanal **tidak pernah dicampur** ke daftar chat pribadi.
Di aplikasi resmi kanal punya tab sendiri (Updates), dan uji beta 2026
memang menambahkan pil/filter khusus kanal di tab Chat, bukan
menyatukannya dengan obrolan pribadi.

Yang dipasang:

- Pil **Saluran** di baris saring, tepat setelah Favorit, dengan jumlah
  belum dibaca sendiri (`Saluran (n)`).
- Baris `@newsletter` **disaring keluar** dari Semua, Belum dibaca,
  Grup, dan Favorit; belum-dibacanya juga tidak lagi menambah angka di
  pil "Belum dibaca".
- Nama saluran disimpan saat `DaftarSaluran` membaca daftar langganan
  (waktu 0, jadi cuplikan pesan lama tidak tertimpa). Baris chat juga
  dibuat untuk kanal yang belum pernah mengirim pesan, supaya langsung
  muncul di pil.
- Kanal dibuka seperti percakapan biasa, tetapi **komposer diganti**
  tulisan "Saluran hanya bisa dibaca" dan balasan cepat dimatikan —
  kanal satu arah.
- Setelah daftar langganan dimuat, daftar chat dibaca ulang supaya pil
  langsung terisi.
- Batas: belum ada tombol berhenti mengikuti dari dalam aplikasi (masih
  lewat menu ⋮ -> Saluran), dan pesan kanal lama yang belum pernah
  tersimpan tidak diunduh otomatis saat dibuka.

### Batch 14 - Gulir percakapan tersendat

Keluhannya: saat riwayat digeser ke atas percakapan terasa
"macet-macet". Diukur dengan `dumpsys gfxinfo` setelah 12 kali geser
di grup HMNM: **median 24-25 ms** per frame (≈40 fps), persentil ke-99
**48-65 ms**, dan penanda "issue draw commands slow" hampir sama
banyak dengan frame tersendat — jadi bebannya di menggambar, bukan di
komposisi.

Empat penyebab yang terbukti, berikut perbaikannya:

1. **Latar digambar dua lintasan penuh layar tiap frame.** Foto lanskap
   (`latar.png`) diskala `Crop` lalu ditimpa gradasi gelap penuh layar:
   dua kali 1080x2400 piksel per frame. Kini keduanya dirangkai
   **sekali** jadi satu bitmap seukuran layar lalu tinggal di-blit 1:1.
   Ini pemotong terbesar: GPU 11 ms -> 7 ms.
2. **Tiap gelembung punya lapisan bayangan** (`shadowElevation = 1.dp`)
   di atas bentuk gelembung kustom. WhatsApp menggambar gelembung rata.
   Bayangan dibuang.
3. **Latar pita selebar layar selalu digambar** untuk setiap gelembung,
   walau alfanya 0. Sekarang hanya digambar saat terpilih atau baru
   disorot.
4. **Pencarian foto pengirim linier atas SELURUH kontak** untuk setiap
   gelembung, tiap kali digambar. Diganti peta nama -> berkas yang
   disusun sekali (O(1) per gelembung). Penanda "slow UI thread" turun
   dari 4-7 menjadi 1 per pengukuran.

Tambahan kecil: `contentType` pada daftar (pemisah hari vs gelembung)
supaya Compose tidak mencoba memakai ulang slot yang isinya beda, dan
`derivedStateOf` untuk tombol "gulir ke bawah".

Hasil ukur (12 geser, pengukuran berulang):

| Metrik | Sebelum | Sesudah |
| --- | --- | --- |
| Median | 24-25 ms | **17 ms** |
| Persentil 90 | 34-38 ms | 23-24 ms |
| Persentil 99 | 48-65 ms | 27-28 ms |
| GPU median | 11 ms | 7 ms |

Daftar chat (Beranda) juga ikut lancar: median 14 ms, persentil 99 18 ms.

### Batch 15 - Nama & tag di kutipan balasan

Keluhannya: pada balasan (kutipan), nama pengirim yang dikutip tampil
sebagai deretan angka (`269084063187040`) dan tag di dalam kutipan
tampil sebagai `@205415786758270`. Padahal di teks gelembung biasa
tag sudah tampil sebagai nama.

Dua sebab terpisah:

1. **JID berperangkat tidak cocok.** Pesan grup membawa pengirim
   `269084063187040:97@lid` (ada akhiran perangkat `:97`), sedangkan
   kutipan menyimpan `269084063187040@lid` tanpa akhiran itu. Peta
   nama/foto di UI memakai JID apa adanya, jadi pencarian pengirim
   yang dikutip selalu meleset dan jatuh ke `nomorRapi()` (angka).
   Perbaikannya: satu fungsi `tanpaPerangkat()` dipakai saat menyusun
   **dan** membaca peta nama/foto, sehingga kedua bentuk dianggap
   orang yang sama. Foto pengirim grup ikut terbetulkan.
2. **Kolom `balas_teks` tidak pernah dirapikan.** Penambal tag lama
   (`perbaikiSebutanLama`) hanya menyentuh kolom `teks`, dan
   pencariannya pun cuma melihat `teks like '%@%'`. Akibatnya balasan
   lama tetap menampilkan `@<nomor>` walau gelembungnya sudah bernama.
   Sekarang penambal juga memilih baris lewat `GLOB '*@[0-9]*'` pada
   `balas_teks` (hanya angka setelah `@`, jadi `@Nama` yang sudah rapi
   tidak diproses ulang) dan menulis hasilnya lewat `perbaruiBalas`.
   Tag di dalam kutipan sengaja **tidak** mengisi daftar `sebutan`:
   daftar itu dipakai menyorot tag di teks utama, sedangkan teks
   kutipan tidak bisa diketuk.

Satuan uji: `TestSebutanLamaDiKutipanDiperbaiki`. Terverifikasi di
perangkat: kutipan kini menampilkan "Merdi anak Syamsudin" dan
"@Raja anak Subekti", bukan angka.

### Batch 16 - Tab Status seperti WhatsApp

Keluhannya: tab Status hanya berupa daftar datar tanpa cincin, tanpa
penampil layar penuh, dan media status tidak pernah bisa diputar.

Penyebab utamanya ada di penyimpanan. Status dulu ditulis ke tabel
`status` tersendiri, lalu **dihapus** dari tabel `pesan` pada setiap
pembukaan basis data. Akibatnya bahan unduhan (`media_kunci`,
`direct_path`, `file_sha256`) hilang: status media tidak akan pernah
bisa diunduh, sama seperti bug stiker dulu.

Perbaikan:

1. **Status menumpang tabel `pesan`** dengan `chat_jid =
   'status@broadcast'`, tanpa membuat baris `chat`. Semua mesin media
   yang sudah ada (kunci unduhan, berkas lokal, MIME) langsung bekerja,
   sedangkan daftar percakapan tetap bersih karena `daftarChat` hanya
   membaca tabel `chat`. Migrasi lama yang memindahkan lalu menghapus
   baris status dibuang; sisanya hanya `delete from chat` untuk membuang
   baris semu versi lama.
2. **`status_dibaca`** ditambahkan ke `pesan` untuk membedakan pembaruan
   baru dan yang sudah ditonton. Status yang lewat 24 jam disaring saat
   dimuat dan disapu beserta berkas medianya saat aplikasi mulai.
3. **Media status diunduh otomatis** lewat `unduhDanSimpan` yang sama
   dengan pesan biasa, dan `perbaruiCuplikan` sengaja dilewati supaya
   status tidak pernah membuat baris chat.
4. **Pengirim**: `KirimStatusTeks`/`KirimStatusMedia` memakai
   `SendMessage(ctx, types.StatusBroadcastJID, …)`. whatsmeow menghitung
   daftar penerima sendiri, jadi tidak perlu `statusJidList` seperti di
   Baileys.
5. **Menonton**: `TandaiStatusDibaca` menulis tanda lokal lebih dulu
   (cincin langsung berubah) lalu mengirim `MarkRead` ke
   `status@broadcast` dengan pengirim sebagai argumen `sender`.
6. **UI**: tab Status bergaya WhatsApp — kartu "Status saya", bagian
   "Pembaruan terkini" (cincin gradasi) dan "Sudah dilihat" (cincin
   kelabu), penampil layar penuh dengan bilah progres tersegmen, ketuk
   kiri/kanan, tahan untuk jeda, geser bawah untuk menutup, serta dialog
   "Buat status" dengan pilihan warna dan gaya huruf.

Satuan uji: `TestStatusTersimpanTanpaBarisChat` mengunci tiga hal —
status tersimpan di `pesan`, tidak muncul di `daftarChat`, dan tersaring
setelah 24 jam.

### Batch 17 - Penampil status: balas, reaksi, simpan, hapus

Penampil status versi Batch 16 ternyata **tidak layar penuh**: ia
dirender di dalam slot konten tab, jadi masih terlihat bilah tab,
kepala aplikasi, dan latar kertas di bawahnya. Fiturnya pun cuma
"ketuk untuk pindah". Keluhan berikutnya: "masa ga full screen, terus
itu fitur fiturnya mana?"

Perbaikan:

1. **Penampil jadi `Dialog` sendiri** dengan
   `usePlatformDefaultWidth = false` + `decorFitsSystemWindows = false`,
   jadi menutupi seluruh layar termasuk bilah tab.
2. **Bilah sistem**: dialog selalu melaporkan inset nol, sehingga
   `statusBarsPadding()` tidak berefek dan kepala status tertimpa jam.
   Tinggi `status_bar_height`/`navigation_bar_height` dibaca langsung
   dari `Resources.getSystem()`, lalu dipakai sebagai padding.
   Bilah progres dan kepala (avatar, nama, waktu, ⋮, ✕) juga ternyata
   berada di dalam satu `Box` dan saling menumpuk; sekarang kepala
   digeser ke bawah bilah progres.
3. **Balas status** (`BalasStatus`): bukan pesan ke `status@broadcast`,
   melainkan DM biasa ke pengirim status dengan `ContextInfo`
   (`StanzaID`, `Participant`, `RemoteJID = status@broadcast`). Balasan
   ikut disimpan sebagai pesan di percakapan itu, jadi langsung terlihat.
4. **Reaksi cepat** (`ReaksiStatus`) lewat `BuildReaction` ke
   `status@broadcast` dengan pengirim sebagai `sender`.
5. **Hapus status sendiri** (`HapusStatus`) lewat `BuildRevoke`; baris
   `pesan` dan berkas medianya ikut dibuang.
6. **Menu ⋮**: simpan ke galeri (MediaStore, Android 10+), salin teks,
   hapus status (hanya milik sendiri), tutup.
7. **Warna teks status**: `ExtendedTextMessage.BackgroundArgb`/`Font`
   disimpan di `status_warna`/`status_font`, jadi status teks orang lain
   tampil dengan warna pilihannya sendiri, bukan gradasi bawaan.
8. **Durasi video** memakai `durasi` asli status, bukan 15 detik tetap.

### Batch 18 - Privasi diam-diam, geser tab, kamera dalam aplikasi

Keluhan batch ini semuanya soal "terasa bukan WhatsApp": nama kita ikut
tercatat di penonton status orang lain, lawan bicara melihat
"sedang mengetik...", centang biru terkirim begitu pesan dibaca, tab
harus diketuk, menu tekan-lama berupa sembulan, warna menu beda dari
tema, dan kamera masih aplikasi lain.

1. **Indikator mengetik bisa dimatikan.** Setelan lokal baru `ketikan`
   (`all`/`none`, bawaan `none`) disimpan di tabel kv `setelan`
   (`store.go`). `KirimKetik` langsung berhenti sebelum menyentuh
   klien. Barisnya muncul di dialog Privasi yang sudah ada, jadi tidak
   perlu layar baru.
2. **Centang biru tidak terkirim.** Saat setelan server
   `readreceipts = none`, `TandaiDibaca` menandai terbaca **lokal**
   saja lalu berhenti sebelum `MarkRead` — tanda biru tidak pernah
   sampai ke lawan. Centang yang **masuk** tidak disentuh, jadi status
   baca pesan kita tetap terlihat.
3. **Nama tidak muncul di penonton status orang lain.** `TandaiStatusDibaca`
   memakai aturan yang sama: cincin status berubah, tetapi `MarkRead`
   ke `status@broadcast` tidak dikirim.
4. **Geser untuk pindah tab.** Chat/Status/Panggilan dipindah ke dalam
   satu `HorizontalPager`; `settledPage` dan `tab` saling menyetel, jadi
   pil dan geseran selalu sinkron. Kontak & Saluran tetap di luar pager.
5. **Tekan lama = bilah aksi di atas.** Mode pilih sekarang dibuka
   langsung oleh tekan lama dan menampilkan bilah di atas daftar
   (✕, "N dipilih", arsip, hapus, ⋮), bukan `DropdownMenu` yang menutupi
   chat. Menu per-baris beserta dialog hapusnya dibuang.
6. **Semua menu turun memakai tema.** `MenuTema` membungkus
   `DropdownMenu` dengan latar `W_PadatNaik`, sudut 18dp, dan garis
   `W_KacaTepi`. Tujuh menu di layar utama ikut pindah ke sana.
7. **Kamera dalam aplikasi** (`ui/kamera/KameraCepat.kt`, CameraX 1.7.0):
   pratinjau penuh, strip galeri horizontal (thumbnail MediaStore +
   tombol buka galeri), pilihan Video/Foto/Catatan video, kilat, ganti
   kamera, ketuk = foto, **tahan = rekam video**, lingkar progres +
   timer. Pengganti jalur `ACTION_IMAGE_CAPTURE` yang lama.
8. **Video bulat (PTV)** dimulai dengan **menekan lama** tombol kamera
   di komposer; `PerekamBulat` langsung merekam kamera depan dalam
   lingkaran, ketuk = stop + kirim, lalu dikirim sebagai `ptv`.

### Batch 19 - Pesan instan, PTV ala WA, editor media, panel ekspresi

Sepuluh keluhan sekaligus, dengan tiga yang paling terasa: pesan baru
muncul setelah jaringan selesai, mengetuk thumbnail kamera langsung
mengirim (tanpa kesempatan memberi keterangan), dan nama di tab Status
memakai nama WhatsApp orang, bukan nama yang sudah kita simpan di kontak.

1. **Kirim instan (optimistic send)** di `kirim.go`. Dulu
   `KirimTeks`/`KirimMedia` menunggu `SendMessage` selesai baru
   menyimpan baris, jadi ada jeda kosong sebelum pesan tampil. Sekarang
   baris lokal disimpan lebih dulu dengan ID sementara dan `status = 0`
   (sedang dikirim), `emitUpdate` langsung dipanggil, lalu setelah
   jaringan selesai `gantiIDPesan` memindahkan baris (beserta reaksi dan
   media) ke ID asli dengan `status = 1`. Gagal kirim = `status = -1`
   (`tandaiGagalKirim`). Kalau ID asli ternyata sudah ada, baris lokal
   dibuang supaya tidak dobel.
2. **Nama status dari kontak.** `DaftarStatus` dulu hanya mencari nama
   bila `Nama` kosong, padahal `Nama` selalu terisi `PushName`. Sekarang
   status memakai `segarkanNamaPengirim` — peta nama yang sama dengan
   daftar chat (prioritas nama kustom > `nama_hp` > nama WhatsApp, cocok
   lewat `kunciKontak`). `namaKontak` juga ikut membaca `nama_hp`.
3. **Jeda status: lepas = lanjut, bukan keluar.** `detectTapGestures`
   dengan `onTap` tetap memicu navigasi setelah jari ditahan lalu
   dilepas. Navigasi (kiri/kanan/tutup) sekarang dipindah ke dalam
   `onPress` dan hanya jalan bila tahanan < 250 ms.
4. **Tab Pembaruan** (`ui/status/Pembaruan.kt`): judul "Pembaruan", baris
   kartu status mendatar (kartu "Tambah status" paling kiri, kartu orang
   dengan gambar status penuh + avatar bercincin + nama di bawah), lalu
   daftar Saluran dengan lencana hijau. Komponen daftar lama
   (`JudulBagian`, `CincinStatus`, `KartuStatusSaya`, `BarisStatus`)
   dibuang.
5. **Perekam bulat** (`ui/kamera/PerekamBulat.kt`) ditulis ulang:
   pratinjau lingkaran ±78% lebar layar, busur progres hijau 4dp, pil
   timer merah, bar bawah tong sampah / stop (kotak merah) / kirim
   (lingkaran hijau), tombol ganti kamera, 60 detik auto-stop, rekaman
   < 1 detik dibuang.
6. **Kamera tidak lagi mengirim langsung** (`ui/kamera/EditorMedia.kt`).
   Jepretan maupun thumbnail galeri membuka layar pratinjau penuh:
   ✕, simpan, HD, crop/rotate, stiker, teks (Aa), coret-coret, kunci
   sekali-lihat, kolom "Tambah keterangan", dan tombol kirim hijau.
   HD nonaktif = JPEG 1600px/80, aktif = resolusi penuh/95, ditulis ke
   `cacheDir` (berkas asli tidak ditimpa). Multi-pilih lewat grid 3
   kolom dengan centang bernomor dan "Kirim (N)".
7. **Panel ekspresi** (`ui/chat/PanelEkspresi.kt`): kolom cari yang
   meluas, pil Emoji/GIF/Stiker/+, grid emoji 8 kolom (~412 emoji, 7
   kelompok) dengan bilah kategori + jam (riwayat di
   `SharedPreferences("emoji_terakhir")`) + backspace, grid stiker 4
   kolom dengan kotak putus-putus "Buat stiker", grid GIF 3 kolom dari
   `filesDir/gif`. `LembarEmoji` lama dibuang.
8. **Sematkan kontak.** Kolom `kontak.disematkan` (migrasi ALTER TABLE
   aman), `SematkanKontak` + `POST /api/semat-kontak`, dan di UI kontak
   yang disemat tampil paling atas dengan ikon bintang; menu barisnya
   berubah jadi "Batalkan sematkan".
9. **Label tidak bisa dihapus.** `DialogTeks` kini punya aksi opsional
   `onHapus` (tombol merah di samping "Batal"), dan menu pilih memuat
   "Hapus label" yang langsung membersihkan label tanpa membuka dialog.
   Sebelumnya label hanya bisa dibersihkan dengan mengosongkan kolom,
   tetapi tombol Simpan mati saat kolom kosong — jadi label permanen.
10. **HD & sekali lihat** mengalir lewat `konteksJSON` (`hd`,
    `sekaliLihat`), jadi tanda tangan publik `KirimMedia` tidak berubah.
    `ViewOnce: true` dipasang pada `ImageMessage`/`VideoMessage`.

Satuan uji: `go/mobile/kirim_lokal_test.go` (9 uji murni, tanpa jaringan)
mengunci baris lokal tersimpan sebelum jaringan, pemindahan ID + media,
gagal = `-1`, bentrok ID tidak menggandakan baris, nama kontak menang
atas PushName, `nama_hp` terbaca lewat `kunciKontak`, dan semat di
puncak daftar.

## Keterbatasan yang diketahui

Celah yang **sengaja** belum ditutup, berikut alasannya (bukan bug
diam-diam):

- **Sematkan pesan**: hanya satu pin per chat. WhatsApp mengizinkan
  sampai tiga; skema `pin` kini satu kolom per chat, jadi banyak pin
  menuntut perubahan skema basis data.
- **Jembatan HTTP lokal** (`127.0.0.1:8770`) tanpa token. Hanya
  mendengarkan di loopback, tetapi aplikasi lain di perangkat yang sama
  bisa memanggilnya. Autentikasi token belum ada.
- **Status/story**: pencabutan (revoke) status orang lain belum
  ditangani, **daftar penonton** status kita sendiri belum bisa dibaca,
  dan status belum bisa diteruskan (forward) dari penampil.
- **Tautan di gelembung belum bisa diketuk** (belum ada linkify).
- **Kiriman teks bertautan** tidak menghasilkan kartu pratinjau tautan
  (thumbnail belum dibuat untuk tautan yang kita kirim).
- **HD untuk video** hanya berupa penanda: `hd` diteruskan ke Go dan
  tidak ada transkode ulang. Gambar benar-benar dikompres ulang
  (1600px/80 vs resolusi penuh/95). Transkode video di perangkat
  menuntut `MediaCodec` + muxer manual, jadi ditunda.
- **GIF tidak dibundel.** Panel GIF membaca `filesDir/gif` yang awalnya
  kosong; berkas .gif/.mp4 masuk ke sana dari "Pilih dari galeri".
- **Baris Saluran** belum punya stempel waktu karena JSON `Saluran`
  belum membawa kolom waktu; sisi kanan baris kosong sampai lencana
  belum-dibaca diisi dari daftar chat.