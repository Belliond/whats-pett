# Design: Perbaikan 16 titik WhatsPett (menyamai WhatsApp asli + rancangan)

Tanggal: 2026-12-06
Status: **menunggu persetujuan**
Sumber kebenaran tampilan: `design/` (mockup terang pastel) dan tangkapan WhatsApp asli
yang dikirim pengguna (15 gambar, 2026-12-06).

## Maksud dan alasan

WhatsPett sudah punya tema terang pastel sesuai `design/`. Sekarang pengguna minta
16 titik perilaku/tampilan disamakan dengan WhatsApp asli dan/atau dengan rancangan
yang ia buat. Sengaja dibatasi: **larisnya fitur, bukan rombak ulang tema**.

Non-tujuan: mengubah palet/tema, mengubah alur login, menyentuh mesin whatsmeow.
Anti-tujuan: merusak fitur yang sudah OK (video bulat layar penuh, geser kiri/kanan
status, caption status, ekor gelembung, centang, panel emoji, arsip, sekali-lihat).

## Kendala

- Nama kontak resmi **hanya boleh dari buku telepon / nama kustom** untuk judul chat.
- Repo publik: tidak ada nomor asli, JID, atau nama orang di dalam commit. Tangkapan
  layar tinggal di temp, tidak pernah masuk repo.
- Setiap klaim selesai wajib disertai keluaran perintah (gradle/test/adb).

## Cara mengerjakan (keputusan proses)

Empat kelompok agar tiap langkah bisa diuji dan di-commit sendiri:

1. **Go/identitas & notifikasi**: A1, A2, A13.
2. **Gelembung & komposer**: A3, A4, A5, A6, A8.
3. **Status**: A9 (repro), A10, A11.
4. **Navigasi & layar daftar**: A12, A14, A15, A16.
5. **Stiker**: A7 (layar baru + bug).

Tiap butir: tes merah lebih dulu bila logikanya bisa diuji tanpa HP (Go/helper
murni), lalu perbaikan, lalu `gradlew :app:testDebugUnitTest`,
`:app:compileReleaseKotlin`, build APK, pasang ke V2237, dan screenshot sebagai bukti.
Perubahan UI murni (tata letak/warna) diverifikasi lewat screenshot, bukan tes palsu.

---

## Butir per butir

### A1 — Judul di daftar chat pakai nama kontak; belum disave → nomor

**Gejala.** Daftar chat menampilkan username WhatsApp (push name) untuk orang yang
tidak ada di buku telepon.

**Akar.** `go/mobile/nama_pengirim.go` `namaTerkuat()` punya jenjang ke-1 = push name
(baris 47–52). Selain itu judul chat disemai push name saat pesan masuk
(`namaChatUntuk`, `go/mobile/bridge.go:1880`) dan tersimpan di tabel `chat`, jadi
ganti jenjang saja tidak cukup untuk baris lama.

**Rencana.**
- `namaTerkuat`/`petaNamaOrang` diberi saklar `pakaiNamaWA bool`; jalur **judul chat**
  memakai `false` (hanya kustom + nama buku telepon), jalur **nama pengirim di
  gelembung grup** tetap `true` (kalau tidak, gelembung grup kehilangan nama).
- `segarkanNamaChatDaftar`: untuk chat 1:1 tanpa nama kuat → kosongkan `Nama`, supaya
  `judulChat()` jatuh ke `nomorRapi(jid)`.
- Berhenti menyemai judul 1:1 dari push name.

**Keputusan saya.** Perubahan berlaku di daftar chat **dan** judul percakapan (sumber
sama). Nama pengirim di gelembung grup tidak diubah.

**Tes.** Tambah kasus di `go/mobile/judul_chat_test.go`: (a) ada nama buku telepon →
pakai itu; (b) tidak ada → judul kosong (UI jadi nomor), bukan push name.

---

### A2 — Notifikasi disamakan dengan WhatsApp

**Gejala (gambar 1).** WA: judul = nama grup + label app, avatar pengirim per pesan,
tombol **Balas**, **Tandai sudah dibaca**, **Senyapkan**, ikon jam (tunda).
WhatsPett: judul "WhatsPett", isi "8 pesan baru" + baris "Grup: …: …", tanpa
"Senyapkan", tanpa avatar, gaya InboxStyle.

