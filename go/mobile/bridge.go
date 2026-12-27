// =========================================================
//  WhatsPett — jembatan Go untuk Android
//
//  Paket ini adalah SATU-SATUNYA bagian yang dilihat Kotlin
//  (lewat gomobile bind). Di dalamnya:
//
//    - menyambung ke WhatsApp sebagai perangkat tertaut (QR)
//    - mencatat setiap pesan ke SQLite (lihat store.go)
//    - MENAHAN pesan yang ditarik pengirim (isi disalin ke
//      kolom cadangan, tampilan tetap "pesan ini telah dihapus")
//    - menangani pesan SEKALI LIHAT (isi disimpan, dibuka
//      sekali, lalu dibuang)
//    - mengunduh media (gambar/video/audio/dokumen/stiker)
//
//  Aturan gomobile: tipe yang di-ekspor hanya sederhana.
//  Daftar/chat/pesan dikirim sebagai JSON string.
// =========================================================

package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waCompanionReg"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waHistorySync"
	"go.mau.fi/whatsmeow/proto/waWa6"
	"go.mau.fi/whatsmeow/proto/waWeb"
	wastore "go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"

	_ "modernc.org/sqlite"
)

// Listener dipanggil dari goroutine Go. Sisi Kotlin WAJIB
// memindahkannya ke UI thread sendiri.
type Listener interface {
	OnQR(code string)
	OnConnected(jid string)
	OnDisconnected(reason string)
	OnError(msg string)
	OnUpdate(jid string)
	// OnKetik dipancarkan saat lawan bicara mulai/berhenti
	// mengetik. `pengirim` kosong untuk percakapan pribadi.
	OnKetik(jid string, pengirim string, sedang bool)
	// OnKehadiran dipancarkan saat status online lawan bicara
	// berubah.
	OnKehadiran(jid string, online bool)
	// OnPesanBaru dipancarkan saat pesan MASUK baru tersimpan
	// (bukan riwayat, bukan pesan kita sendiri). Dipakai untuk
	// notifikasi Android; sisi Kotlin yang memutuskan apakah
	// notifikasi ditampilkan (bisu, chat sedang dibuka, dst).
	OnPesanBaru(chat string, pengirim string, nama string, teks string, sekaliLihat bool)
}

// Bridge adalah pegangan yang disimpan Kotlin.
type Bridge struct {
	// clientMu melindungi penukaran b.client. Klien DIGANTI di
	// klienBaru() (mis. setelah 516 atau logout), sementara
	// goroutine QR dari klien lama masih bisa berjalan. Tanpa
	// kunci ini, goroutine itu bisa memancarkan kode dari klien
	// yang sudah mati — QR tampak terbit tapi TIDAK PERNAH
	// berputar, dan setiap pindai pasti gagal tanpa jejak galat.
	//
	// Semua akses ke b.client WAJIB lewat klien() / setKlien().
	clientMu sync.RWMutex
	client   *whatsmeow.Client

	cont    *sqlstore.Container
	store   *Store
	dataDir string
	list    Listener

	mu      sync.Mutex
	stopped bool

	// siklusMu membuat transisi tukar-klien (klienBaru/Logout/
	// LupakanSesi/TransplantSesi) berjalan satu per satu. Tanpa ini
	// dua transisi bisa balapan — mis. tombol keluar di aplikasi
	// bersamaan dengan peristiwa LoggedOut dari server — dan klien
	// yang kalah balapan tetap tersambung tanpa pemilik: koneksi
	// WhatsApp yang bocor plus dua penulis ke store yang sama.
	//
	// Terpisah dari b.mu supaya tidak bertabrakan dengan Stop().
	siklusMu sync.Mutex

	// gen dinaikkan tiap klien baru. Goroutine QR membawa nomor
	// generasinya; kalau sudah tidak cocok, ia berhenti dan tidak
	// menyentuh state milik klien baru.
	genMu sync.Mutex
	gen   int

	// Server QR kecil untuk laptop (lihat qrsrv.go).
	qrMu      sync.Mutex
	qrTerbaru string
	qrPNG     []byte
	qrPNGCode string
	qrGalat   string
	passkey   string
	server    *http.Server

	// token melindungi server lokal: aplikasi lain di perangkat yang
	// sama juga bisa menghubungi 127.0.0.1:8770. Tanpa token, siapa
	// pun bisa membaca percakapan dan mengirim pesan atas nama
	// pengguna. Lihat token.go.
	tokenMu sync.Mutex
	token   string

	// Jejak kejadian terakhir, dibaca lewat /status. Go tidak
	// menulis ke logcat, jadi tanpa ini kegagalan sambungan
	// tidak terlihat sama sekali.
	catatanMu sync.Mutex
	catatan   []string

	// namaSedangDilengkapi mencegah dua permintaan info pengguna
	// berjalan bersamaan untuk grup yang sama. Tanpa ini,
	// lengkapiNamaLewatServer -> MuatInfoGrup -> simpanAnggotaGrup
	// bisa memicu dirinya sendiri berulang kali.
	lengkapMu sync.Mutex
	lengkap   map[string]bool

	// tanya mencatat kapan satu percakapan terakhir ditanyakan ke
	// server untuk melengkapi namanya. Dipakai bolehTanyaNama agar
	// percakapan yang tetap tanpa nama tidak ditanya berulang kali.
	tanyaMu sync.Mutex
	tanya   map[string]time.Time

	// wifi menandai apakah HP sedang di jaringan Wi-Fi. Hanya dipakai
	// setelan "unduh media hanya di Wi-Fi": Android memberi tahu
	// lewat SetJaringanWifi setiap kali jaringannya berubah.
	jaringMu sync.RWMutex
	wifi     bool

	// sambungMu menyerialkan percobaan sambung ulang (jaringan
	// kembali, watchdog, keepalive timeout) supaya tidak ada dua
	// Disconnect/Connect yang saling menimpa.
	sambungMu sync.Mutex

	// banSampai mencatat kapan ban sementara dari server berakhir;
	// watchdog tidak boleh menyambung ulang sebelum itu.
	banMu     sync.Mutex
	banSampai time.Time

	// --- Balasan otomatis AI --------------------------------
	//
	// aiJalan mencegah dua balasan berjalan bersamaan untuk satu
	// chat: pesan beruntun dari lawan bicara tidak boleh memicu
	// beberapa panggilan API sekaligus.
	//
	// aiBoleh adalah BATAS WAKTU, bukan waktu balasan terakhir:
	// jedanya diacak sekali per balasan, bukan diacak ulang di
	// setiap pemeriksaan.
	//
	// aiTertunda menyimpan pesan yang datang saat asisten masih
	// menjawab atau masih jeda. Pesannya ditunda, bukan dibuang.
	aiMu       sync.Mutex
	aiJalan    map[string]bool
	aiBoleh    map[string]time.Time
	aiTertunda map[string][]Pesan
	aiJumlah   map[string]int
	aiHari     string
	// aiTerkirim mencatat ID balasan yang dikirim asisten per orang, supaya
	// balasan itu sendiri tidak disangka balasan pemilik (yang akan
	// membatalkan pesan tertunda).
	aiTerkirim map[string]string

	// kunci API asisten AI hidup di memori. Salinan permanennya
	// disimpan TERENKRIPSI oleh Android Keystore di sisi Kotlin
	// (Rahasia.kt), jadi basis data dan cadangan tidak lagi memuat
	// kunci polos. Nilai lama di tabel `setelan` tetap dibaca dan
	// dipindahkan saat aplikasi dibuka.
	kunciMu            sync.Mutex
	kunciMem           string
	kunciGeminiMem     string
	kunciOpenRouterMem string
	kunciGroqMem       string
}

// klien mengembalikan klien yang sedang aktif. Jangan simpan
// hasilnya untuk dipakai lama — klien bisa diganti kapan saja.
func (b *Bridge) klien() *whatsmeow.Client {
	b.clientMu.RLock()
	defer b.clientMu.RUnlock()
	return b.client
}

// setKlien memasang klien baru dan menaikkan nomor generasi.
// Generasi lama otomatis dianggap basi oleh goroutine QR-nya.
func (b *Bridge) setKlien(c *whatsmeow.Client) int {
	b.genMu.Lock()
	b.gen++
	g := b.gen
	b.genMu.Unlock()

	b.clientMu.Lock()
	b.client = c
	b.clientMu.Unlock()

	return g
}

// generasiSekarang mengembalikan nomor generasi klien aktif.
func (b *Bridge) generasiSekarang() int {
	b.genMu.Lock()
	defer b.genMu.Unlock()
	return b.gen
}

// pesanMasuk adalah pesan siap-simpan: barisnya plus bahan
// mentah media yang perlu diunduh.
type pesanMasuk struct {
	pesan      Pesan
	muat       any
	diteruskan bool
	// kunci adalah bahan untuk mengunduh media ini nanti.
	//
	// Disimpan ke basis data walau berkasnya tidak langsung
	// diunduh (jalur riwayat). Tanpa ini media dari riwayat tidak
	// akan pernah bisa diunduh — lihat media_unduh.go.
	kunci *mediaKunci
	// sebutan adalah JID orang yang DI-TAG di teks pesan
	// (`contextInfo.mentionedJID`). Teksnya sendiri hanya memuat
	// nomor/LID, jadi daftar ini yang dipakai menggantinya dengan
	// nama sebelum disimpan.
	sebutan []string
	// suara adalah AudioMessage milik stiker bersuara, kalau ada.
	// Diunduh bersama stiker pada jalur pesan langsung.
	suara any
}

// =========================================================
//  Siklus hidup
// =========================================================

// Start membuka store, menyambung, dan mulai memancarkan
// kejadian ke Listener.
func Start(dataDir string, l Listener) (*Bridge, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, fmt.Errorf("gagal buat folder data: %w", err)
	}

	// Kalau basis data utama kosong padahal ada cadangan berisi,
	// pulihkan dulu SEBELUM dibuka. Ini menutup kejadian 29 Nov 2026:
	// data dihapus lewat Setelan Android, dan tanpa langkah ini semua
	// riwayat hilang permanen tanpa cara mengembalikannya.
	//
	// Dipanggil sebelum bukaStore supaya tidak ada koneksi yang perlu
	// ditutup saat berkas diganti.
	// Permintaan pulihkan manual (dari pengaturan cadangan) lebih
	// dulu: kalau ada penandanya, cadangan yang dipilih pengguna
	// dipasang tanpa syarat. Gagalnya permintaan manual sengaja
	// TIDAK menggagalkan Start — lebih baik aplikasi terbuka dengan
	// data lama daripada tidak bisa dibuka sama sekali.
	namaPulih, errPaksa := pulihkanPaksa(dataDir)
	if errPaksa != nil {
		namaPulih = ""
	}
	if namaPulih == "" {
		var err error
		namaPulih, err = pulihkanOtomatis(dataDir)
		if err != nil {
			return nil, fmt.Errorf("gagal memulihkan cadangan: %w", err)
		}
	}

	st, err := bukaStore(filepath.Join(dataDir, namaBasisData))
	if err != nil {
		return nil, err
	}

	dbLog := waLog.Stdout("db", "WARN", true)
	dsn := "file:" + filepath.Join(dataDir, "wa-store.db") +
		"?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)"
	cont, err := sqlstore.New(context.Background(), "sqlite", dsn, dbLog)
	if err != nil {
		st.tutup()
		return nil, fmt.Errorf("gagal buka store whatsmeow: %w", err)
	}

	device, err := cont.GetFirstDevice(context.Background())
	if err != nil {
		_ = cont.Close()
		st.tutup()
		return nil, fmt.Errorf("gagal ambil device: %w", err)
	}

	b := &Bridge{
		cont:    cont,
		store:   st,
		dataDir: dataDir,
		list:    l,
	}
	pasangIdentitasAndroid()
	// Identitas WAJIB dipasang sebelum klien dibuat: whatsmeow
	// membaca wastore.DeviceProps saat klien menyusun payload.
	b.setKlien(b.buatKlien(device))

	if namaPulih != "" {
		b.catat("basis data dipulihkan dari cadangan " + namaPulih)
	}
	if errPaksa != nil {
		b.catatGalat("pemulihan manual gagal: " + pesanGalat(errPaksa))
	}

	if err := b.connect(); err != nil {
		// Tanpa ini, basis data dan store whatsmeow tetap terbuka
		// (berkas terkunci) padahal Start dilaporkan gagal. Percobaan
		// berikutnya lalu gagal dengan galat yang menyesatkan.
		_ = b.cont.Close()
		b.store.tutup()
		return nil, fmt.Errorf("gagal menyambung: %w", err)
	}

	// Cadangan berkala dijalankan di latar: VACUUM INTO menyalin
	// seluruh berkas, jadi jangan menahan proses mulai aplikasi.
	// Dimulai SETELAH connect berhasil supaya tidak menyentuh basis
	// data yang mungkin baru saja ditutup karena gagal menyambung.
	go b.cadangkanKalauPerlu()

	// Pesan lama yang masih menampilkan tag sebagai angka diperbaiki
	// di latar: tidak boleh menahan layar mulai, dan hasilnya hanya
	// terlihat setelah daftar pesan dimuat ulang.
	go b.perbaikiSebutanLama()

	// Status yang lewat 24 jam sudah tidak ditampilkan; berkas
	// medianya ikut dibuang supaya penyimpanan tidak menumpuk.
	go b.bersihkanStatusLama()

	// Jaring pengaman: sambung ulang kalau autoReconnect whatsmeow
	// berhenti sendirian (lihat jagaSambungan).
	go b.jagaSambungan()

	// Server HTTP untuk laptop TIDAK dinyalakan di sini. Rutenya bisa
	// membaca seluruh percakapan dan mengirim pesan atas nama pengguna,
	// jadi aplikasi yang menyalakannya secara sadar (lihat
	// MulaiServerLokal). Sejak ada token per-instal (token.go), build
	// rilis boleh menyalakannya untuk alur QR di laptop.
	return b, nil
}

// MulaiServerLokal menyalakan atau mematikan server HTTP kecil untuk
// laptop (lihat qrsrv.go dan api.go).
//
// Server ini hanya mendengar di 127.0.0.1 dan setiap permintaan wajib
// membawa token acak per-instal (token.go), karena loopback bisa
// dihubungi aplikasi lain di perangkat yang sama.
func (b *Bridge) MulaiServerLokal(nyala bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if nyala {
		if b.server == nil && !b.stopped {
			b.mulaiServerQR()
		}
		return
	}
	if b.server != nil {
		_ = b.server.Close()
		b.server = nil
	}
}

// pasangIdentitasAndroid memasang identitas "perangkat kelas HP" yang
// membuat WhatsApp mengirim ISI pesan sekali lihat, bukan cuma penanda
// `unavailable: view_once`.
//
// WhatsApp memutuskan apa yang dikirim ke sebuah perangkat tertaut
// berdasarkan identitas yang dipakai SAAT MENDAFTAR, dan keputusan itu
// menempel di sesi selamanya. Klien web (bawaan whatsmeow) tidak pernah
// diberi ciphertext view-once; identitas Android diberi.
//
// Nilainya disalin dari WhatsApp Web lewat Baileys, sama dengan resep
// Project 1.1 (server/inti.mjs, deskripsiBrowser). Di Baileys
// `Browsers.android(v)` -> [v, "Android", ""], jadi:
//
//	companion.os       = browser[0] -> "14"
//	platformType       = ANDROID_PHONE
//	userAgent.platform = ANDROID
//	webInfo            = dihapus
//	companion.version  = 10.15.7
//
// Satu hal yang tidak terlihat dari Baileys: tipe klien di QR
// (companion_platform_id) HARUS tetap CHROME ("1"). Kalau dibiarkan
// mengikuti platformType, whatsmeow mengirim PairClientAndroid ("e")
// dan server menolaknya — itu sebab 516 yang lama. Karena itu NewBridge
// memaksa client.QRClientType = whatsmeow.PairClientChrome.
func pasangIdentitasAndroid() {
	wastore.DeviceProps.Os = proto.String("14")
	wastore.DeviceProps.Version = &waCompanionReg.DeviceProps_AppVersion{
		Primary:   proto.Uint32(10),
		Secondary: proto.Uint32(15),
		Tertiary:  proto.Uint32(7),
	}
	wastore.DeviceProps.PlatformType = waCompanionReg.DeviceProps_ANDROID_PHONE.Enum()

	wastore.BaseClientPayload.UserAgent.Platform = waWa6.ClientPayload_UserAgent_ANDROID.Enum()
	wastore.BaseClientPayload.WebInfo = nil
}

