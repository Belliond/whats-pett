// =========================================================
//  Uji penyerapan riwayat (history sync)
//
//  Yang diuji di sini BUKAN jaringan, tapi pemetaan dan
//  penyimpanan: apakah potongan riwayat benar-benar jadi baris
//  di basis data, apakah media dicatat tanpa diunduh, dan apakah
//  pesan yang ditarik ikut ditandai.
//
//  Sebelum ini jalur riwayat hanya dicatat ke log lalu dibuang,
//  jadi daftar chat hanya berisi pesan yang datang SETELAH
//  tautan. Uji-uji ini menjaga agar celah itu tidak kembali.
// =========================================================

package mobile

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waHistorySync"
	"go.mau.fi/whatsmeow/proto/waWeb"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

// errUji dipakai untuk meniru pesan yang gagal diurai.
var errUji = errors.New("pesan rusak")

// wm membuat WebMessageInfo seperti yang dikirim server dalam
// potongan riwayat.
func wm(chat, id, pengirim string, isFromMe bool, detik int64, m *waE2E.Message) *waWeb.WebMessageInfo {
	return &waWeb.WebMessageInfo{
		Key: &waCommon.MessageKey{
			RemoteJID:   proto.String(chat),
			ID:          proto.String(id),
			FromMe:      proto.Bool(isFromMe),
			Participant: proto.String(pengirim),
		},
		Message:          m,
		MessageTimestamp: proto.Uint64(uint64(detik)),
		PushName:         proto.String("Nama " + pengirim),
	}
}

// uraiUji meniru ParseWebMessage tanpa jaringan: cukup membungkus
// WebMessageInfo menjadi events.Message dan membongkar ViewOnce
// seperti yang dilakukan whatsmeow.
func uraiUji(chat types.JID, info *waWeb.WebMessageInfo) (*events.Message, error) {
	evt := &events.Message{
		RawMessage:   info.GetMessage(),
		SourceWebMsg: info,
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:     chat,
				IsFromMe: info.GetKey().GetFromMe(),
				IsGroup:  chat.Server == types.GroupServer,
			},
			ID:        info.GetKey().GetID(),
			PushName:  info.GetPushName(),
			Timestamp: time.Unix(int64(info.GetMessageTimestamp()), 0),
		},
	}
	return evt.UnwrapRaw(), nil
}

// potongan membuat satu potongan riwayat berisi satu percakapan.
func potongan(chat string, pesan ...*waWeb.WebMessageInfo) *waHistorySync.HistorySync {
	msgs := make([]*waHistorySync.HistorySyncMsg, 0, len(pesan))
	for _, p := range pesan {
		msgs = append(msgs, &waHistorySync.HistorySyncMsg{Message: p})
	}
	return &waHistorySync.HistorySync{
		SyncType: waHistorySync.HistorySync_RECENT.Enum(),
		Conversations: []*waHistorySync.Conversation{{
			ID:       proto.String(chat),
			Name:     proto.String("Grup Uji"),
			Messages: msgs,
		}},
	}
}

// Riwayat harus BENAR-BENAR tersimpan, bukan hanya dicatat.
func TestRiwayatTersimpan(t *testing.T) {
	b := bridgeUji(t)

	data := potongan("120363000000000002@g.us",
		wm("120363000000000002@g.us", "m1", "6281@s.whatsapp.net", false, 100,
			&waE2E.Message{Conversation: proto.String("halo dari riwayat")}),
	)

	h := b.serapRiwayat(data, uraiUji)
	if h.chat != 1 || h.baru != 1 {
		t.Fatalf("hitungan salah: %+v", h)
	}

	ps, err := b.store.ambilPesan("120363000000000002@g.us", 10)
	if err != nil {
		t.Fatalf("ambilPesan: %v", err)
	}
	if len(ps) != 1 {
		t.Fatalf("pesan riwayat tidak tersimpan, dapat %d baris", len(ps))
	}
	if ps[0].Teks != "halo dari riwayat" {
		t.Fatalf("teks salah: %q", ps[0].Teks)
	}
	if ps[0].DariSaya {
		t.Fatal("pesan orang lain tercatat sebagai kiriman sendiri")
	}
}