**Akar.** `Notifikasi.kt`: `perlihatkan()` membuat anak per chat + ringkasan
InboxStyle dengan awalan "Grup: "; tidak ada large icon, tidak ada `setCategory`,
tidak ada aksi Senyapkan; anak & ringkasan berbagi satu pola.

**Rencana.**
- Judul anak = nama chat (grup → nama grup; 1:1 → nama orang), subjudul = label app.
- `setLargeIcon` = foto chat (berkas foto yang sudah diunduh) bila ada.
- `MessagingStyle` untuk anak: setiap pesan `Person` = pengirim (nama + avatar),
  sehingga ekspansi menampilkan nama pengirim per baris.
- Tambah aksi **Senyapkan** (panggil `dibisukan` yang sudah ada) di samping Balas dan
  Tandai sudah dibaca.
- Ringkasan: judul "$N pesan baru" + baris tanpa awalan "Grup:", gaya MessagingStyle.
- Tambah `setCategory(CATEGORY_MESSAGE)`, `setShortcutId`.

**Keputusan saya.** Foto pengirim dipakai kalau berkasnya sudah ada; kalau belum,
tanpa avatar (tidak mengunduh di jalur notifikasi).

---

### A3 — Jam + centang kutipan panjang tetap di ujung kanan gelembung

**Gejala (gambar 2).** Gelembung berisi kutipan panjang: "Peg 09:43" — jam menempel
di belakang teks pendek, bukan di tepi kanan gelembung.

**Akar.** Cabang teks `Gelembung` (MainScreen.kt ~6589) memakai
`Column(Modifier.weight(1f, fill = false))` + `Spacer` + `BarisMeta`. `Kutipan`
(~6734) memakai `fillMaxWidth()` saat `lebarPenuh` dan badan teksnya tanpa batas
lebar, sehingga lebar gelembung didorong kutipan, sementara meta berhenti di ujung
kolom isi.

**Rencana.** Batasi lebar `Kutipan` (mis. `widthIn(max = 240.dp)`) dan taruh meta
sebagai baris terakhir yang didorong ke kanan (`Spacer(Modifier.weight(1f))`) di
dalam gelembung, sehingga jam+centang selalu di pojok kanan bawah gelembung, seperti
gelembung di gambar 2 yang sudah benar ("…Klo org itu mau / Gw juga ah 18:10").

**Verifikasi.** Screenshot gelembung berkutipan panjang di HP.

**Koreksi (6 Des, keluhan pengguna).** Perbaikan pertama memasang
`Column(Modifier.weight(1f, fill = !kutipanLebar))`; tanda `fill` itu terbalik,
sehingga SEMUA gelembung teks diisi penuh sisa baris dan mentok 300 dp
("Woi" 60 px teks tapi gelembung 718 px). Yang benar `fill = kutipanLebar`:
tanpa kutipan kolom teks rapat ke isinya (gelembung selebar isi), dengan
kutipan kolom teks mengisi sisa baris supaya jam + centang di pojok kanan
bawah. Lebar gelembung berkutipan = max(kutipan, teks+meta), bukan selalu
300 dp. Meta tetap sebaris dengan teks (bukan baris sendiri seperti rencana
awal) — itulah yang terlihat benar di layar HP.

---

### A4 — Pratinjau gambar pecah

**Gejala (gambar 3).** Foto di gelembung tampak pecah/pudar.

**Akar.** `GambarMedia` (~7798) dan `BingkaiMedia` (~7846) memanggil
`muatGambar(berkas, 560)`. Karena `inSampleSize` hanya pangkat dua, hasilnya
(280–560] px, lalu dinaikkan ke kotak ~250dp (≈619 px) → kabur.

**Rencana.** Pakai batas 1080 (nilai bawaan `muatGambar`) untuk pratinjau di chat;
tidak mengubah pemutar layar penuh.

