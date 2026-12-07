# WhatsPett — aplikasi Android (Kotlin + Go/whatsmeow)

Aplikasi Android mandiri untuk WhatsApp. **Backend (whatsmeow + SQLite) berada
di dalam APK** — tidak butuh Termux, tidak butuh Node.

```
┌────────────────────────────────────────────+
│  SATU APK                                  │
│  ├── Kotlin + Compose   → tampilan (UI)    │
│  └── Go + whatsmeow     → otak WhatsApp    │
│         (libgojni.so)     + SQLite         │
└────────────────────────────────────────────┘
```

## Pasang

Salin `WhatsPett.apk` (±57 MB, build arm64 terkini) ke HP, ketuk, izinkan
"instal dari sumber tidak dikenal". **Hanya arm64** (semua HP Android modern).

## Struktur

```
project 1.4 Whatspett/
├── WhatsPett.apk               APK rilis siap pasang
├── go/
│   ├── go.mod
│   └── mobile/
│       ├── bridge.go           jembatan whatsmeow (kejadian, kirim, media)
│       ├── store.go            SQLite: pesan, chat, reaksi, sekali-lihat
│       ├── store_lain.go       kontak, poll, anggota grup, sunting, cari
│       ├── kirim.go            kirim media/lokasi/kontak, teruskan, hapus
│       ├── kejadian.go         kejadian tambahan (tanda terima, poll, grup)
│       ├── grup.go             grup, profil, kontak, blokir, saluran
│       ├── api.go              endpoint /api/* untuk pemeriksaan dari laptop
│       ├── transplant.go       tanam sesi WhatsApp Web (akal-akalan 516)
│       ├── qrsrv.go            server QR/panel di 127.0.0.1:8770
│       ├── bridge_test.go      uji pemetaan, anti-tarik, sekali-lihat, generasi klien
│       ├── riwayat_test.go     uji penyerapan riwayat, media, pesan tak terbaca, migrasi
│       ├── fitur_test.go       uji fitur baru (poll, kontak, edit, media, migrasi)
│       └── transplant_test.go  uji sesi web: tolak yang rusak, simpan, tanda tangan
├── android/                    proyek Android (AGP 9, Kotlin 2.3, Compose)
│   └── app/
│       ├── libs/whatspett.aar  hasil `gomobile bind` (masuk ke APK)
│       ├── whatspett.keystore  kunci tanda tangan APK rilis
│       └── src/main/kotlin/com/whatspett/
│           ├── bridge/Whatspett.kt      penghubung ke Go + JSON
│           └── ui/main/MainScreen.kt    daftar chat, percakapan, sekali-lihat
└── alat/
    ├── bind-go.ps1             Go  -> whatspett.aar
    ├── build-apk.ps1           aar -> APK rilis -> WhatsPett.apk
    ├── qr-live.ps1             tampilkan QR di laptop (HP tetap memindai)
    └── pasang-apk.ps1          APK -> HP (USB, opsional)
```

## Menautkan WhatsApp (HP cuma satu)

HP tidak bisa memindai layarnya sendiri, jadi QR juga ditampilkan
**live di laptop**. Aplikasi menyalakan server kecil di HP; laptop
menyambungnya lewat USB:

```powershell
.\alat\qr-live.ps1               # buka http://localhost:8770 di peramban
```

Halaman itu meminta **token server** sekali (menunya di aplikasi:
**⋮ → Token server lokal → Salin**). Token acak per-instal ini wajib
karena loopback `127.0.0.1` juga bisa dihubungi aplikasi lain di HP;
tanpa token, siapa pun di perangkat bisa membaca seluruh percakapan.
Mau langsung masuk? `.\alat\qr-live.ps1 -Token <token>`.

Lalu di HP: WhatsApp → **Perangkat tertaut** → **Tautkan perangkat** →
pindai QR di layar laptop. Halaman itu memutar QR otomatis; begitu
tertaut, ia menampilkan status "Tertaut" dan nomornya.

**Dua jalur tautan** tersedia di halaman itu:

1. **QR** — pindai QR yang berputar otomatis (~20 detik per kode).
2. **Kode taut** — isi nomor WhatsApp, klik "Minta kode taut", lalu
   ketik 8 huruf (`ABCD-EFGH`) di HP: WhatsApp → Perangkat tertaut →
   **Tautkan dengan nomor telepon saja**. Kode berlaku ~160 detik,
   jadi buka menu di HP **dulu**, baru minta kode.

Kedua jalur memakai alur server yang berbeda, tapi keduanya kena
penolakan yang sama kalau akun masuk cohort ketat — lihat bagian
[`stream:error 516`](#kalau-tautan-ditolak-streamerror-516) di bawah.

## Cara membangun

```powershell
.\alat\bind-go.ps1               # (kalau kode Go berubah)
.\alat\build-apk.ps1             # hasil: WhatsPett.apk (rilis, arm64)
.\alat\pasang-apk.ps1            # opsional: pasang lewat USB
```

Skrip-skrip itu memuat lingkungan perkakas sendiri lewat `alat\env.ps1`.
Kalau folder perkakas (JDK, Android SDK, Go) tidak ada di
`D:\Project\perkakas`, setel dulu:

```powershell
$env:WHATSPETT_PERKAKAS = "D:\lokasi\perkakas"
```

## Fitur yang sudah jalan

**Inti (jangan diubah):**

- ✅ Tautkan lewat **QR** (perangkat tertaut WhatsApp)
- ✅ Tautkan lewat **kode 8 huruf** (link code) — jalur server terpisah dari QR
- ✅ **Riwayat pesan di SQLite** (tetap ada setelah app ditutup)
- ✅ **View-once (sekali lihat)** — isi disimpan dan bisa dibuka
  **berkali-kali**; isinya tidak pernah dibuang
- ✅ **Tahan pesan ditarik** — pesan orang lain yang ditarik pengirim tetap
  bisa dibaca (isi asli di kolom cadangan); tampilan tetap "telah dihapus"

**Pesan & media:**

- ✅ Teks, **gambar/video/audio/dokumen/stiker**, **lokasi**, **kartu kontak**
- ✅ **Pesan suara (PTT)** — rekam langsung dari komposer. Perekam memakai
  Opus di dalam OGG (format yang diminta WhatsApp); granula tiap page
  ditulis ulang supaya libopusfile di sisi penerima tidak menolak berkasnya.
  Kalau perangkat tidak punya encoder Opus, rekaman jatuh ke MPEG-4/AAC dan
  dikirim sebagai audio biasa (tetap bisa diputar)
- ✅ **Pemutar audio & video di dalam app** — voice note diputar langsung di
  gelembungnya (ketuk putar/jeda), gambar/video dibuka layar penuh
- ✅ **Balas** (kutipan), **teruskan**, **sunting pesan sendiri**
- ✅ **Hapus untuk semua** (hanya pesan sendiri)
- ✅ **Reaksi**, **bintang**, **arsip**, **bisu**, **hapus lokal**
- ✅ **Mode Pilih** ala WhatsApp: **tekan lama** pesan (di mana saja sebaris
  dengan gelembungnya) → bilah **ikon** di atas menggantikan kepala chat,
  deret emoji reaksi, **pilih banyak**, dan gelembung terpilih di-highlight
- ✅ **Simpan stiker**: ketuk sekali stiker yang diterima → "Simpan stiker";
  stiker tersimpan tersedia di **tab Stiker** di samping emoji
- ✅ **Centang berjenjang** (menunggu → terkirim → diterima → dibaca)
- ✅ **Indikator mengetik** dan **status online**
- ✅ **Polling** — buat, pilih, dan lihat hasil (suara dikunci ke teks pilihan
  lewat SHA-256, karena WhatsApp mengirim hash, bukan teks)
- ✅ **Pencarian pesan** — tidak pernah mengembalikan isi sekali lihat
- ✅ **Saring hasil pencarian** — Semua, Media (gambar/video/stiker),
  Tautan, Dokumen
- ✅ **Draf per percakapan** — teks yang belum dikirim diingat saat
  berpindah chat
- ✅ **Pembatas "Pesan belum dibaca"** — chat dibuka tepat di pesan
  pertama yang belum dibaca, plus tombol **gulir ke bawah**
- ✅ **Info pesan** — di grup, lihat siapa saja yang sudah membaca
  pesan yang kamu kirim
- ✅ **Sematkan pesan** — sematkan satu pesan per chat (spanduk di atas
  daftar, ketuk untuk melompat ke pesannya); berlaku untuk semua peserta
  grup lewat pesan sematan WhatsApp
- ✅ **Import paket stiker `.wastickers`** dan **buat stiker dari gambar**
  (potong persegi 512×512 WebP)
- ✅ **Ekspor chat** — seluruh percakapan jadi berkas teks yang bisa
  dibagikan; isi tahanan/sekali-lihat tetap mengikuti aturan tampilan
- ✅ **Pratinjau tautan** — pesan teks yang membawa kartu tautan (judul,
  deskripsi, URL) dari WhatsApp menampilkannya di bawah teks; ketuk untuk
  membuka di peramban. Metadata berasal dari server WhatsApp, jadi tidak
  ada halaman web yang diambil dari HP ini. Gambar mini belum ditampilkan
- ✅ **Format teks WhatsApp** di gelembung pesan: `*tebal*`, `_miring_`,
  `~coret~`, `` `kode` ``, dan blok ```kode``` dirender seperti aplikasi
  asli. Penanda tanpa pasangan atau yang berisi spasi di tepi dibiarkan
  mentah (jadi `2 * 3 * 4` tidak menebal)
- ✅ **Salin pesan** — mode pilih → menu **⋮** → **Salin**. Bisa satu pesan
  atau beberapa sekaligus (digabung per baris) ke papan klip
- ✅ **Penampil media** penuh untuk foto/video kini punya **Simpan ke
  galeri** (lewat MediaStore, Android 10+) dan **Bagikan** (lewat pemilih
  berbagi Android, tanpa izin penyimpanan)
- ✅ **Video bulat (PTV) dan GIF** — kirim dan terima. Video bulat dikirim
  sebagai `ptvMessage` dan diputar di dalam lingkaran; GIF WhatsApp
  sebenarnya berkas video tanpa suara, ditandai `gifPlayback`
- ✅ **Siarkan** — mode pilih di daftar chat → **Siarkan** → ketik sekali,
  terkirim ke semua chat yang dipilih. Pengiriman berurutan, bukan satu
  permintaan grup; tiap chat menerima pesan biasa
- ✅ **Pesan terjadwal** — menu percakapan → **Jadwalkan pesan**, isi teks
  dan berapa menit. Batas jujur: pengirimnya hidup di dalam proses aplikasi,
  jadi jadwal baru terkirim saat aplikasi/prosesnya hidup (dijaga
  `LayananTetap`); kalau proses dibunuh, pesan terkirim begitu aplikasi
  dibuka lagi

**Notifikasi & akun:**

- ✅ **Notifikasi pesan baru** — kanal Android, isi pesan, dan **balas
  langsung dari notifikasi** (RemoteInput). Chat yang sedang dibuka dan
  chat yang dibisukan tidak memunculkan notifikasi; ketuk notifikasi
  membuka percakapannya. Bisa dimatikan dari menu utama
- ✅ **Multi-akun** — tiap akun memakai folder data sendiri (satu folder =
  satu sesi WhatsApp/satu nomor). Menu utama → **Akun**: tambah, tukar,
  hapus. Menukar akun memuat ulang mesin dan layar
- ✅ **Label chat** — tekan lama baris chat → **Beri label**. Penanda lokal
  per chat (mis. "keluarga", "kerja"), tampil sebagai badge dan ikut
  dicari. WhatsApp menyimpannya lewat app-state; whatsmeow belum bisa
  menyamakannya, jadi label ini tidak ikut ke HP primer
- ✅ **Pemulihan cadangan manual** — menu **Penyimpanan** kini mendaftar
  salinan basis data yang ada; pilih satu untuk **Pulihkan**. Pemulihan
  sesungguhnya dikerjakan saat aplikasi dibuka ulang (menimpa basis data
  yang sedang terbuka tidak aman), jadi aplikasi meminta ditutup-buka

**Chat & daftar:**

- ✅ **Sematkan chat**, **hitung belum dibaca**, tandai dibaca
- ✅ **Tandai belum dibaca** — tekan lama baris chat → "Tandai belum
  dibaca". Penandanya **lokal** (disimpan di perangkat, muncul di saring
  "Belum dibaca", hilang begitu chat dibuka). WhatsApp asli
  menyinkronkannya lewat app-state; whatsmeow belum terbukti bisa, jadi
  fitur ini tidak menjanjikan ikut ke HP primer