func (b *Bridge) connect() error {
	ctx := context.Background()

	klien := b.klien()
	if klien == nil {
		return errors.New("klien belum siap")
	}

	// Belum tertaut -> minta QR.
	if klien.Store.ID == nil {
		// Generasi dicatat SEBELUM kanal dibuka. Kalau klien
		// diganti sementara kanal ini berjalan (mis. 516 ->
		// klienBaru), goroutine di bawah akan tahu dirinya basi
		// dan berhenti, bukan memancarkan kode dari klien mati.
		gen := b.generasiSekarang()

		qrChan, err := klien.GetQRChannel(ctx)
		if err != nil {
			return err
		}
		go b.putarQR(qrChan, gen)
	}

	return klien.Connect()
}

// putarQR memancarkan kode QR dari satu kanal sampai kanal tutup.
// Berhenti sendiri kalau generasinya sudah basi (klien diganti).
func (b *Bridge) putarQR(qrChan <-chan whatsmeow.QRChannelItem, gen int) {
	for evt := range qrChan {
		if b.generasiSekarang() != gen {
			b.catat("kanal QR lama berhenti (klien sudah diganti)")
			return
		}

		switch evt.Event {
		case whatsmeow.QRChannelEventCode:
			b.emitQR(evt.Code)
		case whatsmeow.QRChannelEventError:
			b.catatGalat("tautan gagal: " + pesanGalat(evt.Error))
		case whatsmeow.QRChannelEventPasskeyRequest:
			b.catatPasskey(jadianString(evt.PasskeyRequest.PublicKey))
		case whatsmeow.QRChannelEventPasskeyResponse:
			b.catatGalat("passkey terkirim — cocokkan kode " +
				evt.PasskeyConfirmation.Code + " di HP")
		case "success":
			b.emitConnected()
		case "timeout":
			// Kanal QR tutup: kode terakhir jadi kedaluwarsa.
			// Kalau tetap ditampilkan, tiap pindai PASTI gagal.
			b.catatGalat("QR kedaluwarsa — memuat QR baru...")
			b.lupakanQR()
			go b.muatUlangQR(gen)
		case "err-client-outdated":
			b.catatGalat("versi klien whatsmeow kedaluwarsa — perlu diperbarui")
		default:
			b.catatGalat("status tautan: " + evt.Event)
		}
	}
}

// =========================================================
//  Kejadian dari whatsmeow
// =========================================================

func (b *Bridge) onEvent(evt any) {
	switch v := evt.(type) {
	case *events.Connected:
		b.catat("tersambung sebagai " + b.MyJID())
		b.emitConnected()
		// Nama buku alamat yang disinkron WhatsApp hanya ada di
		// basis data whatsmeow. Tanpa disalin, kontak yang
		// tersimpan di WhatsApp — tetapi tidak ada di buku telepon
		// perangkat ini — tetap tampil sebagai nomor.
		go b.safe(b.sinkronNamaWA)
	case *events.Disconnected:
		b.catat("terputus")
		b.emitDisconnected("terputus")
	case *events.LoggedOut:
		b.catat(fmt.Sprintf("KELUAR paksa: onConnect=%v sebab=%d (%s)",
			v.OnConnect, int(v.Reason), v.Reason.String()))
		b.emitError("perangkat keluar (logout)")
		// Klien lama sudah ditandai terhapus oleh whatsmeow dan
		// tidak bisa dipakai lagi. Buat klien baru supaya QR
		// bisa muncul tanpa menutup aplikasi.
		go func() {
			if err := b.klienBaru(); err != nil {
				b.catatGalat("gagal memuat QR baru: " + err.Error())
			}
		}()
	case *events.PairSuccess:
		b.catat(fmt.Sprintf("tautan sukses: %s platform=%s biz=%q",
			v.ID.String(), v.Platform, v.BusinessName))
	case *events.PairError:
		b.catat("tautan gagal: " + pesanGalat(v.Error))
		b.emitError("tautan gagal: " + pesanGalat(v.Error))
	case *events.ConnectFailure:
		b.catat(fmt.Sprintf("koneksi ditolak: %d (%s) %s",
			int(v.Reason), v.Reason.String(), v.Message))
	case *events.StreamError:
		b.catat("galat aliran: " + v.Code + " raw=" + v.Raw.String())
		if v.Code == "516" {
			// Server menolak tautan ini (lihat whatsmeow#1360).
			// Jangan sambung ulang: re-login setelah 516 hanya
			// menghasilkan 401 dan menambah percobaan pada akun
			// yang sedang diblokir. Berhenti dan tunggu.
			//
			// Sesi yang tersimpan juga harus dibuang: pair-success
			// sudah mengisi Store.ID, jadi connect() tidak akan
			// memancarkan QR lagi dan pengguna terjebak tanpa jalan
			// keluar selain menghapus data aplikasi manual.
			b.lupakanQR()
			b.catatGalat("tautan ditolak server (516) — tunggu, jangan pindai lagi")
			b.emitError("tautan ditolak server (516) — tunggu, jangan pindai lagi")
			go func() {
				time.Sleep(2 * time.Second)
				if err := b.LupakanSesi(); err != nil {
					b.catatGalat("gagal memulai sesi baru: " + pesanGalat(err))
				}
			}()
		}
	case *events.Message:
		b.handleMessage(v)
	case *events.UndecryptableMessage:
		b.handleUndecryptable(v)
	case *events.HistorySync:
		b.handleHistorySync(v)
	case *events.KeepAliveTimeout:
		b.catat(fmt.Sprintf("keepalive timeout ke-%d", v.ErrorCount))
		if v.ErrorCount >= 2 {
			// Soket setengah mati: jangan tunggu 3 menit seperti
			// bawaan whatsmeow, sambung ulang saja.
			go b.cobaSambungUlang("keepalive timeout - sambung ulang")
		}
	case *events.TemporaryBan:
		b.catat("dibanned sementara: " + v.String())
		b.banMu.Lock()
		b.banSampai = time.Now().Add(v.Expire)
		if v.Expire <= 0 {
			b.banSampai = time.Now().Add(5 * time.Minute)
		}
		b.banMu.Unlock()
	default:
		// Kejadian lain (centang, mengetik, bintang, sematan,
		// info grup, buku alamat, ...) ditangani di kejadian.go.
		b.tanganiKejadianTambahan(evt)
	}
}

// handleHistorySync menyimpan riwayat yang dikirim server setelah
// perangkat baru tertaut.
//
// Tanpa ini, daftar chat hanya terisi pesan yang datang SETELAH
// tautan berhasil — riwayat lama dibuang. Untuk sesi hasil
// transplant (jalur WhatsApp Web), ini justru sumber utama isi.
//
// Alurnya: server mengirim beberapa potongan (chunk). Tiap potongan
// berisi daftar percakapan; tiap percakapan berisi daftar pesan
// ber-WebMessageInfo. Kita petakan lewat jalur yang sama dengan
// pesan langsung, supaya fitur tahan-tarik dan sekali-lihat tetap
// berlaku untuk pesan lama.
func (b *Bridge) handleHistorySync(v *events.HistorySync) {
	if v.Data == nil {
		return
	}

	c := b.klien()
	if c == nil {
		b.catat("history sync diabaikan: klien belum siap")
		return
	}

	b.serapRiwayat(v.Data, c.ParseWebMessage)
}

// hasilSerap adalah hitungan satu potongan riwayat, dicatat ke
// /status supaya kelihatan apakah server benar-benar mengirim isi.
type hasilSerap struct {
	chat, baru, lama, dilewati, dicabut int
}

// serapRiwayat menyimpan satu potongan riwayat ke basis data.
//
// `urai` memisahkan penguraian pesan dari penyimpanan supaya jalur
// ini bisa diuji tanpa jaringan. Di produksi isinya
// `(*whatsmeow.Client).ParseWebMessage`, yang membongkar sendiri
// DeviceSent, Ephemeral, ViewOnce, dan DocumentWithCaption — jadi
// pesan riwayat melewati pemetaan yang sama persis dengan pesan
// langsung.
func (b *Bridge) serapRiwayat(
	data *waHistorySync.HistorySync,
	urai func(types.JID, *waWeb.WebMessageInfo) (*events.Message, error),
) hasilSerap {
	var h hasilSerap

	percakapan := data.GetConversations()
	if len(percakapan) == 0 {
		// Potongan tanpa percakapan tetap dicatat: kalau server
		// hanya mengirim potongan begini, kita perlu tahu.
		b.catat(fmt.Sprintf("history sync: tipe=%d tanpa percakapan", int(data.GetSyncType())))
		return h
	}

	// Rincian per percakapan dicatat saat hasilnya kosong: tanpa
	// ini, "chat=0" tidak memberi tahu apakah percakapannya tidak
	// punya pesan, atau pesannya ada tapi ditolak.
	var tanpaPesan, tanpaJID int

	terdampak := make([]string, 0, len(percakapan))

	for _, conv := range percakapan {
		jid := conv.GetID()
		if jid == "" {
			tanpaJID++
			continue
		}
		// Status/broadcast bukan percakapan.
		if strings.HasSuffix(jid, "@broadcast") {
			continue
		}
		chatJID, err := types.ParseJID(jid)
		if err != nil {
			h.dilewati++
			continue
		}

		nama := conv.GetName()
		if nama == "" {
			nama = conv.GetDisplayName()
		}

		if len(conv.GetMessages()) == 0 {
			tanpaPesan++
		}

		// Pesan yang ditarik ditandai di putaran KEDUA. Potongan
		// riwayat bisa datang terbalik, jadi pesan aslinya harus
		// sudah tersimpan sebelum ditandai — kalau tidak, tanda
		// itu jatuh ke baris yang belum ada dan hilang.
		var dicabutDiChat []*waWeb.WebMessageInfo

		adaChat := false
		for _, hm := range conv.GetMessages() {
			wm := hm.GetMessage()
			if wm == nil {
				continue
			}

			// Stub = pesan sistem ("X menambahkan Y", "pesan
			// dihapus"). Yang REVOKE kita pakai; sisanya bukan
			// percakapan.
			switch wm.GetMessageStubType() {
			case waWeb.WebMessageInfo_REVOKE:
				dicabutDiChat = append(dicabutDiChat, wm)
				continue
			case waWeb.WebMessageInfo_UNKNOWN:
				// lanjut: pesan biasa
			default:
				continue
			}

			evt, err := urai(chatJID, wm)
			if err != nil {
				h.dilewati++
				continue
			}

			m := petakanPesan(evt)
			if m == nil {
				// Protocol lain (tarik, pin, keep, dsb). Yang
				// REVOKE tetap kita catat supaya putaran kedua
				// bisa menandai pesannya.
				if pm := evt.Message.GetProtocolMessage(); pm != nil &&
					pm.GetType() == waE2E.ProtocolMessage_REVOKE {
					dicabutDiChat = append(dicabutDiChat, wm)
				}
				h.dilewati++
				continue
			}

			b.rapikanSebutan(m)
			ubah, err := b.store.simpanPesan(m.pesan, m.diteruskan)
			if err != nil {
				h.dilewati++
				continue
			}

			// Riwayat juga membawa pasangan LID↔nomor; inilah
			// sumber terbesar untuk menyambungkan nama ke daftar
			// anggota grup dan menyatukan dua baris percakapan
			// milik satu orang.
			//
			// PENTING: `RecipientAlt` adalah alamat alternatif
			// PENERIMA (= lawan bicara), jadi pasangannya adalah
			// `Chat`, BUKAN `Sender`. Dulu di sini tertulis
			// `RecipientAlt` dengan `Sender`: pada pesan yang SAYA
			// kirim, itu memasangkan nomor lawan bicara dengan LID
			// saya sendiri — akibatnya nama lawan bicara menempel
			// di LID saya, dan penggabungan chat bisa menyatukan
			// dua orang yang berbeda. whatsmeow sendiri
			// memasangkannya dengan `Chat` (message.go:54).
			b.simpanPasanganJID(evt.Info.Sender, evt.Info.SenderAlt)
			b.simpanPasanganJID(evt.Info.RecipientAlt, evt.Info.Chat)

			// Keterangan media dicatat TANPA mengunduh berkasnya:
			// satu potongan riwayat bisa berisi ratusan media dan
			// kuota habis kalau semuanya ditarik. Yang penting
			// gelembungnya tahu ini gambar/video berapa ukuran.
			//
			// Bahan unduhannya (`m.kunci`) WAJIB ikut disimpan.
			// Tanpa itu media dari riwayat tidak akan pernah bisa
			// diunduh walau pengguna memintanya — bukan karena
			// gagal, tetapi karena tidak ada yang bisa dikirim ke
			// server. Itulah bug "stiker belum terunduh".
			if m.pesan.MediaMime != "" || m.pesan.MediaNama != "" || m.pesan.MediaUkuran > 0 ||
				(m.kunci != nil && !m.kunci.kosong()) {
				_ = b.store.simpanMediaInfo(m.pesan.ChatJID, m.pesan.ID,
					m.pesan.MediaMime, m.pesan.MediaNama, m.pesan.MediaUkuran, m.kunci)
			}
			// Stiker bersuara: kunci audionya dicatat terpisah supaya
			// tombol putar tetap bisa mengunduh suara dari riwayat.
			if m.pesan.AudioMime != "" {
				_ = b.store.simpanAudioStiker(m.pesan.ChatJID, m.pesan.ID,
					m.pesan.AudioMime, kunciDari(m.pesan.suaraMuat))
			}

			if ubah {
				h.baru++
			} else {
				h.lama++
			}
			adaChat = true
		}

		// Putaran kedua: tandai pesan yang sudah ditarik pengirim.
		// `tahan = true` menyalin isinya ke kolom cadangan lebih
		// dulu, jadi riwayat yang sempat terkirim tetap terbaca
		// walau tampilannya "pesan ini telah dihapus".
		for _, wm := range dicabutDiChat {
			id := idTarikDari(wm)
			if id == "" {
				continue
			}
			if ok, _ := b.store.hapusPesan(jid, id, true); ok {
				h.dicabut++
				adaChat = true
			}
		}

		if adaChat {
			b.perbaruiCuplikan(jid)
			if nama != "" {
				// Waktu 0: nama saja yang diisi, cuplikan dan
				// urutan chat tidak ditimpa.
				_ = b.store.simpanChat(jid, nama, "", 0)
			}
			h.chat++
			terdampak = append(terdampak, jid)
		}
	}
	// Satu potongan bisa berisi ratusan chat. Memancarkan update
	// untuk semuanya berarti Kotlin menyegarkan daftar chat
	// ratusan kali; di atas ambang ini cukup sekali.
	if len(terdampak) <= 20 {
		for _, jid := range terdampak {
			b.emitUpdate(jid)
		}
	} else if len(terdampak) > 0 {
		b.emitUpdate("")
	}

	b.catat(fmt.Sprintf("history sync: tipe=%d chat=%d baru=%d sudah=%d cabut=%d lewat=%d conv=%d tanpaPesan=%d tanpaJID=%d",
		int(data.GetSyncType()), h.chat, h.baru, h.lama, h.dicabut, h.dilewati,
		len(percakapan), tanpaPesan, tanpaJID))
	return h
}

// idTarikDari mengembalikan ID pesan yang DITARIK dari sebuah entri
// riwayat. Ada dua bentuk yang dipakai WhatsApp:
//
//   - stub REVOKE: entri itu sendiri ber-ID pesan aslinya;
//   - ProtocolMessage REVOKE: ID sasarannya ada di `key` milik
//     protocol message, bukan di key entri.
//
// Keduanya harus dibedakan — memakai key entri untuk bentuk kedua
// akan menandai pesan yang salah.
func idTarikDari(wm *waWeb.WebMessageInfo) string {
	if wm == nil {
		return ""
	}
	if pm := wm.GetMessage().GetProtocolMessage(); pm != nil &&
		pm.GetType() == waE2E.ProtocolMessage_REVOKE {
		return pm.GetKey().GetID()
	}
	if wm.GetMessageStubType() == waWeb.WebMessageInfo_REVOKE {
		return wm.GetKey().GetID()
	}
	return ""
}