// Nama percakapan ikut tersimpan, supaya grup tidak tampil
// sebagai deretan angka.
func TestRiwayatSimpanNamaChat(t *testing.T) {
	b := bridgeUji(t)
	b.serapRiwayat(potongan("120363000000000002@g.us",
		wm("120363000000000002@g.us", "m1", "6281@s.whatsapp.net", false, 100,
			&waE2E.Message{Conversation: proto.String("hai")}),
	), uraiUji)

	cs, err := b.store.daftarChat()
	if err != nil {
		t.Fatalf("daftarChat: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("chat tidak tersimpan, dapat %d", len(cs))
	}
	if cs[0].Nama != "Grup Uji" {
		t.Fatalf("nama chat salah: %q", cs[0].Nama)
	}
}

// Media dicatat keterangannya TANPA diunduh. Satu potongan bisa
// berisi ratusan media; mengunduh semuanya menghabiskan kuota.
func TestRiwayatMediaTidakDiunduh(t *testing.T) {
	b := bridgeUji(t)

	data := potongan("6281@s.whatsapp.net",
		wm("6281@s.whatsapp.net", "img1", "6281@s.whatsapp.net", false, 200,
			&waE2E.Message{ImageMessage: &waE2E.ImageMessage{
				Caption:    proto.String("lihat ini"),
				Mimetype:   proto.String("image/jpeg"),
				FileLength: proto.Uint64(4096),
			}}),
	)

	h := b.serapRiwayat(data, uraiUji)
	if h.baru != 1 {
		t.Fatalf("pesan bermedia tidak tersimpan: %+v", h)
	}

	ps, _ := b.store.ambilPesan("6281@s.whatsapp.net", 10)
	if len(ps) != 1 {
		t.Fatalf("dapat %d pesan", len(ps))
	}
	p := ps[0]
	if p.Jenis != "gambar" {
		t.Fatalf("jenis salah: %q", p.Jenis)
	}
	if p.Teks != "lihat ini" {
		t.Fatalf("caption hilang: %q", p.Teks)
	}
	if p.MediaUkuran != 4096 {
		t.Fatalf("ukuran media salah: %d", p.MediaUkuran)
	}
	// Kunci: berkasnya BELUM ada. UI memakai ini untuk
	// menampilkan placeholder, bukan gelembung kosong.
	if p.MediaBerkas != "" {
		t.Fatalf("media seharusnya belum diunduh, tapi berkasnya %q", p.MediaBerkas)
	}
}

// Potongan yang sama datang dua kali (server mengulang) tidak
// boleh menghasilkan baris ganda.
func TestRiwayatTidakMenggandakan(t *testing.T) {
	b := bridgeUji(t)
	data := potongan("6281@s.whatsapp.net",
		wm("6281@s.whatsapp.net", "m1", "6281@s.whatsapp.net", false, 100,
			&waE2E.Message{Conversation: proto.String("sekali saja")}),
	)

	b.serapRiwayat(data, uraiUji)
	h := b.serapRiwayat(data, uraiUji)
	if h.baru != 0 || h.lama != 1 {
		t.Fatalf("potongan ulang seharusnya dikenali sebagai lama: %+v", h)
	}

	ps, _ := b.store.ambilPesan("6281@s.whatsapp.net", 10)
	if len(ps) != 1 {
		t.Fatalf("pesan tergandakan: %d baris", len(ps))
	}
}

// Pesan yang ditarik HARUS tetap bisa dibaca isinya (fitur
// utama WhatsPett) walau statusnya "dihapus".
func TestRiwayatPesanDitarikDitahan(t *testing.T) {
	b := bridgeUji(t)

	// Entri stub REVOKE: ID-nya adalah ID pesan aslinya.
	tarik := &waWeb.WebMessageInfo{
		Key: &waCommon.MessageKey{
			RemoteJID: proto.String("6281@s.whatsapp.net"),
			ID:        proto.String("m1"),
			FromMe:    proto.Bool(false),
		},
		MessageStubType: waWeb.WebMessageInfo_REVOKE.Enum(),
	}

	data := potongan("6281@s.whatsapp.net",
		wm("6281@s.whatsapp.net", "m1", "6281@s.whatsapp.net", false, 100,
			&waE2E.Message{Conversation: proto.String("jangan hilang")}),
		tarik,
	)

	h := b.serapRiwayat(data, uraiUji)
	if h.dicabut != 1 {
		t.Fatalf("pesan ditarik tidak ditandai: %+v", h)
	}

	ps, _ := b.store.ambilPesan("6281@s.whatsapp.net", 10)
	if len(ps) != 1 {
		t.Fatalf("dapat %d pesan", len(ps))
	}
	if !ps[0].Dihapus {
		t.Fatal("pesan seharusnya bertanda dihapus")
	}
	if ps[0].Teks != "jangan hilang" {
		t.Fatalf("isi pesan yang ditarik hilang: %q", ps[0].Teks)
	}
	if !ps[0].Ditahan {
		t.Fatal("pesan yang ditarik seharusnya ditahan")
	}
}

// ProtocolMessage REVOKE menyimpan ID sasaran di key MILIK
// protocol message, bukan di key entri. Salah membacanya berarti
// menandai pesan yang salah.
func TestIdTarikDariDuaBentuk(t *testing.T) {
	stub := &waWeb.WebMessageInfo{
		Key:             &waCommon.MessageKey{ID: proto.String("asli")},
		MessageStubType: waWeb.WebMessageInfo_REVOKE.Enum(),
	}
	if got := idTarikDari(stub); got != "asli" {
		t.Fatalf("stub REVOKE: dapat %q", got)
	}

	protoRevoke := &waWeb.WebMessageInfo{
		Key: &waCommon.MessageKey{ID: proto.String("pembungkus")},
		Message: &waE2E.Message{ProtocolMessage: &waE2E.ProtocolMessage{
			Type: waE2E.ProtocolMessage_REVOKE.Enum(),
			Key:  &waCommon.MessageKey{ID: proto.String("sasaran")},
		}},
	}
	if got := idTarikDari(protoRevoke); got != "sasaran" {
		t.Fatalf("ProtocolMessage REVOKE: dapat %q (memakai key entri?)", got)
	}

	if got := idTarikDari(&waWeb.WebMessageInfo{}); got != "" {
		t.Fatalf("entri biasa seharusnya kosong, dapat %q", got)
	}
}

// Status broadcast bukan percakapan dan tidak boleh masuk daftar
// chat.
func TestRiwayatLewatiStatusBroadcast(t *testing.T) {
	b := bridgeUji(t)
	data := potongan("status@broadcast",
		wm("status@broadcast", "s1", "6281@s.whatsapp.net", false, 100,
			&waE2E.Message{Conversation: proto.String("status")}),
	)

	h := b.serapRiwayat(data, uraiUji)
	if h.chat != 0 || h.baru != 0 {
		t.Fatalf("status broadcast ikut tersimpan: %+v", h)
	}
}

// Pesan yang tidak bisa diurai tidak boleh menghentikan potongan:
// satu pesan rusak jangan membuang seluruh riwayat.
func TestRiwayatPesanRusakTidakMenghentikan(t *testing.T) {
	b := bridgeUji(t)
	data := potongan("6281@s.whatsapp.net",
		wm("6281@s.whatsapp.net", "m1", "6281@s.whatsapp.net", false, 100,
			&waE2E.Message{Conversation: proto.String("selamat")}),
		wm("6281@s.whatsapp.net", "m2", "6281@s.whatsapp.net", false, 200,
			&waE2E.Message{Conversation: proto.String("juga selamat")}),
	)

	// Pesan kedua sengaja gagal diurai.
	n := 0
	urai := func(chat types.JID, info *waWeb.WebMessageInfo) (*events.Message, error) {
		n++
		if info.GetKey().GetID() == "m2" {
			return nil, errUji
		}
		return uraiUji(chat, info)
	}

	h := b.serapRiwayat(data, urai)
	if h.baru != 1 || h.dilewati != 1 {
		t.Fatalf("hitungan salah: %+v", h)
	}
	if n != 2 {
		t.Fatalf("seharusnya kedua pesan dicoba diurai, dapat %d", n)
	}

	ps, _ := b.store.ambilPesan("6281@s.whatsapp.net", 10)
	if len(ps) != 1 || ps[0].Teks != "selamat" {
		t.Fatalf("pesan yang sah ikut hilang: %+v", ps)
	}
}

// Potongan tanpa percakapan (mis. hanya pushname) tetap aman.
func TestRiwayatTanpaPercakapan(t *testing.T) {
	b := bridgeUji(t)
	h := b.serapRiwayat(&waHistorySync.HistorySync{
		SyncType: waHistorySync.HistorySync_PUSH_NAME.Enum(),
	}, uraiUji)
	if h.chat != 0 || h.baru != 0 {
		t.Fatalf("potongan kosong menghasilkan %+v", h)
	}
}

// Pesan sekali lihat di riwayat harus tetap ditandai sekali
// lihat, dan isinya TIDAK boleh ikut terbaca di daftar pesan.
func TestRiwayatSekaliLihat(t *testing.T) {
	b := bridgeUji(t)
	data := potongan("6281@s.whatsapp.net",
		wm("6281@s.whatsapp.net", "vo1", "6281@s.whatsapp.net", false, 300,
			&waE2E.Message{ViewOnceMessageV2: &waE2E.FutureProofMessage{
				Message: &waE2E.Message{ImageMessage: &waE2E.ImageMessage{
					Caption:    proto.String("rahasia"),
					Mimetype:   proto.String("image/jpeg"),
					FileLength: proto.Uint64(1024),
				}},
			}}),
	)

	h := b.serapRiwayat(data, uraiUji)
	if h.baru != 1 {
		t.Fatalf("pesan sekali lihat tidak tersimpan: %+v", h)
	}

	ps, _ := b.store.ambilPesan("6281@s.whatsapp.net", 10)
	if len(ps) != 1 {
		t.Fatalf("dapat %d pesan", len(ps))
	}
	if !ps[0].SekaliLihat {
		t.Fatal("penanda sekali lihat hilang setelah lewat riwayat")
	}
}

// Pesan yang gagal didekripsi HARUS tetap tercatat. Kalau tidak,
// pesan grup hilang diam-diam saat sender key belum tersinkron —
// dan pesan yang berhasil dikirim ulang tidak punya baris untuk
// ditimpa.
func TestPesanTakTerbacaTetapTercatat(t *testing.T) {
	b := bridgeUji(t)

	b.handleUndecryptable(&events.UndecryptableMessage{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat:   jid("120363000000000002@g.us"),
				Sender: jid("6281"),
			},
			ID:        types.MessageID("gagal1"),
			Timestamp: time.UnixMilli(500),
		},
		IsUnavailable: false, // ciphertext ADA, tapi gagal dibuka
	})

	ps, err := b.store.ambilPesan("120363000000000002@g.us", 10)
	if err != nil {
		t.Fatalf("ambilPesan: %v", err)
	}
	if len(ps) != 1 {
		t.Fatalf("pesan tak terbaca dibuang, dapat %d baris", len(ps))
	}
	if ps[0].Jenis != "tak-terbaca" {
		t.Fatalf("jenis salah: %q", ps[0].Jenis)
	}
	if ps[0].SekaliLihat {
		t.Fatal("pesan tak terbaca biasa tidak boleh ditandai sekali lihat")
	}
}

