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
	"slices"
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

	b.simpanStatusKiriman(string(resp.ID), Pesan{
		Jenis: "teks", Teks: teks, Warna: warna, Font: font,
	})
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
	data, err := b.bacaBerkasMedia(berkas, batasUkuranMedia)
	if err != nil {
		return "", err
	}
	if len(data) == 0 {
		return "", errors.New("berkas kosong")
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

// BalasStatus membalas satu pembaruan status.
//
// Balasan status BUKAN pesan ke `status@broadcast`: WhatsApp
// mengirimnya sebagai pesan biasa ke percakapan pengirim status,
// dengan ContextInfo yang menunjuk balik ke status itu. Tanpa
// `RemoteJID` status, penerima tidak tahu ini balasan status.
func (b *Bridge) BalasStatus(pengirim, id, teks string) (string, error) {
	teks = strings.TrimSpace(teks)
	if teks == "" {
		return "", errors.New("balasan kosong")
	}
	tujuan, err := types.ParseJID(pengirim)
	if err != nil {
		return "", errors.New("jid pengirim status tidak sah")
	}
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return "", errors.New("belum tertaut")
	}

	msg := &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{
		Text: proto.String(teks),
		ContextInfo: &waE2E.ContextInfo{
			StanzaID:    proto.String(id),
			Participant: proto.String(pengirim),
			RemoteJID:   proto.String(chatStatus),
		},
	}}
	ctx, batal := konteksKirim()
	defer batal()
	resp, err := c.SendMessage(ctx, tujuan, msg)
	if err != nil {
		return "", err
	}
	// Simpan sebagai pesan biasa di percakapan pengirim supaya
	// balasan langsung muncul di sana.
	b.simpanKiriman(b.chatTampil(tujuan.String()), string(resp.ID), Pesan{
		Jenis: "teks", Teks: teks,
	}, KirimKonteks{BalasID: id, BalasPengirim: pengirim, BalasTeks: "Status"})
	return string(resp.ID), nil
}

// ReaksiStatus mengirim reaksi cepat (emoji) ke satu status.
func (b *Bridge) ReaksiStatus(pengirim, id, emoji string) error {
	if emoji == "" {
		return errors.New("emoji kosong")
	}
	pengirimJID, err := types.ParseJID(pengirim)
	if err != nil {
		return errors.New("jid pengirim status tidak sah")
	}
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return errors.New("belum tertaut")
	}
	ctx, batal := konteksKirim()
	defer batal()
	_, err = c.SendMessage(ctx, types.StatusBroadcastJID,
		c.BuildReaction(types.StatusBroadcastJID, pengirimJID, types.MessageID(id), emoji))
	return err
}