**Keputusan saya.** 1080, bukan 720: pada 396 dpi kotak pratinjau ±619 px, dan
pangkat dua membuat 720 pun bisa turun ke 400 px (tetap pecah).

---

### A5 — Stiker: pil nama tidak tembus pandang + jam bergelembung sendiri

**Gejala (gambar 4).** "Satria anak Muhni / 08:26" berada di satu pil kaca tembus
pandang bersama jam; lanskap terlihat menembus pil.

**Akar.** Cabang stiker `Gelembung` (~6551): satu `Surface(W_KacaNaik)` memuat nama
**dan** `BarisMeta`.

**Rencana.** Pil nama memakai kaca padat (nama tidak tembus pandang), `BarisMeta`
dipindah ke `Surface` kecil sendiri di bawah, rata kanan (`Alignment.End`), sehingga
stiker sendiri tetap tanpa gelembung.

**Verifikasi.** Screenshot stiker di grup.

---

### A6 — Gelembung kedua (tanpa ekor) insetnya beda

**Gejala (gambar 4).** Rentetan gelembung dari satu orang: yang pertama berekor,
yang kedua tidak, dan tepi kiri isinya bergeser ±9 dp.

**Akar.** `BentukGelembung` (6183): badan berekor mulai di `tl = 9.dp` (6225–6226),
tanpa ekor mulai di `x = 0` (6200). Padding isi sama (`start = 14.dp`).

**Rencana.** Samakan tepi kiri **badan** semua gelembung pada `tl` (9 dp) di sisi
ekor, entah berekor atau tidak, sehingga isi rentetan rata.

**Verifikasi.** Screenshot rentetan 3 gelembung dari satu pengirim (grup).

---

### A7 — Stiker: tap stiker sendiri + lembar simpan ala WhatsApp

**Gejala a (gambar 5 vs 6).** Menyimpan stiker memakai `AlertDialog` "Stiker /
Simpan stiker ini supaya bisa dipakai lagi nanti? / Tutup | Simpan stiker".
WA memakai lembar bawah: pratinjau stiker (+ label "Audio" untuk stiker bersuara),
lalu daftar **Tambah ke favorit**, **Tambah ke paket stiker**, **Edit**.

**Gejala b.** Menekan stiker yang **dikirim sendiri** tidak melakukan apa pun.

**Akar a.** Belum ada layar lembar stiker; hanya dialog di MainScreen.kt ~5487.
Pratinjau paket (nama + penulis) juga belum ada — `StikerImpor.kt` hanya mengekstrak
`*.webp` dan mengabaikan `manifest.json`.

**Akar b.** `onKetuk` (MainScreen.kt ~5135) punya cabang hanya untuk
`jenis == "stiker" && !dariSaya`. Stiker sendiri tidak masuk cabang mana pun.

**Rencana.**
- Ganti dialog dengan **lembar bawah** bergaya WA: pratinjau stiker (gambar/animasi
  yang sama dengan pemutar chat), label "Audio" bila stiker bersuara, lalu baris
  Tambah ke favorit / Tambah ke paket stiker / Edit. Untuk stiker yang dikirim
  sendiri, ketuk membuka lembar yang sama.
- Baca `manifest.json` saat impor `.wastickers` (nama paket + penulis) dan simpulkan
  ke dialog pratinjau paket bergaya WA: nama paket, penulis, grid pratinjau, tombol
  "Tambah ke Whatspett".

**Keputusan saya.** "Tambah ke paket stiker" memakai satu paket lokal "Stiker saya"
(karena penyimpanan stiker sekarang rata di `filesDir/stiker`, tanpa paket). Kalau
kelak butuh banyak paket, barulah tabel paket ditambahkan.

**Koreksi (6 Des, bukti di HP).** Lembar terbuka tapi hanya pratinjau yang terlihat;
ketiga baris (Tambah ke favorit / Tambah ke paket stiker / Edit) terpotong di bawah
layar dan swipe tidak menggeser (dump uiautomator byte-identik tiap buka).

Dua sebab terpisah:

1. `Lampiran`: `ModalBottomSheet` M3 tanpa `skipPartiallyExpanded` berhenti di
   jangkar "partial" (tinggi konten / 2) karena kontennya ± 10 `ItemMenu` + grid
   140 dp. `skipPartiallyExpanded = true` cukup; seluruh item terlihat.
2. `LembarStiker`: `skipPartiallyExpanded` saja **tidak cukup**. Panel tetap 596 px
   (puncak 1804) walau isi kolom 842 px. Terukur lewat `Modifier.layout` sementara:
   kolom diukur 478 px (bitmap stiker belum selesai didekode) lalu 842 px, sementara
   tinggi sheet sudah dikunci dari measure pertama (118 px drag handle + 478).
   Perbaikan: pratinjau dimasukkan ke `Box(Modifier.size(160.dp))` sehingga tinggi
   isi sama sejak measure pertama (596 → 960 px; semua baris terlihat).

Sheet pendek (daftar grup ~1494, kartu kontak ~6032, sebutan ~9850) dibiarkan:
jangkar partial di sana sama dengan tinggi kontennya.

---

### A8 — Komposer: teks dan ikon emoji tidak terlihat

**Gejala (gambar 7).** Di pil ketik: tulisan "Ketik pesan…" dan ikon emoji nyaris
tak terlihat.

