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

	// Sebelum dibuka: isi tidak boleh keluar lewat daftar pesan.
	ps, _ := st.ambilPesan("c", 10)
	if ps[0].MediaBerkas != "" {
		t.Fatalf("berkas sekali lihat bocor sebelum dibuka: %q", ps[0].MediaBerkas)
	}
	if ps[0].Teks != "[sekali lihat]" {
		t.Fatalf("teks sekali lihat salah: %q", ps[0].Teks)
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