// HapusStatus menarik kembali status milik sendiri dan membuang
// barisnya (beserta berkas media) dari perangkat ini.
// PenontonStatus mengembalikan siapa saja yang sudah menonton salah
// satu status KITA, terbaru lebih dulu. Status orang lain tidak
// menyimpan daftar ini — WhatsApp juga tidak menampilkannya.
func (b *Bridge) PenontonStatus(id string) (string, error) {
	if id == "" {
		return "[]", nil
	}
	ts, err := b.store.daftarTandaTerima(chatStatus, id)
	if err != nil {
		return "", err
	}
	// Nama penonton diambil dari nama TERKUAT untuk ORANG itu
	// (kustom > buku telepon > nama WhatsApp), bukan dari push name
	// yang cuma menempel di baris LID-nya. Penonton hampir selalu
	// datang sebagai LID; nama buku alamatnya ada di baris nomor
	// telepon, jadi tanpa penggabungan ini daftar "Dilihat oleh"
	// menampilkan username pilihan pemilik akun — bukan nama kontak.
	peta := b.store.petaPasangan()
	namaOrang, _ := b.store.petaNamaOrang(peta, true)
	hasil := make([]TandaTerima, 0, len(ts))
	ada := make(map[string]int, len(ts))
	for _, t := range ts {
		kunci := b.store.orangDariJID(t.JID)
		if n := namaOrang[kunciKontak(kunci)]; n != "" {
			t.Nama = n
		}
		// Satu orang bisa melapor dari dua perangkat/JID (LID dan nomor
		// teleponnya); tampilkan sekali saja seperti WhatsApp — tetapi
		// hitungan "dilihat N×" dari baris kembar itu DIGABUNG, bukan
		// dibuang. Dulu baris kedua dilewati begitu saja, sehingga
		// hitungan selalu 1 walau laporan datang berkali-kali dari dua
		// JID milik orang yang sama.
		// Kunci kelompok adalah identitas ORANG (nomor telepon kalau
		// pasangannya diketahui, selain itu JID tanpa akhiran
		// perangkat) — bukan nama. Dulu dikelompokkan per nama,
		// sehingga dua orang yang kebetulan bernama sama dianggap
		// satu penonton.
		if i, sudah := ada[kunci]; sudah {
			// Gabungkan dengan MENJUMLAHKAN: satu orang bisa melapor
			// dari dua alamat (LID dan nomor), dan tiap laporan adalah
			// satu kali menonton. Dulu yang diambil cuma nilai
			// terbesar, sehingga kedua laporan "1×" tetap terbaca 1×.
			hasil[i].Kali += t.Kali
			if t.Waktu > hasil[i].Waktu {
				hasil[i].Waktu = t.Waktu
			}
			continue
		}
		ada[kunci] = len(hasil)
		hasil = append(hasil, t)
	}
	// WhatsApp menampilkan penonton terbaru di atas; daftar dari
	// penyimpanan urut lama->baru, jadi balik di sini saja (bukan di
	// query bersama yang juga dipakai "dibaca oleh" grup).
	slices.SortStableFunc(hasil, func(a, b TandaTerima) int {
		switch {
		case a.Waktu > b.Waktu:
			return -1
		case a.Waktu < b.Waktu:
			return 1
		default:
			return 0
		}
	})
	return jadian(hasil)
}

func (b *Bridge) HapusStatus(id string) error {
	if id == "" {
		return errors.New("id status kosong")
	}
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return errors.New("belum tertaut")
	}
	ctx, batal := konteksKirim()
	defer batal()
	if _, err := c.SendMessage(ctx, types.StatusBroadcastJID,
		c.BuildRevoke(types.StatusBroadcastJID, types.EmptyJID, types.MessageID(id))); err != nil {
		return err
	}
	var berkas string
	_ = b.store.db.QueryRow(
		`select coalesce(media_berkas, '') from pesan where chat_jid = ? and id = ?`,
		chatStatus, id).Scan(&berkas)
	if _, err := b.store.db.Exec(
		`delete from pesan where chat_jid = ? and id = ?`, chatStatus, id); err != nil {
		return err
	}
	if berkas != "" {
		_ = os.Remove(filepath.Join(b.dataDir, "media", berkas))
	}
	b.emitUpdate(chatStatus)
	return nil
}

// TandaiStatusDibaca mencatat satu pembaruan sudah ditonton, LOKAL
// saja. Tidak ada tanda "sudah dilihat" yang dikirim ke pengirim.
//
// Akibatnya nama kita tidak pernah muncul di daftar penonton status
// orang lain. Arah sebaliknya tidak terpengaruh: laporan baca dari
// orang yang menonton status KITA tetap diterima dan ditampilkan,
// karena itu ditangani di kejadian.go, bukan di sini.
func (b *Bridge) TandaiStatusDibaca(pengirim, id string) error {
	if id == "" || pengirim == "" {
		return nil
	}
	if err := b.store.tandaiStatusDibaca(pengirim, id); err != nil {
		return err
	}
	b.emitUpdate(chatStatus)
	return nil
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
