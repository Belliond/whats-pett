// =========================================================
//  WhatsPett — mengunduh media yang belum tersimpan
//
//  LATAR BELAKANG BUG "stiker belum terunduh"
//
//  Media bisa masuk ke aplikasi lewat dua jalan:
//
//    1. Pesan langsung (events.Message) — diunduh seketika di
//       latar, jadi gelembungnya langsung berisi gambar.
//    2. Riwayat (history sync) — SENGAJA TIDAK diunduh, karena
//       satu potongan riwayat bisa berisi ratusan berkas dan
//       kuota pengguna akan habis. Barisnya hanya dicatat
//       keterangannya (jenis, MIME, ukuran).
//
//  Masalahnya: jalur (2) juga membuang BAHAN untuk mengunduh.
//  `petakanPesan` hanya menyimpan jenis/MIME/ukuran, sedangkan
//  untuk meminta berkas ke server WhatsApp kita butuh empat hal
//  lain: `direct_path`, `media_key`, `file_sha256`, dan
//  `file_enc_sha256`. Tanpa itu media dari riwayat TIDAK PERNAH
//  bisa diunduh — bukan gagal, memang tidak ada bahannya. Itulah
//  sebabnya stiker tampil "Stiker belum terunduh" selamanya,
//  walau koneksi sehat.
//
//  Perbaikan:
//
//    - kolom `media_path` / `media_kunci` / `media_sha` /
//      `media_enc_sha` menyimpan bahan itu (lihat store.go);
//    - berkas ini menyediakan `UnduhMedia` yang memakainya untuk
//      mengunduh saat pengguna benar-benar membutuhkannya;
//    - UI memberi tombol "Unduh" pada gelembung yang belum
//      berisi, jadi pengguna tidak lagi menemui jalan buntu.
//
//  CATATAN PENTING: berkas ini tidak menyentuh kolom `sekali_*`
//  maupun `cadangan_*`. Media sekali lihat tetap hanya keluar
//  lewat jalur `BukaSekaliLihat` yang sudah ada.
// =========================================================

package mobile

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

// mediaKunci adalah bahan mentah untuk mengunduh satu media.
//
// Nama field mengikuti istilah protobuf WhatsApp supaya mudah
// dicocokkan dengan dokumentasi whatsmeow.
type mediaKunci struct {
	// Path adalah `direct_path` di server WhatsApp.
	Path string
	// Kunci adalah `media_key` (32 byte).
	Kunci []byte
	// SHA adalah `file_sha256` dari berkas yang SUDAH didekripsi.
	SHA []byte
	// EncSHA adalah `file_enc_sha256` dari berkas terenkripsi.
	EncSHA []byte
}

// kosong melaporkan apakah tidak ada bahan yang bisa dipakai.
func (k *mediaKunci) kosong() bool {
	return k == nil || (k.Path == "" && len(k.Kunci) == 0)
}

// kunciDari mengambil bahan unduhan dari pesan protobuf.
//
// Mengembalikan nil kalau pesan itu tidak membawa media
// (mis. teks, lokasi, kartu kontak).
func kunciDari(muat any) *mediaKunci {
	d, ok := muat.(whatsmeow.DownloadableMessage)
	if !ok || d == nil {
		return nil
	}
	k := &mediaKunci{
		Path:   d.GetDirectPath(),
		Kunci:  d.GetMediaKey(),
		SHA:    d.GetFileSHA256(),
		EncSHA: d.GetFileEncSHA256(),
	}
	if k.kosong() {
		return nil
	}
	return k
}

// jenisMediaWhatsmeow menerjemahkan jenis pesan kita ke tipe media
// yang dikenal whatsmeow.
//
// Stiker memakai MediaImage: di protokol WhatsApp, stiker memang
// diunggah dan diunduh sebagai media gambar (MIME-nya WebP).
func jenisMediaWhatsmeow(jenis string) whatsmeow.MediaType {
	switch jenis {
	case "gambar", "stiker":
		return whatsmeow.MediaImage
	// GIF dan video bulat diunggah sebagai VIDEO biasa: GIF adalah
	// MP4 pendek, video bulat adalah VideoMessage di dalam
	// `ptvMessage`. Tanpa dua jenis ini, media dari riwayat yang
	// berkasnya belum terunduh tidak akan pernah bisa diunduh —
	// tombol Unduh selalu menjawab "tidak bisa diunduh".
	case "video", "gif", "ptv":
		return whatsmeow.MediaVideo
	case "audio", "suara":
		return whatsmeow.MediaAudio
	case "dokumen":
		return whatsmeow.MediaDocument
	default:
		return ""
	}
}