- ✅ **Hapus chat** — tekan lama baris chat → "Hapus chat". Lokal saja:
  pesan dan medianya dibuang dari perangkat ini, percakapan di HP primer
  tidak terpengaruh
- ✅ **Pilih banyak chat** — tekan lama baris chat → "Pilih", lalu ketuk
  baris untuk memilih beberapa chat sekaligus dan hapus dalam satu proses
- ✅ **Foto profil** diunduh **per baris yang tampil** (lazy, tidak memblokir
  daftar) — untuk daftar chat maupun pengirim di grup

**Privasi:**

- ✅ **Blokir tangkapan layar** (`FLAG_SECURE`) — nyalakan/matikan dari menu
  utama; pilihannya diingat
- ✅ **Kunci aplikasi** — pakai PIN/pola perangkat bawaan Android
  (`KeyguardManager`), diminta saat aplikasi dibuka kembali. Kalau layar
  belum dikunci, fitur ini menolak diaktifkan agar pengguna tidak terkunci
- ✅ **Kunci chat** — tekan lama baris chat → "Kunci chat". Saat dibuka (atau
  saat membuka kuncinya) PIN/pola perangkat diminta. Lokal saja; kalau layar
  belum dikunci, tombolnya menolak dengan pesan
- ✅ **Privasi akun** — menu utama → "Privasi": terakhir dilihat, foto profil,
  status, tambah ke grup, centang dibaca, online, pesan, panggilan, stiker.
  Nilai dibaca dari server dan ditulis kembali lewat `SetPrivacySetting`
- ✅ **Penyimpanan** — menu menampilkan ukuran basis data, media, cadangan,
  dan cache; tombol hapus hanya menyentuh cache

**Grup:**

- ✅ Info grup (nama, deskripsi, anggota, admin, tautan undangan)
- ✅ **Buat grup**, **tambah/keluarkan anggota**, **naikkan/turunkan admin**
- ✅ Ubah nama & deskripsi, hanya-admin-bisa-kirim, hanya-admin-bisa-ubah-info
- ✅ **Keluar grup**, gabung lewat tautan undangan
- ✅ **Permintaan bergabung** — admin melihat daftar orang yang menunggu, lalu
  **Setujui** atau **Tolak**
- ✅ **Buat ulang tautan undangan** — tautan lama berhenti berlaku (admin),
  dengan konfirmasi lebih dulu
- ✅ **Pesan sistem grup** — anggota masuk/keluar dan naik/turun admin
  tercatat sebagai pil kecil di tengah percakapan (lokal, bukan pesan
  terkirim)

**Profil & kontak:**

- ✅ Profil sendiri (nama, status/about, foto)
- ✅ Buku alamat lokal + nama kustom, **cek nomor**, **blokir/buka blokir**
- ✅ Kontak digabung lintas bentuk JID (nomor, LID, bentuk berperangkat)
  supaya satu orang tidak tampil dua kali
- ✅ **Nama diselesaikan dua arah** (nomor↔LID): daftar chat, anggota grup,
  daftar blokir, dan indikator mengetik menampilkan nama, bukan angka JID.
  Nama kustom tidak pernah ditimpa; nama kosong diisi dari server paling
  sering sekali per jam per percakapan

**Saluran (newsletter):** lihat batas di bawah.

**Komunitas:** hanya-baca. whatsmeow bisa membaca grup induk dan subgrupnya
(`GetSubGroups`), tetapi belum bisa membuat atau mengelola komunitas. Menu
utama → **Komunitas** menampilkan struktur itu.

## Risiko yang perlu diketahui sebelum memakai

Aplikasi ini **bukan klien resmi** dan tidak berafiliasi dengan WhatsApp.

- **Ketentuan layanan.** Menautkan perangkat lewat pustaka pihak ketiga
  (whatsmeow) dan menyimpan isi pesan di luar aplikasi resmi melanggar
  Ketentuan Layanan WhatsApp. Akun **bisa dibatasi atau diblokir permanen**
  tanpa pemberitahuan. Nomor yang Anda pakai menanggung risiko itu.
- **Pesan yang ditarik tetap tersimpan.** Pesan yang ditarik pengirim
  (delete-for-everyone) masih bisa dibaca di aplikasi ini karena isi aslinya
  disimpan di kolom cadangan. Melihatnya tanpa memberi tahu lawan bicara
  adalah pilihan Anda, bukan fitur netral.
- **Media sekali lihat.** Foto/video view-once dapat dibuka berulang kali.
- **Salinan lokal.** Semua pesan, media, dan kontak tersimpan di basis data
  aplikasi pada HP ini (tanpa enkripsi tambahan dari aplikasi). Aktifkan
  kunci layar HP; berkas cadangan yang diekspor berisi data yang sama.
- **Repo publik.** Kode sumbernya terbuka, jadi siapa pun bisa membangun
  versi yang dimodifikasi. Jangan menyimpan berkas sesi (`auth/creds.json`,
  `*.keystore`) di repo — lihat `AGENTS.md`.

## Batas jujur (bukan bug aplikasi ini)

