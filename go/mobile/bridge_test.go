package mobile

import (
	"path/filepath"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waCompanionReg"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waWa6"
	wastore "go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

// jid membuat JID nomor biasa untuk uji.
func jid(nomor string) types.JID {
	j, _ := types.ParseJID(nomor + "@s.whatsapp.net")
	return j
}

func pesanMasukUji(m *waE2E.Message, sekali bool) *events.Message {
	return &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: jid("6281"), Sender: jid("6281")},
			ID:            types.MessageID("m1"),
			PushName:      "Pengguna",
			Timestamp:     time.UnixMilli(1_700_000_000_000),
		},
		Message:    m,
		IsViewOnce: sekali,
	}
}

// Pesan teks biasa terpetakan sebagai "teks" dengan isinya. Dulu
// nilainya "lain", dan itu membuat daftar chat menampilkan
// "[media]" untuk percakapan yang isinya teks.
func TestPetakanTeks(t *testing.T) {
	b := petakanPesan(pesanMasukUji(&waE2E.Message{Conversation: proto.String("halo")}, false))
	if b == nil {
		t.Fatal("pesan teks seharusnya dipetakan")
	}
	if b.pesan.Jenis != "teks" || b.pesan.Teks != "halo" {
		t.Fatalf("dapat jenis=%q teks=%q", b.pesan.Jenis, b.pesan.Teks)
	}
}

// Teks yang dikirim dengan extendedTextMessage (membawa konteks
// balasan) juga harus berjenis "teks".
func TestPetakanTeksPanjang(t *testing.T) {
	b := petakanPesan(pesanMasukUji(&waE2E.Message{
		ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: proto.String("halo panjang")},
	}, false))
	if b == nil || b.pesan.Jenis != "teks" || b.pesan.Teks != "halo panjang" {
		t.Fatalf("dapat %+v", b)
	}
}

// Pesan yang tidak punya isi apa pun tetap dibuang: jangan sampai
// baris kosong masuk basis data.
func TestPetakanTanpaIsiDibuang(t *testing.T) {
	if b := petakanPesan(pesanMasukUji(&waE2E.Message{}, false)); b != nil {
		t.Fatalf("pesan kosong seharusnya dibuang, dapat %+v", b)
	}
}

// Gambar terpetakan sebagai "gambar" dan medianya perlu diunduh.
func TestPetakanGambar(t *testing.T) {
	b := petakanPesan(pesanMasukUji(&waE2E.Message{
		ImageMessage: &waE2E.ImageMessage{Caption: proto.String("pantai")},
	}, false))
	if b == nil || b.pesan.Jenis != "gambar" || b.muat == nil {
		t.Fatalf("gambar tidak terpetakan benar: %+v", b)
	}
	if b.pesan.Teks != "pantai" {
		t.Fatalf("keterangan gambar hilang: %q", b.pesan.Teks)
	}
}

// Pesan sekali lihat ditandai, walau bentuknya seperti media biasa.
func TestPetakanSekaliLihat(t *testing.T) {
	b := petakanPesan(pesanMasukUji(&waE2E.Message{
		ImageMessage: &waE2E.ImageMessage{},
	}, true))
	if b == nil || !b.pesan.SekaliLihat {
		t.Fatal("pesan sekali lihat tidak ditandai")
	}
}

// Perangkat tertaut bisa menerima view-once TANPA pembungkus:
// penandanya hanya `viewOnce=true` di dalam ImageMessage. Dulu
// pesan seperti ini tersimpan sebagai media biasa.
func TestPetakanSekaliLihatTanpaPembungkus(t *testing.T) {
	b := petakanPesan(pesanMasukUji(&waE2E.Message{
		ImageMessage: &waE2E.ImageMessage{ViewOnce: proto.Bool(true)},
	}, false))
	if b == nil || !b.pesan.SekaliLihat {
		t.Fatal("view-once tanpa pembungkus tidak ditandai")
	}
}

// Cuplikan tidak pernah membocorkan isi pesan sekali lihat.
func TestCuplikanSekaliLihat(t *testing.T) {
	p := Pesan{SekaliLihat: true, Teks: "rahasia"}
	if got := cuplikan(p); got != "[sekali lihat]" {
		t.Fatalf("cuplikan membocorkan isi: %q", got)
	}
}

func storeUji(t *testing.T) *Store {
	t.Helper()
	st, err := bukaStore(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	t.Cleanup(st.tutup)
	return st
}

// Anti-tarik: pesan orang lain yang ditarik TETAP bisa dibaca
// (isi asli ada di cadangan), tapi tampilannya "telah dihapus".
func TestTahanPesanDitarik(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", Pengirim: "lawan", Teks: "jangan sampai hilang",
		Jenis: "teks", Waktu: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}

	ok, err := st.hapusPesan("c", "m1", true)
	if err != nil || !ok {
		t.Fatalf("hapusPesan(tahan): ok=%v err=%v", ok, err)
	}

	ps, err := st.ambilPesan("c", 10)
	if err != nil || len(ps) != 1 {
		t.Fatalf("ambilPesan: %v (%d baris)", err, len(ps))
	}
	if ps[0].Teks != "jangan sampai hilang" {
		t.Fatalf("isi asli hilang: %q", ps[0].Teks)
	}
	if !ps[0].Ditahan || !ps[0].Dihapus {
		t.Fatalf("penanda tahan/hapus salah: %+v", ps[0])
	}
}

// Pesan kita sendiri yang ditarik memang dibuang.
func TestBuangPesanSendiri(t *testing.T) {
	st := storeUji(t)
	_, _ = st.simpanPesan(Pesan{ChatJID: "c", ID: "m1", DariSaya: true, Teks: "punyaku", Jenis: "teks", Waktu: 1}, false)
	if _, err := st.hapusPesan("c", "m1", false); err != nil {
		t.Fatalf("hapusPesan: %v", err)
	}
	ps, _ := st.ambilPesan("c", 10)
	if len(ps) != 1 || ps[0].Teks != "[pesan ini telah dihapus]" {
		t.Fatalf("pesan sendiri tidak dibuang: %+v", ps)
	}
}