// MintaRiwayat meminta HP primer mengirim riwayat percakapan.
//
// Kenapa perlu: setelah perangkat baru tertaut, server biasanya
// mengirim riwayat sendiri lewat protokol HistorySyncNotification.
// Tapi itu TIDAK selalu terjadi — pada sesi hasil transplant,
// perangkat dianggap sudah pernah menerima riwayat, jadi server
// diam saja. Akibatnya daftar chat hanya berisi pesan yang datang
// SETELAH tautan, padahal percakapan lama ada di HP.
//
// Permintaan ini dikirim sebagai pesan peer (HISTORY_SYNC_ON_DEMAND)
// ke nomor sendiri. HP primer yang menerimanya akan mengunggah
// potongan riwayat, lalu masuk ke handleHistorySync.
//
//	chat   JID percakapan; kosong berarti percakapan terbaru.
//	jumlah banyaknya pesan yang diminta (dibatasi 1..200).
func (b *Bridge) MintaRiwayat(chat string, jumlah int64) error {
	c := b.klien()
	if c == nil {
		return errors.New("klien belum siap")
	}
	if !c.IsLoggedIn() {
		return errors.New("belum tertaut")
	}
	if jumlah <= 0 || jumlah > 200 {
		jumlah = 50
	}

	var target types.JID
	if chat != "" {
		j, err := types.ParseJID(chat)
		if err != nil {
			return fmt.Errorf("JID percakapan tidak sah: %w", err)
		}
		target = j
	} else {
		// Percakapan terbaru: HP butuh titik awal untuk mundur.
		ps, err := b.store.chatTerbaru()
		if err != nil {
			return fmt.Errorf("gagal membaca daftar chat: %w", err)
		}
		if ps == "" {
			return errors.New("belum ada percakapan yang bisa diminta")
		}
		j, err := types.ParseJID(ps)
		if err != nil {
			return fmt.Errorf("JID percakapan tidak sah: %w", err)
		}
		target = j
	}

	// Titik mundur: pesan TERTUA yang kita punya di chat itu. Tanpa
	// ini HP tidak tahu harus mulai dari mana. Memakai pesan terbaru
	// akan membuat permintaan dijawab kosong, karena HP menganggap
	// tidak ada yang lebih lama untuk dikirim.
	tertua, ada := b.store.pesanTertua(target.String())
	if !ada {
		return errors.New("belum ada pesan di percakapan itu untuk dijadikan titik mundur")
	}

	info := &types.MessageInfo{
		MessageSource: types.MessageSource{Chat: target},
		ID:            types.MessageID(tertua.ID),
		Timestamp:     time.UnixMilli(tertua.Waktu),
	}
	info.IsFromMe = tertua.DariSaya

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if _, err := c.SendPeerMessage(ctx, c.BuildHistorySyncRequest(info, int(jumlah))); err != nil {
		return fmt.Errorf("permintaan riwayat gagal dikirim: %w", err)
	}
	b.catat(fmt.Sprintf("minta riwayat: chat=%s dari=%s jumlah=%d", target.String(), tertua.ID, jumlah))
	return nil
}

func (b *Bridge) handleMessage(v *events.Message) {
	if v.Message == nil {
		return
	}
	chat := v.Info.Chat.String()

	// --- Status (pembaruan) -----------------------------------
	//
	// Status orang datang ke percakapan semu `status@broadcast`.
	// Dulu semuanya disimpan sebagai chat biasa, jadi status
	// muncul di daftar chat. Sekarang disimpan terpisah dan hanya
	// tampil di tab Status. Cabang ini berada SEBELUM logika
	// sekali-lihat/tahan-tarik, yang tidak diubah sama sekali.
	if chat == "status@broadcast" {
		b.simpanStatus(v)
		return
	}

	// --- Respons permintaan ulang view-once -------------------
	//
	// Kalau pesan ini adalah balasan dari PLACEHOLDER_MESSAGE_RESEND
	// (UnavailableRequestID diisi), berarti HP primer mengirim
	// kembali isi pesan yang sebelumnya tidak bisa didekripsi.
	// Kita harus meng-update baris yang sudah ada di database.
	if v.UnavailableRequestID != "" {
		b.catat(fmt.Sprintf("resend response: chat=%s id=%s viewOnce=%v jenis=%s",
			chat, v.Info.ID, v.IsViewOnce, jenisMediaDari(v.Message)))
		m := petakanPesan(v)
		if m == nil {
			return
		}
		// Update baris yang sudah ada (disimpan oleh handleUndecryptable).
		b.rapikanSebutan(m)
		_, _ = b.store.simpanPesan(m.pesan, m.diteruskan)
		if m.kunci != nil && !m.kunci.kosong() {
			_ = b.store.simpanMediaInfo(m.pesan.ChatJID, m.pesan.ID,
				m.pesan.MediaMime, m.pesan.MediaNama, m.pesan.MediaUkuran, m.kunci)
		}
		if m.pesan.AudioMime != "" {
			_ = b.store.simpanAudioStiker(m.pesan.ChatJID, m.pesan.ID,
				m.pesan.AudioMime, kunciDari(m.pesan.suaraMuat))
		}
		if m.muat != nil {
			go b.unduhDanSimpan(m.pesan, m.muat)
		}
		b.perbaruiCuplikan(chat)
		b.emitUpdate(chat)
		return
	}

	// --- Tarik pesan (revoke) ---------------------------------
	//
	// Pesan yang ditarik ORANG LAIN isinya DISALIN dulu ke
	// kolom cadangan, jadi tetap bisa dibaca walau tampilannya
	// "pesan ini telah dihapus". Pesan yang KITA tarik memang
	// harus hilang: itu yang kita minta.
	if pm := v.Message.GetProtocolMessage(); pm != nil && pm.GetType() == waE2E.ProtocolMessage_REVOKE {
		target := pm.GetKey().GetID()
		if target == "" {
			return
		}
		// Arah pesan diambil dari baris yang SUDAH tersimpan, bukan
		// dari `ProtocolMessage.key.fromMe`: kunci itu dibawa apa
		// adanya dari sudut pandang pengirim, jadi pesan orang lain
		// bisa tercatat "fromMe" di perangkat ini dan ikut terhapus.
		tahan := !v.Info.IsFromMe
		if ada, dariSaya := b.store.arahPesan(chat, target); ada {
			tahan = !dariSaya
		}
		if ok, _ := b.store.hapusPesan(chat, target, tahan); ok {
			b.perbaruiCuplikan(chat)
			b.emitUpdate(chat)
		}
		return
	}

	// --- Edit pesan ------------------------------------------
	//
	// Dua bentuk harus ditangani, dan dulu hanya bentuk RIWAYAT yang
	// tertangani — sehingga suntingan dari HP utama tidak pernah
	// muncul di perangkat ini:
	//
	//   1. jalur riwayat: whatsmeow sudah membongkar (Info.ID = ID
	//      pesan asal, Message = isi BARU);
	//   2. jalur LANGSUNG: Message masih berupa ProtocolMessage
	//      MESSAGE_EDIT, ID sasaran ada di `key`-nya dan isi barunya
	//      di `editedMessage`. Info.ID di sini ID envelope, bukan
	//      sasaran.
	if v.Info.Edit == types.EditAttributeMessageEdit ||
		v.Message.GetProtocolMessage().GetType() == waE2E.ProtocolMessage_MESSAGE_EDIT {
		target := string(v.Info.ID)
		baru := v.Message
		if pm := v.Message.GetProtocolMessage(); pm != nil &&
			pm.GetType() == waE2E.ProtocolMessage_MESSAGE_EDIT {
			target = pm.GetKey().GetID()
			baru = pm.GetEditedMessage()
		}
		if target == "" {
			return
		}
		if ok, _ := b.store.editPesanLokal(chat, target, teksDari(baru)); ok {
			b.perbaruiCuplikan(chat)
			b.emitUpdate(chat)
		}
		return
	}

	// --- Reaksi ----------------------------------------------
	if r := v.Message.GetReactionMessage(); r != nil {
		target := r.GetKey().GetID()
		if target == "" {
			return
		}
		_ = b.store.simpanReaksi(chat, target, v.Info.Sender.String(), r.GetText())
		b.emitUpdate(chat)
		return
	}

	// --- Sematkan pesan --------------------------------------
	//
	// PinInChatMessage datang sebagai ISI pesan (bukan
	// ProtocolMessage). Isinya hanya menunjuk pesan lain; pesan
	// yang disemat TIDAK ikut terkirim ulang, jadi barisnya harus
	// sudah ada di basis data.
	if pin := v.Message.GetPinInChatMessage(); pin != nil {
		target := pin.GetKey().GetID()
		if target != "" {
			if pin.GetType() == waE2E.PinInChatMessage_UNPIN_FOR_ALL {
				_ = b.store.hapusSemat(chat, target)
			} else {
				_ = b.store.simpanSemat(chat, target)
			}
			b.emitUpdate(chat)
		}
		return
	}

	// --- Polling ---------------------------------------------
	//
	// Polling baru dan suara polling ditangani di kejadian.go.
	// Ditaruh SETELAH cabang tarik/edit/reaksi supaya ketiganya
	// tidak berubah perilakunya.
	if b.tanganiPollPesan(v) {
		return
	}

	// Protocol lain (keep, dsb) tidak disimpan.
	if v.Message.GetProtocolMessage() != nil {
		return
	}

	m := petakanPesan(v)
	if m == nil {
		return
	}
	ubah := b.simpan(m)

	// Pesan membawa pasangan JID alternatif: pengirim bisa datang
	// sebagai LID, sementara `SenderAlt` berisi nomor teleponnya
	// (atau sebaliknya). Pasangan ini adalah SATU-SATUNYA cara
	// menyambungkan nama pengirim (menempel di LID) dengan daftar
	// anggota grup (memakai nomor telepon) pada akun yang peta
	// LID whatsmeow belum lengkap. Pasangan yang sama juga dipakai
	// menyatukan dua baris percakapan satu orang.
	//
	// `RecipientAlt` dipasangkan dengan `Chat` (lawan bicara), bukan
	// dengan `Sender` — lihat penjelasan di jalur riwayat.
	b.simpanPasanganJID(v.Info.Sender, v.Info.SenderAlt)
	b.simpanPasanganJID(v.Info.RecipientAlt, v.Info.Chat)

	// Media diunduh di latar supaya gelembungnya langsung muncul.
	if m.muat != nil {
		go b.unduhDanSimpan(m.pesan, m.muat)
	}
	b.emitUpdate(chat)

	// Pesan masuk yang benar-benar baru (bukan riwayat, bukan pesan
	// sendiri) diberitahukan ke sisi Kotlin untuk notifikasi. Hanya
	// kalau barisnya memang baru: pesan yang sama bisa datang dua
	// kali (penanda lalu isinya) dan dulu memicu dua notifikasi.
	if ubah && !m.pesan.DariSaya {
		p := m.pesan
		b.safe(func() { b.list.OnPesanBaru(chat, p.Pengirim, p.Nama, cuplikan(p), p.SekaliLihat) })
		b.mungkinBalasAI(chat, p)
	}
}

// simpanPasanganJID mencatat bahwa dua bentuk JID ini orang yang sama.
//
// Dua hal dikerjakan:
//
//  1. Nama yang dikenal pada salah satu bentuk disalin ke bentuk
//     lainnya (lewat tabel `kontak`) — supaya nama pengirim grup
//     bertemu dengan daftar anggota yang memakai nomor telepon.
//  2. Pasangan LID↔nomor dicatat di `pasangan_jid` — supaya
//     `daftarChat` bisa menyatukan dua baris percakapan milik orang
//     yang sama (lihat gabung.go).
//
// Sebelumnya langkah 2 TIDAK ADA: pasangan hanya dipakai untuk nama,
// sehingga satu orang tetap tampil dua kali di daftar chat.
func (b *Bridge) simpanPasanganJID(a, c types.JID) {
	if a.IsEmpty() || c.IsEmpty() {
		return
	}
	ja, jc := a.String(), c.String()
	if kunciKontak(ja) == kunciKontak(jc) {
		return
	}
	if b.store != nil {
		_ = b.store.simpanPasanganLID(ja, jc, "pesan")
	}
	if nama := b.store.namaKontak(ja); nama != "" {
		_ = b.store.simpanKontak(Kontak{JID: jc, Nama: nama})
		return
	}
	if nama := b.store.namaKontak(jc); nama != "" {
		_ = b.store.simpanKontak(Kontak{JID: ja, Nama: nama})
	}
}

// handleUndecryptable menangani pesan yang isinya TIDAK dikirim ke
// perangkat tertaut. Kasus yang nyata: pesan sekali lihat yang hanya
// datang sebagai penanda `unavailable: view_once` (tanpa ciphertext).
// whatsmeow memancarkannya sebagai UndecryptableMessage, bukan
// events.Message, jadi tanpa cabang ini pesannya hilang sama sekali.
// Kita simpan penandanya supaya percakapan tetap jujur, lalu coba
// minta HP primer mengirim ulang isinya.
//
// Ada DUA sebab yang sama-sama berakhir di sini, dan keduanya harus
// ditangani — kalau tidak, pesan hilang diam-diam:
//
//  1. `unavailable: view_once` — server sengaja tidak mengirim
//     ciphertext untuk pesan sekali lihat.
//  2. Dekripsi GAGAL — ciphertext ada tetapi tidak bisa dibuka,
//     biasanya karena kunci sesi grup (sender key) belum sampai ke
//     perangkat ini. Ini yang paling sering terjadi tepat setelah
//     perangkat baru tertaut: pesan grup lama menumpuk sementara
//     kunci pengirim belum tersinkron.
//
// Untuk sebab kedua, whatsmeow sudah mengirim retry receipt dan
// meminta HP primer mengirim ulang (AutomaticMessageRerequestFromPhone).
// Tugas kita hanya memastikan barisnya TETAP ADA supaya pesan yang
// berhasil dikirim ulang bisa menimpa baris itu, bukan membuat baris
// baru — dan supaya percakapan tidak tampak bolong.
func (b *Bridge) handleUndecryptable(v *events.UndecryptableMessage) {
	chat := v.Info.Chat.String()
	id := string(v.Info.ID)

	// Status tidak pernah masuk daftar chat.
	if chat == "status@broadcast" {
		return
	}

	sekali := v.UnavailableType == events.UnavailableTypeViewOnce

	jenis := "tak-terbaca"
	if sekali {
		jenis = "sekali-lihat"
	}

	b.catat(fmt.Sprintf("undecryptable: chat=%s id=%s tipe=%q tersedia=%v -> %s",
		chat, id, string(v.UnavailableType), !v.IsUnavailable, jenis))

	b.simpan(&pesanMasuk{pesan: Pesan{
		ChatJID:     chat,
		ID:          id,
		Pengirim:    v.Info.Sender.String(),
		Nama:        v.Info.PushName,
		DariSaya:    v.Info.IsFromMe,
		Waktu:       v.Info.Timestamp.UnixMilli(),
		Jenis:       jenis,
		SekaliLihat: sekali,
	}})
	b.emitUpdate(chat)

	// whatsmeow sudah meminta ulang sendiri untuk pesan yang gagal
	// didekripsi (lewat retry receipt). Untuk view-once ia sengaja
	// TIDAK melakukannya, jadi kita yang meminta.
	if sekali {
		go b.mintaUlangSekali(v.Info)
	}
}

