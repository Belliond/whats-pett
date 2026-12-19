# Rancangan: Kosongkan chat dari dalam percakapan

## Maksud

Saat sedang berada di sebuah percakapan, pemilik ingin bisa langsung
mengosongkan seluruh pesan chat itu tanpa harus keluar ke daftar chat
dan menekan-lama.

## Tujuan

- Menu ⋮ di kepala percakapan (`KepalaPercakapan`) punya butir
  **"Kosongkan chat"**.
- Menekannya membuka dialog konfirmasi; setelah dikonfirmasi seluruh
  pesan dan media percakapan dihapus dari perangkat ini.
- Chat tetap ada di daftar chat (tampil kosong), percakapan tetap
  terbuka dan langsung tampak kosong.
- Tidak ada yang dikirim ke WhatsApp; HP primer tidak terpengaruh.

## Bukan tujuan

- Menghapus baris chat dari daftar ("Hapus chat" sudah ada).
- Menghapus pesan di HP primer / di sisi lawan bicara.
- Mengubah menu tekan-lama di daftar chat (yang sudah punya
  "Bersihkan chat").

## Keadaan sekarang

- `Bridge.BersihkanChat(jid)` di Go sudah menghapus semua pesan +
  berkas media lokal dan mempertahankan baris chat.
- `Whatspett.bersihkanChat(jid)` sudah mengosongkan `keadaan.pesan`,
  `semat`, dan info pesan bila chat itu sedang terbuka, lalu
  menyegarkan daftar chat. Fitur ini sudah dipakai dari menu pilih
  banyak di daftar chat.
- `KepalaPercakapan` belum punya butir tersebut; `Percakapan` juga belum
  menerima `onBersihkanChat`.

## Pendekatan

Satu-satunya jalur yang masuk akal: pakai `BersihkanChat` yang sudah
ada dan tambahkan menu + konfirmasi di UI.

- Ditolak: memakai pola "ketuk sekali lagi" seperti Info kontak —
  menu ⋮ tertutup setelah diklik, jadi butir konfirmasinya tidak
  terlihat tanpa membuka menu lagi.
- Ditolak: menghapus tanpa konfirmasi — tindakan destruktif.

## Keputusan

- **D1** — Tambah parameter `onBersihkanChat: (String) -> Unit` pada
  `Percakapan`, diteruskan dari pemanggil di `LayarUtama` (yang sudah
  punya `onBersihkanChat`). Tambah parameter `onKosongkan: () -> Unit`
  pada `KepalaPercakapan`.
- **D2** — Butir menu "Kosongkan chat" (ikon `Delete`, teks warna
  `W_Bahaya`) di menu opsi percakapan, setelah "Info kontak/grup"
  atau di akhir; memanggil `onKosongkan()`.
- **D3** — Dialog di `Percakapan` (state `kosongkanChat`), pola yang
  sama dengan dialog konfirmasi lain: judul "Kosongkan chat ini?",
  isi "Semua pesan dan media di percakapan ini akan dihapus dari
  perangkat ini. Chat tetap ada di daftar. Percakapan di HP primer
  tidak terpengaruh.", tombol "Kosongkan" (warna bahaya) dan "Batal".
  Konfirmasi memanggil `onBersihkanChat(jid)`.

## Berkas yang disentuh

- `android/app/src/main/kotlin/com/whatspett/ui/main/MainScreen.kt`
  saja (pemanggil `Percakapan`, `Percakapan`, `KepalaPercakapan`).

## Bukti sebelum dinyatakan selesai

- `bind-go.ps1` tidak perlu (tidak ada perubahan Go), tetapi APK tetap
  dibangun ulang lewat `alat\bangun-semua.ps1`.
- `gradlew :app:testDebugUnitTest` lulus; APK terpasang di HP V2237.
- Uji tangan oleh pemilik: buka chat → ⋮ → "Kosongkan chat" → Batal
  tidak mengubah apa pun; konfirmasi mengosongkan pesan, chat tetap di
  daftar.