// Setelah isinya berhasil dikirim ulang, baris "tak-terbaca" harus
// DITIMPA isi sungguhan — bukan jadi baris kedua.
func TestPesanTakTerbacaNaikKeIsi(t *testing.T) {
	b := bridgeUji(t)
	chat := "120363000000000002@g.us"

	b.handleUndecryptable(&events.UndecryptableMessage{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: jid(chat), Sender: jid("6281")},
			ID:            types.MessageID("gagal1"),
			Timestamp:     time.UnixMilli(500),
		},
	})

	// Isi sungguhan menyusul dengan ID yang sama.
	_, err := b.store.simpanPesan(Pesan{
		ChatJID: chat, ID: "gagal1", Pengirim: "6281@s.whatsapp.net",
		Teks: "akhirnya terbaca", Jenis: "teks", Waktu: 500,
	}, false)
	if err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}

	ps, _ := b.store.ambilPesan(chat, 10)
	if len(ps) != 1 {
		t.Fatalf("baris ganda: %d", len(ps))
	}
	if ps[0].Teks != "akhirnya terbaca" {
		t.Fatalf("isi tidak menimpa penanda: %+v", ps[0])
	}
	if ps[0].Jenis != "teks" {
		t.Fatalf("jenis tidak naik: %q", ps[0].Jenis)
	}
}

