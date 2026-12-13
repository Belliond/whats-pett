// =========================================================
//  WhatsPett — mengirim pesan (selain teks biasa)
//
//  Semua fungsi di sini mengikuti pola yang sama:
//
//    1. simpan baris sementara (status 0 = sedang dikirim) lalu
//       beri tahu UI LANGSUNG — gelembung muncul seketika;
//    2. bangun pesan waE2E dan kirim lewat whatsmeow;
//    3. ganti ID sementara dengan ID asli dari server (atau tandai
//       gagal kalau pengiriman tidak jadi).
//
//  Langkah 1+3 perlu karena whatsmeow TIDAK memantulkan pesan yang
//  kita kirim sebagai kejadian. Tanpa salinan lokal gelembungnya
//  tidak muncul sampai aplikasi dibuka ulang; tanpa langkah 1 yang
//  mendahului jaringan, pengguna melihat jeda kosong setelah menekan
//  kirim.
//
//  Catatan penting soal media: berkas diunggah ke server WhatsApp
//  lebih dulu (Upload), lalu hasilnya dirangkai jadi pesan
//  (ImageMessage/VideoMessage/...). MediaKey dan hash dari
//  UploadResponse WAJIB dipakai apa adanya — kalau dihitung ulang,
//  penerima tidak bisa membuka berkasnya.
// =========================================================

package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// KirimKonteks membungkus semua yang dibutuhkan untuk mengirim
// satu pesan. Dikirim sebagai JSON dari Kotlin supaya gomobile
// tidak perlu tahu struct yang rumit.
type KirimKonteks struct {
	// BalasID + BalasPengirim: kutipan pesan yang dibalas.
	BalasID       string `json:"balasId,omitempty"`
	BalasPengirim string `json:"balasPengirim,omitempty"`
	// BalasTeks hanya dipakai salinan lokal: WhatsApp mengisi
	// sendiri kutipan di sisi penerima, tapi salinan kita perlu
	// tahu teks yang dikutip supaya gelembungnya menampilkan
	// kutipan, bukan kosong.
	BalasTeks string `json:"balasTeks,omitempty"`
	// EditID: kalau diisi, ini pesan EDIT, bukan pesan baru.
	EditID string `json:"editId,omitempty"`
	// Durasi suara dalam DETIK; dipakai pesan suara (PTT) supaya
	// penerima tidak menampilkan 0 detik.
	Durasi int64 `json:"durasi,omitempty"`
	// Teruskan: tandai pesan sebagai diteruskan.
	Teruskan bool `json:"teruskan,omitempty"`
	// HD: kirim gambar/video pada resolusi penuh. Go TIDAK
	// mengecilkan atau mengompres berkas media di jalur kirim —
	// berkas dikirim apa adanya — jadi flag ini hanya mengunci niat
	// itu: jangan tambahkan pengecilan untuk jalur biasa.
	HD bool `json:"hd,omitempty"`
	// SekaliLihat: penerima hanya bisa membuka media satu kali.
	SekaliLihat bool `json:"sekaliLihat,omitempty"`
}

// batasUkuranMedia adalah batas aman unggahan WhatsApp.
const batasUkuranMedia = 100 << 20 // 100 MB

// batasUkuranDokumen sedikit lebih besar: WhatsApp mengizinkan
// dokumen sampai 2 GB, tapi kita batasi supaya tidak menghabiskan
// kuota tanpa peringatan.
const batasUkuranDokumen = 100 << 20

// bacaBerkasMedia membaca berkas kirim dengan tiga pemeriksaan
// SEBELUM isinya dibaca: berkas biasa (bukan folder/device/FIFO),
// ukuran tidak melebihi batas, dan letaknya di dalam folder
// aplikasi. Urutannya penting — jalur berkas datang dari Kotlin
// lewat API, jadi tanpa pemeriksaan ini berkas apa pun di perangkat
// (termasuk penyimpanan bersama) bisa dibaca lalu diunggah.
func (b *Bridge) bacaBerkasMedia(berkas string, batas int64) ([]byte, error) {
	f, err := os.Stat(berkas)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca berkas: %w", err)
	}
	if !f.Mode().IsRegular() {
		return nil, errors.New("berkas bukan berkas biasa")
	}
	if f.Size() > batas {
		return nil, fmt.Errorf("berkas terlalu besar (%d MB, batas %d MB)",
			f.Size()>>20, batas>>20)
	}
	if !b.diDalamFolderAplikasi(berkas) {
		return nil, errors.New("berkas di luar folder aplikasi")
	}
	data, err := os.ReadFile(berkas)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca berkas: %w", err)
	}
	return data, nil
}

// diDalamFolderAplikasi memastikan berkas ada di bawah folder data
// atau cache aplikasi, bukan di penyimpanan bersama atau folder
// aplikasi lain. dataDir adalah <filesDir> (akun utama) atau
// <filesDir>/akunNNN, sedangkan cache adalah saudara filesDir.
// Stiker dan GIF selalu berada di <filesDir>/stiker dan
// <filesDir>/gif, walau akun lain sedang aktif.
//
// shortcut: pemeriksaan memakai jalur, bukan symlink yang sudah
// diselesaikan; aman selama hanya aplikasi ini yang bisa menulis ke
// folder privatnya. Ganti ke filepath.EvalSymlinks kalau nanti ada
// jalur yang bisa ditulis pihak luar.
func (b *Bridge) diDalamFolderAplikasi(berkas string) bool {
	ab, err := filepath.Abs(berkas)
	if err != nil {
		return false
	}
	induk := filepath.Dir(b.dataDir)
	for _, akar := range []string{
		b.dataDir,
		filepath.Join(induk, "cache"),
		filepath.Join(filepath.Dir(induk), "cache"),
		filepath.Join(induk, "stiker"),
		filepath.Join(induk, "gif"),
	} {
		akarAbs, err := filepath.Abs(akar)
		if err != nil {
			continue
		}
		rel, err := filepath.Rel(akarAbs, ab)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		return true
	}
	return false
}

// konteksKirim memberi batas tunggu pada setiap panggilan kirim.
//
// Tanpa batas, jaringan yang putus di tengah jalan membuat panggilan
// menggantung selamanya: tombol kirim berputar terus, gelembung pesan
// tidak pernah muncul, dan tidak ada galat yang bisa ditampilkan.
func konteksKirim() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 2*time.Minute)
}