// mintaUlangSekali meminta HP primer mengirim ulang isi pesan yang
// hanya datang sebagai penanda. whatsmeow sengaja melewati view-once.
// Satu kali coba sering gagal saat daftar perangkat pengirim belum
// memuat perangkat ini, jadi kita ulang beberapa kali dengan jeda.
// Berhenti begitu isinya sudah tersimpan.
func (b *Bridge) mintaUlangSekali(info types.MessageInfo) {
	chat := info.Chat.String()
	id := string(info.ID)
	b.catat(fmt.Sprintf("minta ulang sekali-lihat: chat=%s id=%s", chat, id))
	for i := 0; i < 3; i++ {
		if i > 0 {
			time.Sleep(20 * time.Second)
		}
		c := b.klien()
		if c == nil || !c.IsConnected() {
			return
		}
		if b.store.punyaIsi(chat, id) {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		_, _ = c.SendPeerMessage(ctx,
			c.BuildUnavailableMessageRequest(info.Chat, info.Sender, id))
		cancel()
	}
}

// simpan mencatat pesan masuk. Hasilnya melaporkan apakah barisnya
// baru/berubah — pesan yang sama bisa datang dua kali (mis. penanda
// "tak terbaca" lalu isinya setelah didekripsi ulang). Tanpa laporan
// itu, notifikasi ikut muncul dua kali untuk satu pesan.
func (b *Bridge) simpan(m *pesanMasuk) bool {
	b.rapikanSebutan(m)
	p := m.pesan
	// Lencana belum dibaca hanya untuk pesan yang BARISNYA BARU.
	// "Berubah" saja belum cukup: penanda "tak terbaca" lalu isinya
	// adalah dua penyimpanan untuk satu pesan, dan lencananya jadi 2.
	adaBaris, _ := b.store.arahPesan(p.ChatJID, p.ID)
	_ = b.store.simpanChat(p.ChatJID, namaChatUntuk(p), cuplikan(p), p.Waktu)
	ubah, _ := b.store.simpanPesan(p, m.diteruskan)
	// Bahan unduhan ikut dicatat. Pesan langsung memang langsung
	// diunduh di latar, tapi unduhan itu bisa gagal (jaringan
	// putus, server 404). Tanpa kunci yang tersimpan, kegagalan
	// sekilas berubah jadi permanen: gelembungnya kosong selamanya
	// dan tidak ada cara mencoba lagi.
	if m.kunci != nil && !m.kunci.kosong() {
		_ = b.store.simpanMediaInfo(p.ChatJID, p.ID, p.MediaMime, p.MediaNama, p.MediaUkuran, m.kunci)
	}
	if p.AudioMime != "" {
		_ = b.store.simpanAudioStiker(p.ChatJID, p.ID, p.AudioMime, kunciDari(p.suaraMuat))
	}
	// Pesan masuk menambah hitungan belum dibaca. Riwayat TIDAK
	// lewat jalur ini, jadi riwayat lama tidak ikut jadi lencana.
	if ubah && !adaBaris && !p.DariSaya {
		_ = b.store.tambahBelumDibaca(p.ChatJID)
	}
	return ubah
}

// simpanStatus mencatat satu pembaruan status. Status menumpang
// tabel `pesan` (chat_jid `status@broadcast`) supaya mesin media yang
// sudah ada langsung bekerja, tetapi TIDAK membuat baris `chat`
// sehingga tidak pernah muncul di daftar percakapan.
func (b *Bridge) simpanStatus(v *events.Message) {
	m := petakanPesan(v)
	if m == nil {
		return
	}
	p := m.pesan
	// Hapus/sunting status datang sebagai protocol message, dan
	// reaksi sebagai reaction message: tidak ada isi untuk
	// ditampilkan, jadi jangan jadi baris.
	if p.Jenis == "lain" && p.Teks == "" {
		return
	}
	if p.Pengirim == "" {
		p.Pengirim = v.Info.Sender.String()
	}
	if p.Nama == "" {
		p.Nama = v.Info.PushName
	}
	if _, err := b.store.simpanStatus(p); err != nil {
		return
	}
	// Bahan unduhan WAJIB ikut disimpan, jalur yang sama dengan
	// pesan biasa. Tanpa kunci ini media status tidak akan pernah
	// bisa diunduh ulang kalau unduhan pertama gagal.
	if m.kunci != nil && !m.kunci.kosong() {
		_ = b.store.simpanMediaInfo(chatStatus, p.ID,
			p.MediaMime, p.MediaNama, p.MediaUkuran, m.kunci)
	}
	if m.muat != nil {
		// ponytail: status diunduh begitu masuk; kalau kuota jadi
		// masalah, pindahkan ke "unduh saat tab Status dibuka".
		go b.unduhDanSimpan(p, m.muat)
	}
	b.emitUpdate(chatStatus)
}

// perbaruiCuplikan menyegarkan cuplikan daftar chat setelah
// pesan terakhir ditarik/diedit.
//
// Cuplikan diambil dari GABUNGAN pesan satu orang: kalau percakapan
// ditampilkan dengan JID nomor sementara pesan terbarunya tersimpan
// di bawah LID, cuplikan lama akan tetap tampil.
func (b *Bridge) perbaruiCuplikan(chat string) {
	ps, err := b.store.ambilPesanGabungan(chat, 1)
	if err != nil {
		return
	}
	if len(ps) == 0 {
		// Percakapan jadi kosong: cuplikan lama masih menunjuk teks
		// pesan yang baru dibuang, dan tidak ada jalur lain yang
		// membersihkannya (lihat store.bersihkanChat).
		_ = b.store.setCuplikan(chat, "")
		return
	}
	p := ps[len(ps)-1]
	_ = b.store.simpanChat(chat, namaChatUntuk(p), cuplikan(p), p.Waktu)
	// Cuplikan WAJIB bisa berubah walau waktunya tidak maju: setelah
	// pesan terbaru dibuang, pesan yang tersisa lebih lama dan
	// `simpanChat` menolak menurunkannya (supaya urutan chat stabil).
	// Tanpa penulisan terpisah ini, teks pesan yang baru dibuang
	// tetap tertinggal di daftar chat.
	_ = b.store.setCuplikan(chat, cuplikan(p))
}

// =========================================================
//  Pemetaan pesan
// =========================================================

// jenisMediaDari mengembalikan jenis media untuk logging.
func jenisMediaDari(m *waE2E.Message) string {
	switch {
	case m.GetImageMessage() != nil:
		return "gambar"
	case m.GetVideoMessage() != nil:
		return "video"
	case m.GetPtvMessage() != nil:
		return "ptv"
	case m.GetAudioMessage() != nil:
		return "audio"
	case m.GetDocumentMessage() != nil:
		return "dokumen"
	case m.GetStickerMessage() != nil:
		return "stiker"
	case m.GetConversation() != "" || m.GetExtendedTextMessage() != nil:
		return "teks"
	default:
		return "lain"
	}
}

func petakanPesan(v *events.Message) *pesanMasuk {
	m := v.Message
	if m == nil {
		return nil
	}

	out := &pesanMasuk{pesan: Pesan{
		ChatJID:     v.Info.Chat.String(),
		ID:          string(v.Info.ID),
		Pengirim:    v.Info.Sender.String(),
		Nama:        v.Info.PushName,
		DariSaya:    v.Info.IsFromMe,
		Waktu:       v.Info.Timestamp.UnixMilli(),
		Jenis:       "lain",
		SekaliLihat: v.IsViewOnce || mediaViewOnce(m),
	}}

	// Kutipan balasan + penanda "diteruskan".
	if c := konteks(m); c != nil {
		out.pesan.BalasID = c.GetStanzaID()
		out.pesan.BalasPengirim = c.GetParticipant()
		out.pesan.BalasTeks = teksDari(c.GetQuotedMessage())
		out.diteruskan = c.GetForwardingScore() > 0
		out.sebutan = c.GetMentionedJID()
	}

	// Lagu pada status (WhatsApp membolehkan status bersuara). Metadata
	// bisa datang lewat MusicMetadata (EmbeddedMusic) maupun
	// ContextInfo.StatusAttributions; laguPesan membaca keduanya.
	if judul, artis := laguPesan(m); judul != "" || artis != "" {
		out.pesan.Lagu = judul
		out.pesan.LaguArtis = artis
	}

	switch {
	case m.GetImageMessage() != nil:
		im := m.GetImageMessage()
		out.pesan.Jenis = "gambar"
		out.pesan.Teks = im.GetCaption()
		out.pesan.MediaMime = im.GetMimetype()
		out.pesan.MediaUkuran = int64(im.GetFileLength())
		out.muat = im

	case m.GetVideoMessage() != nil:
		vm := m.GetVideoMessage()
		out.pesan.Jenis = "video"
		if vm.GetGifPlayback() {
			out.pesan.Jenis = "gif"
		}
		out.pesan.Teks = vm.GetCaption()
		out.pesan.MediaMime = vm.GetMimetype()
		out.pesan.MediaUkuran = int64(vm.GetFileLength())
		out.pesan.Durasi = int64(vm.GetSeconds())
		out.muat = vm

	case m.GetPtvMessage() != nil:
		// Video bulat (round video) datang sebagai pembungkus
		// `ptvMessage`, BUKAN VideoMessage biasa. Isinya tetap
		// VideoMessage di dalamnya, jadi unduhan/penyimpanan
		// memakai jalur yang sama.
		vm := m.GetPtvMessage()
		out.pesan.Jenis = "ptv"
		out.pesan.MediaMime = vm.GetMimetype()
		out.pesan.MediaUkuran = int64(vm.GetFileLength())
		out.pesan.Durasi = int64(vm.GetSeconds())
		out.muat = vm

	case m.GetAudioMessage() != nil:
		am := m.GetAudioMessage()
		out.pesan.Jenis = "audio"
		out.pesan.MediaMime = am.GetMimetype()
		out.pesan.MediaUkuran = int64(am.GetFileLength())
		out.pesan.Durasi = int64(am.GetSeconds())
		out.pesan.PTT = am.GetPTT()
		out.muat = am

	case m.GetDocumentMessage() != nil:
		dm := m.GetDocumentMessage()
		out.pesan.Jenis = "dokumen"
		out.pesan.Teks = dm.GetCaption()
		out.pesan.MediaMime = dm.GetMimetype()
		out.pesan.MediaNama = dm.GetFileName()
		out.pesan.MediaUkuran = int64(dm.GetFileLength())
		out.muat = dm

	case m.GetStickerMessage() != nil:
		sm := m.GetStickerMessage()
		out.pesan.Jenis = "stiker"
		out.pesan.MediaMime = sm.GetMimetype()
		out.pesan.MediaUkuran = int64(sm.GetFileLength())
		out.muat = sm
		// Stiker bersuara: WhatsApp menempelkan AudioMessage di
		// StickerMessage.audio. Audionya media tersendiri (kunci,
		// hash, dan jalur unduh sendiri), jadi disimpan terpisah
		// dari media stiker.
		if a, ok := sm.GetAudio().(*waE2E.StickerMessage_AudioMessage); ok && a != nil {
			if am := a.AudioMessage; am != nil {
				out.pesan.AudioMime = am.GetMimetype()
				if out.pesan.AudioMime == "" {
					out.pesan.AudioMime = "audio/mp4"
				}
				out.suara = am
			}
		}

	case m.GetContactMessage() != nil:
		out.pesan.Jenis = "kontak"
		out.pesan.Teks = m.GetContactMessage().GetDisplayName()
		out.pesan.VCard = m.GetContactMessage().GetVcard()

	case m.GetLocationMessage() != nil, m.GetLiveLocationMessage() != nil:
		out.pesan.Jenis = "lokasi"
		// Koordinat WAJIB ikut disimpan. Tanpa ini pesan lokasi
		// hanya tersimpan sebagai label "lokasi" tanpa titik,
		// sehingga tidak bisa ditampilkan maupun diteruskan.
		if lm := m.GetLocationMessage(); lm != nil {
			out.pesan.Lintang = lm.GetDegreesLatitude()
			out.pesan.Bujur = lm.GetDegreesLongitude()
			out.pesan.Teks = lm.GetName()
		} else if ll := m.GetLiveLocationMessage(); ll != nil {
			out.pesan.Lintang = ll.GetDegreesLatitude()
			out.pesan.Bujur = ll.GetDegreesLongitude()
			out.pesan.Teks = ll.GetCaption()
		}

	default:
		out.pesan.Teks = teksDari(m)
		// Teks biasa BUKAN "lain". Jenis ini dipakai UI untuk
		// memilih tampilan, dan daftar chat memakainya sebagai
		// cuplikan cadangan — kalau tertinggal "lain", percakapan
		// yang isinya teks biasa tampil seolah berisi media.
		if out.pesan.Teks != "" {
			out.pesan.Jenis = "teks"
		}
		// Warna latar & gaya huruf status teks. Nilai ini hanya
		// dipakai tab Status; pesan biasa mengabaikannya.
		if et := m.GetExtendedTextMessage(); et != nil {
			out.pesan.Warna = int64(et.GetBackgroundArgb())
			out.pesan.Font = int64(et.GetFont())
		}
		// Kartu pratinjau tautan: WhatsApp mengirim judul,
		// deskripsi, dan URL yang SUDAH diambil servernya. Tidak
		// ada halaman web yang diambil dari HP ini.
		if et := m.GetExtendedTextMessage(); et != nil && et.GetMatchedText() != "" {
			pv := &Pratinjau{URL: et.GetMatchedText(), Judul: et.GetTitle(), Deskripsi: et.GetDescription()}
			if pv.Judul != "" || pv.Deskripsi != "" || pv.URL != "" {
				out.pesan.Pratinjau = pv
			}
		}
	}

	// Pesan tanpa isi apa pun tidak disimpan.
	if out.muat == nil && out.pesan.Teks == "" && out.pesan.Jenis == "lain" {
		return nil
	}
	// Bahan unduhan diambil dari bagian media pesannya. Untuk pesan
	// yang tidak membawa media, hasilnya nil dan tidak disimpan.
	out.kunci = kunciDari(out.muat)
	out.pesan.suaraMuat = out.suara
	return out
}

// laguPesan mengembalikan judul & artis lagu yang dipakai pembuat
// status, kosong bila tidak ada.
//
// WhatsApp menaruh metadata lagu di dua tempat berbeda menurut versi
// klien, dan keduanya dibaca supaya judul tidak hilang:
//  1. `ExtendedTextMessage.MusicMetadata` / `LinkPreviewMetadata.
//     MusicMetadata` (EmbeddedMusic) — bentuk baru;
//  2. `ContextInfo.StatusAttributions[].Music` — bentuk atribusi, yang
//     menempel di SEMUA jenis pesan status (teks, gambar, video, audio).
//
// `MusicMetadata` hanya ada di pesan teks, jadi cabang 2 yang menutup
// status media.
func laguPesan(m *waE2E.Message) (string, string) {
	if e := m.GetExtendedTextMessage(); e != nil {
		if j, a := musikEmbed(e.GetMusicMetadata()); j != "" || a != "" {
			return j, a
		}
		if j, a := musikEmbed(e.GetLinkPreviewMetadata().GetMusicMetadata()); j != "" || a != "" {
			return j, a
		}
	}
	// Sebagian klien mengirim lagu sebagai pesan musik tersendiri
	// (MusicMessage), bukan menempelkannya di pesan teks.
	if j, a := musikEmbed(m.GetMusicMessage().GetEmbeddedMusic()); j != "" || a != "" {
		return j, a
	}
	return atribusiMusik(m)
}

// musikEmbed membaca EmbeddedMusic. Artis jatuh ke artistAttribution
// karena sebagian klien hanya mengisi itu (author kosong).
func musikEmbed(m *waE2E.EmbeddedMusic) (string, string) {
	if m == nil {
		return "", ""
	}
	artis := m.GetAuthor()
	if artis == "" {
		artis = m.GetArtistAttribution()
	}
	return m.GetTitle(), artis
}

// atribusiMusik membaca lagu dari ContextInfo.StatusAttributions.
// Semua jenis pesan yang bisa menjadi status diperiksa (teks, gambar,
// video, video bulat, audio, dokumen) supaya judul tidak hilang hanya
// karena jenis statisnya lain.
func atribusiMusik(m *waE2E.Message) (string, string) {
	for _, c := range []*waE2E.ContextInfo{
		m.GetExtendedTextMessage().GetContextInfo(),
		m.GetImageMessage().GetContextInfo(),
		m.GetVideoMessage().GetContextInfo(),
		m.GetPtvMessage().GetContextInfo(),
		m.GetAudioMessage().GetContextInfo(),
		m.GetDocumentMessage().GetContextInfo(),
		m.GetMusicMessage().GetContextInfo(),
	} {
		if c == nil {
			continue
		}
		for _, at := range c.GetStatusAttributions() {
			mus := at.GetMusic()
			if mus == nil {
				continue
			}
			artis := mus.GetAuthor()
			if artis == "" {
				artis = mus.GetArtistAttribution()
			}
			if artis == "" {
				artis = mus.GetAuthorName()
			}
			if mus.GetTitle() != "" || artis != "" {
				return mus.GetTitle(), artis
			}
		}
	}
	return "", ""
}

// mediaViewOnce melaporkan penanda "sekali lihat" yang menempel di
// media itu sendiri. Perangkat tertaut kadang menerima view-once
// TANPA pembungkus ViewOnceMessage — hanya dengan `viewOnce=true`
// di dalam ImageMessage/VideoMessage/AudioMessage. Whatsmeow hanya
// mengisi Info.IsViewOnce dari pembungkus, jadi tanpa pemeriksaan
// ini pesannya tersimpan sebagai media biasa.
func mediaViewOnce(m *waE2E.Message) bool {
	return m.GetImageMessage().GetViewOnce() ||
		m.GetVideoMessage().GetViewOnce() ||
		m.GetAudioMessage().GetViewOnce() ||
		m.GetExtendedTextMessage().GetViewOnce()
}

func teksDari(m *waE2E.Message) string {
	if m == nil {
		return ""
	}
	if c := m.GetConversation(); c != "" {
		return c
	}
	if e := m.GetExtendedTextMessage(); e != nil && e.GetText() != "" {
		return e.GetText()
	}
	if im := m.GetImageMessage(); im != nil && im.GetCaption() != "" {
		return im.GetCaption()
	}
	if vm := m.GetVideoMessage(); vm != nil && vm.GetCaption() != "" {
		return vm.GetCaption()
	}
	if dm := m.GetDocumentMessage(); dm != nil && dm.GetCaption() != "" {
		return dm.GetCaption()
	}
	// Balasan tombol/daftar, undangan grup, dan acara: isinya teks
	// biasa, tapi fieldnya bukan `conversation`. Dulu semuanya
	// menghasilkan "" sehingga pesannya dibuang sama sekali
	// (`petakanPesan` menganggapnya kosong) — percakapan tampak
	// bolong padahal ada pesan masuk.
	if b := m.GetButtonsResponseMessage(); b != nil && b.GetSelectedDisplayText() != "" {
		return b.GetSelectedDisplayText()
	}
	if l := m.GetListResponseMessage(); l != nil && l.GetTitle() != "" {
		return l.GetTitle()
	}
	if t := m.GetTemplateButtonReplyMessage(); t != nil && t.GetSelectedDisplayText() != "" {
		return t.GetSelectedDisplayText()
	}
	if b := m.GetButtonsMessage(); b != nil && b.GetContentText() != "" {
		return b.GetContentText()
	}
	if gi := m.GetGroupInviteMessage(); gi != nil {
		return gi.GetCaption()
	}
	if e := m.GetEventMessage(); e != nil {
		return e.GetName()
	}
	return ""
}

// polaSebutan menangkap token tag di teks WhatsApp: "@" diikuti
// nomor telepon atau angka LID. Nama yang sudah diganti ("@Budi")
// tidak cocok, jadi penggantian berulang aman.
var polaSebutan = regexp.MustCompile(`@(\d{6,})`)

// rapikanSebutan mengganti "@<nomor>" di teks pesan dengan nama
// orang yang disebut, SEBELUM barisnya disimpan.
//
// WhatsApp menaruh JID (nomor telepon atau LID) di dalam teks, dan
// daftar orangnya di `contextInfo.mentionedJID`. Tanpa penggantian
// ini gelembung grup menampilkan "@628123456789", padahal WhatsApp
// menampilkan "@Budi".
func (b *Bridge) rapikanSebutan(m *pesanMasuk) {
	if len(m.sebutan) == 0 || !strings.Contains(m.pesan.Teks+m.pesan.BalasTeks, "@") {
		return
	}
	nama := make(map[string]string, len(m.sebutan)*2)
	pasangan := make(map[string]Sebutan, len(m.sebutan)*2)
	for _, jid := range m.sebutan {
		k := kunciKontak(jid)
		// Teks sering memakai bentuk JID yang berbeda dari daftar
		// sebutan: grup ber-LID menulis LID sementara namanya
		// menempel di nomor telepon, atau sebaliknya. Semua bentuk
		// orang yang sama didaftarkan ke nama yang sama.
		bentuk := []string{k}
		if b.store != nil {
			if pn := b.store.pasanganPN(k); pn != "" {
				bentuk = append(bentuk, kunciKontak(pn))
			}
			if lid := b.store.pasanganLID(k); lid != "" {
				bentuk = append(bentuk, kunciKontak(lid))
			}
		}
		n := ""
		for _, x := range bentuk {
			if n = b.namaTerbaik(x); n != "" {
				break
			}
			// Sumber terakhir: nama percakapan yang sudah tersimpan.
			// Sebagian orang punya baris `chat` bernama tapi tidak
			// punya baris `kontak`, sehingga tanpa ini tag mereka
			// tetap tampil sebagai deretan angka.
			if b.store != nil {
				if c := b.store.namaChat(x); c != "" && !namaTersamar(c) {
					n = c
					break
				}
			}
		}
		if n == "" {
			// Nama belum dikenal: biarkan nomornya tampil. Lebih
			// jujur daripada diganti "+62..." atau "Seseorang".
			continue
		}
		sb := Sebutan{JID: jid, Nama: n}
		for _, x := range bentuk {
			nama[penggunaJID(x)] = n
			pasangan[penggunaJID(x)] = sb
		}
	}
	if len(nama) == 0 {
		return
	}
	var hasil []Sebutan
	dipakai := make(map[string]bool, len(m.sebutan))
	ganti := func(s string) string {
		if n := nama[s[1:]]; n != "" {
			if sb, ok := pasangan[s[1:]]; ok && !dipakai[sb.JID] {
				dipakai[sb.JID] = true
				hasil = append(hasil, sb)
			}
			return "@" + n
		}
		return s
	}
	m.pesan.Teks = polaSebutan.ReplaceAllStringFunc(m.pesan.Teks, ganti)
	// Kutipan balasan ikut membawa token yang sama: pesan yang dikutip
	// bisa saja men-tag orang yang sama.
	if strings.Contains(m.pesan.BalasTeks, "@") {
		m.pesan.BalasTeks = polaSebutan.ReplaceAllStringFunc(m.pesan.BalasTeks, ganti)
	}
	m.pesan.Sebutan = hasil
}

// penggunaJID mengembalikan bagian sebelum "@" sebuah JID.
func penggunaJID(jid string) string {
	if i := strings.IndexByte(jid, '@'); i >= 0 {
		return jid[:i]
	}
	return jid
}

// perbaikiSebutanLama menambal pesan LAMA yang masih menampilkan tag
// sebagai deretan angka.
//
// Pesan yang masuk sebelum daftar `sebutan` disimpan terlanjur memuat
// "@<nomor>" di teksnya, dan daftar orang yang di-tag ikut hilang.
// Nomornya karena itu dicocokkan lewat nama yang tersimpan.
//
// Dijalankan sekali di latar saat aplikasi mulai. Baris yang namanya
// belum dikenal sengaja dibiarkan: ia dicoba lagi pada start
// berikutnya, jadi begitu nama orangnya tersimpan, tag-nya ikut rapi.
func (b *Bridge) perbaikiSebutanLama() {
	if b.store == nil {
		return
	}
	// Baris dikumpulkan DULU: basis data hanya punya satu koneksi,
	// jadi meng-update saat `rows` masih terbuka akan menggantung.
	type baris struct {
		chat, id, teks, balas string
		tanpaSebutan          int
	}
	var daftar []baris
	// Dua kelompok perlu ditambal:
	//  - teks utama yang belum punya daftar `sebutan` (jalur lama), dan
	//  - kutipan balasan yang masih memuat "@<angka>". Kolom
	//    `balas_teks` tidak pernah dirapikan oleh penambal versi
	//    sebelumnya, jadi balasan lama menampilkan deretan angka
	//    walau teks gelembungnya sudah bernama.
	// GLOB dipakai (bukan LIKE) karena hanya dia yang bisa menyebut
	// "huruf @ diikuti angka"; "@Nama" yang sudah rapi tidak ikut
	// terpilih, sehingga baris tidak diproses ulang tiap start.
	rows, err := b.store.db.Query(`
		select chat_jid, id, coalesce(teks, ''), coalesce(balas_teks, ''), sebutan is null
		  from pesan
		 where (sebutan is null and coalesce(teks, '') like '%@%')
		    or coalesce(balas_teks, '') glob '*@[0-9]*'`)
	if err != nil {
		return
	}
	for rows.Next() {
		var r baris
		if err := rows.Scan(&r.chat, &r.id, &r.teks, &r.balas, &r.tanpaSebutan); err != nil {
			rows.Close()
			return
		}
		daftar = append(daftar, r)
	}
	rows.Close()
	// Daftar anggota satu grup dipakai berkali-kali; simpan per chat
	// supaya tidak membaca ulang untuk setiap baris.
	anggotaChat := map[string][]AnggotaGrup{}
	diperbarui := map[string]bool{}
	for _, r := range daftar {
		if r.tanpaSebutan == 1 {
			teks, sebutan := b.sebutanDariNomor(r.teks)
			if len(sebutan) == 0 {
				// Sebagian baris sudah terlanjur diganti nama oleh versi
				// lama: tidak ada nomor yang bisa dicocokkan, hanya
				// "@<nama>". Namanya dicocokkan ke anggota grup.
				a, ok := anggotaChat[r.chat]
				if !ok {
					a, _ = b.store.daftarAnggota(r.chat)
					anggotaChat[r.chat] = a
				}
				sebutan = sebutanDariNama(r.teks, a)
			}
			if teks != r.teks || len(sebutan) > 0 {
				if err := b.store.perbaruiSebutan(r.chat, r.id, teks, sebutan); err == nil {
					diperbarui[r.chat] = true
				}
			}
		}
		// Kutipan balasan membawa teks pesan yang dikutip, lengkap
		// dengan tag-nya. Nomornya dicocokkan ke nama yang sama.
		if polaSebutan.MatchString(r.balas) {
			if balas, _ := b.sebutanDariNomor(r.balas); balas != r.balas {
				if err := b.store.perbaruiBalas(r.chat, r.id, balas); err == nil {
					diperbarui[r.chat] = true
				}
			}
		}
	}
	// Layar yang sudah menampilkan percakapan ini memegang salinan
	// baris lama; tanpa pemberitahuan, perbaikannya baru terlihat
	// setelah percakapan dibuka ulang.
	if b.list != nil {
		for chat := range diperbarui {
			b.list.OnUpdate(chat)
		}
	}
}

// sebutanDariNama mencocokkan "@<nama>" di teks ke daftar anggota grup.
//
// Dipakai hanya untuk menambal baris lama: teks seperti itu dihasilkan
// oleh penggantian nomor menjadi nama versi sebelumnya, jadi setiap
// "@<nama>" memang tag sungguhan. Nama terpanjang dicocokkan lebih dulu
// supaya "@Budi Santoso" tidak diklaim "@Budi", dan rentang yang sudah
// terpakai dilewati.
func sebutanDariNama(teks string, anggota []AnggotaGrup) []Sebutan {
	if teks == "" || len(anggota) == 0 {
		return nil
	}
	urut := make([]AnggotaGrup, len(anggota))
	copy(urut, anggota)
	sort.SliceStable(urut, func(i, j int) bool { return len(urut[i].Nama) > len(urut[j].Nama) })

	terpakai := make([]bool, len(teks))
	var hasil []Sebutan
	sudah := map[string]bool{}
	for _, a := range urut {
		if a.Nama == "" || len(a.Nama)+1 > len(teks) {
			continue
		}
		token := "@" + a.Nama
		for off := 0; ; {
			i := strings.Index(teks[off:], token)
			if i < 0 {
				break
			}
			i += off
			bentrok := false
			for k := i; k < i+len(token) && k < len(terpakai); k++ {
				if terpakai[k] {
					bentrok = true
					break
				}
			}
			if !bentrok {
				for k := i; k < i+len(token) && k < len(terpakai); k++ {
					terpakai[k] = true
				}
				if !sudah[a.JID] {
					sudah[a.JID] = true
					hasil = append(hasil, Sebutan{JID: a.JID, Nama: a.Nama})
				}
			}
			off = i + len(token)
		}
	}
	return hasil
}

// sebutanDariNomor mengganti setiap "@<nomor/LID>" di teks dengan nama
// yang tersimpan, sekaligus mengembalikan daftar orangnya.
func (b *Bridge) sebutanDariNomor(teks string) (string, []Sebutan) {
	if !strings.Contains(teks, "@") {
		return teks, nil
	}
	var hasil []Sebutan
	dipakai := map[string]bool{}
	ganti := func(s string) string {
		nomor := s[1:]
		// Nomor bisa berupa nomor telepon atau LID; coba kedua
		// bentuknya karena teks hanya menyimpan angka.
		for _, server := range []string{types.DefaultUserServer, types.HiddenUserServer} {
			jid := nomor + "@" + server
			n := b.namaTerbaik(jid)
			if n == "" && b.store != nil {
				if c := b.store.namaChat(jid); c != "" && !namaTersamar(c) {
					n = c
				}
			}
			if n == "" || namaTersamar(n) {
				continue
			}
			if !dipakai[jid] {
				dipakai[jid] = true
				hasil = append(hasil, Sebutan{JID: jid, Nama: n})
			}
			return "@" + n
		}
		return s
	}
	return polaSebutan.ReplaceAllStringFunc(teks, ganti), hasil
}

// konteks mengembalikan ContextInfo pesan: kutipan balasan, daftar
// orang yang di-tag, dan penanda "diteruskan" semuanya ada di sini.
//
// Dulu hanya lima jenis yang dibaca, sehingga balasan atas stiker /
// video bulat / lokasi / kartu kontak kehilangan kutipannya, dan
// stiker hasil teruskan tidak pernah diberi label "Diteruskan".
func konteks(m *waE2E.Message) *waE2E.ContextInfo {
	if e := m.GetExtendedTextMessage(); e != nil {
		return e.GetContextInfo()
	}
	if im := m.GetImageMessage(); im != nil {
		return im.GetContextInfo()
	}
	if vm := m.GetVideoMessage(); vm != nil {
		return vm.GetContextInfo()
	}
	// Video bulat punya field sendiri: `ptvMessage` diisi
	// *VideoMessage, jadi GetVideoMessage() nil untuk PTV.
	if vm := m.GetPtvMessage(); vm != nil {
		return vm.GetContextInfo()
	}
	if am := m.GetAudioMessage(); am != nil {
		return am.GetContextInfo()
	}
	if dm := m.GetDocumentMessage(); dm != nil {
		return dm.GetContextInfo()
	}
	if sm := m.GetStickerMessage(); sm != nil {
		return sm.GetContextInfo()
	}
	if lm := m.GetLocationMessage(); lm != nil {
		return lm.GetContextInfo()
	}
	if ll := m.GetLiveLocationMessage(); ll != nil {
		return ll.GetContextInfo()
	}
	if cm := m.GetContactMessage(); cm != nil {
		return cm.GetContextInfo()
	}
	if pc := m.GetPollCreationMessage(); pc != nil {
		return pc.GetContextInfo()
	}
	if gi := m.GetGroupInviteMessage(); gi != nil {
		return gi.GetContextInfo()
	}
	return nil
}

// namaChatUntuk memilih nama yang dipakai daftar chat. Pesan
// kita sendiri, pesan grup, dan percakapan pribadi tidak membawa nama
// percakapan: pushName-nya nama ORANG, bukan nama chat. Judul
// percakapan pribadi diisi dari kontak saat tampil
// (segarkanNamaChatDaftar).
func namaChatUntuk(p Pesan) string {
	if p.DariSaya || strings.HasSuffix(p.ChatJID, "@g.us") || jidOrang(p.ChatJID) {
		return ""
	}
	return p.Nama
}

// cuplikan adalah teks satu baris untuk daftar chat.
func cuplikan(p Pesan) string {
	if p.SekaliLihat {
		return "[sekali lihat]"
	}
	if p.Teks != "" {
		return p.Teks
	}
	return labelJenis(p.Jenis)
}

func labelJenis(jenis string) string {
	switch jenis {
	case "gambar":
		return "[gambar]"
	case "video":
		return "[video]"
	case "ptv":
		return "[video bulat]"
	case "gif":
		return "[GIF]"
	case "audio":
		return "[suara]"
	case "dokumen":
		return "[dokumen]"
	case "stiker":
		return "[stiker]"
	case "kontak":
		return "[kontak]"
	case "lokasi":
		return "[lokasi]"
	case "teks":
		return "[teks]"
	case "dihapus":
		return "[pesan ini telah dihapus]"
	case "tak-terbaca":
		return "[pesan belum terbaca]"
	}
	return ""
}

// =========================================================
//  Unduh media
// =========================================================

// lewatWifi melaporkan apakah HP sedang di jaringan Wi-Fi.
func (b *Bridge) lewatWifi() bool {
	b.jaringMu.RLock()
	defer b.jaringMu.RUnlock()
	return b.wifi
}

// SetJaringanWifi memberi tahu jembatan bahwa HP pindah jaringan.
// Dipanggil Android dari callback jaringan; tidak menyentuh server.
func (b *Bridge) SetJaringanWifi(aktif bool) {
	b.jaringMu.Lock()
	b.wifi = aktif
	b.jaringMu.Unlock()
}

// JaringanHilang dipanggil Android saat internet HP putus. Cukup
// dicatat: whatsmeow sendiri yang mendeteksi soket mati.
func (b *Bridge) JaringanHilang() {
	b.catat("jaringan HP hilang")
}

// perluSambungUlang melaporkan apakah klien yang sudah tertaut
// sedang tidak tersambung penuh. Klien kosong (belum tertaut) tidak
// diurus di sini.
func perluSambungUlang(c *whatsmeow.Client) bool {
	return c != nil && c.Store != nil && c.Store.ID != nil &&
		!(c.IsConnected() && c.IsLoggedIn())
}

func (b *Bridge) sedangDiban() bool {
	b.banMu.Lock()
	defer b.banMu.Unlock()
	return time.Now().Before(b.banSampai)
}

// sambungUlangTerkunci memaksa sambungan baru: hentikan klien yang
// ada (sekaligus membangunkan/menghentikan autoReconnect whatsmeow
// yang sedang tidur), nolkan hitungan jedanya, lalu Connect sekarang.
// Pemanggil wajib memegang sambungMu.
func (b *Bridge) sambungUlangTerkunci(c *whatsmeow.Client, sebab string) {
	b.catat(sebab)
	c.Disconnect()
	// shortcut: AutoReconnectErrors bukan atomik di whatsmeow; tulisan
	// ini bisa bersaing dengan sisa loop autoReconnect, tetapi hanya
	// memperpendek jeda sehingga aman dibiarkan tanpa kunci.
	c.AutoReconnectErrors = 0
	if err := c.Connect(); err != nil {
		// Bukan catatGalat: saat HP memang offline kegagalan dial itu
		// wajar dan tidak boleh menutupi layar dengan galat berulang.
		b.catat("sambung ulang gagal: " + pesanGalat(err))
	}
}

// cobaSambungUlang dipakai watchdog dan keepalive timeout: kalau
// percobaan lain sedang berjalan, lewati dulu daripada menumpuk.
func (b *Bridge) cobaSambungUlang(sebab string) {
	if !b.sambungMu.TryLock() {
		return
	}
	defer b.sambungMu.Unlock()
	b.mu.Lock()
	berhenti := b.stopped
	b.mu.Unlock()
	if berhenti || b.sedangDiban() {
		return
	}
	c := b.klien()
	if c == nil || c.Store == nil || c.Store.ID == nil {
		return
	}
	b.sambungUlangTerkunci(c, sebab)
}

// JaringanKembali dipanggil Android saat internet HP tersedia lagi
// (atau pindah jaringan) supaya sambungan tidak menunggu jeda
// autoReconnect yang makin panjang.
//
// Jeda autoReconnect whatsmeow = AutoReconnectErrors x 2 detik dan
// hanya dinolkan setelah sambungan sukses; setelah sejam offline
// jedanya bisa bermenit-menit. ResetConnection juga tidak
// membangunkan loop yang sedang tidur (dan tidak melakukan apa pun
// kalau soket sudah nil). Di sini loop lama dihentikan lewat
// Disconnect (expected disconnect membangunkan WaitTimeoutCtx),
// hitungannya dinolkan, lalu Connect mencoba sekarang juga.
func (b *Bridge) JaringanKembali() {
	b.sambungMu.Lock()
	defer b.sambungMu.Unlock()
	b.mu.Lock()
	berhenti := b.stopped
	b.mu.Unlock()
	if berhenti || b.sedangDiban() {
		return
	}
	c := b.klien()
	if c == nil || c.Store == nil || c.Store.ID == nil {
		return
	}
	b.sambungUlangTerkunci(c, "jaringan HP kembali - sambung ulang sekarang")
}

// jagaSambungan adalah jaring pengaman sambungan. Apa pun yang
// membuat autoReconnect whatsmeow berhenti (mis. connect failure yang
// memanggil expectDisconnect, stream replaced, atau loop yang macet),
// selama sesi masih tertaut dan belum tersambung penuh watchdog ini
// mencoba lagi. Jeda 15 detik lalu berlipat sampai 60 detik supaya
// tidak menghajar server saat HP memang sedang offline. Dijalankan
// sekali per Bridge; berhenti setelah Stop.
func (b *Bridge) jagaSambungan() {
	jeda := 15 * time.Second
	for {
		time.Sleep(jeda)
		b.mu.Lock()
		berhenti := b.stopped
		b.mu.Unlock()
		if berhenti {
			return
		}
		c := b.klien()
		if !perluSambungUlang(c) || b.sedangDiban() {
			jeda = 15 * time.Second
			continue
		}
		if !b.sambungMu.TryLock() {
			jeda = 5 * time.Second
			continue
		}
		// Periksa ulang setelah dapat kunci: bisa saja baru
		// tersambung oleh percobaan lain.
		if perluSambungUlang(c) && !b.sedangDiban() {
			b.sambungUlangTerkunci(c, "penjaga sambungan: belum tersambung - sambung ulang")
		}
		b.sambungMu.Unlock()
		jeda *= 2
		if jeda > 60*time.Second {
			jeda = 60 * time.Second
		}
	}
}

// UnduhOtomatis mengembalikan setelan unduh media masuk:
// "selalu", "wifi", atau "tidak".
func (b *Bridge) UnduhOtomatis() string {
	return b.store.bacaSetelan("unduh_otomatis", "selalu")
}

// SetUnduhOtomatis menyimpan setelan unduh media masuk.
func (b *Bridge) SetUnduhOtomatis(nilai string) error {
	switch nilai {
	case "selalu", "wifi", "tidak":
	default:
		return errors.New("nilai unduh otomatis tidak dikenal: " + nilai)
	}
	return b.store.tulisSetelan("unduh_otomatis", nilai)
}

func (b *Bridge) unduhDanSimpan(p Pesan, muat any) {
	// Setelan "Unduh otomatis": sama seperti WhatsApp, media masuk
	// tidak diunduh sama sekali kalau pengguna memilih "Tidak", dan
	// ditahan selama bukan Wi-Fi kalau memilih "Hanya Wi-Fi".
	switch b.store.bacaSetelan("unduh_otomatis", "selalu") {
	case "tidak":
		return
	case "wifi":
		if !b.lewatWifi() {
			return
		}
	}
	data, err := b.unduh(muat)
	if err != nil {
		// Isi tidak pernah sampai: biarkan `sekali_isi` 0, UI
		// akan menjelaskannya.
		return
	}

	nama := amanNama(p.ID) + "." + ekstensi(p.MediaMime, p.Jenis)
	dir := filepath.Join(b.dataDir, "media")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	if err := os.WriteFile(filepath.Join(dir, nama), data, 0o600); err != nil {
		return
	}

	_ = b.store.setMedia(p.ChatJID, p.ID, p.MediaMime, nama, int64(len(data)), p.SekaliLihat)

	// Stiker bersuara: audio diunduh bersama stikernya. Gagal di
	// sini tidak membatalkan stiker — kuncinya sudah tersimpan,
	// jadi tombol putar masih bisa mencoba mengunduh lagi.
	b.unduhAudioStiker(p, p.suaraMuat)

	// Status tidak punya baris chat: memperbarui cuplikan justru
	// MEMBUAT baris `chat` untuk `status@broadcast`, lalu status
	// muncul di daftar percakapan. Lewati.
	if p.ChatJID != chatStatus {
		b.perbaruiCuplikan(p.ChatJID)
	}
	b.emitUpdate(p.ChatJID)
}

// unduhAudioStiker mengunduh audio milik stiker bersuara.
//
// Dengan `muat` langsung dari pesan yang baru masuk, audio tidak
// perlu dicari dulu. Dengan `muat` nil (mis. stiker dari riwayat),
// kunci yang tersimpan di database yang dipakai.
func (b *Bridge) unduhAudioStiker(p Pesan, muat any) {
	if p.AudioMime == "" {
		return
	}
	if p.AudioStiker != "" {
		if _, err := os.Stat(filepath.Join(b.dataDir, "media", p.AudioStiker)); err == nil {
			return
		}
		// Berkasnya sudah tidak ada (mis. folder media dibersihkan):
		// anggap belum terunduh supaya bisa diambil ulang.
		p.AudioStiker = ""
		_ = b.store.setAudioStiker(p.ChatJID, p.ID, p.AudioMime, "")
	}
	var (
		data []byte
		err  error
	)
	if muat != nil {
		data, err = b.unduh(muat)
	} else {
		kunci, mime, kerr := b.store.kunciAudioStiker(p.ChatJID, p.ID)
		if kerr != nil || kunci == nil || kunci.kosong() {
			return
		}
		if p.AudioMime == "" {
			p.AudioMime = mime
		}
		c := b.klien()
		if c == nil {
			return
		}
		data, err = c.DownloadMediaWithPath(context.Background(),
			kunci.Path, kunci.EncSHA, kunci.SHA, kunci.Kunci,
			whatsmeow.MediaAudio, "", false)
	}
	if err != nil || len(data) == 0 {
		return
	}
	nama := amanNama(p.ID) + "_suara." + ekstensi(p.AudioMime, "audio")
	dir := filepath.Join(b.dataDir, "media")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	if err := os.WriteFile(filepath.Join(dir, nama), data, 0o600); err != nil {
		return
	}
	_ = b.store.setAudioStiker(p.ChatJID, p.ID, p.AudioMime, nama)
}

func (b *Bridge) unduh(muat any) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	c := b.klien()
	if c == nil {
		return nil, errors.New("klien belum siap")
	}

	switch m := muat.(type) {
	case *waE2E.ImageMessage:
		return c.Download(ctx, m)
	case *waE2E.VideoMessage:
		return c.Download(ctx, m)
	case *waE2E.AudioMessage:
		return c.Download(ctx, m)
	case *waE2E.DocumentMessage:
		return c.Download(ctx, m)
	case *waE2E.StickerMessage:
		return c.Download(ctx, m)
	}
	return nil, errors.New("jenis media tidak bisa diunduh")
}