// ---------------------------------------------------------
//  Sisi basis data
// ---------------------------------------------------------

// kunciMedia tersimpan mengembalikan bahan unduhan satu pesan.
//
// `jenis` dan `mime` ikut dikembalikan karena pemanggil butuh
// keduanya untuk menentukan tipe media dan nama berkas lokal.
// Untuk pesan yang ditahan (ditarik pengirim), yang dibaca adalah
// kolom cadangan — di sanalah isinya masih tersimpan.
//
// PENTING: satu orang bisa punya pesan tersimpan di BEBERAPA JID
// (nomor telepon dan LID-nya). UI mengirim JID percakapan yang
// tampil, sedangkan barisnya bisa tersimpan di JID pasangannya.
// Karena itu pencariannya menelusuri seluruh JID gabungan; dulu
// hanya JID yang dikirim, sehingga media yang ada di pasangannya
// dilaporkan "tidak ditemukan".
func (s *Store) kunciMediaTersimpan(chat, id string) (mediaKunci, string, string, error) {
	var k mediaKunci
	var jenis, mime string
	var sha, encSha []byte

	jids := s.jidGabungan(chat)
	args := make([]any, 0, len(jids)+1)
	for _, j := range jids {
		args = append(args, j)
	}
	args = append(args, id)

	err := s.db.QueryRow(`
		select coalesce(case when ditahan = 1 then cadangan_jenis else jenis end, ''),
		       coalesce(case when ditahan = 1 then cadangan_media_mime else media_mime end, ''),
		       coalesce(media_path, ''),
		       media_kunci, media_sha, media_enc_sha
		  from pesan
		 where chat_jid in (`+tandaTanya(len(jids))+`) and id = ?
		 limit 1`, args...).
		Scan(&jenis, &mime, &k.Path, &k.Kunci, &sha, &encSha)
	if err != nil {
		return k, "", "", err
	}
	k.SHA = sha
	k.EncSHA = encSha
	return k, jenis, mime, nil
}

// pengirimPesan mengembalikan JID pengirim satu pesan. Dipakai
// saat meminta HP primer mengirim ulang pesan.
//
// Sama seperti kunciMediaTersimpan, pencariannya menelusuri semua
// JID gabungan karena barisnya bisa tersimpan di pasangan LID.
func (s *Store) pengirimPesan(chat, id string) string {
	jids := s.jidGabungan(chat)
	args := make([]any, 0, len(jids)+1)
	for _, j := range jids {
		args = append(args, j)
	}
	args = append(args, id)

	var jid string
	_ = s.db.QueryRow(
		`select coalesce(pengirim, '') from pesan
		  where chat_jid in (`+tandaTanya(len(jids))+`) and id = ? limit 1`,
		args...).Scan(&jid)
	return jid
}

// jangkarRiwayat mencari pesan TERDEKAT yang LEBIH BARU dari
// sebuah pesan, untuk dijadikan titik jangkar permintaan riwayat.
//
// `BuildHistorySyncRequest` meminta pesan-pesan yang berada SEBELUM
// titik jangkar. Jadi untuk memulihkan pesan X, jangkarnya harus
// pesan sesudah X — bukan X itu sendiri.
//
// Mengembalikan ok=false kalau pesan X adalah yang terbaru di
// percakapan itu: tidak ada titik jangkar, sehingga isinya tidak
// bisa diminta lewat jalur ini.
func (s *Store) jangkarRiwayat(chat, id string) (Pesan, bool) {
	jids := s.jidGabungan(chat)
	args := make([]any, 0, len(jids)+1)
	for _, j := range jids {
		args = append(args, j)
	}
	args = append(args, id)

	var waktu int64
	err := s.db.QueryRow(
		`select coalesce(waktu, 0) from pesan
		  where chat_jid in (`+tandaTanya(len(jids))+`) and id = ? limit 1`,
		args...).Scan(&waktu)
	if err != nil {
		return Pesan{}, false
	}

	args2 := make([]any, 0, len(jids)+1)
	for _, j := range jids {
		args2 = append(args2, j)
	}
	args2 = append(args2, waktu)

	rows, err := s.db.Query(`select `+kolomTampil+`
		  from pesan p
		 where p.chat_jid in (`+tandaTanya(len(jids))+`) and p.waktu > ?
		 order by p.waktu asc limit 1`, args2...)
	if err != nil {
		return Pesan{}, false
	}
	defer rows.Close()
	if !rows.Next() {
		return Pesan{}, false
	}
	p, err := bacaPesan(rows)
	if err != nil {
		return Pesan{}, false
	}
	p.ChatJID = chat
	return p, true
}