**Akar.** `Komposer` (~8406, ~8416): ikon emoji `W_TeksRedup` (#8B95AC) dan
placeholder `W_TeksRedup` di atas pil kaca terang.

**Rencana.** Ikon emoji + placeholder memakai `W_TeksKedua` (#5C6884); teks yang
diketik tetap `W_Teks`.

**Verifikasi.** Screenshot komposer (belum diketik dan sudah diketik) di HP.

---

### A9 — Lencana "Belum dibaca" tidak berangka

**Gejala (gambar 8).** Pil "Belum dibaca" bergabung dengan bulatan putih **tanpa
angka**.

**Akar.** Belum pasti — diduga kombinasi `jumlah` (MainScreen.kt ~2290) dengan warna
teks di dalam bulatan ~2316–2328, atau jalur lain yang menggambar bulatan kosong.

**Rencana.** **Reproduksi dulu di HP** (systematic-debugging): ambil screenshot pil
aktif dan non-aktif, periksa nilai `belumTotal` dan warna yang benar-benar dipakai,
baru perbaiki. Tidak menebak.

---

### A10 — Status: tombol Balas & love belum sesuai rancangan

**Gejala (gambar 9).** Pil "Balas..." abu-abu dan hati merah; permintaan: disamakan
dengan rancangan yang pengguna buat.

**Akar.** `StatusPenuh` (`Status.kt` ~986–1028) memakai `Color(0x33FFFFFF)`
(pil abu) untuk kolom balas dan `Text("❤️")` mentah untuk tombol love.

**Rencana.** Samakan bahasa rupa app: pil balas kaca putih (`W_KacaTipis`/
`W_KacaNaik`) dengan teks `W_OnLatar`, tombol love memakai ikon hati garis
(nonaktif) → hati penuh merah saat ditekan, dengan animasi pendek. Tombol kirim
muncul saat ada isi (sudah ada).

**Pertanyaan terbuka:** rancangan pengguna untuk tombol ini tidak ada di 15 gambar
yang masuk. Mohon kirim ulang, atau setujui tafsir di atas.

---

### A11 — Cincin avatar status: hijau (belum dilihat) / putih (sudah)

**Gejala (gambar 10 = WhatsApp asli).** Setiap status orang menampilkan foto profil
kecil yang dilingkari hijau bila belum dilihat, putih bila sudah.

**Akar.** `Pembaruan.kt`: `KartuStatus` memakai gambar latar penuh dengan
`BingkaiKartu` bergaris `W_Langit`/`W_KacaTepi` 1 dp; tidak ada avatar bulat
bercincin seperti WA.

**Rencana.** Di daftar Status (bagian "Status" layar Pembaruan): gambar avatar bulat
di dalam cincin 2,5 dp — hijau `#25D366` bila `Kelompok.baru`, putih/`W_KacaTepi`
bila sudah dilihat — dengan celah 2 dp antara cincin dan foto. Data
"belum dilihat" sudah ada (`Pesan.dibaca` → `Kelompok.baru`).

---

### A12 — Menu tekan-lama di daftar chat: posisi + kelengkapan

**Gejala (gambar 11 vs 12).** WhatsPett: tekan lama menampilkan **bilah aksi** di
atas daftar. WA asli: menu **sembulan** yang muncul di baris yang ditekan.

**Akar.** `BarisChat` `onLongClick` → `onMulaiPilih()` → `modePilih` → bilah aksi
(`DaftarChat` ~2106–2232). Titik jangkar baris tidak pernah dipakai.

**Rencana.**
- Menu sembulan berjangkar pada baris yang ditekan (`DropdownMenu` di dalam `Box`
  baris), muncul di posisi baris itu — bukan bilah atas.
- Lengkapi isinya seperti WA: Tandai belum dibaca/sudah dibaca, Sematkan/Lepas
  sematan, Bisukan/Lanjutkan notifikasi, Arsipkan, Kunci chat, Beri label,
  Bersihkan chat, **Hapus chat**, dan untuk 1:1 **Blokir**, untuk grup
  **Keluar dari grup**.
- Mode Pilih (centang banyak) tetap ada lewat pilihan "Pilih" di menu.

**Keputusan saya.** Tiap baris membawa menunya sendiri (tidak perlu menghitung
posisi layar), jadi posisi otomatis persis di baris yang ditekan.

---

### A13 — Landing chat: pesan belum dibaca, kalau tidak ada → paling bawah

**Gejala.** Permintaan: saat chat dibuka, mendarat di pesan belum dibaca; kalau tidak
ada, di paling bawah.

**Keadaan sekarang.** Sudah ada `indeksBelumDibaca()` (MainScreen.kt ~6087) +
`LaunchedEffect(idTerakhir, indeksBelum)` (~4761) yang memanggil
`scrollToItem(indeksBelum)`, dan jatuh ke `scrollToItem(lastIndex)` bila tidak ada.
Jadi mungkin **tidak bekerja pada sebagian kasus**, bukan belum ada.

**Rencana.** Reproduksi dulu di HP (systematic-debugging): buka chat yang punya
`belumDibacaAwal > 0` dan yang = 0, screenshot posisi awal. Perbaiki setelah
penyebabnya terbukti (dugaan: `belumDibacaAwal` kosong saat masuk dari daftar, atau
tinggi item belum terukur saat `scrollToItem` dipanggil sehingga perlu `scrollToItem`
dua kali / `requestScrollToItem`).

---

### A14 — Tap avatar di daftar chat → kartu profil (tidak langsung masuk chat)

**Gejala (gambar 13 = WA asli).** WA menampilkan kartu sembulan berisi foto profil,
nama, dan tombol: pesan, telepon, video, info. WhatsPett langsung masuk chat.

**Akar.** `Avatar` (`Pembantu.kt:51`) tidak punya `onClick`; `BarisChat` menaruh
seluruh kartu sebagai `combinedClickable` yang membuka chat.

**Rencana.** Beri `Avatar` parameter `onClick` opsional; di `BarisChat`, tap avatar
membuka kartu sembulan berjangkar avatar berisi: avatar besar, nama, nomor/`tentang`,
tombol Pesan / Telepon / Info (Info membuka `LembarInfoKontak` dari
`LembarKontak.kt:71` yang sudah ada). Kartu grup pakai `LembarInfoGrup`.

---

### A15 — Pengaturan: foto profil besar di tengah atas, nama + nomor di bawahnya

**Gejala (gambar 14).** Sekarang: baris horizontal — avatar 62 dp di kiri, nama dan
nomor di kanan.

**Akar.** `LayarSetelan` (`MainScreen.kt` ~2536–2585).

**Rencana.** Susun ulang kepala profil: avatar 110 dp di tengah, nama `titleLarge` di
bawahnya, nomor `nomorIndah(k.saya)` di bawah nama, "Tentang" + status di bawahnya.
Semua tetap di atas lanskap dengan teks putih (`W_OnLatar`). Daftar menu tidak
berubah.

---

### A16 — Back dari menu Kontak kembali ke daftar chat, bukan keluar app

**Gejala.** Dari Setelan → Kontak, tombol Back menutup aplikasi.

**Akar.** Tab Kontak bukan pager, dan `TabKontak` (`MainScreen.kt` ~3298) tidak punya
`onTutup`. `BackHandler` di `:531` dan `:951` tidak aktif pada keadaan itu, sehingga
Back tidak tertangani dan Activity selesai.

**Rencana.** `BackHandler` baru di `Beranda`: bila `tab != Tab.CHAT.ordinal` maka
kembali ke daftar chat; kalau sudah di daftar chat, biarkan perilaku bawaan. Urutan
prioritas dengan `BackHandler` yang sudah ada (chat terbuka > mode cari > tab lain).

**Tes.** Tambah tes unit helper murni yang menentukan "Back harus ke mana"
(`sasaranBack(tab, modeCari, ...)`), lalu screenshot/perilaku di HP.

---

## Yang paling mungkin menggigit (fokus tinjauan)

1. Chat 1:1 yang belum disimpan → judul harus jadi nomor, **bukan** kosong.
2. Nama pengirim gelembung grup **tidak boleh** ikut hilang (jenjang push name tetap).
3. Gelembung berekor + kutipan panjang → jam+centang tetap di pojok kanan, tidak
   terpotong keluar layar.
4. Notifikasi grup: judul = nama grup, aksi Senyapkan tidak menghapus notifikasi.
5. Back di daftar chat (tab CHAT) harus tetap keluar app (tidak tertahan selamanya).

## Yang diserahkan ke pelaksana

- Nilai pasti ukuran (avatar 110 dp, cincin 2,5 dp, batas kutipan 240 dp) boleh
  disesuaikan saat verifikasi screenshot.
- Urutan pengerjaan per kelompok seperti di atas; commit per kelompok.

## Pertanyaan terbuka untuk pengguna

1. **A10**: gambar rancangan tombol Balas & love tidak ada di kiriman; kirim ulang
   atau setujui tafsir di atas?
2. **A2**: cukup menyamai WhatsApp seperti daftar di A2, atau ada detail lain yang
   Anda maksud?

## Koreksi lanjutan (6 Des, keluhan baru)

1. **Kartu profil** dari avatar daftar chat: dulu `MenuTema` (dropdown berjangkar,
   avatar 64 dp) → sekarang `Dialog` di tengah layar, avatar 112 dp, dan avatar bisa
   diketuk membuka foto layar penuh (`GambarZoom`, dialog
   `usePlatformDefaultWidth = false`). Avatar besar memuat 3x ukuran dp (minimal
   200 px) supaya tidak buram.
2. **Nomor pengirim grup**: `Pesan.NomorPengirim` (Go) diisi
   `segarkanNamaPengirim` hanya saat nama terbaik masih push name (pangkat < 2,
   artinya orangnya tidak ada di buku telepon); nomor LID diterjemahkan lewat
   `pasangan_jid`. UI menampilkan `~ nama` + nomor (`nomorIndah`) di kanan baris
   nama; pada pesan media baris nama dibuat selebar bingkai supaya nomor menempel
   di tepi kanan. Supaya baris selebar bingkai itu tidak melebarkan gelembung
   (pita kosong di samping foto), kolom isi media memakai `width(IntrinsicSize.Max)`
   sehingga lebar gelembung tetap ditentukan bingkainya.
3. **Gelembung foto + kutipan terpotong**: akarnya badan gelembung masuk tanpa
   ekor digeser 9 dp (`insetEkorDp`) sementara padding isi media hanya 3 dp, jadi
   nama, kutipan, foto, dan keterangan tergambar 6 dp di luar badan lalu dipotong
   bentuk gelembung. Perbaikan: padding sisi kiri isi media masuk = `insetEkorDp()
   + 3 dp`; media keluar tetap 3 dp. Terukur di HP: teks nama mulai x=143 px
   sedangkan badan gelembung x=152 px sebelum perbaikan (terpotong 9 px); sesudah
   perbaikan nama selalu di dalam badan (143→148 px).