func ekstensi(mime, jenis string) string {
	switch {
	case strings.Contains(mime, "jpeg"), strings.Contains(mime, "jpg"):
		return "jpg"
	case strings.Contains(mime, "png"):
		return "png"
	case strings.Contains(mime, "webp"):
		return "webp"
	case strings.Contains(mime, "gif"):
		return "gif"
	case strings.Contains(mime, "heic"), strings.Contains(mime, "heif"):
		return "heic"
	case strings.Contains(mime, "bmp"):
		return "bmp"
	// "audio/mp4" harus diperiksa SEBELUM "mp4" umum: kalau tidak,
	// audio m4a tersimpan dengan ekstensi .mp4 dan pemutar di
	// perangkat menganggapnya video.
	case strings.Contains(mime, "audio/mp4"), strings.Contains(mime, "m4a"):
		return "m4a"
	case strings.Contains(mime, "webm"):
		return "webm"
	case strings.Contains(mime, "mp4"):
		return "mp4"
	case strings.Contains(mime, "3gpp"):
		return "3gp"
	case strings.Contains(mime, "ogg"), strings.Contains(mime, "opus"):
		return "ogg"
	case strings.Contains(mime, "mpeg"):
		return "mp3"
	case strings.Contains(mime, "aac"):
		return "aac"
	case strings.Contains(mime, "wav"):
		return "wav"
	case strings.Contains(mime, "amr"):
		return "amr"
	case strings.Contains(mime, "flac"):
		return "flac"
	case strings.Contains(mime, "pdf"):
		return "pdf"
	case strings.Contains(mime, "zip"):
		return "zip"
	case strings.Contains(mime, "vcard"):
		return "vcf"
	case strings.Contains(mime, "text/plain"):
		return "txt"
	}
	switch jenis {
	case "gambar":
		return "jpg"
	case "video":
		return "mp4"
	case "gif", "ptv":
		return "mp4"
	case "audio":
		return "ogg"
	case "stiker":
		return "webp"
	}
	return "bin"
}