// Penanda sekali lihat yang belum berisi tidak boleh ditimpa
// sembarang pesan — hanya isi sungguhan yang boleh menimpanya.
// (Perilaku lama: hanya baris sekali-lihat tanpa isi yang boleh
// di-upsert.)
func TestTakTerbacaTidakMenimpaSekaliLihatBerisi(t *testing.T) {
	st := storeUji(t)
	_, _ = st.simpanPesan(Pesan{
		ChatJID: "c", ID: "v1", Pengirim: "lawan", Jenis: "gambar",
		SekaliLihat: true, Waktu: 1,
	}, false)
	_ = st.setMedia("c", "v1", "image/jpeg", "v1.jpg", 100, true)

	// Upsert dengan isi lain tidak boleh merusak isi yang sudah ada.
	_, _ = st.simpanPesan(Pesan{
		ChatJID: "c", ID: "v1", Pengirim: "lawan", Jenis: "teks",
		Teks: "bukan isi asli", Waktu: 1,
	}, false)

	ps, _ := st.ambilPesan("c", 10)
	if len(ps) != 1 {
		t.Fatalf("baris ganda: %d", len(ps))
	}
	if ps[0].Jenis != "gambar" {
		t.Fatalf("isi sekali lihat tertimpa: %+v", ps[0])
	}
}

