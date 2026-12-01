// =========================================================
//  WhatsPett — pembaruan status (status@broadcast)
//
//  Status adalah pesan biasa yang dialamatkan ke JID semu
//  `status@broadcast` dan kedaluwarsa setelah 24 jam. WhatsPett
//  memakai kembali tabel `pesan` untuk menyimpannya (lihat
//  store.simpanStatus), jadi semua mesin media — kunci unduhan,
//  berkas lokal, MIME — langsung bekerja tanpa jalur kedua.
//
//  Berkas ini hanya berisi aksi sisi-KLIEN: mengirim status,
//  menandainya sudah dilihat, dan menyapu yang kedaluwarsa.
//  Penerimaan status ada di bridge.simpanStatus.
// =========================================================

package mobile

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// umurStatus adalah masa berlaku pembaruan status di WhatsApp.
const umurStatus = 24 * time.Hour

// KirimStatusTeks mengirim status berupa teks berwarna.
//
// `warna` adalah ARGB (mis. 0xFF1FA15A) dan `font` salah satu gaya
// yang dikenal WhatsApp (0 = sistem, 1 = tebal, ...). Keduanya
// hanya memengaruhi tampilan di sisi penerima. Tipe `int64` dipakai
// supaya jembatan gomobile memetakannya ke `long` Java tanpa
// kehilangan bit warna.
func (b *Bridge) KirimStatusTeks(teks string, warna int64, font int64) (string, error) {
	teks = strings.TrimSpace(teks)
	if teks == "" {
		return "", errors.New("teks status kosong")
	}
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return "", errors.New("belum tertaut")
	}

	msg := &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{
		Text:           proto.String(teks),
		BackgroundArgb: proto.Uint32(uint32(warna)),
		Font:           waE2E.ExtendedTextMessage_FontType(int32(font)).Enum(),
	}}
	ctx, batal := konteksKirim()
	defer batal()
	resp, err := c.SendMessage(ctx, types.StatusBroadcastJID, msg)
	if err != nil {
		return "", err
	}

	b.simpanStatusKiriman(string(resp.ID), Pesan{Jenis: "teks", Teks: teks})
	return string(resp.ID), nil
}

// KirimStatusMedia mengirim status berupa gambar atau video.
//
// `jenis` hanya "gambar" atau "video": keduanya yang lazim dipakai
// di status. Berkas dibaca dari penyimpanan lokal, diunggah, lalu
// salinannya disimpan supaya "Status saya" langsung bisa diputar
// tanpa mengunduh ulang.
func (b *Bridge) KirimStatusMedia(berkas, jenis, teks string) (string, error) {
	if jenis != "gambar" && jenis != "video" {
		return "", errors.New("status hanya mendukung gambar atau video")
	}
	data, err := os.ReadFile(berkas)
	if err != nil {
		return "", err
	}
	if len(data) == 0 {
		return "", errors.New("berkas kosong")
	}
	if len(data) > batasUkuranMedia {
		return "", errors.New("berkas terlalu besar")
	}
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return "", errors.New("belum tertaut")
	}

	nama := filepath.Base(berkas)
	mime := mimeDari(jenis, nama)
	appInfo := whatsmeow.MediaImage
	if jenis == "video" {
		appInfo = whatsmeow.MediaVideo
	}

	ctx, batal := konteksKirim()
	defer batal()
	up, err := c.Upload(ctx, data, appInfo)
	if err != nil {
		return "", err
	}

	var msg *waE2E.Message
	if jenis == "video" {
		msg = &waE2E.Message{VideoMessage: &waE2E.VideoMessage{
			URL:           proto.String(up.URL),
			DirectPath:    proto.String(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    proto.Uint64(up.FileLength),
			Mimetype:      proto.String(mime),
			Caption:       optStr(teks),
		}}
	} else {
		msg = &waE2E.Message{ImageMessage: &waE2E.ImageMessage{
			URL:           proto.String(up.URL),
			DirectPath:    proto.String(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    proto.Uint64(up.FileLength),
			Mimetype:      proto.String(mime),
			Caption:       optStr(teks),
		}}
	}

	resp, err := c.SendMessage(ctx, types.StatusBroadcastJID, msg)
	if err != nil {
		return "", err
	}
	id := string(resp.ID)
	b.simpanStatusKiriman(id, Pesan{
		Jenis:       jenis,
		Teks:        teks,
		MediaMime:   mime,
		MediaNama:   nama,
		MediaUkuran: int64(len(data)),
	})

	// Simpan berkasnya lokal supaya status sendiri bisa ditonton
	// tanpa jaringan. Berkas ditulis SETELAH barisnya ada, karena
	// setMedia hanya memperbarui baris yang sudah tersimpan.
	simpanNama := amanNama(id) + "." + ekstensi(mime, jenis)
	dir := filepath.Join(b.dataDir, "media")
	if err := os.MkdirAll(dir, 0o700); err == nil {
		if err := os.WriteFile(filepath.Join(dir, simpanNama), data, 0o600); err == nil {
			_ = b.store.setMedia(chatStatus, id, mime, simpanNama, int64(len(data)), false)
		}
	}
	b.emitUpdate(chatStatus)
	return id, nil
}

// simpanStatusKiriman mencatat salinan status yang baru kita kirim.
func (b *Bridge) simpanStatusKiriman(id string, p Pesan) {
	p.ID = id
	p.Pengirim = b.MyJID()
	p.DariSaya = true
	p.Dibaca = true
	if p.Waktu == 0 {
		p.Waktu = time.Now().UnixMilli()
	}
	_, _ = b.store.simpanStatus(p)
	b.emitUpdate(chatStatus)
}

// TandaiStatusDibaca mencatat satu pembaruan sudah ditonton dan
// mengirim tanda "sudah dilihat" ke pengirimnya.
//
// Tanda lokal ditulis lebih dulu: cincin di tab langsung berubah
// tanpa menunggu server. Kalau pengiriman tanda gagal, pembuat
// status memang tidak melihat "sudah dilihat" — tetapi pengguna
// tetap sudah menontonnya, jadi status lokal itu yang benar.
func (b *Bridge) TandaiStatusDibaca(pengirim, id string) error {
	if id == "" {
		return nil
	}
	if pengirim == "" {
		return nil
	}
	if err := b.store.tandaiStatusDibaca(pengirim, id); err != nil {
		return err
	}
	b.emitUpdate(chatStatus)

	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return nil
	}
	pengirimJID, err := types.ParseJID(pengirim)
	if err != nil {
		return nil
	}
	ctx, batal := konteksKirim()
	defer batal()
	return c.MarkRead(ctx,
		[]types.MessageID{types.MessageID(id)}, time.Now(),
		types.StatusBroadcastJID, pengirimJID)
}

// bersihkanStatusLama membuang status yang lewat 24 jam beserta
// berkas medianya. Dijalankan sekali saat aplikasi mulai.
func (b *Bridge) bersihkanStatusLama() {
	if b.store == nil {
		return
	}
	berkas, err := b.store.hapusStatusKedaluwarsa(
		time.Now().Add(-umurStatus).UnixMilli())
	if err != nil {
		return
	}
	for _, nama := range berkas {
		_ = os.Remove(filepath.Join(b.dataDir, "media", nama))
	}
}