func amanNama(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "berkas"
	}
	return b.String()
}

// =========================================================
//  API untuk Kotlin
// =========================================================

// SendText mengirim pesan teks ke jid (mis. 62812...@s.whatsapp.net).
func (b *Bridge) SendText(jid string, text string) error {
	// Validasi dulu, sebelum menyentuh jaringan: teks kosong atau JID
	// salah tidak perlu dikirim ke WhatsApp sama sekali.
	if strings.TrimSpace(text) == "" {
		return errors.New("teks kosong")
	}
	c, target, err := b.siapkanKirim(jid)
	if err != nil {
		return err
	}
	resp, err := kirimDenganBatas(c, target, &waE2E.Message{
		Conversation: proto.String(text),
	})
	if err != nil {
		return err
	}
	// whatsmeow tidak memantulkan pesan kita sendiri sebagai event,
	// jadi simpan salinannya di sini supaya gelembungnya langsung muncul.
	p := Pesan{
		ChatJID:  jid,
		ID:       string(resp.ID),
		DariSaya: true,
		Waktu:    time.Now().UnixMilli(),
		Jenis:    "teks",
		Teks:     text,
	}
	b.simpan(&pesanMasuk{pesan: p})
	b.emitUpdate(jid)
	return nil
}

func (b *Bridge) ListChats() (string, error) {
	// Lengkapi pasangan LID↔nomor untuk percakapan yang sudah ada,
	// sekali saja di latar. Tanpa ini, chat ganda yang tersimpan
	// sebelum tabel pasangan dibuat tetap tampil dua kali sampai ada
	// pesan baru yang membawa pasangannya.
	b.selaraskanSekali()

	cs, err := b.store.daftarChat()
	if err != nil {
		return "", err
	}
	// Judul chat memakai nama terbaik (buku telepon > push name),
	// sama seperti gelembung pesan. Tanpa ini, judul bisa basi:
	// chat `10000000000001@lid` tetap berjudul "Bot" padahal buku
	// telepon HP berisi "Bot Saya".
	cs = b.store.segarkanNamaChatDaftar(cs)
	// Pelengkapan nama berjalan di latar: daftar chat harus tetap
	// cepat tampil meski server lambat menjawab.
	if b.adaChatTanpaNama(cs) {
		go b.lengkapiNamaChat()
	}
	return jadian(cs)
}

// selaraskanSekali menjalankan selaraskanPasangan sekali per proses.
//
// Daftar chat dimuat berkali-kali oleh UI; tanpa penjaga ini setiap
// muat akan menanyakan peta LID untuk semua percakapan.
func (b *Bridge) selaraskanSekali() {
	b.lengkapMu.Lock()
	if b.lengkap == nil {
		b.lengkap = make(map[string]bool)
	}
	if b.lengkap["#pasangan"] {
		b.lengkapMu.Unlock()
		return
	}
	b.lengkap["#pasangan"] = true
	b.lengkapMu.Unlock()

	go func() {
		b.safe(b.selaraskanPasangan)
		b.lengkapMu.Lock()
		delete(b.lengkap, "#pasangan")
		b.lengkapMu.Unlock()
	}()
}