// ---------------------------------------------------------
//  Minta kirim ulang dari HP primer
// ---------------------------------------------------------

// mintaRiwayatUlang meminta HP primer mengirim ULANG potongan
// riwayat yang memuat satu pesan tertentu.
//
// Ini jalur cadangan saat `mintaUlangMedia` tidak dijawab.
// `PLACEHOLDER_MESSAGE_RESEND` hanya dipakai WhatsApp untuk pesan
// yang GAGAL didekripsi; untuk pesan yang sudah pernah diterima
// utuh (hanya kuncinya tidak tersimpan), HP primer menganggap
// tidak ada yang perlu dikirim ulang dan diam saja.
//
// Riwayat on-demand berbeda: isinya potongan percakapan, dan tiap
// pesan di dalamnya membawa kunci unduhannya lagi. Potongan itu
// masuk lewat `handleHistorySync` → `serapRiwayat`, yang sekarang
// ikut menyimpan kunci.
//
// Mengembalikan true kalau kunci unduhan akhirnya tersedia.
func (b *Bridge) mintaRiwayatUlang(chat, id string) bool {
	c := b.klien()
	if c == nil || !c.IsConnected() {
		return false
	}
	chatJID, err := types.ParseJID(chat)
	if err != nil {
		return false
	}

	jangkar, ada := b.store.jangkarRiwayat(chat, id)
	if !ada {
		// Pesan yang diminta adalah yang terbaru: tidak ada pesan
		// sesudahnya untuk dijadikan titik jangkar.
		b.catat("minta riwayat ulang: tidak ada pesan yang lebih baru sebagai jangkar")
		return false
	}

	info := &types.MessageInfo{
		MessageSource: types.MessageSource{Chat: chatJID},
		ID:            types.MessageID(jangkar.ID),
		Timestamp:     time.UnixMilli(jangkar.Waktu),
	}
	info.IsFromMe = jangkar.DariSaya

	b.catat(fmt.Sprintf("minta riwayat ulang: chat=%s jangkar=%s", chat, jangkar.ID))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	_, err = c.SendPeerMessage(ctx, c.BuildHistorySyncRequest(info, 50))
	cancel()
	if err != nil {
		b.catatGalat("minta riwayat ulang gagal: " + err.Error())
		return false
	}

	// Riwayat datang sebagai potongan; beri waktu lebih panjang
	// daripada permintaan resend karena isinya bisa besar.
	for i := 0; i < 20; i++ {
		time.Sleep(1500 * time.Millisecond)
		k, _, _, err := b.store.kunciMediaTersimpan(chat, id)
		if err == nil && !k.kosong() {
			return true
		}
	}
	return false
}