// MintaRiwayat tanpa klien harus gagal dengan pesan yang jelas,
// bukan panic.
func TestMintaRiwayatTanpaKlien(t *testing.T) {
	b := bridgeUji(t)
	if err := b.MintaRiwayat("6281@s.whatsapp.net", 50); err == nil {
		t.Fatal("seharusnya gagal saat klien belum siap")
	}
}

// MintaRiwayat butuh titik mundur: pesan yang sudah ada. Tanpa
// itu HP primer tidak tahu harus mulai dari mana.
func TestMintaRiwayatButuhTitikMundur(t *testing.T) {
	b := bridgeUji(t)
	err := b.MintaRiwayat("6281@s.whatsapp.net", 50)
	if err == nil {
		t.Fatal("seharusnya gagal saat belum ada pesan")
	}
	if !contains(err.Error(), "klien") && !contains(err.Error(), "titik mundur") {
		t.Fatalf("sebab salah: %q", err.Error())
	}
}

// pesanTertua HARUS mengembalikan yang paling lama, bukan yang
// paling baru. Ini pernah salah dan membuat permintaan riwayat
// dijawab kosong oleh HP primer.
func TestPesanTertua(t *testing.T) {
	st := storeUji(t)
	for _, p := range []Pesan{
		{ChatJID: "c", ID: "tengah", Teks: "tengah", Jenis: "teks", Waktu: 200},
		{ChatJID: "c", ID: "palingbaru", Teks: "baru", Jenis: "teks", Waktu: 900},
		{ChatJID: "c", ID: "palinglama", Teks: "lama", Jenis: "teks", Waktu: 100},
	} {
		if _, err := st.simpanPesan(p, false); err != nil {
			t.Fatalf("simpanPesan: %v", err)
		}
	}

	p, ada := st.pesanTertua("c")
	if !ada {
		t.Fatal("pesan tertua tidak ditemukan")
	}
	if p.ID != "palinglama" {
		t.Fatalf("bukan pesan tertua: %q (waktu %d)", p.ID, p.Waktu)
	}

	if _, ada := st.pesanTertua("tidak-ada"); ada {
		t.Fatal("percakapan kosong seharusnya melaporkan tidak ada")
	}
}