// kirimDenganBatas mengirim satu pesan dengan batas tunggu konteksKirim.
func kirimDenganBatas(c *whatsmeow.Client, tujuan types.JID, msg *waE2E.Message) (whatsmeow.SendResponse, error) {
	ctx, batal := konteksKirim()
	defer batal()
	return c.SendMessage(ctx, tujuan, msg)
}

// siapkanKirim memeriksa klien + JID dan mengembalikan keduanya.
func (b *Bridge) siapkanKirim(chat string) (*whatsmeow.Client, types.JID, error) {
	tujuan, err := types.ParseJID(chat)
	if err != nil {
		return nil, types.EmptyJID, fmt.Errorf("jid tidak sah: %w", err)
	}
	c := b.klien()
	if c == nil {
		return nil, types.EmptyJID, errors.New("klien belum siap")
	}
	if !c.IsLoggedIn() {
		return nil, types.EmptyJID, errors.New("belum tertaut")
	}
	return c, tujuan, nil
}

// sebutanDalamText menyiapkan tag grup untuk dikirim.
//
// WhatsApp mengenali tag dari teks "@<nomor/LID>" DITAMBAH daftar JID di
// contextInfo.mentionedJID; nama tampilan tidak dikenali. Kotak ketik
// kita menyisipkan "@<nama>" supaya enak dibaca, jadi di sini nama itu
// dipetakan ke bentuk nomor dan JID-nya dikumpulkan.
//
// Nama dicocokkan dengan daftar anggota grup tersimpan (sumber yang sama
// dengan saran tag di layar). Anggota tanpa nama dicocokkan lewat
// nomornya. Kalau dua anggota bernama sama, yang pertama dipakai
// (admin lebih dulu — lihat daftarAnggota).
//
// Hasil keduanya dikembalikan: teks berisi nomor untuk server, dan
// daftar `Sebutan` berguna untuk menyorot tag di gelembung.
func (b *Bridge) sebutanDalamText(chat, teks string) (string, []Sebutan) {
	if b.store == nil || !strings.Contains(teks, "@") {
		return teks, nil
	}
	anggota, err := b.store.daftarAnggota(chat)
	if err != nil || len(anggota) == 0 {
		return teks, nil
	}
	// Nama terpanjang dulu: "@Budi Santoso" jangan dipotong "@Budi".
	sort.SliceStable(anggota, func(i, j int) bool {
		return len(anggota[i].Nama) > len(anggota[j].Nama)
	})
	var hasil []Sebutan
	for _, a := range anggota {
		user, _, _ := strings.Cut(a.JID, "@")
		token := a.Nama
		if token == "" {
			token = user
		}
		if token == "" || !strings.Contains(teks, "@"+token) {
			continue
		}
		teks = strings.ReplaceAll(teks, "@"+token, "@"+user)
		hasil = append(hasil, Sebutan{JID: a.JID, Nama: token})
	}
	return teks, hasil
}

// jidsDari mengambil JID dari daftar sebutan untuk
// `contextInfo.mentionedJID`.
func jidsDari(s []Sebutan) []string {
	if len(s) == 0 {
		return nil
	}
	out := make([]string, len(s))
	for i, x := range s {
		out[i] = x.JID
	}
	return out
}

// konteksPesan merangkai ContextInfo untuk balasan/teruskan.
func konteksPesan(chat string, k KirimKonteks, sender types.JID) *waE2E.ContextInfo {
	if k.BalasID == "" && !k.Teruskan {
		return nil
	}
	ci := &waE2E.ContextInfo{}
	if k.BalasID != "" {
		ci.StanzaID = proto.String(k.BalasID)
		if k.BalasPengirim != "" {
			ci.Participant = proto.String(k.BalasPengirim)
		}
	}
	if k.Teruskan {
		ci.ForwardingScore = proto.Uint32(1)
		ci.IsForwarded = proto.Bool(true)
	}
	_ = chat
	_ = sender
	return ci
}

// simpanKiriman menyimpan salinan pesan yang baru kita kirim.
func (b *Bridge) simpanKiriman(chat, id string, p Pesan, k KirimKonteks) {
	b.simpanKirimanStatus(chat, id, p, k, 1) // 1 = terkirim
}

// simpanKirimanStatus menyimpan salinan pesan kita dengan status
// tertentu. Status 0 dipakai baris sementara (optimistic send) yang
// belum tentu sampai ke server.
func (b *Bridge) simpanKirimanStatus(chat, id string, p Pesan, k KirimKonteks, status int) {
	p.ChatJID = chat
	p.ID = id
	p.DariSaya = true
	p.Pengirim = b.MyJID()
	if p.Waktu == 0 {
		p.Waktu = time.Now().UnixMilli()
	}
	p.Diteruskan = k.Teruskan
	p.Status = status
	if k.BalasID != "" {
		p.BalasID = k.BalasID
		p.BalasPengirim = k.BalasPengirim
		p.BalasTeks = k.BalasTeks
	}

	// `diteruskan` disimpan dari flag pesanMasuk, BUKAN dari
	// field Pesan. Tanpa ini, hasil teruskan tersimpan sebagai
	// pesan biasa dan penanda "Diteruskan" tidak pernah muncul.
	b.simpan(&pesanMasuk{pesan: p, diteruskan: k.Teruskan})
}

// simpanKirimanLokal menyimpan baris pesan berstatus "sedang
// dikirim" dan mengembalikan ID sementaranya.
//
// Dipisah dari pengiriman jaringan supaya gelembung pesan bisa
// muncul lebih dulu; pemanggil wajib menutupnya dengan
// selesaikanKiriman (sukses) atau gagalkanKiriman (gagal).
func (b *Bridge) simpanKirimanLokal(chat string, p Pesan, k KirimKonteks) string {
	id := "lokal:" + string(whatsmeow.GenerateMessageID())
	b.simpanKirimanStatus(chat, id, p, k, 0)
	// Segarkan UI SEKARANG, sebelum jaringan disentuh: gelembung
	// dengan ikon jam muncul seketika, tidak menunggu kiriman
	// selesai (dan tidak sempat terlihat "hilang" lebih dulu).
	b.emitUpdate(chat)
	return id
}

// selesaikanKiriman memindahkan baris sementara ke ID asli dari
// server lalu menyegarkan tampilan.
func (b *Bridge) selesaikanKiriman(chat, lokal string, asli types.MessageID) {
	if err := b.store.gantiIDPesan(chat, lokal, string(asli)); err != nil {
		// Pesannya SUDAH sampai ke server; menampilkan galat di sini
		// membuat pengguna mengirim ulang. Cukup dicatat.
		b.catatGalat("id pesan lokal gagal dipindah: " + err.Error())
	}
	b.emitUpdate(chat)
}