// DaftarStatus mengembalikan pembaruan status yang belum kedaluwarsa
// (24 jam terakhir), urut lama->baru.
//
// Status disimpan di tabel `pesan` tetapi tanpa baris `chat`, jadi
// tidak pernah muncul di daftar percakapan.
func (b *Bridge) DaftarStatus() (string, error) {
	ps, err := b.store.daftarStatus(time.Now().Add(-umurStatus).UnixMilli())
	if err != nil {
		return "", err
	}
	// Nama pengirim diambil dari KONTAK — prioritas nama kustom >
	// `nama_hp` (buku telepon) > nama WhatsApp — BUKAN dari PushName
	// yang tersimpan di baris status. PushName adalah username
	// pilihan pemilik akun ("budi_keren"); kalau dipakai, nama
	// kontak yang sudah dinamai pengguna ("Budi") terabaikan.
	ps = b.store.segarkanNamaPengirim(ps)
	// Sisanya yang masih kosong dicoba dari riwayat pesan dan peta
	// lintas JID.
	for i := range ps {
		if ps[i].Nama != "" {
			continue
		}
		if ps[i].Nama = b.store.namaPesanUntuk(ps[i].Pengirim); ps[i].Nama == "" {
			ps[i].Nama = b.namaLintasJID(ps[i].Pengirim)
		}
	}
	return jadian(ps)
}

// adaChatTanpaNama melaporkan apakah masih ada percakapan tanpa nama.
func (b *Bridge) adaChatTanpaNama(cs []Chat) bool {
	for _, c := range cs {
		if strings.TrimSpace(c.Nama) == "" {
			return true
		}
	}
	return false
}

func (b *Bridge) ListMessages(chat string, batas int64) (string, error) {
	if batas <= 0 {
		batas = 300
	}
	// Satu orang bisa punya dua JID (nomor telepon dan LID). Pesan
	// dari keduanya harus tampil dalam satu percakapan, jadi yang
	// dibaca adalah gabungannya. `ChatJID` tiap pesan tetap JID asli
	// tempat barisnya tersimpan, supaya aksi per pesan (bintang,
	// reaksi, hapus, sekali lihat) tetap menemukan barisnya.
	jids := b.store.jidGabungan(chat)
	ps, err := b.store.ambilPesanDariJids(jids, int(batas))
	if err != nil {
		return "", err
	}
	if ps, err = b.store.lengkapiPesanGabungan(jids, ps); err != nil {
		return "", err
	}
	// Nama pengirim di gelembung memakai nama buku alamat, bukan
	// push name yang menempel di pesan. Tanpa ini, gelembung grup
	// menampilkan "Budi S." padahal info grup menampilkan
	// "Budi Santoso" (lihat nama_pengirim.go).
	ps = b.store.segarkanNamaPengirim(ps)
	return jadian(ps)
}

// ListMessagesSebelum mengambil pesan yang LEBIH LAMA dari pesan tertua
// yang sudah tampil, untuk memuat riwayat secara bertahap saat pengguna
// menggulir ke atas. Kursor `sebelumWaktu`/`sebelumID` adalah pesan
// tertua di layar; keduanya kosong berarti sama dengan ListMessages.
func (b *Bridge) ListMessagesSebelum(chat string, batas int64, sebelumWaktu int64, sebelumID string) (string, error) {
	if batas <= 0 {
		batas = 100
	}
	jids := b.store.jidGabungan(chat)
	var kursor *kursorSebelum
	if sebelumWaktu > 0 || sebelumID != "" {
		kursor = &kursorSebelum{Waktu: sebelumWaktu, ID: sebelumID}
	}
	ps, err := b.store.ambilPesanDariJidsSebelum(jids, int(batas), kursor)
	if err != nil {
		return "", err
	}
	if ps, err = b.store.lengkapiPesanGabungan(jids, ps); err != nil {
		return "", err
	}
	ps = b.store.segarkanNamaPengirim(ps)
	return jadian(ps)
}

// MediaChat mengembalikan pesan bermedia dan pesan berisi tautan dari
// satu percakapan, terbaru lebih dulu, untuk layar "Media, tautan,
// dokumen" di info kontak/grup.
func (b *Bridge) MediaChat(chat string, batas int64) (string, error) {
	if batas <= 0 {
		batas = 500
	}
	jids := b.store.jidGabungan(chat)
	ps, err := b.store.ambilPesanBermedia(jids, int(batas))
	if err != nil {
		return "", err
	}
	if ps, err = b.store.lengkapiPesanGabungan(jids, ps); err != nil {
		return "", err
	}
	ps = b.store.segarkanNamaPengirim(ps)
	return jadian(ps)
}

func (b *Bridge) ListBerbintang(batas int64) (string, error) {
	if batas <= 0 {
		batas = 200
	}
	ps, err := b.store.berbintang(int(batas))
	if err != nil {
		return "", err
	}
	ps = b.store.segarkanNamaPengirim(ps)
	return jadian(ps)
}

// BukaSekaliLihat menandai pesan sekali lihat terbuka dan
// mengembalikan isinya. `sebab` kosong berarti berhasil.
//
// Logika sekali lihat TIDAK diubah sama sekali di sini: yang
// ditambahkan hanya penerjemahan JID, karena pesan yang tampil di
// percakapan JID nomor bisa tersimpan di bawah LID-nya.
func (b *Bridge) BukaSekaliLihat(chat string, id string) (string, error) {
	h := b.store.bukaSekaliLihat(b.jidPesan(chat, id), id)
	b.emitUpdate(chat)
	return jadian(h)
}

// TutupSekaliLihat membuang isi view-once untuk selamanya.
func (b *Bridge) TutupSekaliLihat(chat string, id string) error {
	if nama := b.store.tutupSekaliLihat(b.jidPesan(chat, id), id); nama != "" {
		_ = os.Remove(b.MediaPath(nama))
	}
	b.emitUpdate(chat)
	return nil
}

func (b *Bridge) Bintangi(chat string, id string, bintang bool) error {
	ok, err := b.store.bintangi(b.jidPesan(chat, id), id, bintang)
	if err != nil {
		return err
	}
	if ok {
		b.emitUpdate(chat)
	}
	return nil
}

func (b *Bridge) SetArsip(chat string, on bool) error {
	err := b.store.setArsip(chat, on)
	b.emitUpdate(chat)
	return err
}

func (b *Bridge) SetBisu(chat string, on bool) error {
	err := b.store.setBisu(chat, on)
	b.emitUpdate(chat)
	return err
}

// SematkanChat menaruh percakapan di puncak daftar chat, atau
// melepasnya. Sama seperti WhatsApp, ini preferensi lokal: tidak ada
// yang dikirim ke server, jadi tidak ikut tersinkron ke perangkat lain.
//
// Nilainya ditulis ke SEMUA bentuk JID milik orang yang sama (nomor dan
// LID), karena daftar chat menggabungkan keduanya menjadi satu baris —
// kalau hanya satu yang ditandai, sematan bisa hilang tergantung baris
// mana yang menang saat digabung.
func (b *Bridge) SematkanChat(chat string, semat bool) error {
	jids := b.store.jidGabungan(chat)
	if len(jids) == 0 {
		return errors.New("chat tidak ditemukan")
	}
	var galat error
	for _, j := range jids {
		if err := b.store.setSematan(j, semat); err != nil {
			galat = err
		}
	}
	b.emitUpdate(chat)
	return galat
}

// BuangLokal membuang pesan HANYA di perangkat ini.
func (b *Bridge) BuangLokal(chat string, id string) error {
	// Pesan yang tampil di percakapan JID nomor bisa tersimpan di
	// bawah LID-nya; buang baris yang benar.
	asal := b.jidPesan(chat, id)
	nama := b.store.berkasPesan(asal, id)
	ok, err := b.store.buangPesan(asal, id)
	if err != nil {
		return err
	}
	// Berkas media baru dibuang setelah barisnya benar-benar
	// terhapus; kalau penghapusan baris gagal, medianya masih
	// dirujuk dan tidak boleh hilang.
	if ok {
		if nama != "" {
			_ = os.Remove(b.MediaPath(nama))
		}
		b.perbaruiCuplikan(asal)
		b.emitUpdate(chat)
	}
	return nil
}

// HapusChat membuang percakapan dari daftar chat LOKAL beserta
// seluruh isinya (termasuk berkas media). Tidak ada yang dikirim ke
// WhatsApp, jadi percakapan tetap ada di HP primer.
func (b *Bridge) HapusChat(jid string) error {
	return b.hapusChatJIDs([]string{jid})
}

// HapusChatBanyak menghapus beberapa percakapan sekaligus dalam SATU
// transaksi. `jidJSON` adalah array JSON berisi JID seperti yang
// tampil di daftar chat.
func (b *Bridge) HapusChatBanyak(jidJSON string) (int64, error) {
	var daftar []string
	if err := json.Unmarshal([]byte(jidJSON), &daftar); err != nil {
		return 0, err
	}
	if err := b.hapusChatJIDs(daftar); err != nil {
		return 0, err
	}
	return int64(len(daftar)), nil
}

// hapusChatJIDs mengerjakan penghapusan untuk sekumpulan JID, termasuk
// bentuk gabungan (nomor↔LID) dan berkas medionya.
func (b *Bridge) hapusChatJIDs(daftar []string) error {
	var semua []string
	for _, j := range daftar {
		semua = append(semua, b.store.jidGabungan(j)...)
	}
	media, err := b.store.hapusChat(semua)
	if err != nil {
		return err
	}
	for _, m := range media {
		if m != "" {
			_ = os.Remove(b.MediaPath(m))
		}
	}
	return nil
}

// BersihkanChat membuang seluruh pesan sebuah percakapan secara LOKAL
// tetapi mempertahankan barisnya di daftar chat (jadi tampil kosong),
// seperti "Bersihkan chat" di WhatsApp. Tidak ada yang dikirim ke
// WhatsApp, jadi percakapan di HP primer tidak terpengaruh.
func (b *Bridge) BersihkanChat(jid string) error {
	media, err := b.store.bersihkanChat(b.store.jidGabungan(jid))
	if err != nil {
		return err
	}
	for _, m := range media {
		if m != "" {
			_ = os.Remove(b.MediaPath(m))
		}
	}
	return nil
}