// Foto/video kita yang kita hapus (tarik) tetap bisa dibuka layar
// penuh: teksnya memang dibuang, tetapi rujukan berkas medianya tetap
// disimpan. Berkas fisiknya sendiri tidak pernah dihapus dari disk.
func TestBuangMediaSendiriTetapBisaDibuka(t *testing.T) {
	st := storeUji(t)
	_, _ = st.simpanPesan(Pesan{
		ChatJID: "c", ID: "v1", DariSaya: true, Jenis: "video",
		Teks: "lihat ini", Waktu: 1,
	}, false)
	if err := st.setMedia("c", "v1", "video/mp4", "v1.mp4", 2048, false); err != nil {
		t.Fatalf("setMedia: %v", err)
	}
	if _, err := st.hapusPesan("c", "v1", false); err != nil {
		t.Fatalf("hapusPesan: %v", err)
	}

	ps, _ := st.ambilPesan("c", 10)
	if len(ps) != 1 {
		t.Fatalf("baris hilang: %+v", ps)
	}
	if !ps[0].Dihapus {
		t.Fatalf("penanda hapus tidak terpasang: %+v", ps[0])
	}
	if ps[0].Teks != "[pesan ini telah dihapus]" {
		t.Fatalf("teks tidak dibuang: %q", ps[0].Teks)
	}
	// Inilah yang dijaga: jenis & berkas media tetap ada supaya UI
	// masih menggambarnya sebagai media dan bisa dibuka penuh.
	if ps[0].Jenis != "video" || ps[0].MediaBerkas != "v1.mp4" {
		t.Fatalf("media hilang padahal berkasnya ada: jenis=%q berkas=%q",
			ps[0].Jenis, ps[0].MediaBerkas)
	}
}

// Media yang memang tidak punya berkas tetap ditandai "dihapus" seperti
// dulu, jadi tidak ada gelembung kosong tanpa keterangan.
func TestBuangMediaTanpaBerkasJadiDihapus(t *testing.T) {
	st := storeUji(t)
	_, _ = st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m2", DariSaya: true, Jenis: "gambar", Waktu: 1,
	}, false)
	if _, err := st.hapusPesan("c", "m2", false); err != nil {
		t.Fatalf("hapusPesan: %v", err)
	}
	ps, _ := st.ambilPesan("c", 10)
	if len(ps) != 1 || ps[0].Jenis != "dihapus" {
		t.Fatalf("jenis tanpa berkas seharusnya 'dihapus': %+v", ps)
	}
}

// Sekali lihat: isi disembunyikan sampai dibuka, TAPI bisa dibuka
// berkali-kali (isi tidak pernah dibuang).
func TestAlurSekaliLihat(t *testing.T) {
	st := storeUji(t)
	_, _ = st.simpanPesan(Pesan{
		ChatJID: "c", ID: "v1", Pengirim: "lawan", Jenis: "gambar",
		SekaliLihat: true, Waktu: 1,
	}, false)
	if err := st.setMedia("c", "v1", "image/jpeg", "v1.jpg", 100, true); err != nil {
		t.Fatalf("setMedia: %v", err)
	}

	// Sebelum dibuka: media sekali lihat boleh menampilkan bingkainya
	// (WhatsApp pun memperlihatkan gambarnya dengan lencana "1x"), tapi
	// teks aslinya tidak boleh ikut terkirim ke daftar pesan.
	ps, _ := st.ambilPesan("c", 10)
	if !ps[0].SekaliLihat || ps[0].Jenis != "gambar" {
		t.Fatalf("jenis sekali lihat salah: %+v", ps[0])
	}
	if ps[0].Teks != "" {
		t.Fatalf("teks sekali lihat bocor sebelum dibuka: %q", ps[0].Teks)
	}
	if !ps[0].SekaliIsi {
		t.Fatal("sekali_isi seharusnya 1 setelah media tersimpan")
	}

	// Buka berkali-kali: isinya selalu keluar.
	for i := 0; i < 3; i++ {
		h := st.bukaSekaliLihat("c", "v1")
		if h.Sebab != "" || h.Berkas != "v1.jpg" {
			t.Fatalf("buka ke-%d gagal: %+v", i+1, h)
		}
	}

	// Tutup penampil: isi TETAP ada dan masih bisa dibuka lagi.
	if nama := st.tutupSekaliLihat("c", "v1"); nama != "" {
		t.Fatalf("tutup tidak boleh membuang berkas: %q", nama)
	}
	ps2, _ := st.ambilPesan("c", 10)
	if !ps2[0].SekaliIsi {
		t.Fatal("isi sekali lihat ikut terbuang setelah ditutup")
	}
	if h := st.bukaSekaliLihat("c", "v1"); h.Sebab != "" || h.Berkas != "v1.jpg" {
		t.Fatalf("buka setelah tutup gagal: %+v", h)
	}
}

// Edit mengubah isi dan mencabut tanda "dihapus".
func TestEditPesan(t *testing.T) {
	st := storeUji(t)
	_, _ = st.simpanPesan(Pesan{ChatJID: "c", ID: "m1", Teks: "lama", Jenis: "teks", Waktu: 1}, false)
	ok, err := st.editPesanLokal("c", "m1", "baru")
	if err != nil || !ok {
		t.Fatalf("editPesanLokal: ok=%v err=%v", ok, err)
	}
	ps, _ := st.ambilPesan("c", 10)
	if ps[0].Teks != "baru" || ps[0].Dihapus {
		t.Fatalf("edit tidak diterapkan: %+v", ps[0])
	}
}