// gagalkanKiriman menandai baris sementara sebagai gagal kirim
// (status -1) supaya pengguna tahu pesannya tidak berangkat.
func (b *Bridge) gagalkanKiriman(chat, lokal string) {
	_ = b.store.tandaiGagalKirim(chat, lokal)
	b.emitUpdate(chat)
}

// KirimTeks mengirim teks, dengan dukungan balasan dan edit.
func (b *Bridge) KirimTeks(chat string, teks string, konteksJSON string) (string, error) {
	k, err := uraiKonteks(konteksJSON)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(teks) == "" {
		return "", errors.New("teks kosong")
	}
	c, tujuan, err := b.siapkanKirim(chat)
	if err != nil {
		return "", err
	}

	// EDIT: bukan pesan baru, tapi ProtocolMessage berisi isi baru.
	if k.EditID != "" {
		teksKirim, sebutan := b.sebutanDalamText(chat, teks)
		jids := jidsDari(sebutan)
		isi := &waE2E.Message{Conversation: proto.String(teksKirim)}
		if len(jids) > 0 {
			isi.Conversation = nil
			isi.ExtendedTextMessage = &waE2E.ExtendedTextMessage{
				Text:        proto.String(teksKirim),
				ContextInfo: &waE2E.ContextInfo{MentionedJID: jids},
			}
		}
		msg := c.BuildEdit(tujuan, types.MessageID(k.EditID), isi)
		ctx, batal := konteksKirim()
		defer batal()
		if _, err := c.SendMessage(ctx, tujuan, msg); err != nil {
			return "", err
		}
		// Baris pesannya bisa tersimpan di JID pasangan.
		ok, err := b.store.editPesan(b.jidPesan(chat, k.EditID), k.EditID, teks, sebutan)
		if err != nil {
			// Suntingan SUDAH sampai ke server. Melaporkan galat di
			// sini membuat pengguna mengulang suntingan padahal
			// perubahannya berhasil; cukup dicatat ke log.
			b.catatGalat("suntingan tersimpan di server tapi gagal ditulis lokal: " + err.Error())
			ok = false
		}
		if ok {
			// Cuplikan daftar chat ikut disegarkan: kalau yang
			// disunting adalah pesan TERBARU, teks lamanya masih
			// tertinggal di daftar chat (terlihat seperti suntingan
			// gagal).
			b.perbaruiCuplikan(chat)
			b.emitUpdate(chat)
		}
		return k.EditID, nil
	}

	// Teks yang DIKIRIM berbeda dari yang disimpan bila ada @sebutan:
	// WhatsApp menuntut "@<nomor>" di teks, kotak ketik memakai nama.
	teksKirim, sebutan := b.sebutanDalamText(chat, teks)
	jids := jidsDari(sebutan)

	// Kartu pratinjau tautan: WhatsApp mengambil judul dan deskripsi
	// halaman di sisi PENGIRIM, lalu menyertakannya di pesan. Tanpa
	// ini pesan kita yang berisi tautan tampil sebagai teks gundul,
	// sementara pesan masuk punya kartu.
	pv := pratinjauTautan(teksKirim, 900*time.Millisecond)

	msg := &waE2E.Message{}
	ci := konteksPesan(chat, k, tujuan)
	if len(jids) > 0 {
		if ci == nil {
			ci = &waE2E.ContextInfo{}
		}
		ci.MentionedJID = jids
	}
	if ci != nil || pv != nil {
		et := &waE2E.ExtendedTextMessage{Text: proto.String(teksKirim)}
		if ci != nil {
			et.ContextInfo = ci
		}
		if pv != nil {
			et.MatchedText = proto.String(pv.URL)
			if pv.Judul != "" {
				et.Title = proto.String(pv.Judul)
			}
			if pv.Deskripsi != "" {
				et.Description = proto.String(pv.Deskripsi)
			}
		}
		msg.ExtendedTextMessage = et
	} else {
		msg.Conversation = proto.String(teksKirim)
	}

	// Baris lokal disimpan SEBELUM jaringan: gelembung pesan langsung
	// tampil (status 0 = sedang dikirim). Dulu baris baru ditulis
	// setelah SendMessage selesai, jadi pengguna melihat jeda kosong
	// setelah menekan kirim.
	lokal := b.simpanKirimanLokal(chat, Pesan{
		Jenis:     "teks",
		Teks:      teks,
		Sebutan:   sebutan,
		Pratinjau: pv,
	}, k)
	b.emitUpdate(chat)

	resp, err := kirimDenganBatas(c, tujuan, msg)
	if err != nil {
		b.gagalkanKiriman(chat, lokal)
		return "", err
	}
	b.selesaikanKiriman(chat, lokal, resp.ID)
	return string(resp.ID), nil
}