// BersihkanSemuaChat membuang seluruh pesan di SEMUA percakapan
// secara LOKAL, tetapi baris chat-nya (orang/grup) tetap ada di
// daftar chat. Tidak ada yang dikirim ke WhatsApp.
func (b *Bridge) BersihkanSemuaChat() error {
	rows, err := b.store.db.Query(`
		select jid from chat
		union
		select distinct chat_jid from pesan`)
	if err != nil {
		return err
	}
	var semua []string
	for rows.Next() {
		var jid string
		if err := rows.Scan(&jid); err != nil {
			rows.Close()
			return err
		}
		if jid != "" {
			semua = append(semua, jid)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	media, err := b.store.bersihkanChat(semua)
	if err != nil {
		return err
	}
	for _, m := range media {
		if m != "" {
			_ = os.Remove(b.MediaPath(m))
		}
	}
	return nil
}

// KirimReaksi mengirim reaksi dan mencatatnya secara lokal.
func (b *Bridge) KirimReaksi(chat string, id string, emoji string) error {
	// Reaksi harus menempel pada percakapan tempat pesannya
	// tersimpan, bukan pada JID yang kebetulan dipakai untuk
	// menampilkannya.
	asal := b.jidPesan(chat, id)
	tujuan, err := types.ParseJID(asal)
	if err != nil {
		return fmt.Errorf("jid tidak sah: %w", err)
	}
	c := b.klien()
	if c == nil {
		return errors.New("klien belum siap")
	}
	// Kunci reaksi harus menunjuk pesan yang SAMA seperti yang
	// dilihat lawan bicara: FromMe dan Participant mengikuti
	// pengirim pesan aslinya, bukan akun ini. Dulu keduanya diisi
	// "dari saya", sehingga reaksi untuk pesan orang lain tidak
	// menemukan pesannya dan tidak pernah muncul di sana.
	milikSaya := b.store.pesanMilikSaya(asal, id)
	pengirim := b.store.pengirimPesan(asal, id)
	kunci := &waCommon.MessageKey{
		RemoteJID: proto.String(asal),
		FromMe:    proto.Bool(milikSaya),
		ID:        proto.String(id),
	}
	if !milikSaya && pengirim != "" &&
		tujuan.Server != types.DefaultUserServer &&
		tujuan.Server != types.HiddenUserServer &&
		tujuan.Server != types.MessengerServer {
		if p, e := types.ParseJID(pengirim); e == nil {
			kunci.Participant = proto.String(p.ToNonAD().String())
		}
	}
	pesan := &waE2E.Message{
		ReactionMessage: &waE2E.ReactionMessage{
			Key:               kunci,
			Text:              proto.String(emoji),
			SenderTimestampMS: proto.Int64(time.Now().UnixMilli()),
		},
	}
	if _, err := kirimDenganBatas(c, tujuan, pesan); err != nil {
		return err
	}
	saya := ""
	if c.Store.ID != nil {
		saya = c.Store.ID.ToNonAD().String()
	}
	_ = b.store.simpanReaksi(asal, id, saya, emoji)
	b.emitUpdate(chat)
	return nil
}

// SematkanPesan menyematkan pesan di sebuah percakapan, atau
// melepasnya kalau semat bernilai false.
//
// WhatsApp memakai PinInChatMessage di dalam ISI pesan — BUKAN
// ProtocolMessage — dengan tipe PIN_FOR_ALL supaya semua peserta
// grup melihat sematan yang sama.
func (b *Bridge) SematkanPesan(chat string, id string, semat bool) error {
	asal := b.jidPesan(chat, id)
	tujuan, err := types.ParseJID(asal)
	if err != nil {
		return fmt.Errorf("jid tidak sah: %w", err)
	}
	c := b.klien()
	if c == nil {
		return errors.New("klien belum siap")
	}
	tipe := waE2E.PinInChatMessage_PIN_FOR_ALL
	if !semat {
		tipe = waE2E.PinInChatMessage_UNPIN_FOR_ALL
	}
	if _, err := kirimDenganBatas(c, tujuan, &waE2E.Message{
		PinInChatMessage: &waE2E.PinInChatMessage{
			Key: &waCommon.MessageKey{
				RemoteJID: proto.String(asal),
				FromMe:    proto.Bool(b.store.pesanMilikSaya(asal, id)),
				ID:        proto.String(id),
			},
			Type:              tipe.Enum(),
			SenderTimestampMS: proto.Int64(time.Now().UnixMilli()),
		},
	}); err != nil {
		return err
	}
	if semat {
		_ = b.store.simpanSemat(asal, id)
	} else {
		_ = b.store.hapusSemat(asal, id)
	}
	b.emitUpdate(chat)
	return nil
}

// PesanTersemat mengembalikan isi pesan yang disematkan di sebuah
// percakapan sebagai array JSON (kosong kalau tidak ada). WhatsApp
// mengizinkan sampai tiga sematan sekaligus, jadi semuanya dikirim.
func (b *Bridge) PesanTersemat(chat string) (string, error) {
	// Satu orang bisa punya dua JID (nomor & LID); sematannya bisa
	// tersimpan di salah satunya. Gabungkan keduanya supaya tidak
	// dobel dan tetap paling banyak tiga, seperti WhatsApp.
	hasil := make([]Pesan, 0, 3)
	for _, s := range b.store.daftarSematGabungan(b.store.jidGabungan(chat)) {
		p, err := b.store.ambilSatuPesan(s.ChatJID, s.ID)
		if err != nil {
			// Pesan tersemat sudah tidak ada (dihapus/ditarik):
			// bersihkan sematannya supaya tidak menunjuk ke ruang kosong.
			_ = b.store.hapusSemat(s.ChatJID, s.ID)
			continue
		}
		hasil = append(hasil, p)
	}
	return jadian(hasil)
}

// SematkanKontak menaruh kontak di puncak daftar buku alamat, atau
// melepasnya. Tidak ada yang dikirim ke WhatsApp: ini preferensi
// tampilan lokal, sama seperti semat percakapan.
func (b *Bridge) SematkanKontak(jid string, semat bool) error {
	jid = strings.TrimSpace(jid)
	if jid == "" {
		return errors.New("jid kosong")
	}
	return b.store.setSematkanKontak(jid, semat)
}

// MediaPath mengubah nama berkas di database menjadi jalur
// lengkap yang bisa dibuka Kotlin.
func (b *Bridge) MediaPath(berkas string) string {
	if berkas == "" {
		return ""
	}
	return filepath.Join(b.dataDir, "media", filepath.Base(berkas))
}

func (b *Bridge) Connected() bool {
	c := b.klien()
	return c != nil && c.IsConnected()
}

func (b *Bridge) LoggedIn() bool {
	c := b.klien()
	return c != nil && c.Store.ID != nil
}

func (b *Bridge) MyJID() string {
	c := b.klien()
	if c == nil || c.Store.ID == nil {
		return ""
	}
	return c.Store.ID.String()
}

// platform mengembalikan platform sesi (mis. "android"), atau ""
// kalau belum tertaut. Dipakai /status.
func (b *Bridge) platform() string {
	c := b.klien()
	if c == nil {
		return ""
	}
	return c.Store.Platform
}

// PairPhone meminta KODE TAUT 8 huruf ("ABCD-EFGH") yang diketik
// di HP: WhatsApp -> Perangkat tertaut -> Tautkan dengan nomor
// telepon saja.
//
// Ini JALUR SERVER YANG BERBEDA dari QR, bukan variasi QR:
//
//	companion_hello -> primary_hello -> companion_finish
//
// QR memakai kanal `pair-device`/`pair-success`, sedangkan kode
// taut memakai `link_code_companion_reg`. Akun yang ditolak di
// jalur QR (stream:error 516) kadang masih diterima di jalur ini,
// jadi keduanya perlu dicoba.
//
// Syarat: websocket harus sudah tersambung (QR pertama sudah
// terbit). clientDisplayName WAJIB berformat "Browser (OS)" dan
// hanya browser/OS umum yang diterima server — kalau tidak,
// server membalas 400. clientType harus PairClientChrome, sama
// seperti QRClientType: PairClientAndroid ditolak server.
func (b *Bridge) PairPhone(nomor string) (string, error) {
	c := b.klien()
	if c == nil || !c.IsConnected() {
		return "", errors.New("belum tersambung ke WhatsApp — tunggu QR muncul dulu")
	}

	ctx, batal := context.WithTimeout(context.Background(), 30*time.Second)
	defer batal()

	kode, err := c.PairPhone(ctx, nomor, true,
		whatsmeow.PairClientChrome, "Chrome (Windows)")
	if err != nil {
		b.catatGalat("gagal minta kode taut: " + pesanGalat(err))
		return "", err
	}

	b.catat("kode taut terbit: " + kode + " — ketik di HP")
	return kode, nil
}

// LupakanSesi membuang sesi yang tersimpan tanpa menyentuh server,
// lalu memulai perangkat kosong sehingga QR baru bisa terbit.
//
// Ini yang dibutuhkan setelah penolakan 516: Store.ID sudah terisi
// dari pair-success padahal server menolak sesinya, jadi connect()
// tidak akan pernah memancarkan QR lagi. Logout() tidak bisa dipakai
// di sini karena ia memanggil server (dan gagal dengan 401).
func (b *Bridge) LupakanSesi() error {
	b.siklusMu.Lock()
	defer b.siklusMu.Unlock()
	b.catat("sesi dilupakan — mulai perangkat kosong")
	lama := b.klien()
	if lama != nil {
		lama.Disconnect()
		if lama.Store.ID != nil {
			if err := b.cont.DeleteDevice(context.Background(), lama.Store); err != nil {
				b.catatGalat("gagal hapus perangkat lama: " + pesanGalat(err))
			}
		}
	}

	return b.klienBaruTerkunci()
}

func (b *Bridge) Logout() error {
	b.siklusMu.Lock()
	defer b.siklusMu.Unlock()
	lama := b.klien()
	if lama == nil {
		return errors.New("klien belum siap")
	}
	if err := lama.Logout(context.Background()); err != nil {
		return err
	}
	return b.klienBaruTerkunci()
}

// TransplantSesi menanam sesi WhatsApp Web yang sudah tertaut ke
// store, lalu menyambung ulang sebagai perangkat itu.
//
// Ini jalur untuk akun yang DITOLAK saat menautkan (516). Alih-alih
// meminta tautan baru — yang akan ditolak lagi — kita mengambil sesi
// yang sudah berhasil dibuat oleh WhatsApp Web resmi.
//
// nomorNoise memilih kandidat kunci Noise (-1 = coba berurutan).
func (b *Bridge) TransplantSesi(jsonSesi string, nomorNoise int) error {
	b.siklusMu.Lock()
	defer b.siklusMu.Unlock()
	var sesi SesiWeb
	if err := json.Unmarshal([]byte(jsonSesi), &sesi); err != nil {
		return fmt.Errorf("berkas sesi tidak terbaca: %w", err)
	}
	if err := PeriksaSesi(sesi); err != nil {
		b.catatGalat("sesi ditolak sebelum dipakai: " + err.Error())
		return err
	}

	// Buang perangkat lama dulu: satu akun hanya boleh punya satu
	// baris perangkat di store ini, dan sesi baru menggantikannya.
	lama := b.klien()
	if lama != nil {
		lama.Disconnect()
		if lama.Store.ID != nil {
			_ = b.cont.DeleteDevice(context.Background(), lama.Store)
		}
	}

	device, err := TerapkanSesi(b.cont, sesi, nomorNoise)
	if err != nil {
		b.catatGalat("transplant gagal: " + err.Error())
		return err
	}
	b.catat(fmt.Sprintf("sesi web ditanam: %s (perangkat :%d)", device.ID, device.ID.Device))

	c := b.buatKlien(device)
	b.setKlien(c)
	b.lupakanQR()
	return b.connect()
}

// buatKlien membuat klien whatsmeow dengan pengaturan yang SAMA di
// semua jalur (taut QR, kode taut, transplant, klien baru). Dulu
// pengaturannya ditulis ulang di tiap jalur, dan itu berbahaya:
// satu jalur yang lupa memasang sesuatu membuat fitur mati diam-diam
// hanya pada jalur itu.
// logStanza meneruskan baris log whatsmeow ke logger bawaan, dan
// menyalin stanza MENTAH dari server yang menyangkut status ke jejak
// /status. Peristiwa yang sudah diurai tidak cukup untuk membuktikan
// apakah server mengirim laporan ulang saat status dibuka berkali-kali
// oleh orang yang sama: hanya stanza aslinya yang bisa menjawabnya.
type logStanza struct {
	b    *Bridge
	base waLog.Logger
}

func (l logStanza) Warnf(m string, a ...any)  { l.base.Warnf(m, a...) }
func (l logStanza) Errorf(m string, a ...any) { l.base.Errorf(m, a...) }
func (l logStanza) Infof(m string, a ...any)  { l.base.Infof(m, a...) }

func (l logStanza) Debugf(m string, a ...any) {
	l.base.Debugf(m, a...)
	if baris := fmt.Sprintf(m, a...); strings.Contains(baris, "status@broadcast") {
		l.b.catat("RAW " + baris)
	}
}

func (l logStanza) Sub(mod string) waLog.Logger {
	return logStanza{b: l.b, base: l.base.Sub(mod)}
}

func (b *Bridge) buatKlien(device *wastore.Device) *whatsmeow.Client {
	c := whatsmeow.NewClient(device, logStanza{b: b, base: waLog.Stdout("wa", "WARN", true)})
	c.QRClientType = whatsmeow.PairClientChrome

	// Pesan yang gagal didekripsi (biasanya pesan grup saat sender
	// key belum tersinkron) membuat whatsmeow meminta HP primer
	// mengirim ulang. Tanpa ini, pesan itu hilang tanpa jejak:
	// tidak tersimpan, tidak bisa diminta ulang.
	c.AutomaticMessageRerequestFromPhone = true

	// Percobaan sambung PERTAMA harus dicoba lagi di latar kalau
	// gagal. Bawaan whatsmeow mematikannya: satu kegagalan jaringan
	// (mis. layanan dinyalakan PenerimaBoot tepat setelah HP menyala,
	// sebelum jaringan siap) langsung dibiarkan gagal, dan karena
	// Start() menganggapnya fatal seluruh mesin mati - aplikasi
	// menampilkan "gagal menyambung" + layar "Tautkan WhatsApp"
	// sampai dibuka ulang. Keduanya (Enable + Initial) disyaratkan
	// whatsmeow; Enable sudah benar bawaannya, Initial tidak.
	c.InitialAutoReconnect = true

	c.AddEventHandler(b.onEvent)
	return c
}

// klienBaru mengganti klien dengan perangkat kosong. Klien lama
// tidak bisa dipakai lagi setelah perangkatnya dihapus
// ("invalid use of deleted device"), baik karena kita keluar
// maupun karena server memutus tautannya.
//
// Transisinya diserialkan lewat siklusMu: dipanggil dari beberapa
// jalur yang bisa terjadi bersamaan (lihat klienBaruTerkunci).
func (b *Bridge) klienBaru() error {
	b.siklusMu.Lock()
	defer b.siklusMu.Unlock()
	return b.klienBaruTerkunci()
}

// klienBaruTerkunci adalah isi klienBaru tanpa penguncian; pemanggil
// wajib sudah memegang siklusMu.
func (b *Bridge) klienBaruTerkunci() error {
	device, err := b.cont.GetFirstDevice(context.Background())
	if err != nil {
		return err
	}
	b.catat(fmt.Sprintf("klien baru: perangkat kosong=%v", device.ID == nil))
	b.setKlien(b.buatKlien(device))
	b.lupakanQR()
	return b.connect()
}

func (b *Bridge) Stop() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.stopped {
		return
	}
	b.stopped = true
	if b.server != nil {
		_ = b.server.Close()
	}
	if lama := b.klien(); lama != nil {
		lama.Disconnect()
	}
	_ = b.cont.Close()
	b.store.tutup()
}

// =========================================================
//  Pemancar (aman dari panic)
// =========================================================

func (b *Bridge) safe(fn func()) {
	defer func() { _ = recover() }()
	if b.list == nil {
		return
	}
	fn()
}

func (b *Bridge) emitQR(code string) {
	b.qrMu.Lock()
	b.qrTerbaru = code
	b.qrGalat = ""
	b.qrMu.Unlock()
	b.safe(func() { b.list.OnQR(code) })
}

// catatGalat menyimpan pesan kegagalan tautan terbaru, supaya
// halaman di laptop bisa menjelaskan apa yang sebenarnya terjadi.
func (b *Bridge) catatGalat(msg string) {
	b.qrMu.Lock()
	b.qrGalat = msg
	b.qrMu.Unlock()
	b.emitError(msg)
}

// catatPasskey menyimpan permintaan passkey/WebAuthn (lihat qrsrv.go).
func (b *Bridge) catatPasskey(challengeJSON string) {
	pesan := "akun ini butuh passkey (WebAuthn)"
	b.qrMu.Lock()
	b.passkey = challengeJSON
	b.qrGalat = pesan
	b.qrMu.Unlock()
	b.emitError(pesan)
}

// lupakanQR membuang kode QR yang sudah kedaluwarsa supaya
// halaman di laptop berhenti menyajikan kode mati.
//
// Permintaan passkey ikut dilupakan: itu milik satu percobaan
// tautan, dan halaman laptop menyembunyikan QR, kode taut, dan
// transplant selama flag-nya menyala. Tanpa pengosongan di sini,
// satu permintaan passkey (atau satu tautan yang batal) mengunci
// halaman itu di pesan galat sampai aplikasi di-restart.
func (b *Bridge) lupakanQR() {
	b.qrMu.Lock()
	b.qrTerbaru = ""
	b.qrPNG = nil
	b.qrPNGCode = ""
	b.passkey = ""
	b.qrMu.Unlock()
}

// muatUlangQR menyambung ulang agar whatsmeow memancarkan QR
// baru. Kanal QR whatsmeow tutup setelah beberapa kode; tanpa
// ini, kode terakhir yang sudah mati akan terus ditampilkan.
//
// gen adalah generasi klien yang memicu pemuatan ulang. Kalau
// klien sudah diganti sejak itu, permintaan ini basi: menyambung
// ulang klien yang sudah mati hanya menghasilkan QR yang tidak
// pernah berputar.
func (b *Bridge) muatUlangQR(gen int) {
	time.Sleep(2 * time.Second)

	if b.generasiSekarang() != gen {
		b.catat("muat ulang QR dilewati (klien sudah diganti)")
		return
	}
	if b.LoggedIn() {
		return
	}

	if lama := b.klien(); lama != nil {
		lama.Disconnect()
	}
	if err := b.connect(); err != nil {
		b.catatGalat("gagal memuat QR baru: " + err.Error())
	}
}

// potong memendekkan teks panjang untuk keluaran diagnosa.
func potong(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func pesanGalat(err error) string {
	if err == nil {
		return "tanpa keterangan"
	}
	return err.Error()
}

func jadianString(v any) string {
	s, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(s)
}

func (b *Bridge) emitConnected() {
	b.safe(func() { b.list.OnConnected(b.MyJID()) })
}

func (b *Bridge) emitDisconnected(reason string) {
	b.safe(func() { b.list.OnDisconnected(reason) })
}

func (b *Bridge) emitError(msg string) { b.safe(func() { b.list.OnError(msg) }) }

func (b *Bridge) emitUpdate(jid string) { b.safe(func() { b.list.OnUpdate(b.chatTampil(jid)) }) }

// chatTampil menyeragamkan JID untuk pemberitahuan ke UI.
//
// Satu orang bisa punya dua JID (nomor telepon dan LID), sedangkan
// daftar chat hanya menampilkan SATU baris — yang memakai JID nomor.
// Pesan baru bisa saja masuk lewat LID. Tanpa penyeragaman ini, UI
// membandingkan JID LID dengan percakapan yang sedang terbuka (JID
// nomor), menganggapnya percakapan lain, dan pesan barunya tidak
// muncul sampai daftar chat dimuat ulang.
//
// JID yang bukan milik orang (grup, saluran, status) dikembalikan
// apa adanya.
func (b *Bridge) chatTampil(jid string) string {
	if b.store == nil || jid == "" {
		return jid
	}
	return b.store.jidUtama(jid)
}

// OrangSama melaporkan apakah dua JID menunjuk orang yang sama.
//
// Satu orang bisa punya dua JID (nomor telepon dan LID). Baris chat
// kadang tersimpan sebagai LID sementara pesan baru masuk lewat nomor
// (atau sebaliknya), sehingga pembandingan JID apa adanya gagal. UI
// memakai ini untuk mengenali "percakapan yang sedang terbuka" tanpa
// peduli bentuk JID-nya.
func (b *Bridge) OrangSama(a, c string) bool {
	if a == c {
		return true
	}
	if a == "" || c == "" {
		return false
	}
	if b.store == nil {
		return kunciKontak(a) == kunciKontak(c)
	}
	return b.store.orangDariJID(a) == b.store.orangDariJID(c)
}

// jidPesan menerjemahkan (percakapan, id) ke JID tempat pesan itu
// benar-benar tersimpan. Lihat Store.jidPesan.
func (b *Bridge) jidPesan(chat, id string) string {
	if b.store == nil {
		return chat
	}
	return b.store.jidPesan(chat, id)
}

// emitKetik meneruskan indikator "sedang mengetik".
func (b *Bridge) emitKetik(jid, pengirim string, sedang bool) {
	b.safe(func() { b.list.OnKetik(jid, pengirim, sedang) })
}

// emitKehadiran meneruskan status online lawan bicara.
func (b *Bridge) emitKehadiran(jid string, online bool) {
	b.safe(func() { b.list.OnKehadiran(jid, online) })
}

// catat menyimpan kejadian terakhir (maksimal 200) supaya bisa
// dibaca dari /status di laptop.
//
// 200, bukan 12: pertanyaan seperti "apakah server mengirim ulang
// laporan baca saat status dibuka berkali-kali" hanya bisa dijawab
// dari jejak ini, dan buffer kecil mudah terhapus oleh kejadian lain
// (pesan masuk) sebelum sempat dibaca.
func (b *Bridge) catat(baris string) {
	b.catatanMu.Lock()
	defer b.catatanMu.Unlock()
	b.catatan = append(b.catatan, time.Now().Format("15:04:05")+" "+baris)
	if len(b.catatan) > 200 {
		b.catatan = b.catatan[len(b.catatan)-200:]
	}
}

func (b *Bridge) ambilCatatan() []string {
	b.catatanMu.Lock()
	defer b.catatanMu.Unlock()
	return append([]string(nil), b.catatan...)
}

func jadian(v any) (string, error) {
	t, err := json.Marshal(v)
	return string(t), err
}