// Isi pesan sekali lihat yang DITAHAN (ditarik pengirimnya) tetap
// bisa dibuka lewat cadangan.
func TestSekaliLihatDitahan(t *testing.T) {
	st := storeUji(t)
	_, _ = st.simpanPesan(Pesan{
		ChatJID: "c", ID: "v1", Pengirim: "lawan", Jenis: "gambar",
		SekaliLihat: true, Waktu: 1,
	}, false)
	_ = st.setMedia("c", "v1", "image/jpeg", "v1.jpg", 100, true)

	// Pengirim menarik pesan sekali lihatnya.
	if ok, _ := st.hapusPesan("c", "v1", true); !ok {
		t.Fatal("hapusPesan(tahan) gagal")
	}

	h := st.bukaSekaliLihat("c", "v1")
	if h.Sebab != "" || h.Berkas != "v1.jpg" {
		t.Fatalf("isi yang ditahan tidak bisa dibuka: %+v", h)
	}
}

// ---------------------------------------------------------
//  Kejadian (bukan cuma isi basis data)
// ---------------------------------------------------------

func bridgeUji(t *testing.T) *Bridge {
	t.Helper()
	return &Bridge{store: storeUji(t), dataDir: t.TempDir()}
}

// pesanTarik membuat ProtocolMessage REVOKE. `keyFromMe` sengaja
// dipisah dari `infoFromMe`: WhatsApp membawa kunci itu apa adanya
// dari sudut pandang pengirim, jadi bisa true walau pesannya milik
// orang lain.
func pesanTarik(chatJID, target string, infoFromMe, keyFromMe bool) *events.Message {
	info := types.MessageInfo{
		MessageSource: types.MessageSource{Chat: jid(chatJID), Sender: jid(chatJID)},
		ID:            types.MessageID("rev1"),
		Timestamp:     time.UnixMilli(2),
	}
	info.IsFromMe = infoFromMe
	return &events.Message{
		Info: info,
		Message: &waE2E.Message{ProtocolMessage: &waE2E.ProtocolMessage{
			Type: waE2E.ProtocolMessage_REVOKE.Enum(),
			Key: &waCommon.MessageKey{
				ID:     proto.String(target),
				FromMe: proto.Bool(keyFromMe),
			},
		}},
	}
}

// Pesan ORANG LAIN yang ditarik harus tetap terbaca, walau kuncinya
// membawa fromMe=true. Ini regresi: dulu pesannya ikut terhapus.
func TestTarikPesanOrangLainTetapTerbaca(t *testing.T) {
	b := bridgeUji(t)
	c := jid("6281").String()
	_, _ = b.store.simpanPesan(Pesan{
		ChatJID: c, ID: "m1", Pengirim: jid("6281").String(),
		Teks: "jangan hilang", Jenis: "teks", Waktu: 1,
	}, false)

	b.handleMessage(pesanTarik("6281", "m1", false, true))

	ps, _ := b.store.ambilPesan(c, 10)
	if len(ps) != 1 || !ps[0].Ditahan || ps[0].Teks != "jangan hilang" {
		t.Fatalf("pesan orang lain ikut terhapus: %+v", ps)
	}
}

// Pesan KITA yang ditarik dari perangkat lain memang dibuang.
func TestTarikPesanSendiriDibuang(t *testing.T) {
	b := bridgeUji(t)
	c := jid("6281").String()
	_, _ = b.store.simpanPesan(Pesan{
		ChatJID: c, ID: "m2", DariSaya: true,
		Teks: "punyaku", Jenis: "teks", Waktu: 1,
	}, false)

	b.handleMessage(pesanTarik("6281", "m2", true, true))

	ps, _ := b.store.ambilPesan(c, 10)
	if len(ps) != 1 || ps[0].Teks != "[pesan ini telah dihapus]" || ps[0].Ditahan {
		t.Fatalf("pesan sendiri tidak dibuang: %+v", ps)
	}
}

// Penanda `unavailable: view_once` (isi tidak dikirim ke perangkat
// tertaut) tetap harus tercatat sebagai gelembung, bukan hilang.
func TestSekaliLihatTanpaIsiTetapTercatat(t *testing.T) {
	b := bridgeUji(t)
	c := jid("6281").String()

	b.handleUndecryptable(&events.UndecryptableMessage{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: jid("6281"), Sender: jid("6281")},
			ID:            types.MessageID("v1"),
			PushName:      "Pengguna",
			Timestamp:     time.UnixMilli(5),
		},
		IsUnavailable:   true,
		UnavailableType: events.UnavailableTypeViewOnce,
	})

	ps, _ := b.store.ambilPesan(c, 10)
	if len(ps) != 1 {
		t.Fatalf("penanda sekali lihat tidak tercatat: %+v", ps)
	}
	p := ps[0]
	if !p.SekaliLihat || p.SekaliIsi {
		t.Fatalf("tanda sekali lihat salah: %+v", p)
	}
	if p.Jenis != "sekali-lihat-gagal" || p.Teks != "[sekali lihat — isi tidak bisa diambil]" {
		t.Fatalf("tampilan sekali lihat salah: jenis=%q teks=%q", p.Jenis, p.Teks)
	}
}