| Fitur | Status | Sebab |
|---|---|---|
| **Panggilan suara/video** | [x] tidak mungkin | whatsmeow tidak punya call stack sama sekali |
| **Verifikasi dua langkah (2FA)** | [x] tidak mungkin | whatsmeow tidak punya API `SetTwoStepVerification`; PIN dua langkah hanya bisa diatur dari HP primer |
| **Status/Story** | [x] tidak dibuat | jalur unggahnya berisiko dan tidak stabil di pustaka |
| **Saluran/Newsletter** | ⚠? terbatas | whatsmeow belum bisa mengurai balasan berformat "argo" (`newsletter.go`: `argo decoding is currently broken`). Tab Saluran menampilkan penjelasan, bukan galat mentah |
| **"100% seperti WhatsApp"** | [x] harfiah tidak mungkin | ini **perangkat tertaut**, bukan pengganti aplikasi utama. Beberapa hal memang hanya ada di HP primer |
| **Nama grup yang sudah ditinggalkan** | ⚠? tidak bisa | server menjawab `you're not participating in that group`; nama tidak pernah diterima, jadi barisnya tampil "Grup tanpa nama" |
| **Nama saluran** | ⚠? tidak bisa | jalur pengambilan nama saluran ikut rusak bersama pengurai "argo" di atas |
| **Dua baris chat untuk satu orang** | ⚠? bisa terjadi | WhatsApp mengganti LID akun; pesan lama tetap menempel di LID lama, dan whatsmeow tidak memberi cara memetakan LID lama ke nomor. Chat lama & baru tampil terpisah dengan nama sama |
| **Kontak tanpa nama** | sebagian | nomor yang tidak ada di buku telepon HP *dan* tidak pernah mengirim pesan memang tidak punya nama di sumber mana pun; WhatsApp juga hanya menampilkan nomornya |
| **Pesan terjadwal saat aplikasi mati** | ⚠? terbatas | pengirimnya berjalan di proses aplikasi; kalau proses dibunuh Android, jadwal yang jatuh tempo baru dikirim saat proses hidup lagi. Tidak memakai `AlarmManager`/WorkManager agar tidak menambah dependensi |
| **Label chat & "belum dibaca"** | ⚠? lokal | disimpan di perangkat ini saja; tidak disamakan ke HP primer karena app-state WhatsApp belum bisa ditulis whatsmeow |
| **Komunitas** | ⚠? hanya-baca | whatsmeow belum punya API membuat/mengelola komunitas; yang tampil hanya struktur grup induk + subgrup |
| **Multi-akun** | ⚠? manual | satu folder data = satu sesi; menukar akun memuat ulang mesin (dan kemungkinan diminta pindai QR untuk akun yang belum tertaut). Tidak ada notifikasi lintas-akun sekaligus |

Isi pesan sekali lihat dan pesan yang ditarik **sengaja tidak diubah** pada
pembaruan ini. Tidak ada fungsi baru yang menulis ke kolom `sekali_*`,
`cadangan_*`, `ditahan`, atau `dihapus`; `editPesan` justru menolak baris
`sekali_lihat = 1`, dan `TeruskanPesan` menolak pesan sekali lihat maupun
pesan yang sudah ditarik.

## Kalau riwayat tiba-tiba kosong

Pernah terjadi: `/diagnosa` melaporkan `jumlahChat: 0`, `jumlahPesan: 0`,
dan sesi transplant ikut hilang — padahal sebelumnya ada ratusan pesan.
Setelah ditelusuri lewat `logcat -b events`, penyebabnya **bukan** kode
aplikasi:

```
11:32:01 am_clear_app_data_caller: [27281,1000,com.whatspett.app]
```

`pid 27281` adalah `com.android.settings`. Artinya data aplikasi dihapus
lewat **Setelan Android → Penyimpanan & cache → Hapus data** (atau
`adb shell pm clear`). Aplikasi tidak bisa mencegahnya.

Dua pengaman sekarang dipasang (`go/mobile/cadangan.go`):

1. **Terlihat.** `GET /diagnosa` menyertakan blok `basisData` berisi path,
   ukuran berkas utama/`-wal`/`-shm`, dan catatan tegas kalau berkasnya
   memang tidak ada. Dulu "tabel kosong" dan "berkas hilang" sama-sama
   tampil sebagai angka `0` sehingga tidak bisa dibedakan.
2. **Tertolong.** Salinan basis data dibuat otomatis tiap 6 jam (maksimal
   5 salinan, `VACUUM INTO` supaya konsisten walau ada penulisan
   berjalan). Saat aplikasi mulai, kalau basis data utama **tidak ada**
   atau **0 chat dan 0 pesan**, salinan terbaru yang benar-benar berisi
   dipulihkan otomatis. Basis data yang masih berisi **tidak pernah**
   ditimpa.

Cadangan bisa diperiksa/dibuat manual:

```powershell
$T = "<token dari Setelan>"
curl.exe -s --noproxy "*" -H "X-Token: $T" http://127.0.0.1:8770/api/cadangan          # daftar
curl.exe -s --noproxy "*" -H "X-Token: $T" -X POST http://127.0.0.1:8770/api/cadangan  # buat sekarang
```

Kalau sesi transplant juga hilang, tanam ulang `wa-session.json` lewat
`POST /transplant` (halaman `http://127.0.0.1:8770`), lalu minta riwayat
dengan `POST /riwayat` (`jumlah=50`).

## Kenapa satu orang bisa muncul dua kali di daftar chat

WhatsApp kini memakai **dua bentuk alamat** untuk orang yang sama:

| Bentuk | Contoh |
|---|---|
| Nomor telepon | `6281000000005@s.whatsapp.net` |
| LID (identitas internal) | `100000000000006@lid` |

Pesan lama (dan pesan dari HP primer) memakai bentuk nomor; pesan baru makin
sering memakai LID. Karena kunci tabel `chat` adalah JID apa adanya, satu
orang berakhir dengan **dua baris percakapan** dan riwayat yang terbelah.

Perbaikannya ada di `go/mobile/gabung.go`:

1. **Tabel `pasangan_jid`** mencatat pasangan LID↔nomor. Sumbernya
   `SenderAlt`/`RecipientAlt` pada pesan dan riwayat masuk, ditambah peta LID
   milik whatsmeow untuk chat lama yang sudah terlanjur tersimpan.
2. **`daftarChat` mengelompokkan per orang**, bukan per JID mentah. Baris yang
   dipertahankan memakai **JID nomor telepon** (bentuk yang paling luas
   dikenali server); kalau tidak ada bentuk nomor, dipakai yang paling baru.
3. **Pesan tidak dipindahkan.** `ListMessages` membaca gabungan kedua JID dan
   mengurutkannya menurut waktu. `ChatJID` tiap pesan tetap JID asli tempat
   barisnya tersimpan, supaya bintang/reaksi/hapus/sekali-lihat tetap
   menemukan baris yang benar (`Store.jidPesan`).

Yang **tidak** berubah: logika sekali lihat dan tahan-tarik. Penggabungan
hanya membaca baris yang sudah ada; tidak ada pesan yang disalin, dihapus,
atau diubah. Uji di `gabung_test.go` mengunci janji ini.

Memeriksa hasilnya:

```powershell
$T = "<token dari Setelan>"
curl.exe -s --noproxy "*" -H "X-Token: $T" http://127.0.0.1:8770/api/chats
curl.exe -s --noproxy "*" -H "X-Token: $T" http://127.0.0.1:8770/diagnosa   # lihat jumlahPasangan
```

Kalau `jumlahPasangan` naik sementara `jumlahChat` turun, penggabungan bekerja.
Pasangan yang belum diketahui **tidak** ditebak: lebih baik satu orang tampil
dua kali daripada dua orang berbeda tersatukan.

## Kenapa nama kontak berbeda dari WhatsApp asli

WhatsApp menampilkan nama kontak dari **buku telepon HP**, bukan dari nama
yang dipilih pemilik akun (push name). Contoh nyata:

| Sumber | Nilai |
|---|---|
| Buku telepon HP | `Budi Santoso` |
| Push name WhatsApp | `Budi S.` |

WhatsApp asli menampilkan **`Budi Santoso`**. WhatsPett dulu hanya tahu
push name, karena aplikasi ini tidak punya izin membaca buku telepon —
akibatnya namanya tampil `Budi S.` dan terlihat "beda".

Sejak perbaikan ini WhatsPett meminta izin `READ_CONTACTS` sekali (opsional),
membaca buku telepon, lalu mencocokkan nomornya dengan JID WhatsApp yang
sudah dikenal. Hasilnya tersimpan di kolom `kontak.nama_hp`, yang **menang**
atas nama dari WhatsApp — persis urutan prioritas yang dipakai WhatsApp.

Urutan prioritas nama, dari yang paling kuat:

1. Nama yang Anda ketik sendiri di WhatsPett (`kontak.kustom = 1`)
2. Nama dari buku telepon HP (`kontak.nama_hp`)
3. Nama dari WhatsApp: buku alamat, lalu push name (`kontak.nama`)

Menolak izin kontak **tidak merusak apa pun**: aplikasi tetap jalan dan
memakai nama dari WhatsApp saja. Yang hilang hanya kecocokan dengan buku
telepon.

### Bug yang mendahului ini: nomor tersamar

Sebelumnya ada bug yang membuat nama asli **hilang** dan diganti deretan
titik. Penyebabnya: WhatsApp mengirim atribut `display_name` di daftar
anggota grup berisi **nomor tersamar** (`+62∙∙∙∙∙∙∙∙∙23`), dan whatsmeow
menamai field itu `DisplayName` — terdengar seperti nama tampilan, padahal
dokumentasinya menyebutnya _"obfuscated phone number"_. Kode lama
memakainya sebagai nama utama lalu menulisnya ke tabel `kontak`, sehingga
setiap kali info grup dimuat, nama asli tertimpa. Terukur: 2.559 dari 2.591
kontak berisi nomor tersamar, dan 5 nama asli hilang dalam ~2 menit.