// KirimMedia mengunggah berkas lalu mengirimnya sebagai
// gambar/video/audio/dokumen/stiker.
//
//	jenis  gambar | video | audio | suara | dokumen | stiker
//	berkas jalur LENGKAP di perangkat
//
// "suara" adalah nama samaran untuk pesan suara (PTT): hanya dikirim
// sebagai PTT kalau berkasnya benar-benar Ogg Opus.
func (b *Bridge) KirimMedia(chat string, jenis string, berkas string, teks string, konteksJSON string) (string, error) {
	k, err := uraiKonteks(konteksJSON)
	if err != nil {
		return "", err
	}
	c, tujuan, err := b.siapkanKirim(chat)
	if err != nil {
		return "", err
	}

	var batas int64 = batasUkuranMedia
	if jenis == "dokumen" {
		batas = batasUkuranDokumen
	}
	data, err := b.bacaBerkasMedia(berkas, batas)
	if err != nil {
		return "", err
	}
	if len(data) == 0 {
		return "", errors.New("berkas kosong")
	}

	nama := filepath.Base(berkas)
	mime := mimeDari(jenis, nama)

	// HD: Go TIDAK mengecilkan gambar/video di jalur kirim — berkas
	// dikirim apa adanya, jadi versi resolusi penuh otomatis yang
	// terpakai. Pengecilan hanya ada di sisi Kotlin (siapkanBerkas,
	// untuk stiker). Kalau kelak ditambah pengoptimalan di sini,
	// lewati saat k.HD bernilai true.

	// Pesan suara (PTT) WAJIB Opus di dalam OGG — klien WhatsApp
	// tidak bisa memutar PTT dengan kodek lain. Kalau perekam di
	// perangkat tidak punya Opus dan jatuh ke m4a, kirim sebagai
	// audio biasa (PTT=false) supaya penerima tetap bisa memutar.
	ptt, mim := mimeSuara(jenis, mime, nama, data)

	// Granula Ogg dari MediaRecorder ditolak klien WhatsApp; lihat
	// berkas ogg.go. Berkas lokal pun ikut diperbaiki. Pemeriksaannya
	// memakai MIME, bukan flag PTT: audio Ogg yang dikirim lewat menu
	// "Suara" juga dibuka libopusfile di sisi penerima. Fungsi itu
	// sendiri mengembalikan data apa adanya kalau bukan Ogg Opus.
	if strings.Contains(mim, "ogg") || strings.Contains(mime, "ogg") {
		data = perbaikiOggOpus(data)
	}

	appInfo := whatsmeow.MediaImage
	switch jenis {
	case "video", "gif", "ptv":
		appInfo = whatsmeow.MediaVideo
	case "audio", "suara":
		appInfo = whatsmeow.MediaAudio
	case "dokumen":
		appInfo = whatsmeow.MediaDocument
	case "stiker":
		appInfo = whatsmeow.MediaImage
	}

	// "suara" hanya nama samaran saat mengirim; pesan yang tersimpan
	// dan yang diterima kembali sebagai audio memakai jenis "audio",
	// supaya gelembungnya dikenali UI. PTT tetap jadi penandanya.
	if jenis == "suara" {
		jenis = "audio"
	}

	// Optimistic send: baris + berkas lokal disimpan SEBELUM unggah
	// supaya gambar/video langsung tampil dari perangkat, tidak
	// menunggu jaringan selesai.
	lokal := b.simpanKirimanLokal(chat, Pesan{
		Jenis:       jenis,
		PTT:         ptt,
		Teks:        teks,
		MediaMime:   mim,
		MediaNama:   nama,
		MediaUkuran: int64(len(data)),
		Durasi:      k.Durasi,
		SekaliLihat: k.SekaliLihat,
	}, k)
	namaLokal := amanNama(lokal) + "." + ekstensi(mim, jenis)
	berkasLokal := b.tulisMediaLokal(namaLokal, data)
	if berkasLokal != "" {
		_ = b.store.setMedia(chat, lokal, mim, berkasLokal, int64(len(data)), k.SekaliLihat)
	}
	b.emitUpdate(chat)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	up, err := c.Upload(ctx, data, appInfo)
	if err != nil {
		b.gagalkanKiriman(chat, lokal)
		return "", fmt.Errorf("gagal mengunggah: %w", err)
	}

	ci := konteksPesan(chat, k, tujuan)
	var msg *waE2E.Message

	// Stiker bersuara: berkas damping audio di folder stiker ikut
	// diunggah sebagai media audio, lalu ditempel ke StickerMessage.
	// Gagal mengunggah audio TIDAK menggagalkan stiker — lebih baik
	// stiker diam terkirim daripada tidak terkirim sama sekali.
	var suaraStiker *waE2E.AudioMessage
	if jenis == "stiker" {
		if jalur := suaraDamping(berkas); jalur != "" {
			suaraData, rerr := os.ReadFile(jalur)
			if rerr != nil || len(suaraData) == 0 {
				b.catatGalat("audio stiker tidak bisa dibaca: " + jalur)
			} else if up2, uerr := c.Upload(ctx, suaraData, whatsmeow.MediaAudio); uerr != nil {
				b.catatGalat("audio stiker gagal diunggah: " + uerr.Error())
			} else {
				suaraStiker = &waE2E.AudioMessage{
					URL:           proto.String(up2.URL),
					DirectPath:    proto.String(up2.DirectPath),
					MediaKey:      up2.MediaKey,
					FileEncSHA256: up2.FileEncSHA256,
					FileSHA256:    up2.FileSHA256,
					FileLength:    proto.Uint64(up2.FileLength),
					Mimetype:      proto.String(mimeDari("audio", jalur)),
					PTT:           proto.Bool(false),
				}
			}
		}
	}

	switch jenis {
	case "gambar":
		msg = &waE2E.Message{ImageMessage: &waE2E.ImageMessage{
			URL:           proto.String(up.URL),
			DirectPath:    proto.String(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    proto.Uint64(up.FileLength),
			Mimetype:      proto.String(mime),
			Caption:       optStr(teks),
			// Sekali lihat: penerima hanya bisa membuka sekali.
			ViewOnce:    optBool(k.SekaliLihat),
			ContextInfo: ci,
		}}
	case "video":
		msg = &waE2E.Message{VideoMessage: &waE2E.VideoMessage{
			URL:           proto.String(up.URL),
			DirectPath:    proto.String(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    proto.Uint64(up.FileLength),
			Mimetype:      proto.String(mime),
			Caption:       optStr(teks),
			ViewOnce:      optBool(k.SekaliLihat),
			// Durasi WAJIB ikut. Tanpa ini penerima melihat 0:00
			// dan tidak bisa menggeser posisi putar, sedangkan
			// salinan lokal kita menampilkan durasi yang benar —
			// dua tampilan berbeda untuk satu pesan.
			Seconds:     proto.Uint32(uint32(k.Durasi)),
			ContextInfo: ci,
		}}
	case "gif":
		// GIF WhatsApp = video MP4 pendek dengan penanda gifPlayback.
		msg = &waE2E.Message{VideoMessage: &waE2E.VideoMessage{
			URL:            proto.String(up.URL),
			DirectPath:     proto.String(up.DirectPath),
			MediaKey:       up.MediaKey,
			FileEncSHA256:  up.FileEncSHA256,
			FileSHA256:     up.FileSHA256,
			FileLength:     proto.Uint64(up.FileLength),
			Mimetype:       proto.String(mime),
			Caption:        optStr(teks),
			Seconds:        proto.Uint32(uint32(k.Durasi)),
			GifPlayback:    proto.Bool(true),
			GifAttribution: waE2E.VideoMessage_NONE.Enum(),
			ContextInfo:    ci,
		}}
	case "ptv":
		// Video bulat: VideoMessage yang dibungkus `ptvMessage`.
		msg = &waE2E.Message{PtvMessage: &waE2E.VideoMessage{
			URL:           proto.String(up.URL),
			DirectPath:    proto.String(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    proto.Uint64(up.FileLength),
			Mimetype:      proto.String(mime),
			Seconds:       proto.Uint32(uint32(k.Durasi)),
			ContextInfo:   ci,
		}}
	case "audio", "suara":
		msg = &waE2E.Message{AudioMessage: &waE2E.AudioMessage{
			URL:           proto.String(up.URL),
			DirectPath:    proto.String(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    proto.Uint64(up.FileLength),
			Mimetype:      proto.String(mim),
			PTT:           proto.Bool(ptt),
			Seconds:       proto.Uint32(uint32(k.Durasi)),
			ContextInfo:   ci,
		}}
	case "dokumen":
		msg = &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{
			URL:           proto.String(up.URL),
			DirectPath:    proto.String(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    proto.Uint64(up.FileLength),
			Mimetype:      proto.String(mime),
			FileName:      proto.String(nama),
			Title:         proto.String(nama),
			Caption:       optStr(teks),
			ContextInfo:   ci,
		}}
	case "stiker":
		st := &waE2E.StickerMessage{
			URL:           proto.String(up.URL),
			DirectPath:    proto.String(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    proto.Uint64(up.FileLength),
			Mimetype:      proto.String(mime),
			IsAnimated:    proto.Bool(false),
			ContextInfo:   ci,
		}
		// Stiker bersuara: audionya adalah media tersendiri yang
		// menempel di StickerMessage.audio.
		if suaraStiker != nil {
			st.Audio = &waE2E.StickerMessage_AudioMessage{AudioMessage: suaraStiker}
		}
		msg = &waE2E.Message{StickerMessage: st}
	default:
		return "", fmt.Errorf("jenis media tidak dikenal: %q", jenis)
	}

	resp, err := c.SendMessage(ctx, tujuan, msg)
	if err != nil {
		b.gagalkanKiriman(chat, lokal)
		return "", err
	}

	// Berkas lokal diganti nama mengikuti ID asli, supaya cocok
	// dengan baris pesan yang sekarang memakai ID itu. Rename bisa
	// gagal (di Windows tujuan yang sudah ada menolak ditimpa), jadi
	// ada jalan cadangan menulis ulang.
	dir := filepath.Join(b.dataDir, "media")
	namaAsli := amanNama(string(resp.ID)) + "." + ekstensi(mim, jenis)
	if berkasLokal != "" && namaLokal != namaAsli {
		if err := os.Rename(filepath.Join(dir, namaLokal), filepath.Join(dir, namaAsli)); err != nil {
			namaAsli = b.tulisMediaLokal(namaAsli, data)
		}
	}

	// Pindahkan ID dulu, baru tempelkan berkasnya: `setMedia` bekerja
	// pada baris yang sudah ada, dan UI baru disegarkan setelah
	// keduanya beres supaya gelembung tidak sempat tampil kosong.
	if err := b.store.gantiIDPesan(chat, lokal, string(resp.ID)); err != nil {
		b.catatGalat("id pesan media gagal dipindah: " + err.Error())
	}
	if namaAsli != "" {
		// `mim` (bukan `mime`): pesan suara memakai MIME turunan
		// "audio/ogg; codecs=opus", dan kolom media_mime harus
		// cocok dengan isi berkas yang benar-benar dikirim.
		_ = b.store.setMedia(chat, string(resp.ID), mim, namaAsli, int64(len(data)), k.SekaliLihat)
	}
	b.emitUpdate(chat)
	return string(resp.ID), nil
}

// KirimLokasi mengirim titik peta.
func (b *Bridge) KirimLokasi(chat string, lintang float64, bujur float64, teks string, konteksJSON string) (string, error) {
	k, err := uraiKonteks(konteksJSON)
	if err != nil {
		return "", err
	}
	// Koordinat di luar jangkauan ini tidak mungkin titik peta yang
	// sah; menolaknya di sini mencegah bola dunia menerima nilai
	// sampah (NaN, 91°, -200°).
	if math.IsNaN(lintang) || math.IsNaN(bujur) ||
		lintang < -90 || lintang > 90 || bujur < -180 || bujur > 180 {
		return "", errors.New("koordinat lokasi tidak sah")
	}

	c, tujuan, err := b.siapkanKirim(chat)
	if err != nil {
		return "", err
	}

	msg := &waE2E.Message{LocationMessage: &waE2E.LocationMessage{
		DegreesLatitude:  proto.Float64(lintang),
		DegreesLongitude: proto.Float64(bujur),
		Name:             optStr(teks),
		ContextInfo:      konteksPesan(chat, k, tujuan),
	}}
	lokal := b.simpanKirimanLokal(chat, Pesan{
		Jenis:   "lokasi",
		Lintang: lintang,
		Bujur:   bujur,
		Teks:    teks,
	}, k)
	b.emitUpdate(chat)

	resp, err := kirimDenganBatas(c, tujuan, msg)
	if err != nil {
		b.gagalkanKiriman(chat, lokal)
		return "", err
	}
	b.selesaikanKiriman(chat, lokal, resp.ID)
	return string(resp.ID), nil
}

// KirimKontak mengirim satu kartu kontak (vCard).
func (b *Bridge) KirimKontak(chat string, nama string, nomor string, konteksJSON string) (string, error) {
	k, err := uraiKonteks(konteksJSON)
	if err != nil {
		return "", err
	}
	// Validasi isi dulu: kartu kontak tanpa nama atau nomor tidak
	// berguna, dan nomor harus berupa angka supaya bisa ditelepon.
	nomor = strings.TrimPrefix(strings.TrimSpace(nomor), "+")
	nama = strings.TrimSpace(nama)
	if nomor == "" || nama == "" {
		return "", errors.New("nama dan nomor harus diisi")
	}
	for _, r := range nomor {
		if r < '0' || r > '9' {
			return "", errors.New("nomor kontak hanya boleh berisi angka")
		}
	}

	c, tujuan, err := b.siapkanKirim(chat)
	if err != nil {
		return "", err
	}

	vcard := "BEGIN:VCARD\n" +
		"VERSION:3.0\n" +
		"N:" + nama + ";;;;\n" +
		"FN:" + nama + "\n" +
		"TEL;type=CELL;waid=" + nomor + ":+" + nomor + "\n" +
		"END:VCARD"

	msg := &waE2E.Message{ContactMessage: &waE2E.ContactMessage{
		DisplayName: proto.String(nama),
		Vcard:       proto.String(vcard),
		ContextInfo: konteksPesan(chat, k, tujuan),
	}}
	lokal := b.simpanKirimanLokal(chat, Pesan{
		Jenis: "kontak",
		Teks:  nama,
		VCard: vcard,
	}, k)
	b.emitUpdate(chat)

	resp, err := kirimDenganBatas(c, tujuan, msg)
	if err != nil {
		b.gagalkanKiriman(chat, lokal)
		return "", err
	}
	b.selesaikanKiriman(chat, lokal, resp.ID)
	return string(resp.ID), nil
}

// TeruskanPesan meneruskan pesan yang sudah ada ke percakapan lain.
//
// Yang diteruskan adalah SALINAN isi pesan aslinya, dibungkus
// penanda "diteruskan". Pesan sekali lihat sengaja DITOLAK: isinya
// tidak boleh keluar dari aplikasi ini.
func (b *Bridge) TeruskanPesan(dariChat string, id string, keChat string) (string, error) {
	// Pesan asal diperiksa sebelum klien/tujuan disiapkan: meneruskan
	// pesan yang tidak ada atau tidak boleh diteruskan tidak perlu
	// menyentuh jaringan sama sekali.
	asal, err := b.store.ambilSatuPesan(b.jidPesan(dariChat, id), id)
	if err != nil {
		return "", fmt.Errorf("pesan asal tidak ditemukan: %w", err)
	}
	if asal.SekaliLihat {
		return "", errors.New("pesan sekali lihat tidak bisa diteruskan")
	}
	if asal.Dihapus || asal.Ditahan {
		// Isinya masih ada di cadangan, tapi meneruskan pesan
		// yang sudah ditarik berarti menyebarkan isi yang
		// pengirimnya sudah berusaha hapus.
		return "", errors.New("pesan yang sudah ditarik tidak bisa diteruskan")
	}
	// Berkas media diperiksa keberadaannya sebelum klien disiapkan:
	// pesan yang medianya belum terunduh tidak perlu menyentuh jaringan.
	switch asal.Jenis {
	case "gambar", "video", "gif", "ptv", "audio", "dokumen", "stiker":
		if asal.MediaBerkas == "" {
			return "", errors.New("media pesan ini belum diunduh, tidak bisa diteruskan")
		}
		if _, err := os.Stat(filepath.Join(b.dataDir, "media", filepath.Base(asal.MediaBerkas))); err != nil {
			return "", errors.New("berkas media tidak terbaca, tidak bisa diteruskan")
		}
	}

	c, tujuan, err := b.siapkanKirim(keChat)
	if err != nil {
		return "", err
	}

	ci := &waE2E.ContextInfo{
		ForwardingScore: proto.Uint32(1),
		IsForwarded:     proto.Bool(true),
	}

	var msg *waE2E.Message
	switch asal.Jenis {
	case "teks", "":
		msg = &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{
			Text:        proto.String(asal.Teks),
			ContextInfo: ci,
		}}

	case "lokasi":
		// Lokasi tidak punya berkas, jadi tidak perlu diunduh.
		// Sebelumnya jenis ini jatuh ke cabang media dan ditolak
		// dengan pesan "media belum diunduh", padahal isinya
		// sudah lengkap di baris pesan.
		msg = &waE2E.Message{LocationMessage: &waE2E.LocationMessage{
			DegreesLatitude:  proto.Float64(asal.Lintang),
			DegreesLongitude: proto.Float64(asal.Bujur),
			Name:             optStr(asal.Teks),
			ContextInfo:      ci,
		}}

	case "kontak":
		// Sama seperti lokasi: vCard-nya tersimpan di baris pesan.
		if asal.VCard == "" {
			return "", errors.New("isi kartu kontak tidak tersimpan, tidak bisa diteruskan")
		}
		msg = &waE2E.Message{ContactMessage: &waE2E.ContactMessage{
			DisplayName: proto.String(asal.Teks),
			Vcard:       proto.String(asal.VCard),
			ContextInfo: ci,
		}}

	case "poll":
		// Polling adalah pesan interaktif: suara orang menempel
		// pada ID pesan aslinya. Menyalinnya sebagai pesan biasa
		// akan menghasilkan poll yang tidak bisa dipilih.
		return "", errors.New("polling tidak bisa diteruskan")

	case "gambar", "video", "gif", "ptv", "audio", "dokumen", "stiker":
		// Media: unggah ulang berkas lokalnya.
		jalur := filepath.Join(b.dataDir, "media", filepath.Base(asal.MediaBerkas))
		if asal.MediaBerkas == "" {
			return "", errors.New("media pesan ini belum diunduh, tidak bisa diteruskan")
		}
		data, err := os.ReadFile(jalur)
		if err != nil {
			return "", fmt.Errorf("berkas media tidak terbaca: %w", err)
		}
		appInfo := whatsmeow.MediaImage
		switch asal.Jenis {
		case "video", "gif", "ptv":
			appInfo = whatsmeow.MediaVideo
		case "audio":
			appInfo = whatsmeow.MediaAudio
		case "dokumen":
			appInfo = whatsmeow.MediaDocument
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		up, err := c.Upload(ctx, data, appInfo)
		if err != nil {
			return "", fmt.Errorf("gagal mengunggah ulang: %w", err)
		}
		switch asal.Jenis {
		case "gambar":
			msg = &waE2E.Message{ImageMessage: &waE2E.ImageMessage{
				URL: proto.String(up.URL), DirectPath: proto.String(up.DirectPath),
				MediaKey: up.MediaKey, FileEncSHA256: up.FileEncSHA256,
				FileSHA256: up.FileSHA256, FileLength: proto.Uint64(up.FileLength),
				Mimetype: proto.String(asal.MediaMime), Caption: optStr(asal.Teks),
				ContextInfo: ci,
			}}
		case "stiker":
			// Stiker WAJIB dikirim sebagai StickerMessage. Dulu jenis
			// ini ikut cabang "gambar", jadi hasil teruskan tampil
			// sebagai gambar biasa (dengan bingkai) bukan stiker.
			msg = &waE2E.Message{StickerMessage: &waE2E.StickerMessage{
				URL: proto.String(up.URL), DirectPath: proto.String(up.DirectPath),
				MediaKey: up.MediaKey, FileEncSHA256: up.FileEncSHA256,
				FileSHA256: up.FileSHA256, FileLength: proto.Uint64(up.FileLength),
				Mimetype: proto.String(asal.MediaMime),
				// Animated tidak disimpan di basis data; stiker
				// bergerak yang diteruskan akan tampil sebagai
				// bingkai pertama (statis). Lebih baik jujur
				// daripada menandai animasi yang tidak ada.
				IsAnimated:  proto.Bool(false),
				ContextInfo: ci,
			}}
		case "video":
			msg = &waE2E.Message{VideoMessage: &waE2E.VideoMessage{
				URL: proto.String(up.URL), DirectPath: proto.String(up.DirectPath),
				MediaKey: up.MediaKey, FileEncSHA256: up.FileEncSHA256,
				FileSHA256: up.FileSHA256, FileLength: proto.Uint64(up.FileLength),
				Mimetype: proto.String(asal.MediaMime), Caption: optStr(asal.Teks),
				Seconds:     proto.Uint32(uint32(asal.Durasi)),
				ContextInfo: ci,
			}}
		case "gif":
			msg = &waE2E.Message{VideoMessage: &waE2E.VideoMessage{
				URL: proto.String(up.URL), DirectPath: proto.String(up.DirectPath),
				MediaKey: up.MediaKey, FileEncSHA256: up.FileEncSHA256,
				FileSHA256: up.FileSHA256, FileLength: proto.Uint64(up.FileLength),
				Mimetype: proto.String(asal.MediaMime), Caption: optStr(asal.Teks),
				Seconds:        proto.Uint32(uint32(asal.Durasi)),
				GifPlayback:    proto.Bool(true),
				GifAttribution: waE2E.VideoMessage_NONE.Enum(),
				ContextInfo:    ci,
			}}
		case "ptv":
			msg = &waE2E.Message{PtvMessage: &waE2E.VideoMessage{
				URL: proto.String(up.URL), DirectPath: proto.String(up.DirectPath),
				MediaKey: up.MediaKey, FileEncSHA256: up.FileEncSHA256,
				FileSHA256: up.FileSHA256, FileLength: proto.Uint64(up.FileLength),
				Mimetype:    proto.String(asal.MediaMime),
				Seconds:     proto.Uint32(uint32(asal.Durasi)),
				ContextInfo: ci,
			}}
		case "audio":
			msg = &waE2E.Message{AudioMessage: &waE2E.AudioMessage{
				URL: proto.String(up.URL), DirectPath: proto.String(up.DirectPath),
				MediaKey: up.MediaKey, FileEncSHA256: up.FileEncSHA256,
				FileSHA256: up.FileSHA256, FileLength: proto.Uint64(up.FileLength),
				Mimetype: proto.String(asal.MediaMime), ContextInfo: ci,
				PTT: proto.Bool(asal.PTT), Seconds: proto.Uint32(uint32(asal.Durasi)),
			}}
		case "dokumen":
			msg = &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{
				URL: proto.String(up.URL), DirectPath: proto.String(up.DirectPath),
				MediaKey: up.MediaKey, FileEncSHA256: up.FileEncSHA256,
				FileSHA256: up.FileSHA256, FileLength: proto.Uint64(up.FileLength),
				Mimetype: proto.String(asal.MediaMime),
				FileName: proto.String(asal.MediaNama), Caption: optStr(asal.Teks),
				ContextInfo: ci,
			}}
		default:
			return "", fmt.Errorf("jenis %q tidak bisa diteruskan", asal.Jenis)
		}
	}

	resp, err := kirimDenganBatas(c, tujuan, msg)
	if err != nil {
		return "", err
	}

	salinan := asal
	salinan.SekaliLihat = false
	salinan.SekaliIsi = false
	salinan.SekaliDibuka = false
	salinan.Dihapus = false
	salinan.Ditahan = false
	salinan.MediaBerkas = ""
	b.simpanKiriman(keChat, string(resp.ID), Pesan{
		Jenis:       salinan.Jenis,
		Teks:        salinan.Teks,
		MediaMime:   salinan.MediaMime,
		MediaNama:   salinan.MediaNama,
		MediaUkuran: salinan.MediaUkuran,
		// Lokasi dan kartu kontak tidak punya berkas; isinya
		// hanya ada di kolom-kolom ini. Tanpa disalin, hasil
		// teruskan tampil sebagai pesan kosong.
		Lintang: salinan.Lintang,
		Bujur:   salinan.Bujur,
		VCard:   salinan.VCard,
		Durasi:  salinan.Durasi,
		PTT:     salinan.PTT,
	}, KirimKonteks{Teruskan: true})

	// Kalau berkasnya ada di perangkat, salin supaya gelembung
	// hasil teruskan langsung bisa ditampilkan.
	if asal.MediaBerkas != "" {
		sumber := filepath.Join(b.dataDir, "media", filepath.Base(asal.MediaBerkas))
		if data, err := os.ReadFile(sumber); err == nil {
			nama := amanNama(string(resp.ID)) + filepath.Ext(asal.MediaBerkas)
			dir := filepath.Join(b.dataDir, "media")
			if err := os.WriteFile(filepath.Join(dir, nama), data, 0o600); err == nil {
				_ = b.store.setMedia(keChat, string(resp.ID), asal.MediaMime, nama, int64(len(data)), false)
			}
		}
	}

	b.emitUpdate(keChat)
	return string(resp.ID), nil
}

// HapusUntukSemua menarik pesan dari semua orang.
//
// Ini satu-satunya tempat yang memanggil Revoke. Aturan tahan-tarik
// TIDAK berlaku untuk pesan sendiri: yang kita tarik memang harus
// hilang. Dulu di sini `tahan=true`, jadi isinya disalin ke kolom
// cadangan dan gelembungnya menampilkan teks asli lagi — persis
// kebalikan dari yang diminta. Arah yang sama sudah dipakai jalur
// pesan masuk (`tahan = !dariSaya`, lihat bridge.go).
func (b *Bridge) HapusUntukSemua(chat string, id string) error {
	c, tujuan, err := b.siapkanKirim(chat)
	if err != nil {
		return err
	}
	ctx, batal := konteksKirim()
	defer batal()
	if _, err := c.SendMessage(ctx, tujuan,
		c.BuildRevoke(tujuan, types.EmptyJID, types.MessageID(id))); err != nil {
		return err
	}
	// Baris pesannya bisa tersimpan di JID pasangan (LID/nomor),
	// bukan di JID yang dipakai menampilkan percakapan.
	asal := b.jidPesan(chat, id)
	nama := b.store.berkasPesan(asal, id)
	// Penunjuk berkasnya dilepas DULU supaya `hapusPesan` menetapkan
	// jenisnya 'dihapus' (bukan media yang berkasnya sudah tiada),
	// dan berkas di disk baru dibuang setelah barisnya benar-benar
	// terbarui — kalau gagal, baris tidak menunjuk berkas hilang.
	if err := b.store.lupakanMedia(asal, id); err != nil {
		return err
	}
	ok, err := b.store.hapusPesan(asal, id, false)
	if err != nil {
		return err
	}
	if ok && nama != "" {
		_ = os.Remove(b.MediaPath(nama))
	}
	b.perbaruiCuplikan(chat)
	b.emitUpdate(chat)
	return nil
}

// tulisMediaLokal menyalin berkas kiriman ke folder media aplikasi
// dan mengembalikan nama berkasnya ("" kalau gagal).
//
// Dipakai pola optimistic send: berkas disimpan lebih dulu dengan
// nama ID sementara supaya gelembung media langsung punya isi.
func (b *Bridge) tulisMediaLokal(nama string, data []byte) string {
	dir := filepath.Join(b.dataDir, "media")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return ""
	}
	if err := os.WriteFile(filepath.Join(dir, nama), data, 0o600); err != nil {
		return ""
	}
	return nama
}

// uraiKonteks membaca JSON konteks kirim. String kosong berarti
// tidak ada konteks.
func uraiKonteks(s string) (KirimKonteks, error) {
	var k KirimKonteks
	if strings.TrimSpace(s) == "" {
		return k, nil
	}
	if err := json.Unmarshal([]byte(s), &k); err != nil {
		return k, fmt.Errorf("konteks kirim tidak sah: %w", err)
	}
	return k, nil
}

// mimeSuara menentukan flag PTT dan MIME untuk pesan audio yang
// DIKIRIM. Pesan suara WhatsApp wajib Opus di dalam OGG: klien
// penerima tidak bisa memutar PTT dengan kodek lain. Jenis lain
// (mis. m4a) dikirim sebagai audio biasa (PTT=false) supaya tetap
// bisa diputar; `mime` adalah MIME dasar dari berkasnya.
//
// Pemeriksaan memakai ISI berkas ("OpusHead"), bukan hanya ekstensi
// `.ogg`. Beberapa perangkat menghasilkan Ogg Vorbis saat diminta
// OGG/Opus; kalau itu dikirim sebagai PTT, penerima melihat "terjadi
// kesalahan di file audio". Ogg non-Opus tetap dikirim, tapi sebagai
// audio biasa.
func mimeSuara(jenis, mime, nama string, data []byte) (ptt bool, hasil string) {
	if jenis != "suara" || !strings.EqualFold(filepath.Ext(nama), ".ogg") {
		return false, mime
	}
	if !opusDiDalamOgg(data) {
		return false, mime
	}
	return true, "audio/ogg; codecs=opus"
}

// opusDiDalamOgg melaporkan apakah data Ogg ini memuat paket
// "OpusHead". Pencarian dibatasi ke awal berkas karena page header
// Opus selalu yang pertama.
func opusDiDalamOgg(data []byte) bool {
	if len(data) < 4 || string(data[:4]) != "OggS" {
		return false
	}
	batas := len(data)
	if batas > 512 {
		batas = 512
	}
	return strings.Contains(string(data[:batas]), "OpusHead")
}

// mimeDari menebak tipe MIME dari jenis media dan nama berkas.
// WhatsApp butuh MIME yang benar; tebakan yang salah membuat
// penerima gagal membuka berkasnya.
// ekstensiSuaraStiker adalah ekstensi berkas audio yang boleh menemani
// stiker bersuara di folder stiker. `.mp4` dan `.webm` sengaja tidak
// ikut: keduanya stiker bergerak, bukan suara.
var ekstensiSuaraStiker = []string{".ogg", ".opus", ".m4a", ".mp3", ".aac", ".wav", ".amr"}

// suaraDamping mencari berkas audio dengan nama dasar sama di folder
// yang sama dengan stiker. Kosong berarti stiker ini tidak bersuara.
func suaraDamping(berkas string) string {
	dasar := strings.TrimSuffix(berkas, filepath.Ext(berkas))
	for _, ext := range ekstensiSuaraStiker {
		if _, err := os.Stat(dasar + ext); err == nil {
			return dasar + ext
		}
	}
	return ""
}

func mimeDari(jenis, nama string) string {
	switch strings.ToLower(filepath.Ext(nama)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	case ".heic", ".heif":
		return "image/heic"
	case ".bmp":
		return "image/bmp"
	case ".mp4":
		return "video/mp4"
	case ".3gp":
		return "video/3gp"
	case ".mkv":
		return "video/x-matroska"
	case ".webm":
		return "video/webm"
	case ".mp3":
		return "audio/mpeg"
	case ".ogg", ".opus", ".oga":
		return "audio/ogg"
	case ".m4a":
		return "audio/mp4"
	case ".aac":
		return "audio/aac"
	case ".wav":
		return "audio/wav"
	case ".amr":
		return "audio/amr"
	case ".flac":
		return "audio/flac"
	case ".pdf":
		return "application/pdf"
	case ".zip":
		return "application/zip"
	case ".doc", ".docx":
		return "application/msword"
	case ".xls", ".xlsx":
		return "application/vnd.ms-excel"
	case ".ppt", ".pptx":
		return "application/vnd.ms-powerpoint"
	case ".txt":
		return "text/plain"
	case ".csv":
		return "text/csv"
	case ".vcf":
		return "text/vcard"
	}
	switch jenis {
	case "gambar":
		return "image/jpeg"
	case "video":
		return "video/mp4"
	case "gif", "ptv":
		return "video/mp4"
	case "audio":
		return "audio/ogg"
	case "suara":
		return "audio/mp4"
	case "stiker":
		return "image/webp"
	}
	return "application/octet-stream"
}

// optStr mengembalikan pointer string, atau nil kalau kosong.
func optStr(s string) *string {
	if s == "" {
		return nil
	}
	return proto.String(s)
}

// optBool mengembalikan pointer bool, atau nil kalau false.
func optBool(b bool) *bool {
	if !b {
		return nil
	}
	return proto.Bool(true)
}