// Isi susulan yang datang dengan ID sama harus MENIMPA penanda kosong,
// bukan diabaikan oleh upsert.
func TestSekaliLihatPenandaNaikKeIsi(t *testing.T) {
	st := storeUji(t)

	// Mula-mula hanya penanda (isi tidak dikirim ke perangkat tertaut).
	_, _ = st.simpanPesan(Pesan{
		ChatJID: "c", ID: "v1", Pengirim: "lawan", Jenis: "sekali-lihat",
		SekaliLihat: true, Waktu: 1,
	}, false)
	if st.punyaIsi("c", "v1") {
		t.Fatal("penanda tanpa isi seharusnya dianggap belum punya isi")
	}

	// Isi sungguhan menyusul dengan ID yang sama.
	_, _ = st.simpanPesan(Pesan{
		ChatJID: "c", ID: "v1", Pengirim: "lawan", Jenis: "gambar",
		SekaliLihat: true, Waktu: 1,
	}, false)
	_ = st.setMedia("c", "v1", "image/jpeg", "v1.jpg", 100, true)

	ps, _ := st.ambilPesan("c", 10)
	if len(ps) != 1 {
		t.Fatalf("baris ganda setelah isi susulan: %d", len(ps))
	}
	if ps[0].Jenis != "gambar" || !ps[0].SekaliIsi || !st.punyaIsi("c", "v1") {
		t.Fatalf("penanda tidak naik ke isi: %+v", ps[0])
	}
}

// Identitas Android adalah satu-satunya hal yang membuat WhatsApp
// mengirim isi view-once. Kalau salah satu bidang ini kembali ke
// bawaan whatsmeow, isinya berhenti datang lagi.
func TestIdentitasAndroid(t *testing.T) {
	pasangIdentitasAndroid()

	if got := wastore.DeviceProps.GetPlatformType(); got != waCompanionReg.DeviceProps_ANDROID_PHONE {
		t.Fatalf("platformType bukan ANDROID_PHONE: %v", got)
	}
	if got := wastore.BaseClientPayload.UserAgent.GetPlatform(); got != waWa6.ClientPayload_UserAgent_ANDROID {
		t.Fatalf("userAgent.platform bukan ANDROID: %v", got)
	}
	if wastore.BaseClientPayload.WebInfo != nil {
		t.Fatalf("webInfo harus dihapus, masih ada: %v", wastore.BaseClientPayload.WebInfo)
	}
	if wastore.DeviceProps.GetOs() != "14" {
		t.Fatalf("os kompanion bukan 14: %q", wastore.DeviceProps.GetOs())
	}
}

// =========================================================
//  Generasi klien (anti QR beku)
// =========================================================
//
// Bug yang dijaga di sini: klien DIGANTI di klienBaru()
// sementara goroutine QR dari klien lama masih berjalan. Tanpa
// nomor generasi, goroutine basi itu bisa memancarkan kode dari
// klien yang sudah mati — QR tampak terbit tapi TIDAK PERNAH
// berputar, dan setiap pindai gagal tanpa jejak galat.

func TestGenerasiNaikSaatKlienDiganti(t *testing.T) {
	b := &Bridge{}

	awal := b.generasiSekarang()
	b.setKlien(nil)
	kedua := b.generasiSekarang()

	if kedua <= awal {
		t.Fatalf("generasi harus naik setelah klien diganti: awal=%d kedua=%d", awal, kedua)
	}
}

func TestGenerasiBasiDikenali(t *testing.T) {
	b := &Bridge{}

	// Goroutine QR mencatat generasi saat kanal dibuka.
	genLama := b.generasiSekarang()

	// Klien diganti (mis. karena 516 -> klienBaru).
	b.setKlien(nil)

	if b.generasiSekarang() == genLama {
		t.Fatal("generasi lama seharusnya sudah basi setelah klien diganti")
	}
}

func TestKlienAmanSaatKosong(t *testing.T) {
	b := &Bridge{}

	// Sebelum klien dipasang, semua penanya status harus aman
	// (tidak panic) dan melaporkan "belum tertaut".
	if b.Connected() {
		t.Fatal("Connected() harus false saat klien kosong")
	}
	if b.LoggedIn() {
		t.Fatal("LoggedIn() harus false saat klien kosong")
	}
	if got := b.MyJID(); got != "" {
		t.Fatalf("MyJID() harus kosong saat klien kosong, dapat %q", got)
	}
	if got := b.platform(); got != "" {
		t.Fatalf("platform() harus kosong saat klien kosong, dapat %q", got)
	}
}

// Salinan lokal pesan balasan harus menyimpan teks yang dikutip.
// Tanpa ini, gelembung balasan kita sendiri tampil tanpa kutipan
// karena WhatsApp tidak memantulkan pesan yang kita kirim.
func TestSimpanKirimanMenyimpanKutipan(t *testing.T) {
	st, err := bukaStore(filepath.Join(t.TempDir(), "kutipan.db"))
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	defer st.tutup()

	b := &Bridge{store: st}
	b.simpanKiriman("6281@s.whatsapp.net", "m1",
		Pesan{Jenis: "teks", Teks: "balasan"},
		KirimKonteks{
			BalasID:       "q1",
			BalasPengirim: "6282@s.whatsapp.net",
			BalasTeks:     "halo",
		})

	ps, err := st.ambilPesan("6281@s.whatsapp.net", 10)
	if err != nil || len(ps) == 0 {
		t.Fatalf("pesan tidak tersimpan: %v", err)
	}
	if ps[0].BalasID != "q1" || ps[0].BalasTeks != "halo" {
		t.Fatalf("kutipan hilang: id=%q teks=%q", ps[0].BalasID, ps[0].BalasTeks)
	}
}

// Video bulat datang sebagai `ptvMessage` (pembungkus), bukan
// VideoMessage biasa. Salah membaca berarti gelembungnya tampil
// sebagai video biasa atau tidak bisa diunduh sama sekali.
func TestPetakanVideoBulat(t *testing.T) {
	b := petakanPesan(pesanMasukUji(&waE2E.Message{
		PtvMessage: &waE2E.VideoMessage{Mimetype: proto.String("video/mp4"), Seconds: proto.Uint32(7)},
	}, false))
	if b == nil || b.pesan.Jenis != "ptv" || b.muat == nil {
		t.Fatalf("video bulat tidak terpetakan: %+v", b)
	}
	if b.pesan.Durasi != 7 {
		t.Fatalf("durasi video bulat %d, seharusnya 7", b.pesan.Durasi)
	}
	if labelJenis("ptv") != "[video bulat]" {
		t.Fatalf("label video bulat: %q", labelJenis("ptv"))
	}
}