// Migrasi harus mengubah baris lama berjenis 'lain' yang berisi
// teks menjadi 'teks'. Tanpa ini, basis data yang sudah terisi
// (mis. dari riwayat yang baru diserap) tetap menampilkan "[media]"
// untuk pesan teks.
func TestMigrasiJenisLainJadiTeks(t *testing.T) {
	berkas := filepath.Join(t.TempDir(), "m.db")

	st, err := bukaStore(berkas)
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	// Baris "lama": jenis 'lain' padahal isinya teks.
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "lama", Teks: "pesan teks lama", Jenis: "lain", Waktu: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}
	// Baris tanpa isi: harus DIBIARKAN 'lain' — tidak ada teks
	// untuk dijadikan alasan mengubahnya.
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "kosong", Jenis: "lain", Waktu: 2,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}
	st.tutup()

	// Buka ulang: migrasi berjalan.
	st2, err := bukaStore(berkas)
	if err != nil {
		t.Fatalf("bukaStore ulang: %v", err)
	}
	defer st2.tutup()

	var jenis string
	if err := st2.db.QueryRow(
		`select jenis from pesan where chat_jid = 'c' and id = 'lama'`).Scan(&jenis); err != nil {
		t.Fatalf("baca baris: %v", err)
	}
	if jenis != "teks" {
		t.Fatalf("baris lama tidak dimigrasi, masih %q", jenis)
	}

	if err := st2.db.QueryRow(
		`select jenis from pesan where chat_jid = 'c' and id = 'kosong'`).Scan(&jenis); err != nil {
		t.Fatalf("baca baris kosong: %v", err)
	}
	if jenis != "lain" {
		t.Fatalf("baris tanpa isi seharusnya tetap 'lain', dapat %q", jenis)
	}

	// Idempoten: membuka lagi tidak mengubah apa pun / gagal.
	st2.tutup()
	st3, err := bukaStore(berkas)
	if err != nil {
		t.Fatalf("bukaStore ketiga: %v", err)
	}
	st3.tutup()
}

// chatTerbaru dipakai MintaRiwayat untuk memilih percakapan.
func TestChatTerbaru(t *testing.T) {
	st := storeUji(t)
	if got, err := st.chatTerbaru(); err != nil || got != "" {
		t.Fatalf("basis data kosong seharusnya kosong, dapat %q / %v", got, err)
	}

	_ = st.simpanChat("lama@s.whatsapp.net", "Lama", "a", 100)
	_ = st.simpanChat("baru@s.whatsapp.net", "Baru", "b", 200)

	got, err := st.chatTerbaru()
	if err != nil {
		t.Fatalf("chatTerbaru: %v", err)
	}
	if got != "baru@s.whatsapp.net" {
		t.Fatalf("percakapan terbaru salah: %q", got)
	}
}

// simpanMediaInfo tidak boleh menimpa berkas yang sudah ada.
func TestSimpanMediaInfoTidakMenimpa(t *testing.T) {
	st := storeUji(t)
	_, _ = st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", Jenis: "gambar", Waktu: 1,
	}, false)
	if err := st.setMedia("c", "m1", "image/jpeg", "berkas.jpg", 999, false); err != nil {
		t.Fatalf("setMedia: %v", err)
	}

	if err := st.simpanMediaInfo("c", "m1", "image/png", "lain.png", 1, nil); err != nil {
		t.Fatalf("simpanMediaInfo: %v", err)
	}

	ps, _ := st.ambilPesan("c", 1)
	if len(ps) != 1 {
		t.Fatalf("dapat %d pesan", len(ps))
	}
	if ps[0].MediaBerkas != "berkas.jpg" {
		t.Fatalf("berkas yang sudah diunduh tertimpa: %q", ps[0].MediaBerkas)
	}
	if ps[0].MediaMime != "image/jpeg" {
		t.Fatalf("mime tertimpa: %q", ps[0].MediaMime)
	}
}