Perbaikannya berlapis:

- `simpanAnggotaGrup` tidak lagi memakai `DisplayName` sebagai nama. Nilai
  itu hanya dipakai untuk tampilan daftar anggota bila tidak ada sumber lain,
  dan **tidak pernah** ditulis ke tabel `kontak`.
- `simpanKontak` menolak nama yang berbentuk nomor tersamar.
- `bersihkanNamaSamar` membuang nomor tersamar yang terlanjur tersimpan,
  saat basis data dibuka. Baris `kustom = 1` tidak pernah disentuh.

Nama asli yang dulu tertimpa tidak kembali sendiri (barisnya sudah kosong).
Untuk memulihkannya, impor buku telepon dijalankan sekali setelah izin
diberikan; nama yang memang ada di HP langsung terisi lagi.

### Satu orang tampil dua kali di tab Kontak

WhatsApp memakai dua bentuk alamat untuk orang yang sama: nomor telepon
(`6281000000004@s.whatsapp.net`) dan LID (`100000000000002@lid`). Tabel
`kontak` bisa berisi keduanya, dan karena itu buku alamat menampilkan satu
orang **dua kali** — mis. "sari" muncul sebagai nomor *dan* sebagai deretan
angka LID. Terukur di perangkat ini: 87 baris LID, 80 nama tampil ganda.

Perbaikannya memakai peta pasangan yang **sudah ada** untuk daftar chat
(`pasangan_jid`, lihat bagian penggabungan percakapan di atas):

- `daftarKontak` mengelompokkan baris per **orang**, bukan per JID, lalu
  memilih bentuk nomor telepon sebagai JID yang ditampilkan.
- Nama dipilih menurut peringkat sumber (kustom > buku telepon > WhatsApp),
  bukan menurut urutan baris dari SQL. Tanpa peringkat, push name dari baris
  LID bisa menimpa nama buku telepon (`Budi Santoso` menjadi `Budi S.`).
- Nama yang isinya hanya tanda baca (`.` atau `?`) tetap disimpan, tetapi
  **tidak boleh menang** saat penggabungan (`namaBerguna`).
- Blokir dan foto ikut bergabung: blokir berlaku untuk orangnya.
- `selaraskanPasanganKontak` melengkapi pasangan untuk baris buku alamat yang
  **belum pernah dipakai mengobrol**. Sebelumnya pasangan hanya dicari untuk
  JID yang punya baris di tabel `chat`, jadi orang yang ada di buku alamat
  tetapi belum pernah bertukar pesan tidak pernah punya pasangan.

Penggabungan **tidak** menebak dari kemiripan nama: dua orang berbeda yang
kebetulan bernama sama tetap dua baris. Hasil terukur di perangkat:

| Ukuran | Sebelum | Sesudah |
|---|---|---|
| Total baris | 1.417 | 1.330 |
| Baris LID | 87 | 0 |
| Baris nomor telepon | 1.330 | **1.330** (tidak berubah) |
| Nama tampil >1 kali | 80 | 2 (`dodi`, `gita` — memang orang berbeda) |
| Nama yang berubah karena penggabungan | — | **0** |

### Nama di gelembung grup berbeda dari info grup

**Gejala.** Di info grup namanya benar (`Budi Santoso`), tetapi di
gelembung pesan tampil nama lain (`Budi S.`), atau `?`/`.` sama sekali.

**Penyebab.** Dua jalur yang berbeda mengambil nama dari sumber berbeda:

| Tempat | Sumber nama |
|---|---|
| Info grup | `namaTerbaik` → tabel `kontak` → **buku telepon HP** |
| Gelembung pesan | `pesan.pengirim_nama`, diisi `v.Info.PushName` saat pesan masuk → **username WhatsApp** |

Nama pengirim disimpan **pada saat pesan diterima** dan tidak pernah
diperbarui lagi. Jadi orang yang kemudian disimpan ke buku telepon tetap
tampil dengan push name lamanya di gelembung. Terukur di perangkat ini,
grup `Grup Uji B`: 0 dari 5 pesan cocok dengan info grup.

**Perbaikan.** Nama pengirim pada daftar pesan disegarkan setiap kali
pesan dibaca (`segarkanNamaPengirim`, berkas `nama_pengirim.go`), memakai
urutan prioritas yang sama dengan buku alamat:

1. nama kustom (`kontak.kustom = 1`)
2. nama buku telepon HP (`kontak.nama_hp`)
3. nama WhatsApp (`kontak.nama`)

Pencocokan dilakukan per **orang**, bukan per JID: pesan grup dikirim
dengan LID, sedangkan nama buku telepon tersimpan pada baris nomor
telepon, jadi `pasangan_jid` dipakai untuk menyambungkannya. Nama yang
isinya hanya tanda baca (`.` atau `?`) tidak menimpa nama yang berguna.

Perbaikan ini **hanya mengubah field tampilan di memori** — tidak ada
pesan yang disalin, ditulis ulang, atau dihapus, dan kolom `sekali_*`,
`cadangan_*`, `ditahan` tidak pernah disentuh. Uji di
`nama_pengirim_test.go` mengunci janji itu.

Hasil terukur setelah perbaikan:

| Grup | Sebelum | Sesudah |
|---|---|---|
| Grup Uji B | `Siti Aminah`, `ㅇ`, `Budi S.` | `dr. Citra`, `Timmy`, `Budi Santoso` |
| Grup Uji C | `.` (4×) | `andi` (4×) |
| Grup Uji A | `Budi S.`, `.` | `Budi Santoso`, `andi` |

### Judul chat masih memakai nama lama

**Gejala.** Chat `10000000000001@lid` berjudul `Bot`, padahal WhatsApp asli
dan buku telepon HP menampilkan `Bot Saya`.

**Penyebab.** Judul percakapan dibaca dari tabel `chat` (kolom `nama`),
yang diisi `namaChatUntuk(p)` → `v.Info.PushName` **saat pesan masuk**.
Nama itu tidak pernah diperbarui lagi. `segarkanNamaChat()` hanya
dipanggil sekali setelah impor buku telepon, jadi judul yang sudah
terlanjur basi tetap basi selamanya.

**Perbaikan.** `segarkanNamaChatDaftar` (berkas `nama_pengirim.go`)
dipanggil setiap kali `ListChats` membaca daftar chat, memakai urutan
prioritas yang sama dengan gelembung pesan. Aturan yang dijaga:

- nama kustom yang diketik pengguna (`chat.nama_kustom`) **tidak pernah**
  ditimpa;
- judul grup tidak disentuh (nama grup bukan nama orang);
- nama tanpa huruf/angka (`.` / `?`) tidak menimpa judul yang berguna;
- hanya field tampilan di memori yang berubah — **tidak ada** `UPDATE`
  ke basis data, sehingga penanda pesan tidak tersentuh.

Hasil terukur: `10000000000001@lid` → `Bot` menjadi **`Bot Saya`**, baik
di daftar chat maupun di judul dalam percakapan.

### Gelembung pesan yang ditarik pengirim tampak aneh

**Gejala.** Gelembung foto berisi penanda "Pesan ditarik pengirim — isi
disimpan" yang **meluber keluar** gelembung, menutupi foto.

**Penyebab.** Di jalur foto, `IsiPesan` dipanggil di dalam `Box` yang
hanya selebar gambarnya. Penanda "ditarik pengirim" adalah **anak kedua**
`Box` itu, sehingga `Box` melebar mengikuti teks penanda (terukur 492 px,
sementara gambarnya 334 px). Teks penanda lalu menumpuk di atas foto dan
keluar dari batas gelembung.

**Perbaikan.** Penanda digambar sebagai lapisan dengan `matchParentSize()`
di dalam gambar — ia tidak ikut menentukan lebar `Box`, jadi lebarnya
selalu selebar gambar. Rupa barunya: ikon + teks putih di atas gradasi
gelap tipis di bagian atas foto, dua baris maksimum dengan elipsis.
`IsiPesan` menerima parameter `tanpaPenanda` supaya penandanya tidak
digambar dua kali.

### Label "tersimpan lokal" di judul percakapan

Label itu dulu muncul untuk setiap chat perorangan dan menyesatkan —
seolah percakapannya bukan dengan orang sungguhan. Sekarang baris status
di bawah judul hanya diisi bila ada isinya (`online`, `sedang mengetik…`,
`grup`); untuk chat perorangan yang tidak diketahui statusnya, baris itu
dikosongkan seperti WhatsApp.

### Chat kosong saat dibuka, isinya muncul setelah keluar-masuk