// mintaUlangMedia meminta HP primer mengirim ULANG satu pesan.
//
// Dipakai untuk baris yang sudah tersimpan SEBELUM bahan unduhan
// ikut dicatat: barisnya ada, jenis dan ukurannya diketahui, tetapi
// kunci unduhannya tidak pernah tersimpan. Tanpa jalan ini, media
// seperti itu tidak akan bisa diunduh selamanya.
//
// HP primer menjawab dengan isi pesan lengkap (termasuk kunci
// unduhan). Jawaban itu masuk lewat `handleMessage` dengan
// `UnavailableRequestID` terisi, lalu kuncinya ikut tersimpan dan
// berkasnya langsung diunduh.
//
// Mengembalikan true kalau kunci unduhan akhirnya tersedia.
func (b *Bridge) mintaUlangMedia(chat, id string) bool {
	c := b.klien()
	if c == nil || !c.IsConnected() {
		return false
	}
	chatJID, err := types.ParseJID(chat)
	if err != nil {
		return false
	}
	sender := b.store.pengirimPesan(chat, id)
	senderJID, err := types.ParseJID(sender)
	if err != nil || senderJID.IsEmpty() {
		// Tanpa pengirim yang jelas, permintaan tidak bisa diarahkan.
		return false
	}

	b.catat(fmt.Sprintf("minta ulang media: chat=%s id=%s pengirim=%s", chat, id, sender))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	_, err = c.SendPeerMessage(ctx, c.BuildUnavailableMessageRequest(chatJID, senderJID, id))
	cancel()
	if err != nil {
		b.catatGalat("minta ulang media gagal: " + err.Error())
		return false
	}

	// Jawaban HP primer tidak datang seketika; tunggu sampai kunci
	// unduhannya benar-benar tersimpan.
	for i := 0; i < 12; i++ {
		time.Sleep(1500 * time.Millisecond)
		k, _, _, err := b.store.kunciMediaTersimpan(chat, id)
		if err == nil && !k.kosong() {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------
//  Unduh
// ---------------------------------------------------------

// UnduhMedia mengunduh berkas media satu pesan yang sebelumnya
// hanya tercatat keterangannya (mis. dari riwayat).
//
// Dipanggil dari UI saat pengguna menekan "Unduh" pada gelembung
// yang belum berisi. Hasilnya JSON berisi nama berkas lokal yang
// baru ditempelkan ke pesannya.
func (b *Bridge) UnduhMedia(chat, id string) (string, error) {
	if chat == "" || id == "" {
		return "", errors.New("percakapan atau pesan tidak disebutkan")
	}

	k, jenis, mime, err := b.store.kunciMediaTersimpan(chat, id)
	if err != nil {
		return "", fmt.Errorf("pesan tidak ditemukan: %w", err)
	}
	if k.kosong() {
		// Baris lama (tersimpan sebelum bahan unduhan ikut
		// dicatat) tidak punya kunci. Dua jalan dicoba berurutan:
		//
		//   1. minta HP primer mengirim ulang PESAN itu
		//      (PLACEHOLDER_MESSAGE_RESEND);
		//   2. kalau diam — biasa terjadi kalau pesannya dulu
		//      berhasil didekripsi, hanya kuncinya tidak
		//      tersimpan — minta potongan RIWAYAT yang memuatnya.
		//
		// Keduanya berakhir dengan kunci tersimpan lewat jalur
		// yang sudah ada; tidak ada logika sekali-lihat yang
		// tersentuh.
		berhasil := b.mintaUlangMedia(chat, id) || b.mintaRiwayatUlang(chat, id)
		if berhasil {
			k, jenis, mime, err = b.store.kunciMediaTersimpan(chat, id)
			if err != nil {
				return "", fmt.Errorf("pesan tidak ditemukan: %w", err)
			}
		}
	}
	if k.kosong() {
		// Bukan kegagalan sementara: barisnya memang tidak
		// menyimpan bahan unduhan, dan HP primer tidak menjawab.
		return "", errors.New("berkas pesan ini tidak bisa diunduh: HP utama tidak mengirim ulang kuncinya")
	}

	t := jenisMediaWhatsmeow(jenis)
	if t == "" {
		return "", fmt.Errorf("jenis media %q tidak bisa diunduh", jenis)
	}

	c := b.klien()
	if c == nil || !c.IsConnected() {
		return "", errors.New("belum tersambung ke WhatsApp")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	data, err := c.DownloadMediaWithPath(ctx, k.Path, k.EncSHA, k.SHA, k.Kunci, t, "", false)
	if err != nil {
		return "", fmt.Errorf("gagal mengunduh: %w", err)
	}
	if len(data) == 0 {
		return "", errors.New("server mengirim berkas kosong")
	}

	nama := amanNama(id) + "." + ekstensi(mime, jenis)
	dir := filepath.Join(b.dataDir, "media")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("gagal menyiapkan folder media: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, nama), data, 0o600); err != nil {
		return "", fmt.Errorf("gagal menyimpan berkas: %w", err)
	}

	// `sekaliLihat` diisi false dengan sengaja: media sekali lihat
	// tidak pernah lewat jalur ini (UI tidak menampilkan tombol
	// unduh untuknya), jadi penanda `sekali_isi` tidak boleh
	// tersentuh dari sini.
	//
	// JID-nya dicari lewat `jidPesan`: baris pesan bisa tersimpan
	// di JID pasangan (LID), sedangkan UI mengirim JID percakapan
	// yang tampil. Menulis ke JID yang salah membuat berkasnya
	// tidak pernah terlihat.
	jidBaris := b.store.jidPesan(chat, id)
	if err := b.store.setMedia(jidBaris, id, mime, nama, int64(len(data)), false); err != nil {
		return "", fmt.Errorf("gagal mencatat berkas: %w", err)
	}

	b.perbaruiCuplikan(jidBaris)
	b.emitUpdate(jidBaris)
	b.emitUpdate(chat)
	b.catat(fmt.Sprintf("unduh media: chat=%s id=%s jenis=%s ukuran=%d",
		jidBaris, id, jenis, len(data)))

	return jadian(map[string]any{
		"berkas": nama,
		"jenis":  jenis,
		"mime":   mime,
		"ukuran": len(data),
	})
}

// MediaTertunda menghitung media yang tercatat tetapi berkasnya
// belum ada. Dipakai untuk diagnosa: kalau angkanya besar, berarti
// unduhan memang belum pernah berjalan, bukan gagal sesaat.
func (b *Bridge) MediaTertunda() (string, error) {
	rows, err := b.store.db.Query(`
		select jenis, count(*)
		  from pesan
		 where coalesce(media_berkas, '') = ''
		   and coalesce(media_mime, '') <> ''
		   and jenis in ('gambar', 'video', 'gif', 'ptv', 'audio', 'stiker', 'dokumen')
		 group by jenis order by count(*) desc`)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	out := map[string]int{}
	total := 0
	for rows.Next() {
		var jenis string
		var n int
		if err := rows.Scan(&jenis, &n); err != nil {
			return "", err
		}
		out[jenis] = n
		total += n
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	return jadian(map[string]any{"perJenis": out, "total": total})
}

// UnduhSuaraStiker memastikan audio milik stiker bersuara sudah ada
// di folder media, lalu mengembalikan nama berkasnya.
//
// Dipanggil dari UI saat pengguna menekan ikon suara pada stiker.
// Kalau audionya sudah terunduh (jalur pesan langsung), tidak ada
// kerja jaringan sama sekali.
func (b *Bridge) UnduhSuaraStiker(chat, id string) (string, error) {
	if chat == "" || id == "" {
		return "", errors.New("percakapan atau pesan tidak disebutkan")
	}
	// UI mengirim JID percakapan yang tampil; barisnya bisa tersimpan di
	// JID pasangannya (LID), seperti pada UnduhMedia.
	jid := b.jidPesan(chat, id)
	p, err := b.store.ambilSatuPesan(jid, id)
	if err != nil {
		return "", fmt.Errorf("pesan tidak ditemukan: %w", err)
	}
	if p.AudioMime == "" {
		return "", errors.New("stiker ini tidak bersuara")
	}
	if p.AudioStiker != "" {
		if _, err := os.Stat(filepath.Join(b.dataDir, "media", p.AudioStiker)); err == nil {
			return p.AudioStiker, nil
		}
	}
	b.unduhAudioStiker(p, nil)
	p, err = b.store.ambilSatuPesan(jid, id)
	if err != nil {
		return "", fmt.Errorf("pesan tidak ditemukan: %w", err)
	}
	if p.AudioStiker == "" {
		return "", errors.New("suara stiker belum bisa diunduh")
	}
	if _, err := os.Stat(filepath.Join(b.dataDir, "media", p.AudioStiker)); err != nil {
		// Nama lama menunjuk berkas yang sudah tidak ada; jangan
		// dilaporkan berhasil, nanti pemutarnya gagal membuka berkas.
		_ = b.store.setAudioStiker(jid, id, p.AudioMime, "")
		return "", errors.New("berkas suara stiker tidak ditemukan")
	}
	return p.AudioStiker, nil
}
