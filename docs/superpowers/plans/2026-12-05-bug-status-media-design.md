# Rencana: perbaikan status/media + penyelarasan design

## Sasaran

1. Status berhenti di status yang sama setelah jari dilepas (tidak melompat ke orang berikutnya).
2. "Dilihat N×" benar-benar bisa naik.
3. Tombol unduh + putar/jeda di pemutar video layar penuh (termasuk video sekali-lihat).
4. Layar Teruskan jadi layar penuh.
5. Tema & layar diselaraskan dengan `design/`.

## Pendekatan bug

- **Lompat:** `progres` direset lewat `LaunchedEffect(io, idx, p.id)` yang korutinnya
  DIBATALKAN saat kunci berubah. Selama jari menahan, `progres` berhenti; saat dilepas
  timer melanjutkan dari posisi yang tersisa. Bila sisa < ~1 frame, status langsung
  maju. Perbaikan: saat jeda berakhir, jangan langsung lanjut — beri sisa waktu
  minimal 1,2 detik untuk status yang sedang tampil, dan tahan `lanjut()` selama
  jeda masih aktif (baca `diam` di dalam loop, bukan hanya saat menambah progres).
- **Dilihat N×:** hitungan per orang memang dibatasi protokol (satu receipt per
  penonton). Yang bisa dan masuk akal: **(a)** angka "dilihat N×" per penonton
  dihitung dari jumlah baris laporan (LID + nomor) — sudah; **(b)** tambahkan
  **hitungan tayangan per status** yang naik setiap kali daftar penonton dimuat
  ulang dan ada penonton baru, supaya pengguna melihat angkanya bergerak;
  **(c)** tampilkan label per-orang hanya bila > 1 (sudah). Keputusan: label
  "dilihat N×" per orang tetap tampil bila > 1, dan header lembar penonton
  menyebut total tayangan. Batas protokol dilaporkan ke pengguna; tidak ada cara
  klien untuk mengarang angka.

### Pembaruan 2026-12-07 (keputusan diganti)

Label per orang kini SELALU tampil ("Hari ini, 13:32 · dilihat 1×"): pengguna
mencari "berapa kali dilihat oleh orang yang sama" dan tidak menemukannya di mana
pun, karena angka 1 disembunyikan. Bukti `/api/diag-penonton` pada status video
sendiri (38 penonton): `kaliMaks = 1` — WhatsApp memang hanya mengirim SATU
laporan "dibaca" per orang per status, jadi angka di atas 1 baru muncul kalau
orang itu benar-benar membuka statusnya lagi.

## Pendekatan design

Satu perubahan token di `ui/theme/Color.kt` + `Theme.kt` + `Type.kt` (kaca terang,
teks biru-tinta, radius besar, aksen biru lembut), lalu komponen bersama baru
`ui/theme/Komponen.kt`: `KartuKaca`, `PilTerpilih`, `BarisKartu`, `TombolBulat`.
Layar menyusul per tahap dengan komponen itu. Wallpaper `latar.png` dipertahankan.