**Gejala.** Kadang percakapan terbuka dalam keadaan kosong ("Belum ada
pesan"), padahal sebelumnya berisi. Keluar lalu masuk lagi membuat
isinya muncul. Tidak selalu terjadi, jadi sulit ditangkap.

**Penyebab.** Ini balapan antar-coroutine di `Whatspett.kt`, bukan data
yang hilang. Urutannya:

```
1. pesan baru masuk  -> onUpdate -> segarkan() mulai memuat
2. pengguna membuka chat -> buka() mengosongkan daftar pesan
3. muatPesan() selesai -> isi percakapan tampil
4. segarkan() yang lama selesai -> menulis pesan = [] dari cuplikan
   keadaan yang diambil SEBELUM langkah 2  -> LAYAR KOSONG
```

Penyebab utamanya: `segarkan()` menyalin `_keadaan.value` di awal, lalu
menulis kembali `pesan` dari salinan itu setelah pemanggilan Go selesai.
Salinan tersebut sudah basi, sehingga hasil pemuatan yang lebih baru
tertimpa daftar kosong. Keluar-masuk chat memicu pemuatan baru, jadi
isinya muncul lagi.

Ada dua jalur tambahan yang memperparah:

- `muatPesan` memakai `getOrDefault(emptyList())` — galat sesaat dari
  basis data (sibuk, satu koneksi dipakai bergantian) tampil sebagai
  "percakapan kosong", bukan sebagai galat.
- Dua pemuatan bisa berjalan bersamaan dan selesai tidak berurutan,
  sehingga yang lebih lama menimpa yang lebih baru.

**Perbaikan.**

1. `segarkan()` **tidak lagi menulis `pesan`**. Ia hanya menulis daftar
   chat, lalu meminta `muatPesan()` memuat isi percakapan.
2. `muatPesan()` dijaga `PenjagaMuat` (berkas `PenjagaMuat.kt`): hasil
   yang nomornya lebih kecil dari hasil yang sudah dipakai ditolak,
   sehingga hasil lama tidak bisa menimpa hasil baru. Pemisahan
   `diminta` dan `terpakai` penting — kalau disatukan, satu permintaan
   yang gagal akan membuang hasil lain yang sebenarnya berhasil.
3. Galat baca **tidak** lagi dianggap "kosong": isi yang sudah tampil
   dipertahankan dan galatnya dilaporkan. Ada satu percobaan ulang
   otomatis (jeda 250 ms) untuk kegagalan sesaat.
4. Semua penulisan keadaan memakai `_keadaan.update { }` sehingga tidak
   ada lagi pola baca-ubah-tulis yang bisa saling menimpa.
5. Membuka chat yang **sama** tidak mengosongkan isi yang sudah tampil.
6. UI membedakan **"Memuat pesan…"** dari **"Belum ada pesan"** lewat
   `Keadaan.memuatPesan`.

Uji: `android/app/src/test/kotlin/com/whatspett/bridge/PenjagaMuatTest.kt`
(7 uji) mengunci skenario balapan di atas, termasuk skenario lengkap
yang meniru bug di perangkat.

### Berkas terkait
- `go/mobile/store_lain.go` — `namaTersamar`, `namaBerguna`,
  `bersihkanNamaSamar`, `simpanNamaBukuTelepon`, `simpanKontak`,
  `daftarKontak`, `kunciKontak`
- `go/mobile/gabung.go` — `petaPasangan`, `selaraskanPasanganKontak`
- `go/mobile/nama_pengirim.go` — `namaTerkuat`, `petaNamaOrang`,
  `segarkanNamaPengirim` (nama gelembung = nama info grup),
  `segarkanNamaChatDaftar` (judul chat = nama buku telepon)
- `go/mobile/kejadian.go` — `simpanAnggotaGrup` (sumber bug lama)
- `go/mobile/sinkron_nama.go` — `SinkronKontak`, `imporNamaDariStoreWA`
- `go/mobile/buku_telepon_test.go`, `go/mobile/nama_test.go`,
  `go/mobile/kontak_gabung_test.go`, `go/mobile/nama_pengirim_test.go`,
  `go/mobile/judul_chat_test.go` — 40 uji
- `android/.../bridge/Whatspett.kt` — `imporBukuTelepon`, `bacaBukuTelepon`
- `android/.../bridge/Whatspett.kt` — `buka`, `muatPesan`, `segarkan`
  (pemuatan pesan tahan balapan)
- `android/.../bridge/PenjagaMuat.kt` + `PenjagaMuatTest.kt` — 7 uji
  urutan pemuatan pesan

## Kenapa stiker dan foto tampil "belum terunduh"

Gejalanya: di chat, sebagian stiker dan foto tampil sebagai kotak
"Stiker belum terunduh" / "Foto belum terunduh", dan tidak ada cara
mengambilnya. Koneksi sehat, pesan lain normal.

### Penyebab: kunci unduhannya dibuang

Media masuk lewat dua jalan, dan keduanya berbeda perlakuan:

1. **Pesan langsung** (`events.Message`) — diunduh seketika di latar,
   jadi gelembungnya langsung berisi gambar.
2. **Riwayat** (`history sync`) — **sengaja TIDAK diunduh**. Satu
   potongan riwayat bisa berisi ratusan berkas; mengunduh semuanya
   sekaligus menghabiskan kuota pengguna. Barisnya hanya dicatat
   keterangannya (jenis, MIME, ukuran).

Masalahnya ada di jalan (2). Untuk meminta berkas ke server WhatsApp,
kita butuh empat nilai dari pesan aslinya:

| Nilai | Field protobuf |
|---|---|
| jalur langsung | `direct_path` |
| kunci media | `media_key` |
| hash berkas | `file_sha256` |
| hash berkas terenkripsi | `file_enc_sha256` |

Keempatnya **tidak pernah disimpan**. `petakanPesan` hanya mengisi
jenis/MIME/ukuran, lalu `simpanMediaInfo` menulis ketiga kolom itu
saja. Jadi media dari riwayat **bukan gagal diunduh — memang tidak
punya bahan untuk diunduh**. Tidak ada jalan keluarnya sama sekali:
tidak ada method di `Bridge`, tidak ada endpoint, dan UI hanya
menampilkan teks mati.

Ini juga menjelaskan kenapa stiker yang saya kirim sendiri ikut
terkena: pesan itu masuk lewat riwayat, bukan lewat jalur kirim.

### Perbaikan

Tiga lapis, semuanya di berkas terpisah supaya logika sekali-lihat
dan tahan-tarik tidak tersentuh:

1. **Simpan bahannya.** Empat kolom baru di tabel `pesan`
   (`media_path`, `media_kunci`, `media_sha`, `media_enc_sha`).
   `pesanMasuk.kunci` diisi `petakanPesan` lewat `kunciDari`, dan
   `simpanMediaInfo` menulisnya dengan `coalesce` — kunci yang sudah
   ada **tidak ditimpa** riwayat yang lebih tua.
2. **Unduh saat diminta.** `UnduhMedia` memakai
   `DownloadMediaWithPath`. Stiker dipetakan ke `MediaImage`, karena
   di protokol WhatsApp stiker memang media gambar (WebP).
3. **Beri jalan di UI.** Gelembung yang belum berisi menampilkan
   kartu "Unduh Foto/Stiker/Video" berisi ukuran berkas. Saat ditekan
   berubah jadi "Mengunduh…", lalu gambarnya muncul.

Media dari riwayat **tetap tidak diunduh otomatis** — penghematan
kuota yang lama tidak diubah.

### Baris lama: dipulihkan, bukan diubah

Baris yang tersimpan sebelum perbaikan ini tidak punya kunci, dan
tidak bisa "dikarang". Dua jalan dicoba berurutan saat tombol Unduh
ditekan:

1. `BuildUnavailableMessageRequest` — minta HP primer mengirim ulang
   pesan itu (`PLACEHOLDER_MESSAGE_RESEND`);
2. kalau HP primer diam (biasa terjadi kalau pesannya dulu berhasil
   didekripsi, hanya kuncinya tidak tersimpan),
   `BuildHistorySyncRequest` — minta potongan **riwayat** yang
   memuatnya. Riwayat datang lagi lewat `serapRiwayat`, yang sekarang
   ikut menyimpan kunci.

Jalur (2) butuh titik jangkar: `BuildHistorySyncRequest` meminta pesan
**sebelum** jangkar, jadi jangkarnya harus pesan yang lebih baru dari
yang dicari. `jangkarRiwayat` mencari pesan tepat sesudahnya. Kalau
pesan yang dicari adalah yang terbaru, jalur ini tidak tersedia.

### Satu orang, beberapa JID

Satu orang bisa punya pesan tersimpan di beberapa JID (nomor telepon
dan LID-nya), sedangkan UI mengirim JID percakapan yang tampil. Dulu
`kunciMediaTersimpan`, `pengirimPesan`, dan `jangkarRiwayat` hanya
mencari di JID yang dikirim — sehingga media yang ada di pasangannya
dilaporkan "tidak ditemukan". Sekarang ketiganya menelusuri
`jidGabungan`, dan `setMedia` menulis ke JID baris yang sebenarnya
lewat `jidPesan`.

### Hasil di perangkat

- Stiker di chat "Rudi Hartono" (`ACCCA3B1…` 22.864 byte dari
  Rudi, `AC37ABCA…` 558.530 byte dari saya) berhasil diunduh dan
  tampil sebagai gambar. Keduanya cocok persis dengan ukuran yang
  tercatat.
- Tombol unduh di layar bekerja: kartu "Unduh Foto — 25 KB" →
  "Mengunduh…" → foto muncul.
- Stiker yang ikut tersinkron dari permintaan riwayat baru juga
  langsung bisa diunduh (`AC35400D…` 96.238 byte,
  `ACE4A626…` 43.550 byte) — bukti jalur riwayat kini menyimpan kunci.
- Sisa 18 media tertunda semuanya di chat "pengguna" (percakapan dengan
  diri sendiri); HP primer tidak menjawab permintaan kirim ulang
  untuk chat itu.

### Endpoint baru

| Endpoint | Metode | Guna |
|---|---|---|
| `/api/unduh-media` | POST | unduh satu media (`chat`, `id`) |
| `/api/media-tertunda` | GET | hitung media yang belum berberkas, per jenis |

### Berkas terkait
- `go/mobile/media_unduh.go` — `mediaKunci`, `kunciDari`,
  `jenisMediaWhatsmeow`, `kunciMediaTersimpan`, `pengirimPesan`,
  `jangkarRiwayat`, `mintaUlangMedia`, `mintaRiwayatUlang`,
  `UnduhMedia`, `MediaTertunda`
- `go/mobile/media_unduh_test.go` — 11 uji (kunci tersimpan, tidak
  menimpa, pencarian lintas JID, arah jangkar riwayat)
- `go/mobile/store.go` — kolom `media_path`/`media_kunci`/`media_sha`/
  `media_enc_sha`, `simpanMediaInfo`, `kosongJadiNil`
- `go/mobile/bridge.go` — `pesanMasuk.kunci`, `petakanPesan`,
  `simpan`, jalur `serapRiwayat`, jalur resend view-once
- `go/mobile/api.go` — `apiUnduhMedia`, `apiMediaTertunda`
- `android/.../bridge/Whatspett.kt` — `Keadaan.unduhMedia`,
  `unduhMedia`
- `android/.../ui/main/MainScreen.kt` — `TombolUnduhMedia`, cabang
  stiker/gambar/video di `IsiPesan`

## Kenapa nama pengirim di atas foto terpotong

**Gejala.** Di grup, nama pengirim pada gelembung **foto** dan **stiker**
kehilangan huruf pertamanya. "Andi Wijaya" tampil **"ndi
Wijaya"**, "Siti Aminah" tampil **"iti
Aminah"**. Tepi kiri gambarnya juga ikut terpotong sedikit. Gelembung
**teks** tidak kena sama sekali.

**Penyebab.** Bukan data. Nama di basis data benar
(`'Andi Wijaya'`). Masalahnya di bentuk gelembung:

- `BentukGelembung` menggambar ekor (beak) di kiri-bawah dan menyisakan
  **7dp** di tepi kiri untuk ruang ekor itu.
- Padding isi gelembung media justru lebih rapat: `fotoMedia` **3dp**,
  `stiker` **4dp**, `bingkaiMedia` **6dp**.
- Isi yang lebih rapat dari 7dp otomatis **terpotong** oleh `Outline`
  bentuk gelembung. Karena nama digambar paling atas, huruf pertamanya
  yang jadi korban.
- Gelembung teks aman karena padding kirinya **22dp**.

Jadi ini murni geometri: ruang yang disediakan bentuk lebih lebar
daripada jarak isi ke tepi.

**Perbaikan.** `BentukGelembung` diberi parameter `ekor: Boolean = true`.
Gelembung **media** memakai `ekor = false`:

```kotlin
val bentuk = remember(sendiri, stiker, fotoMedia, bingkaiMedia) {
    BentukGelembung(
        masuk = !sendiri,
        ekor = !(stiker || fotoMedia || bingkaiMedia),
    )
}
```

Tanpa ekor, gelembung media memakai sudut bulat penuh yang lebih kecil
(**8dp**, bukan 16/24dp) supaya lengkung sudutnya tidak ikut memakan
huruf pertama nama di pojok kiri-atas. Gelembung teks tetap memakai ekor
seperti WhatsApp.

**Hasil di perangkat.** Grup Grup Uji A, 29 Nov 21:22: nama "Andi anak
Wijaya" di atas foto minion dan "Siti Aminah" di atas
stiker tampil **utuh**, tepi kiri media tidak terpotong, dan gelembung
teks biasa tidak berubah.

**Berkas terkait.**
- `android/.../ui/main/MainScreen.kt` — `BentukGelembung` (parameter
  `ekor`, sudut 8dp), `Gelembung` (perhitungan `bentuk`)

## Keamanan data di perangkat

- **Token server lokal.** Semua rute `127.0.0.1:8770` (termasuk `/` dan
  `/qr.png`) wajib membawa token acak yang dibuat sekali per instal dan
  disimpan di `server.token` (0600). Tanpa token, aplikasi lain di HP
  tidak bisa membaca percakapan lewat loopback.
- **Kunci API asisten AI tidak disimpan polos.** Salinan permanennya
  dienkripsi AES-GCM dengan kunci Android Keystore
  (`android/.../bridge/Rahasia.kt`); Go hanya memegangnya di memori.
  Kunci lama yang terlanjur ada di tabel `setelan` dipindahkan dan
  dihapus saat aplikasi dibuka, jadi cadangan basis data tidak lagi
  memuatnya.
- **Basis data WhatsApp** (whatsmeow) tetap SQLite biasa di penyimpanan
  privat aplikasi, dengan `allowBackup=false`. Sesi WhatsApp di dalamnya
  setara kredensial — jangan menyalin folder data ke tempat lain.

## Belum (tahap berikutnya)

- [x] Notifikasi latar saat aplikasi ditutup — `LayananTetap.kt`
  (foreground service yang menyalakan mesin Go) + `Notifikasi.kt`
  (kanal "Pesan baru", ringkasan, ketukan membuka chat)
- [ ] UI bisa diubah-ubah sendiri (tema/ukuran) — belum ada pemilih
  tema; warna masih tetap dari `ui/theme/Color.kt`
- [ ] APK universal (arm32/x86) — `abiFilters` masih `arm64-v8a` saja
- [~] Saluran — daftar, ikuti tautan, dan baca pesan sudah jalan; yang
  belum adalah penguraian balasan "argo" (masih rusak di whatsmeow),
  jadi metadata kanal bisa kosong. Lihat `Whatspett.kt` → `muatSaluran`
  untuk pesan galat yang ditampilkan ke pengguna

## Kalau tautan ditolak: `stream:error 516`

**Gejala.** QR terbaca, HP menampilkan "Tautkan perangkat?", lalu HP
membalas **"Tidak dapat menautkan perangkat"**. Di `/status` terlihat:

```
11:03:27 tautan sukses: 628xxx:70@s.whatsapp.net platform=android biz=""
11:03:28 galat aliran: 516 raw=<stream:error code="516"/>
```

Perhatikan `tautan sukses` muncul **lebih dulu**. Artinya seluruh alur
pairing kita benar — server menerima, lalu membatalkan satu detik
kemudian. Ini **bukan** bug aplikasi.

**Penyebab.** Sejak akhir 2026, `pair-success` untuk sebagian akun
membawa blok baru `<encryption-metadata>` (`encrypted_key`,
`encrypted_data`, `auth_tag`). whatsmeow dan Baileys belum
mengimplementasikannya, jadi server membalas 516. Isi `encrypted_key`
bahkan dikirim sebagai literal `"redacted"` — servernya sengaja
menahan kunci, jadi companion tidak bisa mendekripsinya. Rujukan:
[whatsmeow#1360](https://github.com/tulir/whatsmeow/issues/1360).

Ini **cohort per-akun** (A/B test di sisi server), bukan per-aplikasi.
Akun yang tidak masuk cohort tetap bisa menaut normal.

**Yang sudah diuji dan TERBUKTI BUKAN penyebab** (jangan diulang):

| Yang diuji | Hasil |
|---|---|
| QR + identitas Android (`pasangIdentitasAndroid`) | 516 |
| QR + identitas Chrome murni (`Windows`/`Chrome`) | 515 → lalu 401 |
| Kode taut / link code (`PairPhone`) | 516 — sama persis |
| Passkey dihapus dari akun | 516 |
| Batas 4 perangkat tertaut | bukan (hanya 1 perangkat) |
| Battery saver / izin latar belakang | sudah dimatikan + whitelist |
| `Store.IsHosted` | field-nya sudah tidak ada di whatsmeow |
| **Nomor lain, build & HP yang sama** | ✅ **berhasil** |
| WhatsApp Web resmi di akun yang sama | ✅ berhasil |

Baris terakhir adalah bukti terkuat: nomor lain berhasil dengan kode
yang sama persis, sedangkan WhatsApp Web resmi juga berhasil di akun
yang ditolak. Jadi yang menolak adalah **akunnya**, bukan kode kita.

**Kenapa WhatsApp Web bisa.** Itu klien resmi dan mengimplementasikan
seluruh protokol pairing versi baru, termasuk `encryption-metadata`
dan shortcake/passkey. whatsmeow belum — dan tidak bisa, selama
`encrypted_key` masih `"redacted"`.

**Yang TIDAK menolong** (jangan dicoba, hanya menambah hitungan
percobaan di akun yang sedang ditolak):

- Memindai QR berulang kali — tiap percobaan memperpanjang penolakan
- Memalsukan `PlatformType` ke iOS atau mengubah `buildHash`
- Mengganti `QRClientType` / `PairClientType`

**Yang masuk akal:**

1. **Pakai nomor lain.** Terbukti berhasil. WhatsApp mendukung nomor
   kedua di HP yang sama (Setelan → Akun → Tambah akun, atau Dual App).
2. **Tunggu upstream** — pantau whatsmeow#1360.
3. **Jeda 24–48 jam** sebelum mencoba lagi dengan nomor yang sama.
4. **Tanam sesi WhatsApp Web** — jalur ketiga, lihat
   [bagian di bawah](#jalur-ketiga-menanam-sesi-whatsapp-web-transplant).
   Ini yang dipakai kalau tautan terus ditolak.

Aplikasi sekarang menangani 516 dengan benar: QR disembunyikan, sesi
basi dibuang otomatis (`LupakanSesi`), dan `/status` melaporkan
`tertaut: false` — supaya tidak ada lagi "Tertaut" palsu yang membuat
percobaan sia-sia.

## Jembatan Go ↔ Kotlin (yang dihasilkan gomobile)

| Kotlin | Guna |
|---|---|
| `Mobile.start(dir, listener): Bridge` | buka store, sambung, mulai |
| `listChats() / listMessages(jid, batas)` | JSON daftar chat / pesan |
| `sendText(jid, teks)` | kirim teks |
| `pairPhone(nomor)` | minta kode taut 8 huruf (link code) |
| `lupakanSesi()` | buang sesi basi, mulai perangkat kosong |
| `transplantSesi(json, nomorNoise)` | tanam sesi WhatsApp Web yang sudah tertaut |
| `mintaRiwayat(chat, jumlah)` | minta HP primer unggah riwayat percakapan |
| `bukaSekaliLihat(jid, id) / tutupSekaliLihat(...)` | view-once |
| `bintangi / kirimReaksi / setArsip / setBisu / buangLokal` | fitur percakapan |
| `mediaPath(nama)` | jalur berkas media untuk UI |
| `kirimMedia / kirimLokasi / kirimKontak` | kirim media, lokasi, kartu kontak |
| `teruskanPesan / hapusUntukSemua / editPesan` | teruskan, hapus-untuk-semua, sunting |
| `tandaiDibaca / kirimKetik / setOnline` | tanda dibaca, indikator mengetik, kehadiran |
| `buatPoll / pilihPoll` | polling |
| `imporBukuTelepon(daftarJSON)` | salin nama dari buku telepon HP (butuh izin `READ_CONTACTS`) |
| `muatInfoGrup / buatGrup / ubahGrup / ubahPesertaGrup` | kelola grup |
| `profilSaya / fotoProfil / setStatus / cekNomor` | profil & kontak |
| `daftarKontak / simpanKontak / ubahNamaKontak / blokirKontak` | buku alamat & blokir |
| `muatFotoChat(jid)` | unduh foto profil satu chat (dipanggil menyusul) |
| `daftarSaluran / ikutiSaluran / pesanSaluran` | saluran (terbatas, lihat atas) |
| `Listener.onUpdate(jid)` | ada perubahan → UI memuat ulang |
| `Listener.onKetik(jid, nama)` / `onKehadiran(jid, online)` | indikator mengetik & online |

### Endpoint server QR (`127.0.0.1:8770`)

Semua endpoint (termasuk `/` dan `/qr.png`) wajib membawa token server.
Halaman lokal memintanya sekali lewat formulir lalu menyimpannya sebagai
cookie; alat/curl memakai header `X-Token: <token>` atau `?t=<token>`.
Token diambil dari aplikasi: **⋮ → Token server lokal**. Tanpa token,
server membalas `401` — ini yang mencegah aplikasi lain di perangkat
membaca percakapan lewat loopback.

| Endpoint | Guna |
|---|---|
| `GET /` | halaman QR + panel kode taut |
| `GET /qr.png` | PNG QR terkini (404 kalau belum ada) |
| `GET /status` | JSON: `tertaut`, `tersambung`, `saya`, `galat`, `adaQR`, `qrPlatform`, `catatan` |
| `POST /tautkan` | `nomor=628xxx` → `{"kode":"ABCD-EFGH"}` |
| `POST /transplant` | body JSON sesi web → `{"ok":true,"saya":"..."}` |
| `POST /riwayat` | `chat=<jid>&jumlah=100` → minta HP primer unggah riwayat lama |
| `GET /diagnosa` | JSON: jumlah chat/pesan/kontak/poll/anggota/**pasangan JID**, contoh pesan, pesan tertua, plus `basisData` (path/ukuran/keberadaan berkas) — bukti isi benar-benar masuk |

### Endpoint fitur (`/api/*`)

Semua hanya mendengar di `127.0.0.1` dan wajib membawa token server
(header `X-Token: <token>`; lihat bagian endpoint QR). Dipakai untuk
memeriksa aplikasi rilis dari laptop, karena `run-as` gagal pada APK
release dan logcat tidak menampilkan apa pun dari Go.

| Endpoint | Guna |
|---|---|
| `GET /api/chats` | daftar chat (disematkan di atas) |
| `GET /api/pesan?chat=&batas=` | pesan satu percakapan |
| `GET /api/kontak` | buku alamat gabungan (kontak + pengirim pesan) |
| `GET /api/profil` | identitas sendiri |
| `GET /api/grup?jid=` | info grup + anggota |
| `GET /api/saluran` | daftar saluran (lihat batas di atas) |
| `GET /api/blokir` | daftar nomor diblokir |
| `GET /api/foto-chat?jid=` | unduh foto profil satu chat |
| `POST /api/kirim` | kirim teks (termasuk sunting lewat `konteks`) |
| `POST /api/media` | kirim media (berkas lokal) |
| `POST /api/lokasi` | kirim lokasi |
| `POST /api/kartu-kontak` | kirim kartu kontak |
| `POST /api/teruskan` | teruskan pesan (menolak sekali lihat/ditarik) |
| `POST /api/hapus` | hapus untuk semua |
| `POST /api/baca` | tandai dibaca |
| `POST /api/ketik` | kirim indikator mengetik |
| `POST /api/poll` | buat poll / pilih |
| `POST /api/grup-ubah` | ubah nama/deskripsi/pengaturan grup |
| `POST /api/blokir-ubah` | blokir / buka blokir |
| `POST /api/status-saya` | ubah status/about sendiri |
| `POST /api/cek-nomor` | cek nomor terdaftar WhatsApp |
| `POST /api/nama-saya` | ganti nama tampilan sendiri (`nama`) lewat app state |
| `POST /api/riwayat` | minta HP primer unggah riwayat (`chat`, `jumlah`) |
| `POST /api/kehadiran` | berlangganan presence satu chat (`jid`) |
| `POST /api/foto-grup` | ganti foto grup (`jid`, `berkas`) — JPEG/PNG sah, ≥200×200 |
| `POST /api/bintang` | pasang/lepas bintang (`chat`, `id`, `on=0` untuk lepas) |
| `GET /api/cari?q=&batas=` | cari pesan lintas percakapan |
| `GET /api/berbintang?batas=` | daftar pesan berbintang |
| `POST /api/nama-kontak` | ganti nama tampilan satu kontak (`jid`, `nama`) |
| `GET /api/cadangan` | daftar salinan basis data + keadaan berkasnya |
| `POST /api/cadangan` | buat salinan basis data sekarang |
| `POST /api/buku-telepon` | salin nama dari buku telepon HP (`daftar` = JSON `[{"nama","nomor"}]`) |
| `POST /api/sinkron-kontak` | minta ulang buku alamat WhatsApp ke server lalu salin namanya |
| `POST /api/unduh-media` | unduh satu media yang berkasnya belum ada (`chat`, `id`) |
| `GET /api/media-tertunda` | hitung media yang belum berberkas, dikelompokkan per jenis |
| `GET /api/diag-nama` | hitung nama yang masih tersimpan di basis data whatsmeow |
| `GET /api/diag-pasangan` | baca-saja: isi `pasangan_jid` + pemetaan tiap baris LID ke nomor teleponnya |
| `GET /api/diag-penonton` | baca-saja: penonton status kita dari `tanda_terima` + berapa kali (`kali`) tiap orang; `id` membatasi satu status |

`tertaut` bernilai `loggedIn() && connected()` — **bukan** hanya
"punya ID". Setelah 516, `Store.ID` sudah terisi padahal server
menolak sesinya; tanpa syarat ini halaman akan berbohong "Tertaut".

> Callback Go datang dari thread Go; `Whatspett.keadaan` (StateFlow) aman
> diubah dari thread mana pun.

## Jalur ketiga: menanam sesi WhatsApp Web (`transplant`)

Ini jalur untuk akun yang **ditolak menaut** (516). Alih-alih meminta
tautan baru — yang akan ditolak lagi — sesi yang sudah berhasil dibuat
WhatsApp Web resmi dipindahkan ke aplikasi.

### Kenapa ini bisa bekerja

Saat login, whatsmeow hanya mengirim ini ke server
(`store/clientpayload.go`, `getLoginPayload`):

```go
payload.Username = device.ID.UserInt()
payload.Device   = device.ID.Device
payload.Passive  = true
payload.Pull     = true
```

**Tidak ada satu pun kunci kripto di situ.** Server memercayai handshake
Noise, dan handshake Noise hanya memakai `NoiseKey`
(`handshake.go:94-99`). Jadi kunci yang wajib benar-benar cocok cuma
satu: `NoiseKey`.

Field lain dipakai belakangan dan bisa dibuat ulang:

| Field | Dipakai untuk | Bisa dibuat ulang? |
|---|---|---|
| `SignedPreKey` | unggah prekey (`prekeys.go:81`) | ya — dibuat baru, ditandatangani `IdentityKey` |
| `RegistrationID` | prekey & retry (`retry.go:505`) | ya |
| `IdentityKey` | dekripsi pesan masuk | **harus** dari sesi |
| `Account` | lampiran device-identity saat kirim (`send.go:1285`) | **harus** dari sesi |
| `AdvSecretKey` | HMAC saat menautkan ulang (`pair.go:170`) | boleh kosong — WhatsApp Web menghapusnya setelah pairing |

### Bukti bahwa rantainya sampai ke server

Diuji di perangkat dengan sesi ber-`NoiseKey` sah tetapi ADV karangan:

```
sesi web ditanam: 6281000000002:26@s.whatsapp.net (perangkat :26)
KELUAR paksa: onConnect=true sebab=401 (401: logged out from another device)
```

`401 logged out from another device` — bukan penolakan handshake.
Artinya Noise lolos dan server mengenali perangkat `:26`; yang ditolak
hanya ADV karangan itu. Dengan sesi asli, langkah ini lolos.

### Cara pakai

1. Tautkan **web.whatsapp.com** di Chrome (jalur ini berhasil di akun
   yang menolak whatsmeow).
2. F12 → Console → tempel isi `alat/ambil-sesi-web.js` → Enter.
   Berkas `wa-session.json` terunduh.
3. Buka `http://localhost:8770`, panel **"Tanam sesi WhatsApp Web"**,
   pilih berkas itu, tekan **Tanam sesi**.

Atau lewat curl:

```powershell
curl.exe -X POST http://127.0.0.1:8770/transplant `
  -H "content-type: application/json" --data-binary "@wa-session.json"
```

### Yang perlu diketahui sebelum memakai

| Hal | Kenyataan |
|---|---|
| Sesi di browser | **Mati.** Satu sesi = satu perangkat; tab WhatsApp Web terlempar |
| Berkas `wa-session.json` | Setara kata sandi. Simpan seperti kredensial |
| Sesi Signal per-kontak | Tidak ikut pindah; dibangun ulang dari server |
| Kalau WhatsApp Web update | Format IndexedDB bisa berubah; skrip perlu disesuaikan |
| Risiko | Sama seperti semua klien tidak resmi — pakai hanya di akun sendiri |

### Berkas terkait

| Berkas | Isi |
|---|---|
| `go/mobile/transplant.go` | `SesiWeb`, `PeriksaSesi`, `TerapkanSesi`, `BuatTandaTanganPerangkat` |
| `go/mobile/transplant_test.go` | 9 uji: penolakan sesi rusak, penyimpanan ke SQLite, verifikasi tanda tangan |
| `go/mobile/riwayat_test.go` | 19 uji: penyerapan riwayat, media tanpa unduh, tarik-ditahan, pesan tak terbaca, titik mundur, migrasi jenis |
| `go/mobile/fitur_test.go` | 49 uji: lapisan data fitur baru (kirim, poll, grup, kontak, migrasi, penyelesai nama dua arah, urutan buku alamat, jeda penanyaan nama) |
| `alat/ambil-sesi-web.js` | skrip browser: baca IndexedDB, dekripsi Noise (HKDF+AES-CBC) & identitas (AES-CTR), unduh JSON |
| `Bridge.TransplantSesi(json, nomorNoise)` | tanam + sambung ulang |
| `Bridge.MintaRiwayat(chat, jumlah)` | minta HP primer unggah riwayat lama |

`deviceSignature` tidak diekspor WhatsApp Web, tetapi kolomnya `NOT NULL`
di SQLite. Nilainya dibuat ulang dengan rumus yang sama seperti
whatsmeow (`pair.go:298`):

```
prefix {6,1} || details || identityPub || accountSignatureKey
```

ditandatangani dengan kunci privat `IdentityKey` — yang kita pegang.

## Hasil transplant (berhasil, 28 Nov)

```
07:42:38 sesi web ditanam: 6281000000002:79@s.whatsapp.net (perangkat :79)
07:42:40 tersambung sebagai 6281000000002:79@s.whatsapp.net
```

`/status` → `tertaut:true`, `platform:"android"`. Sesi **bertahan setelah
`adb install -r`** (reinstall tanpa hapus data), jadi benar-benar tersimpan
di SQLite, bukan cuma di memori.

Setelah itu pesan grup masuk dan terdekripsi:

```
14:46:44  terakhir=Pesan grup contoh untuk dokumentasi.
14:47:04  terakhir=Contoh pesan
```

### Dua celah yang baru ketahuan setelah sesi hidup

Sesi yang tertaut membuka masalah berikutnya yang sebelumnya tidak terlihat.

**1. Riwayat dari server dibuang.** `events.HistorySync` hanya dicatat ke
log lalu dilupakan, jadi daftar chat cuma berisi pesan yang datang *setelah*
tautan. Sekarang tiap potongan diserap: pesan dipetakan lewat
`Client.ParseWebMessage` — jalur yang sama persis dengan pesan langsung,
sehingga DeviceSent/Ephemeral/ViewOnce/DocumentWithCaption ikut terbongkar
— lalu disimpan. Media **tidak** diunduh saat penyerapan (satu potongan bisa
berisi ratusan berkas); hanya keterangannya yang dicatat.

**2. Server tidak mengirim riwayat untuk sesi hasil transplant.** Perangkat
dianggap sudah pernah menerimanya. Solusinya `POST /riwayat`, yang mengirim
`HISTORY_SYNC_ON_DEMAND` ke nomor sendiri supaya HP primer mengunggah
potongan riwayat. Hasil nyata:

```
13:02 minta riwayat: chat=120363000000000002@g.us dari=3AEAAD0E1D8F9E88125E jumlah=100
13:04 history sync: tipe=6 chat=1 baru=89 sudah=0 cabut=0 lewat=1
13:31 minta riwayat: chat=120363000000000002@g.us dari=ACCD6243E130D62940EC5BE11F507E13 jumlah=100
13:32 history sync: tipe=6 chat=1 baru=98 sudah=0 cabut=0 lewat=0
```

`jumlahPesan` di `/diagnosa` naik dari **1 → 351**, nama grup ikut terisi
(`"Grup Uji A"`), dan pesan tertua bergeser ke `"pesan contoh"`.

Satu jebakan yang sempat salah dan membuat permintaan dijawab kosong:
`ambilPesan(chat, 1)` mengembalikan pesan **terbaru** (urutannya `desc`),
padahal titik mundur harus pesan **tertua**. Sekarang ada `pesanTertua()`
khusus untuk itu, dengan ujinya sendiri.

### Pesan yang gagal didekripsi tidak lagi hilang

Tepat setelah perangkat baru tertaut, pesan grup sering gagal dibuka karena
sender key belum tersinkron. Dulu `handleUndecryptable` hanya menangani
`view_once` dan **membuang** sisanya tanpa jejak. Sekarang:

- barisnya tetap disimpan berjenis `tak-terbaca` (UI menjelaskannya, bukan
  gelembung kosong), sehingga pesan yang berhasil dikirim ulang **menimpa**
  baris itu alih-alih membuat baris baru;
- `AutomaticMessageRerequestFromPhone` dinyalakan supaya whatsmeow meminta
  HP primer mengirim ulang;
- `upsert` di `simpanPesan` juga mengizinkan baris `tak-terbaca` ditimpa.

Pembuatan klien whatsmeow dipusatkan di `Bridge.buatKlien()` — dulu
pengaturannya ditulis ulang di empat jalur (QR, kode taut, transplant,
klien baru), dan satu jalur yang lupa memasang sesuatu mematikan fitur
diam-diam hanya di jalur itu.

### Jenis pesan teks: `"lain"` → `"teks"`

Pemetaan pesan hanya mengenali media; sisanya jatuh ke nilai bawaan
`"lain"`. Akibatnya pesan teks biasa tersimpan sebagai `"lain"`, dan
daftar chat menampilkan **`[media]`** untuk percakapan yang isinya teks.
Sekarang teks berjenis `"teks"`, dan ada migrasi idempoten saat basis
data dibuka untuk membetulkan baris lama (447 baris yang sudah terlanjur
tersimpan ikut berubah). Baris `"lain"` yang **tanpa isi** sengaja
dibiarkan — tidak ada teks yang bisa dijadikan alasan mengubahnya.


## Perkakas (di `D:\Project\perkakas`)

Go 1.27.4 • JDK 17 • Android SDK (platform 36, build-tools 36, NDK 26.3) •
gomobile • Gradle 9.1.