// GIF WhatsApp dikirim sebagai VideoMessage dengan flag gifPlayback.
// Flag itu yang membedakannya dari video biasa.
func TestPetakanGif(t *testing.T) {
	b := petakanPesan(pesanMasukUji(&waE2E.Message{
		VideoMessage: &waE2E.VideoMessage{GifPlayback: proto.Bool(true)},
	}, false))
	if b == nil || b.pesan.Jenis != "gif" || b.muat == nil {
		t.Fatalf("gif tidak terpetakan: %+v", b)
	}
	if labelJenis("gif") != "[GIF]" {
		t.Fatalf("label gif: %q", labelJenis("gif"))
	}
}

// Tag orang di grup: teks WhatsApp hanya memuat nomor/LID, sedangkan
// namanya ada di contextInfo.mentionedJID. Tanpa penggantian, gelembung
// menampilkan "@628123456789".
func TestSebutanDigantiNama(t *testing.T) {
	b := bridgeUji(t)
	const pn = "6281000000001@s.whatsapp.net"
	const lid = "100000000000001@lid"
	if err := b.store.simpanKontak(Kontak{JID: pn, Nama: "Budi"}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}
	if err := b.store.simpanPasanganLID(lid, pn, "uji"); err != nil {
		t.Fatalf("simpanPasangan: %v", err)
	}

	// Teks menulis NOMOR, daftar sebutan membawa LID (dan sebaliknya).
	m := &pesanMasuk{
		pesan:   Pesan{Teks: "@6281000000001 halo @100000000000001, cek @62810000000011"},
		sebutan: []string{lid},
	}
	b.rapikanSebutan(m)
	const harap = "@Budi halo @Budi, cek @62810000000011"
	if m.pesan.Teks != harap {
		t.Fatalf("teks sebutan = %q, harap %q", m.pesan.Teks, harap)
	}
	// Daftar orang yang di-tag ikut disimpan supaya UI bisa menyorot
	// dan membuka kontaknya. Dicatat SEKALI walau disebut dua kali.
	if len(m.pesan.Sebutan) != 1 || m.pesan.Sebutan[0].JID != lid || m.pesan.Sebutan[0].Nama != "Budi" {
		t.Fatalf("sebutan tersimpan = %+v", m.pesan.Sebutan)
	}

	// Nama belum dikenal: nomornya dibiarkan, bukan diganti "+62...".
	m2 := &pesanMasuk{
		pesan:   Pesan{Teks: "hai @6289999999999"},
		sebutan: []string{"6289999999999@s.whatsapp.net"},
	}
	b.rapikanSebutan(m2)
	if m2.pesan.Teks != "hai @6289999999999" {
		t.Fatalf("sebutan tak dikenal berubah: %q", m2.pesan.Teks)
	}
}

// Tag KELUAR: kotak ketik memakai "@Nama" supaya enak dibaca, tetapi
// WhatsApp hanya mengenali "@<nomor>" + contextInfo.mentionedJID. Nama
// terpanjang harus diproses dulu, kalau tidak "@Budi Santoso" terpotong
// jadi "@<nomor Budi> Santoso".
func TestSebutanKeluarNamaJadiNomor(t *testing.T) {
	b := bridgeUji(t)
	const g = "120363000000000001@g.us"
	const budi = "6281000000001@s.whatsapp.net"
	const santoso = "6281000000002@s.whatsapp.net"
	const tanpaNama = "6281000000003@s.whatsapp.net"
	for _, k := range []Kontak{{JID: budi, Nama: "Budi"}, {JID: santoso, Nama: "Budi Santoso"}} {
		if err := b.store.simpanKontak(k); err != nil {
			t.Fatalf("simpanKontak: %v", err)
		}
	}
	if err := b.store.simpanAnggota(g, []AnggotaGrup{
		{JID: budi}, {JID: santoso}, {JID: tanpaNama},
	}); err != nil {
		t.Fatalf("simpanAnggota: %v", err)
	}

	teks, sebutan := b.sebutanDalamText(g, "@Budi Santoso halo @Budi dan @6281000000003")
	const harap = "@6281000000002 halo @6281000000001 dan @6281000000003"
	if teks != harap {
		t.Fatalf("teks tag = %q, harap %q", teks, harap)
	}
	jids := jidsDari(sebutan)
	if len(jids) != 3 || jids[0] != santoso || jids[1] != budi || jids[2] != tanpaNama {
		t.Fatalf("jids = %v", jids)
	}
	// Nama untuk sorotan di gelembung = nama yang diketik pengguna.
	if len(sebutan) != 3 || sebutan[0].Nama != "Budi Santoso" || sebutan[1].Nama != "Budi" {
		t.Fatalf("sebutan = %+v", sebutan)
	}

	// Bukan grup: tidak ada anggota, teks harus utuh.
	if teks2, s2 := b.sebutanDalamText("6281@s.whatsapp.net", "hai @Budi"); teks2 != "hai @Budi" || len(s2) != 0 {
		t.Fatalf("tag di luar grup berubah: %q %v", teks2, s2)
	}
}

// Pesan lama terlanjur menyimpan "@<nomor>" tanpa daftar sebutan.
// Penambal harus menggantinya dengan nama dan mencatat orangnya.
func TestSebutanLamaDiperbaiki(t *testing.T) {
	b := bridgeUji(t)
	const rasya = "100000000000011@lid"
	// Nama hanya ada di baris chat (kasus nyata: baris `kontak` belum
	// ada, sedangkan `chat` sudah bernama dari buku alamat).
	if err := b.store.simpanChat(rasya, "Rasya", "", 0); err != nil {
		t.Fatalf("simpanChat: %v", err)
	}
	teks, sb := b.sebutanDariNomor("@100000000000011 suruh udahan")
	if teks != "@Rasya suruh udahan" {
		t.Fatalf("teks = %q", teks)
	}
	if len(sb) != 1 || sb[0].JID != rasya || sb[0].Nama != "Rasya" {
		t.Fatalf("sebutan = %+v", sb)
	}
}

// Kutipan balasan menyimpan teks pesan yang dikutip di kolom
// `balas_teks`, dan itu bisa memuat tag yang sama dengan teks utama.
// Penambal harus merapikannya juga — dulu hanya `teks` yang disentuh,
// sehingga balasan lama tampil sebagai "@<nomor>".
func TestSebutanLamaDiKutipanDiperbaiki(t *testing.T) {
	b := bridgeUji(t)
	const chat = "120363000000000003@g.us"
	const lid = "100000000000012@lid"
	if err := b.store.simpanChat(lid, "Rasya anak Endi", "", 0); err != nil {
		t.Fatalf("simpanChat: %v", err)
	}
	// Teks utama tidak memuat tag: hanya KUTIPANNYA yang bertag.
	if _, err := b.store.simpanPesan(Pesan{
		ChatJID:   chat,
		ID:        "m1",
		Pengirim:  "6281000000001@s.whatsapp.net",
		Waktu:     1,
		Jenis:     "teks",
		Teks:      "cie cie",
		BalasID:   "q1",
		BalasTeks: "@100000000000012",
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}

	b.perbaikiSebutanLama()

	p, err := b.store.ambilSatuPesan(chat, "m1")
	if err != nil {
		t.Fatalf("ambilSatuPesan: %v", err)
	}
	if p.BalasTeks != "@Rasya anak Endi" {
		t.Fatalf("balas_teks = %q", p.BalasTeks)
	}
	if p.Teks != "cie cie" {
		t.Fatalf("teks utama berubah: %q", p.Teks)
	}
	// Kutipan saja tidak boleh mengisi daftar sebutan: daftar itu
	// dipakai untuk menyorot tag di teks utama.
	if len(p.Sebutan) != 0 {
		t.Fatalf("sebutan terisi dari kutipan: %+v", p.Sebutan)
	}
}

// Baris lama yang teksnya sudah bernama ("@Budi") tidak punya nomor
// untuk dicocokkan. Namanya dicocokkan ke anggota grup; nama terpanjang
// menang supaya "@Budi Santoso" tidak diklaim "@Budi".
func TestSebutanDariNama(t *testing.T) {
	anggota := []AnggotaGrup{
		{JID: "6281000000001@s.whatsapp.net", Nama: "Budi"},
		{JID: "6281000000002@s.whatsapp.net", Nama: "Budi Santoso"},
		{JID: "6281000000003@s.whatsapp.net", Nama: "Pindo anak bambang"},
	}
	sb := sebutanDariNama("paham ga mas @Pindo anak bambang dan @Budi Santoso", anggota)
	if len(sb) != 2 || sb[0].Nama != "Pindo anak bambang" || sb[1].Nama != "Budi Santoso" {
		t.Fatalf("sebutan = %+v", sb)
	}
	// Bukan tag: tidak ada yang cocok.
	if sb := sebutanDariNama("mail a@b.com", anggota); len(sb) != 0 {
		t.Fatalf("bukan tag jadi sebutan: %+v", sb)
	}
}

// ---------------------------------------------------------
//  Audit fitur: unduh, konteks, suntingan, lencana
// ---------------------------------------------------------

// GIF dan video bulat adalah video saat diunduh. Dulu keduanya tidak
// punya jenis media, jadi tombol Unduh selalu menjawab "tidak bisa
// diunduh" untuk media yang datang dari riwayat.
func TestJenisMediaGifDanVideoBulat(t *testing.T) {
	video := jenisMediaWhatsmeow("video")
	if video == "" {
		t.Fatal("jenis video tidak dikenal")
	}
	if jenisMediaWhatsmeow("gif") != video {
		t.Fatalf("gif dipetakan ke %v, seharusnya seperti video", jenisMediaWhatsmeow("gif"))
	}
	if jenisMediaWhatsmeow("ptv") != video {
		t.Fatalf("ptv dipetakan ke %v, seharusnya seperti video", jenisMediaWhatsmeow("ptv"))
	}
}

// Konteks (kutipan / tag / "diteruskan") ada juga di stiker, video
// bulat, lokasi, dan kartu kontak — bukan hanya di lima jenis yang
// dulu dibaca.
func TestKonteksStikerDanVideoBulat(t *testing.T) {
	ci := func() *waE2E.ContextInfo {
		return &waE2E.ContextInfo{
			StanzaID:        proto.String("m0"),
			ForwardingScore: proto.Uint32(2),
		}
	}

	kasus := map[string]*waE2E.Message{
		"stiker":      {StickerMessage: &waE2E.StickerMessage{ContextInfo: ci()}},
		"video bulat": {PtvMessage: &waE2E.VideoMessage{ContextInfo: ci()}},
		"lokasi":      {LocationMessage: &waE2E.LocationMessage{ContextInfo: ci()}},
		"kontak":      {ContactMessage: &waE2E.ContactMessage{ContextInfo: ci()}},
	}
	for nama, m := range kasus {
		p := petakanPesan(pesanMasukUji(m, false))
		if p == nil {
			t.Fatalf("%s: pesan tidak terpetakan", nama)
		}
		if p.pesan.BalasID != "m0" || !p.diteruskan {
			t.Fatalf("%s: konteks hilang (balasID=%q diteruskan=%v)",
				nama, p.pesan.BalasID, p.diteruskan)
		}
	}
}

// Balasan tombol/daftar yang dikirim pelanggan bisnis dulu dibuang
// seluruhnya karena teksnya tidak dikenali.
func TestPetakanBalasanTombol(t *testing.T) {
	p := petakanPesan(pesanMasukUji(&waE2E.Message{
		ButtonsResponseMessage: &waE2E.ButtonsResponseMessage{
			Response: &waE2E.ButtonsResponseMessage_SelectedDisplayText{
				SelectedDisplayText: "Ya, lanjut",
			},
		},
	}, false))
	if p == nil || p.pesan.Teks != "Ya, lanjut" || p.pesan.Jenis != "teks" {
		t.Fatalf("balasan tombol tidak terpetakan: %+v", p)
	}
}

// Suntingan dari HP utama datang sebagai ProtocolMessage MESSAGE_EDIT
// di jalur langsung: ID sasaran ada di dalamnya, bukan di Info.ID.
// Dulu cabang ini memakai Info.ID sehingga suntingan tidak pernah
// tersimpan.
func TestEditPesanDariOrangLain(t *testing.T) {
	b := bridgeUji(t)
	chat := jid("6281").String()
	b.simpan(petakanPesan(pesanMasukUji(
		&waE2E.Message{Conversation: proto.String("halo")}, false)))

	env := pesanMasukUji(&waE2E.Message{ProtocolMessage: &waE2E.ProtocolMessage{
		Type:          waE2E.ProtocolMessage_MESSAGE_EDIT.Enum(),
		Key:           &waCommon.MessageKey{ID: proto.String("m1")},
		EditedMessage: &waE2E.Message{Conversation: proto.String("halo, sudah diedit")},
	}}, false)
	env.Info.ID = "envelope-1"
	env.Info.Edit = types.EditAttributeMessageEdit
	b.handleMessage(env)

	ps, err := b.store.ambilPesan(chat, 10)
	if err != nil || len(ps) != 1 {
		t.Fatalf("ambilPesan: %v (%d baris)", err, len(ps))
	}
	if ps[0].Teks != "halo, sudah diedit" {
		t.Fatalf("suntingan tidak tersimpan: %q", ps[0].Teks)
	}
	if ps[0].EditWaktu == 0 {
		t.Fatal("waktu suntingan tidak dicatat (label diedit tidak akan muncul)")
	}
}

// Menyunting keterangan foto TIDAK boleh mengubah jenis pesannya:
// dulu `jenis` dipaksa 'teks' dan fotonya lenyap dari gelembung.
func TestEditKeteranganFotoTetapFoto(t *testing.T) {
	b := bridgeUji(t)
	chat := jid("6281").String()
	b.simpan(petakanPesan(pesanMasukUji(&waE2E.Message{
		ImageMessage: &waE2E.ImageMessage{Caption: proto.String("keterangan lama")},
	}, false)))

	env := pesanMasukUji(&waE2E.Message{ProtocolMessage: &waE2E.ProtocolMessage{
		Type: waE2E.ProtocolMessage_MESSAGE_EDIT.Enum(),
		Key:  &waCommon.MessageKey{ID: proto.String("m1")},
		EditedMessage: &waE2E.Message{ImageMessage: &waE2E.ImageMessage{
			Caption: proto.String("keterangan baru"),
		}},
	}}, false)
	env.Info.Edit = types.EditAttributeMessageEdit
	b.handleMessage(env)

	ps, err := b.store.ambilPesan(chat, 10)
	if err != nil || len(ps) != 1 {
		t.Fatalf("ambilPesan: %v (%d baris)", err, len(ps))
	}
	if ps[0].Jenis != "gambar" {
		t.Fatalf("jenis foto berubah jadi %q", ps[0].Jenis)
	}
	if ps[0].Teks != "keterangan baru" {
		t.Fatalf("keterangan tidak diperbarui: %q", ps[0].Teks)
	}
}

// Satu pesan bisa tersimpan dua kali: penanda "belum terbaca" dulu,
// lalu isinya setelah didekripsi ulang. Lencana belum dibaca hanya
// boleh bertambah sekali.
func TestPesanSamaTidakMenambahLencanaDuaKali(t *testing.T) {
	b := bridgeUji(t)
	chat := jid("6281").String()

	b.simpan(&pesanMasuk{pesan: Pesan{
		ChatJID: chat, ID: "m1", Pengirim: chat,
		Waktu: 1_700_000_000_000, Jenis: "tak-terbaca",
	}})
	b.simpan(petakanPesan(pesanMasukUji(
		&waE2E.Message{Conversation: proto.String("halo")}, false)))

	cs, err := b.store.daftarChat()
	if err != nil || len(cs) != 1 {
		t.Fatalf("daftarChat: %v (%d baris)", err, len(cs))
	}
	if cs[0].BelumDibaca != 1 {
		t.Fatalf("lencana belum dibaca = %d, seharusnya 1", cs[0].BelumDibaca)
	}
}

// Setelah pesan TERBARU dibuang ("hapus untuk saya"), cuplikan daftar
// chat harus ikut berubah ke pesan yang tersisa — walau waktunya
// lebih lama. Urutan chat (waktu) tetap tidak boleh mundur.
func TestCuplikanIkutBerubahSetelahPesanTerbaruDibuang(t *testing.T) {
	b := bridgeUji(t)
	chat := jid("6281").String()
	b.simpan(&pesanMasuk{pesan: Pesan{
		ChatJID: chat, ID: "m1", Waktu: 1_000, Jenis: "teks", Teks: "pesan lama",
	}})
	b.simpan(&pesanMasuk{pesan: Pesan{
		ChatJID: chat, ID: "m2", Waktu: 2_000, Jenis: "teks", Teks: "isi rahasia",
	}})

	if ok, err := b.store.buangPesan(chat, "m2"); err != nil || !ok {
		t.Fatalf("buangPesan: ok=%v err=%v", ok, err)
	}
	b.perbaruiCuplikan(chat)

	cs, err := b.store.daftarChat()
	if err != nil || len(cs) != 1 {
		t.Fatalf("daftarChat: %v (%d baris)", err, len(cs))
	}
	if cs[0].Terakhir != "pesan lama" {
		t.Fatalf("cuplikan masih %q, seharusnya pesan yang tersisa", cs[0].Terakhir)
	}
	if cs[0].Waktu != 2_000 {
		t.Fatalf("waktu chat berubah jadi %d, urutan tidak boleh mundur", cs[0].Waktu)
	}
}

// Daftar chat menampilkan nama pengirim sebelum cuplikan: nama
// pengirim grup, "Kamu" untuk pesan sendiri, dan nama lawan bicara
// pada chat pribadi.
func TestCuplikanDaftarChatAdaNamaPengirim(t *testing.T) {
	b := bridgeUji(t)
	grup := "120363000000000001@g.us"
	b.simpan(&pesanMasuk{pesan: Pesan{
		ChatJID: grup, ID: "m1", Pengirim: "6281@s.whatsapp.net",
		Nama: "Budi", Waktu: 1_000, Jenis: "teks", Teks: "halo",
	}})
	pribadi := jid("6282").String()
	b.simpan(&pesanMasuk{pesan: Pesan{
		ChatJID: pribadi, ID: "m2", Pengirim: pribadi,
		Nama: "Dewi", Waktu: 1_000, Jenis: "teks", Teks: "hai",
	}})
	b.simpan(&pesanMasuk{pesan: Pesan{
		ChatJID: pribadi, ID: "m3", Pengirim: b.MyJID(),
		DariSaya: true, Waktu: 2_000, Jenis: "teks", Teks: "ya",
	}})

	cs, err := b.store.daftarChat()
	if err != nil {
		t.Fatalf("daftarChat: %v", err)
	}
	cuplikan := map[string]string{}
	for _, c := range cs {
		cuplikan[c.JID] = c.Terakhir
	}
	if got := cuplikan[grup]; got != "Budi: halo" {
		t.Fatalf("cuplikan grup = %q, mau %q", got, "Budi: halo")
	}
	if got := cuplikan[pribadi]; got != "Anda: ya" {
		t.Fatalf("cuplikan pribadi = %q, mau %q", got, "Anda: ya")
	}
}

// Cuplikan grup harus memakai nama KONTAK yang disimpan pengguna, bukan
// username WhatsApp (push name) yang menempel di pesan.
//
// Dulu barisnya berbunyi "<push name>: halo" padahal buku telepon
// berisi nama lain.
func TestCuplikanGrupPakaiNamaKontak(t *testing.T) {
	b := bridgeUji(t)

	if err := b.store.simpanNamaBukuTelepon("6281000000001@s.whatsapp.net", "Budi Santoso"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	grup := "120363000000000001@g.us"
	b.simpan(&pesanMasuk{pesan: Pesan{
		ChatJID: grup, ID: "m1", Pengirim: "6281000000001@s.whatsapp.net",
		Nama: "budi_keren", Waktu: 1_000, Jenis: "teks", Teks: "halo",
	}})

	cs, err := b.store.daftarChat()
	if err != nil {
		t.Fatalf("daftarChat: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("harus 1 chat, dapat %d", len(cs))
	}
	if cs[0].Terakhir != "Budi Santoso: halo" {
		t.Fatalf("cuplikan grup = %q, mau %q", cs[0].Terakhir, "Budi Santoso: halo")
	}
}

// Chat pribadi tidak perlu mengawali cuplikan dengan nama pengirim:
// judul barisnya sudah nama orang itu. Yang tidak boleh muncul adalah
// username WhatsApp-nya.
func TestCuplikanChatPribadiTanpaNamaPengirim(t *testing.T) {
	b := bridgeUji(t)

	pribadi := jid("6281000000009").String()
	b.simpan(&pesanMasuk{pesan: Pesan{
		ChatJID: pribadi, ID: "m1", Pengirim: pribadi,
		Nama: "budi_keren", Waktu: 1_000, Jenis: "teks", Teks: "hai",
	}})

	cs, err := b.store.daftarChat()
	if err != nil {
		t.Fatalf("daftarChat: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("harus 1 chat, dapat %d", len(cs))
	}
	if cs[0].Terakhir != "hai" {
		t.Fatalf("cuplikan pribadi = %q, mau %q", cs[0].Terakhir, "hai")
	}
}

// ---------------------------------------------------------
//  Setelan klien
// ---------------------------------------------------------

// Percobaan sambung PERTAMA harus dicoba lagi di latar kalau
// jaringannya belum siap. Bawaan whatsmeow mematikan sambung-ulang
// untuk percobaan pertama; karena Start() menganggap kegagalan itu
// fatal, satu kali jaringan belum siap saat aplikasi/boot dinyalakan
// mematikan seluruh mesin sampai aplikasi dibuka ulang (gejala:
// "gagal menyambung" + layar "Tautkan WhatsApp" walau sesi utuh).
func TestKlienMenyambungUlangPadaPercobaanPertama(t *testing.T) {
	c := (&Bridge{}).buatKlien(&wastore.Device{})
	if !c.EnableAutoReconnect {
		t.Fatal("EnableAutoReconnect harus menyala")
	}
	if !c.InitialAutoReconnect {
		t.Fatal("InitialAutoReconnect harus menyala supaya kegagalan sambung pertama tidak fatal")
	}
}
