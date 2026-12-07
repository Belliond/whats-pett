// =========================================================
//  WhatsPett — penanganan kejadian dari WhatsApp
//
//  Berkas ini menampung kejadian yang dulu tidak ditangani:
//  centang terkirim/dibaca, indikator mengetik, kehadiran,
//  bintang, sematan, bisu, arsip, buku alamat, perubahan grup,
//  dan foto profil.
//
//  Dipisah dari bridge.go dengan alasan yang sama seperti
//  store_lain.go: logika tahan-tarik dan sekali-lihat ada di
//  sana, dan berkas ini tidak menyentuhnya sama sekali.
// =========================================================

package mobile

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

// tanganiKejadianTambahan menangani kejadian yang tidak berkaitan
// dengan isi pesan. Mengembalikan true kalau kejadiannya dikenali.
//
// Dipanggil dari onEvent SETELAH cabang-cabang lama, jadi
// perilaku lama tidak berubah: kejadian yang sudah ditangani di
// sana tidak pernah sampai ke sini.
func (b *Bridge) tanganiKejadianTambahan(evt any) bool {
	switch v := evt.(type) {

	// --- Centang terkirim / diterima / dibaca -----------------
	case *events.Receipt:
		b.tanganiTandaTerima(v)

	// --- Lawan bicara sedang mengetik -------------------------
	case *events.ChatPresence:
		// Nama diselesaikan di sini, bukan di UI: pengirim sering
		// hanya dikenal lewat LID, dan UI tidak punya akses ke
		// peta nomor↔LID. Tanpa ini, indikator menampilkan angka
		// JID mentah ("10000000000005 sedang mengetik...").
		pengirim := v.Sender.String()
		if nama := b.namaTerbaik(pengirim); nama != "" {
			pengirim = nama
		}
		b.emitKetik(v.Chat.String(), pengirim, v.State == types.ChatPresenceComposing)

	// --- Lawan bicara online / offline ------------------------
	case *events.Presence:
		b.emitKehadiran(v.From.String(), !v.Unavailable)

	// --- Panggilan suara / video ---------------------------------
	// Perangkat tertaut tidak bisa menelepon, tetapi panggilan yang
	// masuk (atau dipanggil dari HP utama) tetap dicatat supaya tab
	// Panggilan berisi riwayat nyata, lengkap dengan status terlewat.
	case *events.CallOffer:
		b.tanganiTawaranPanggilan(v)
	case *events.CallAccept:
		b.tanganiPanggilanDiterima(v)
	case *events.CallTerminate:
		b.tanganiPanggilanSelesai(v)
	case *events.CallReject:
		b.tanganiPanggilanDitolak(v)

	// --- Bintang -------------------------------------------------
	case *events.Star:
		if v.Action == nil {
			return true
		}
		if ok, _ := b.store.bintangi(v.ChatJID.String(), v.MessageID, v.Action.GetStarred()); ok {
			b.emitUpdate(v.ChatJID.String())
		}

	// --- Sematan percakapan --------------------------------------
	case *events.Pin:
		if v.Action == nil {
			return true
		}
		_ = b.store.setSematan(v.JID.String(), v.Action.GetPinned())
		b.emitUpdate(v.JID.String())

	// --- Bisukan percakapan --------------------------------------
	case *events.Mute:
		if v.Action == nil {
			return true
		}
		_ = b.store.setBisu(v.JID.String(), v.Action.GetMuted())
		b.emitUpdate(v.JID.String())

	// --- Arsipkan percakapan -------------------------------------
	case *events.Archive:
		if v.Action == nil {
			return true
		}
		_ = b.store.setArsip(v.JID.String(), v.Action.GetArchived())
		b.emitUpdate(v.JID.String())

	// --- Tandai sudah/belum dibaca dari perangkat lain -----------
	case *events.MarkChatAsRead:
		if v.Action == nil {
			return true
		}
		if v.Action.GetRead() {
			// Versi GABUNGAN: satu orang bisa punya baris LID dan
			// baris nomor telepon, dan lencananya menempel di baris
			// tempat pesannya masuk. Menolkan satu baris saja
			// menyisakan lencana yang tidak bisa hilang.
			b.store.nolkanBelumDibacaGabungan(v.JID.String())
		}
		b.emitUpdate(v.JID.String())

	// --- Buku alamat berubah -------------------------------------
	case *events.Contact:
		b.tanganiKontak(v)

	// --- Status (about) seseorang berubah ------------------------
	case *events.UserAbout:
		_ = b.store.simpanKontak(Kontak{
			JID:     v.JID.String(),
			Tentang: v.Status,
		})
		b.emitUpdate(v.JID.String())

	// --- Nama tampilan seseorang berubah -------------------------
	case *events.PushName:
		_ = b.store.simpanKontak(Kontak{
			JID:  v.JID.String(),
			Nama: v.NewPushName,
		})

	// --- Info grup berubah ---------------------------------------
	case *events.GroupInfo:
		b.tanganiInfoGrup(v)

	// --- Baru masuk / ditambahkan ke grup ------------------------
	case *events.JoinedGroup:
		_ = b.store.simpanChat(v.JID.String(), v.GroupName.Name, "", 0)
		_ = b.store.setTentangChat(v.JID.String(), v.GroupTopic.Topic)
		b.simpanAnggotaGrup(v.JID.String(), v.Participants)
		b.emitUpdate(v.JID.String())

	// --- Foto profil berubah -------------------------------------
	case *events.Picture:
		// Berkas lama tidak dipakai lagi; nama berkasnya
		// dikosongkan supaya UI memuat ulang dari WhatsApp.
		_ = b.store.setFotoChat(v.JID.String(), "", v.PictureID)
		b.emitUpdate(v.JID.String())

	// --- Daftar blokir berubah -----------------------------------
	case *events.Blocklist:
		b.tanganiBlokir(v)

	// --- Pesan dihapus hanya untuk saya (dari perangkat lain) ----
	case *events.DeleteForMe:
		chat := v.ChatJID.String()
		// Barisnya bisa tersimpan di JID pasangan (LID/nomor),
		// bukan di JID yang dipakai menampilkan percakapan. Tanpa
		// ini penghapusan dari HP utama diam saja.
		asal := b.jidPesan(chat, v.MessageID)
		nama := b.store.berkasPesan(asal, v.MessageID)
		// Baris dulu, berkas menyusul: kalau penghapusan barisnya
		// gagal, media masih dirujuk dan tidak boleh hilang.
		if ok, err := b.store.buangPesan(asal, v.MessageID); err == nil {
			if ok && nama != "" {
				_ = os.Remove(b.MediaPath(nama))
			}
			b.perbaruiCuplikan(chat)
			b.emitUpdate(chat)
		}

	// --- Media retry: whatsmeow menangani sendiri ----------------
	case *events.MediaRetry:
		if v.Error != nil {
			b.catat(fmt.Sprintf("media retry gagal (kode %d)", v.Error.Code))
		}

	default:
		return false
	}
	return true
}

// tanganiTandaTerima menaikkan status pesan kita sendiri.
//
// Status hanya boleh NAIK: laporan "dibaca" bisa datang sebelum
// "diterima", dan menurunkannya akan membuat centang mundur.
func (b *Bridge) tanganiTandaTerima(v *events.Receipt) {
	chat := v.Chat.String()
	// Jejak MENTAH setiap laporan, dicatat SEBELUM disaring jenisnya,
	// supaya terbukti apakah server mengirim ulang saat status dibuka
	// berkali-kali oleh orang yang sama. SEMUA jenis ikut dicatat untuk
	// chat status (termasuk `delivered`), plus `*_self` dan laporan
	// tanpa id pesan (n=0). `delivered` chat biasa tidak dicatat agar
	// jejak tidak banjir.
	if chat == chatStatus || v.Type != types.ReceiptTypeDelivered {
		b.catat(fmt.Sprintf("terima %s oleh %s chat=%s n=%d ids=%v",
			v.Type, v.Sender.String(), v.Chat.String(), len(v.MessageIDs), v.MessageIDs))
	}

	status := 0
	switch v.Type {
	case types.ReceiptTypeDelivered:
		status = 2
	case types.ReceiptTypeRead, types.ReceiptTypeReadSelf:
		status = 3
	case types.ReceiptTypePlayed, types.ReceiptTypePlayedSelf:
		status = 3
	default:
		return
	}

	berubah := false
	for _, id := range v.MessageIDs {
		// naikkanStatus hanya menyentuh baris yang statusnya masih
		// lebih rendah, dan melaporkan apakah ada yang berubah:
		// laporan berulang dari banyak anggota grup tidak boleh
		// memicu muat ulang layar.
		if naik, err := b.store.naikkanStatus(chat, string(id), status); err == nil && naik {
			berubah = true
		}
	}

	// Penonton status: tanda terima untuk status KITA datang dengan
	// `Chat` = status@broadcast (bentuk baru) atau JID penontonnya
	// (bentuk lama), sementara `Sender`/`MessageSender` berisi penonton.
	//
	// `ReadSelf`/`PlayedSelf` juga masuk ke sini supaya jejaknya tercatat
	// di `/status`, tetapi TIDAK menambah hitungan "dilihat N×": WhatsApp
	// mengirim dua jenis laporan untuk SATU kali menonton, sehingga orang
	// yang baru membuka sekali akan terbaca "dilihat 2×".
	//
	// Jangan memeriksa `v.Chat.Server` saja: pada laporan status, `Chat`
	// bisa berisi JID penonton sendiri. Yang menentukan cukup
	// `pesanMilikSaya(chatStatus, id)` di dalam — hanya status KITA yang
	// cocok. Jejak `/status` mencatat bentuk mentahnya supaya terbukti
	// apakah server mengirim ulang laporan dari orang yang sama.
	statusBerubah := false
	if v.Type == types.ReceiptTypeRead || v.Type == types.ReceiptTypePlayed ||
		v.Type == types.ReceiptTypeReadSelf || v.Type == types.ReceiptTypePlayedSelf {
		penonton := v.Sender.String()
		if penonton == "" || penonton == chatStatus {
			penonton = v.Chat.String()
		}
		if penonton != "" && penonton != chatStatus && penonton != b.MyJID() {
			for _, id := range v.MessageIDs {
				if b.store.pesanMilikSaya(chatStatus, string(id)) {
					// Laporan yang datang dari perangkat penonton sendiri
					// ("dibaca di HP ini") tidak boleh menambah hitungan:
					// orang yang sama akan muncul dua kali (dari HP dan
					// dari server) sehingga "dilihat 2×" padahal baru
					// sekali membuka.
					b.catat(fmt.Sprintf("status %s oleh %s chat=%s id=%s",
						v.Type, penonton, v.Chat.String(), id))
					if v.Type != types.ReceiptTypeReadSelf && v.Type != types.ReceiptTypePlayedSelf {
						if err := b.store.simpanTandaTerima(
							chatStatus, string(id), penonton, 3,
						); err == nil {
							berubah = true
							statusBerubah = true
						}
					}
				}
			}
		}
	}

	// Di grup, simpan siapa saja yang sudah membaca pesan KITA.
	// `ReadSelf`/`PlayedSelf` adalah perangkat kita sendiri, bukan
	// pembaca lain, jadi tidak dihitung.
	//
	// Status (`status@broadcast`) WAJIB dilewati: laporan penonton status
	// juga datang sebagai receipt `IsGroup` dengan `Chat` =
	// `status@broadcast` (lihat `parseMessageSource` di whatsmeow), jadi
	// tanpa pemeriksaan ini satu kali menonton tercatat DUA kali dan
	// hitungan "dilihat N×" jadi dobel.
	grup := v.IsGroup
	if grup && chat != chatStatus && v.Sender.String() != "" &&
		(v.Type == types.ReceiptTypeRead || v.Type == types.ReceiptTypePlayed) {
		for _, id := range v.MessageIDs {
			if b.store.pesanMilikSaya(chat, string(id)) {
				if err := b.store.simpanTandaTerima(
					chat, string(id), v.Sender.String(), status,
				); err == nil {
					berubah = true
				}
			}
		}
	}

	// JID pada kejadian status bisa JID penonton, bukan
	// status@broadcast. Tanpa cabang ini tab Status (dan lembar
	// "dilihat N×" yang terbuka) tidak pernah menyegarkan diri walau
	// penonton baru sudah tercatat di basis data.
	if statusBerubah {
		b.emitUpdate(chatStatus)
	}
	if berubah && !statusBerubah {
		b.emitUpdate(chat)
	}
}

// tanganiKontak menyimpan perubahan buku alamat.
func (b *Bridge) tanganiKontak(v *events.Contact) {
	jid := v.JID.String()
	if v.Action == nil {
		// Kontak dihapus: namanya dibiarkan, hanya penanda
		// kustom yang dilepas. Baris tidak dihapus supaya nama
		// lama tidak hilang dari riwayat.
		return
	}
	nama := v.Action.GetFullName()
	if nama == "" {
		nama = v.Action.GetFirstName()
	}
	_ = b.store.simpanKontak(Kontak{JID: jid, Nama: nama})
}

// tanganiInfoGrup menyimpan perubahan nama/deskripsi/anggota grup.
func (b *Bridge) tanganiInfoGrup(v *events.GroupInfo) {
	jid := v.JID.String()

	if v.Name != nil && v.Name.Name != "" {
		_ = b.store.simpanChat(jid, v.Name.Name, "", 0)
	}
	if v.Topic != nil {
		_ = b.store.setTentangChat(jid, v.Topic.Topic)
	}
	// Kejadian ini tidak membawa daftar anggota lengkap, hanya
	// siapa yang masuk/keluar/dinaikkan. Daftar penuhnya diambil
	// ulang lewat GetGroupInfo saat layar info grup dibuka.
	if len(v.Join) > 0 || len(v.Leave) > 0 || len(v.Promote) > 0 || len(v.Demote) > 0 {
		b.simpanSistemGrup(v)
		go func() {
			if err := b.MuatInfoGrup(jid); err != nil {
				b.catatGalat("muat info grup: " + err.Error())
			}
		}()
	}
	b.emitUpdate(jid)
}

// sebutUser mengembalikan nama yang layak ditampilkan untuk satu JID,
// jatuh ke nomor telepon kalau namanya belum dikenal.
func (b *Bridge) sebutUser(jid string) string {
	if n := b.namaTerbaik(jid); n != "" {
		return n
	}
	if j, err := types.ParseJID(jid); err == nil && j.User != "" {
		return "+" + j.User
	}
	return "Seseorang"
}

// simpanSistemGrup mencatat kejadian grup (anggota masuk/keluar,
// naik/turun admin) sebagai pesan sistem supaya percakapan punya
// jejaknya, seperti WhatsApp. Aktornya dipakai kalau ada: "Budi
// menambahkan Andi" lebih jelas daripada "Andi bergabung".
//
// ID-nya turunan dari waktu+aksi+orang sehingga event yang diputar
// ulang tidak menghasilkan baris kembar (simpanPesan mengabaikan
// bentrokan untuk pesan biasa).
func (b *Bridge) simpanSistemGrup(v *events.GroupInfo) {
	chat := v.JID.String()
	ms := v.Timestamp.UnixMilli()
	if ms <= 0 {
		ms = time.Now().UnixMilli()
	}
	aktor := ""
	if v.Sender != nil {
		aktor = v.Sender.String()
		if v.SenderPN != nil {
			aktor = v.SenderPN.String()
		}
		aktor = b.sebutUser(aktor)
	}
	ada := false
	simpan := func(aksi string, orang types.JID, teks string) {
		id := fmt.Sprintf("sys-%d-%s-%s", ms, aksi, orang.String())
		if _, err := b.store.simpanPesan(Pesan{
			ChatJID: chat, ID: id, Waktu: ms, Jenis: "sistem", Teks: teks,
		}, false); err != nil {
			b.catatGalat("simpan pesan sistem: " + err.Error())
			return
		}
		ada = true
	}
	for _, j := range v.Join {
		teks := b.sebutUser(j.String()) + " bergabung"
		if aktor != "" {
			teks = aktor + " menambahkan " + b.sebutUser(j.String())
		}
		simpan("join", j, teks)
	}
	for _, j := range v.Leave {
		teks := b.sebutUser(j.String()) + " keluar"
		if aktor != "" {
			teks = aktor + " mengeluarkan " + b.sebutUser(j.String())
		}
		simpan("leave", j, teks)
	}
	for _, j := range v.Promote {
		teks := b.sebutUser(j.String()) + " jadi admin"
		if aktor != "" {
			teks = aktor + " menjadikan " + b.sebutUser(j.String()) + " admin"
		}
		simpan("naik", j, teks)
	}
	for _, j := range v.Demote {
		teks := b.sebutUser(j.String()) + " tidak lagi admin"
		if aktor != "" {
			teks = aktor + " memberhentikan " + b.sebutUser(j.String()) + " sebagai admin"
		}
		simpan("turun", j, teks)
	}
	if ada {
		b.perbaruiCuplikan(chat)
	}
}

// simpanAnggotaGrup mengganti daftar anggota satu grup.
func (b *Bridge) simpanAnggotaGrup(chat string, peserta []types.GroupParticipant) {
	anggota := make([]AnggotaGrup, 0, len(peserta))
	for _, p := range peserta {
		jid := p.JID.String()
		if p.PhoneNumber.Server != "" {
			jid = p.PhoneNumber.String()
		}

		// Nama bisa datang dari dua arah: nama yang sudah dikenal
		// lewat pesan, atau buku alamat. Pesan di grup sering
		// dikirim dengan JID LID, sedangkan daftar anggota memakai
		// nomor telepon, jadi namanya dicari lewat kedua bentuk itu.
		//
		// `p.DisplayName` SENGAJA TIDAK DIPAKAI. Menurut dokumentasi
		// whatsmeow ia hanya ada "for anonymous users in announcement
		// groups" dan isinya nomor telepon yang disamarkan
		// ("+62∙∙∙∙∙∙∙∙∙23"), bukan nama orang. Dulu di sini ia
		// diutamakan: setiap kali info grup dimuat, nama asli di buku
		// alamat tertimpa deretan titik — dan itu berulang, sehingga
		// makin lama makin banyak nama yang hilang. Nama samar tetap
		// disimpan di daftar anggota kalau memang tidak ada sumber
		// lain, tapi tidak pernah masuk ke buku alamat.
		lid := ""
		if p.LID.Server != "" {
			lid = p.LID.String()
		}
		nama := b.namaLintasJID(jid)
		if nama == "" && lid != "" {
			nama = b.namaLintasJID(lid)
		}
		if nama == "" {
			// Terakhir: telusuri pasangan nomor↔LID ke dua arah.
			// Inilah yang menyambungkan nama dari pesan (menempel
			// di LID) ke baris anggota (memakai nomor telepon),
			// dan sebaliknya untuk anggota yang hanya dikenal
			// lewat nomornya.
			nama = b.namaTerbaik(jid)
		}
		// Nama samar hanya dipakai kalau TIDAK ADA sumber lain —
		// dan hanya untuk tampilan daftar anggota, tidak masuk buku
		// alamat (lihat penyimpanan di bawah).
		samar := nama == ""
		if samar {
			nama = p.DisplayName
		}

		anggota = append(anggota, AnggotaGrup{
			JID:   jid,
			Nama:  nama,
			Admin: p.IsAdmin || p.IsSuperAdmin,
		})

		// Nama dari daftar anggota juga mengisi buku alamat:
		// inilah sumber nama paling andal untuk grup, karena
		// anggotanya sering belum pernah mengirim pesan pribadi.
		//
		// Nama disimpan pada KEDUA bentuk JID (nomor telepon dan
		// LID). Pesan grup menempelkan nama pada LID, sedangkan
		// daftar anggota memakai nomor telepon; kalau hanya salah
		// satu yang diisi, salah satu tampilan tetap tanpa nama.
		//
		// Nama SAMAR tidak pernah disimpan: menuliskan
		// "+62∙∙∙∙∙∙∙∙∙23" ke buku alamat akan menimpa nama asli
		// yang mungkin sudah dikenal dari pesan, dan itu berulang
		// setiap info grup dimuat.
		if nama != "" && !samar && !namaTersamar(nama) {
			_ = b.store.simpanKontak(Kontak{JID: jid, Nama: nama})
			if lid != "" && lid != jid {
				_ = b.store.simpanKontak(Kontak{JID: lid, Nama: nama})
			}
		}
	}
	_ = b.store.simpanAnggota(chat, anggota)

	// Anggota yang masih tanpa nama ditanyakan ke server di latar.
	// Server mengembalikan pasangan LID↔nomor, dan nama yang sudah
	// dikenal menempel pada LID — itulah penyambung terakhir untuk
	// anggota yang belum pernah mengirim pesan.
	if b.adaTanpaNama(anggota) {
		go b.lengkapiNamaLewatServer(chat, peserta)
	}
}

// adaTanpaNama melaporkan apakah masih ada anggota tanpa nama.
func (b *Bridge) adaTanpaNama(anggota []AnggotaGrup) bool {
	for _, a := range anggota {
		if a.Nama == "" {
			return true
		}
	}
	return false
}

// lengkapiNamaLewatServer menanyakan info pengguna ke server untuk
// anggota grup yang namanya belum dikenal, lalu menyebarkan nama
// yang ditemukan ke kedua bentuk JID.
//
// Dijalankan di latar: daftar anggota sudah tampil lebih dulu, dan
// kegagalan di sini tidak boleh menahan layar info grup.
func (b *Bridge) lengkapiNamaLewatServer(chat string, peserta []types.GroupParticipant) {
	// Penjaga: fungsi ini bisa memicu MuatInfoGrup, yang pada
	// gilirannya memanggil simpanAnggotaGrup lagi. Tanpa penjaga,
	// grup yang anggotanya tetap tanpa nama akan ditanyakan ke
	// server tanpa henti.
	b.lengkapMu.Lock()
	if b.lengkap == nil {
		b.lengkap = make(map[string]bool)
	}
	if b.lengkap[chat] {
		b.lengkapMu.Unlock()
		return
	}
	b.lengkap[chat] = true
	b.lengkapMu.Unlock()
	defer func() {
		b.lengkapMu.Lock()
		delete(b.lengkap, chat)
		b.lengkapMu.Unlock()
	}()

	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return
	}
	daftar := make([]types.JID, 0, len(peserta))
	for _, p := range peserta {
		if p.PhoneNumber.Server != "" {
			daftar = append(daftar, p.PhoneNumber.ToNonAD())
		} else if p.JID.Server == types.DefaultUserServer {
			daftar = append(daftar, p.JID.ToNonAD())
		}
	}
	if len(daftar) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	info, err := c.GetUserInfo(ctx, daftar)
	if err != nil {
		b.catatGalat("info pengguna untuk anggota grup: " + err.Error())
		return
	}

	ubah := false
	for jid, u := range info {
		if u.LID.IsEmpty() {
			continue
		}
		// Nama yang dikenal menempel di LID; pindahkan ke nomor
		// telepon lewat pasangan yang baru saja diberikan server.
		// Pencarian memakai namaTerbaik supaya arah sebaliknya
		// (nomor -> LID) juga ikut terpakai.
		if nama := b.namaTerbaik(u.LID.String()); nama != "" {
			if err := b.store.simpanKontak(Kontak{JID: jid.String(), Nama: nama}); err == nil {
				ubah = true
			}
		}
		if u.LID.String() != jid.String() {
			if nama := b.namaTerbaik(jid.String()); nama != "" {
				_ = b.store.simpanKontak(Kontak{JID: u.LID.String(), Nama: nama})
			}
		}
	}
	if ubah {
		// Muat ulang daftar anggota supaya namanya ikut tampil.
		if err := b.MuatInfoGrup(chat); err != nil {
			b.catatGalat("muat ulang info grup: " + err.Error())
		}
		b.emitUpdate(chat)
	}
}

// namaLintasJID mencari nama tampilan satu JID dari semua sumber
// lokal: buku alamat, lalu nama yang pernah menempel di pesan.
//
// Pencocokan memakai kunciKontak, jadi JID berperangkat
// (`1041:63@lid`) dan bentuk tanpa akhiran dianggap orang yang sama.
func (b *Bridge) namaLintasJID(jid string) string {
	if b.store != nil {
		if nama := b.store.namaKontak(jid); nama != "" {
			return nama
		}
		if nama := b.store.namaPesanUntuk(kunciKontak(jid)); nama != "" {
			return nama
		}
	}
	return b.namaDariStoreWA(jid)
}

// namaDariStoreWA mencari nama di basis data whatsmeow sendiri.
//
// whatsmeow menyimpan push name dan nama buku alamat per JID di
// tabelnya sendiri (terpisah dari tabel `kontak` milik WhatsPett).
// Untuk anggota grup yang belum pernah mengirim pesan, inilah
// satu-satunya tempat nama mereka bisa tersimpan.
func (b *Bridge) namaDariStoreWA(jid string) string {
	c := b.klien()
	if c == nil || c.Store == nil || c.Store.Contacts == nil {
		return ""
	}
	j, err := types.ParseJID(jid)
	if err != nil || j.User == "" {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	info, err := c.Store.Contacts.GetContact(ctx, j.ToNonAD())
	if err != nil {
		return ""
	}
	// Nama buku alamat lebih diutamakan daripada push name: itulah
	// nama yang dipilih pemilik akun sendiri.
	if info.FullName != "" {
		return info.FullName
	}
	if info.FirstName != "" {
		return info.FirstName
	}
	if info.PushName != "" && info.PushName != "-" {
		return info.PushName
	}
	if info.BusinessName != "" {
		return info.BusinessName
	}
	return ""
}

// namaLewatLID mencari nama untuk JID NOMOR TELEPON dengan menelusuri
// pasangan nomor↔LID yang disimpan whatsmeow.
//
// Ini penyambung yang hilang: pesan di grup dikirim dengan JID LID,
// jadi nama pengirim menempel di sana, sedangkan daftar anggota grup
// memakai nomor telepon. Tanpa penelusuran ini, daftar anggota hanya
// berisi deretan nomor meski namanya sudah dikenal.
//
// Gagal-menelusuri bukan galat: kalau pasangannya belum diketahui,
// hasilnya string kosong dan pemanggil memakai sumber lain.
func (b *Bridge) namaLewatLID(jid string) string {
	if b.cont == nil || b.cont.LIDMap == nil {
		return ""
	}
	pn, err := types.ParseJID(jid)
	if err != nil || pn.Server != types.DefaultUserServer {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	lid, err := b.cont.LIDMap.GetLIDForPN(ctx, pn.ToNonAD())
	if err != nil || lid.IsEmpty() {
		return ""
	}
	return b.namaLintasJID(lid.String())
}

// namaLewatPN adalah kebalikan namaLewatLID: untuk JID LID, ia
// mencari nomor telepon pasangannya lalu nama yang menempel di sana.
//
// Daftar blokir dari server kadang hanya membawa LID (tanpa nomor
// telepon), sedangkan nama yang dikenal sering tersimpan pada bentuk
// nomor. Tanpa penelusuran ini, daftar blokir hanya berisi deretan
// angka LID meski orangnya sudah dikenal.
func (b *Bridge) namaLewatPN(jid string) string {
	if b.cont == nil || b.cont.LIDMap == nil {
		return ""
	}
	lid, err := types.ParseJID(jid)
	if err != nil || lid.Server != types.HiddenUserServer {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	pn, err := b.cont.LIDMap.GetPNForLID(ctx, lid.ToNonAD())
	if err != nil || pn.IsEmpty() {
		return ""
	}
	return b.namaLintasJID(pn.String())
}

// namaTerbaik mencari nama dari semua sumber lokal, menelusuri
// pasangan nomor↔LID ke DUA arah.
//
// Dipakai tempat yang tidak punya petunjuk bentuk JID mana yang
// menyimpan nama (mis. daftar blokir dan daftar anggota grup).
func (b *Bridge) namaTerbaik(jid string) string {
	if nama := b.namaLintasJID(jid); nama != "" {
		return nama
	}
	if nama := b.namaLewatLID(jid); nama != "" {
		return nama
	}
	return b.namaLewatPN(jid)
}

// lengkapiNamaChat mengisi nama percakapan yang masih kosong.
//
// Daftar chat bisa memuat baris tanpa nama (riwayat yang diserap
// sebelum nama grup tiba, atau newsletter yang namanya belum
// tersimpan). Tanpa ini, daftar chat menampilkan angka JID mentah.
//
// Dijalankan di latar dan tidak pernah menimpa nama kustom.
func (b *Bridge) lengkapiNamaChat() {
	if b.store == nil {
		return
	}
	// Penjaga: ListChats dipanggil berulang oleh UI, dan tiap
	// panggilan bisa memicu fungsi ini lagi selagi yang pertama
	// masih menunggu jawaban server.
	b.lengkapMu.Lock()
	if b.lengkap == nil {
		b.lengkap = make(map[string]bool)
	}
	if b.lengkap["#chat"] {
		b.lengkapMu.Unlock()
		return
	}
	b.lengkap["#chat"] = true
	b.lengkapMu.Unlock()
	defer func() {
		b.lengkapMu.Lock()
		delete(b.lengkap, "#chat")
		b.lengkapMu.Unlock()
	}()

	kosong, err := b.store.chatTanpaNama()
	if err != nil || len(kosong) == 0 {
		return
	}
	c := b.klien()

	for _, jid := range kosong {
		// Grup yang sudah pernah ditanya dan tetap tanpa nama
		// (mis. sudah bukan anggota) tidak ditanya lagi sampai
		// jeda lewat. Tanpa ini, setiap muat daftar chat
		// mengirim permintaan ke server untuk grup yang sama.
		if !b.bolehTanyaNama(jid) {
			continue
		}
		nama := ""
		switch {
		case strings.HasSuffix(jid, "@g.us"):
			// Nama grup hanya bisa didapat dari server.
			if c != nil && c.IsLoggedIn() {
				if j, err := types.ParseJID(jid); err == nil {
					ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
					info, err := c.GetGroupInfo(ctx, j)
					cancel()
					if err == nil && info != nil {
						nama = info.Name
					}
				}
			}
		case strings.HasSuffix(jid, "@newsletter"):
			// Nama saluran tidak bisa diambil (lihat batas di
			// README); lewati tanpa galat.
		default:
			nama = b.namaTerbaik(jid)
		}
		if nama == "" {
			continue
		}
		if err := b.store.setNamaChat(jid, nama); err == nil {
			b.emitUpdate(jid)
		}
	}
}

// bolehTanyaNama membatasi seberapa sering satu percakapan
// ditanyakan ke server. Percakapan yang tetap tanpa nama setelah
// ditanya (mis. sudah bukan anggota grup) tidak ditanya lagi
// selama satu jam.
func (b *Bridge) bolehTanyaNama(jid string) bool {
	b.tanyaMu.Lock()
	defer b.tanyaMu.Unlock()
	if b.tanya == nil {
		b.tanya = make(map[string]time.Time)
	}
	if t, ada := b.tanya[jid]; ada && time.Since(t) < time.Hour {
		return false
	}
	b.tanya[jid] = time.Now()
	return true
}

// tanganiBlokir menandai kontak yang diblokir/dibuka.
func (b *Bridge) tanganiBlokir(v *events.Blocklist) {
	for _, c := range v.Changes {
		blokir := c.Action == events.BlocklistChangeActionBlock
		jid := c.JID.String()
		_ = b.store.setBlokirKontak(jid, blokir)
		b.emitUpdate(jid)
	}
}

// tanganiPollPesan menyimpan polling baru dan suara polling yang
// masuk. Mengembalikan true kalau pesannya sudah ditangani di sini.
//
// Suara polling dikirim sebagai pesan TERENKRIPSI terpisah
// (PollUpdateMessage); isinya baru bisa dibaca setelah didekripsi
// dengan kunci khusus polling, jadi jalur ini perlu klien aktif.
func (b *Bridge) tanganiPollPesan(v *events.Message) bool {
	chat := v.Info.Chat.String()
	m := v.Message

	// --- Polling baru -----------------------------------------
	if p := m.GetPollCreationMessage(); p != nil {
		b.simpanPollBaru(chat, string(v.Info.ID), p)
		return true
	}
	if p := m.GetPollCreationMessageV2(); p != nil {
		b.simpanPollBaru(chat, string(v.Info.ID), p)
		return true
	}
	if p := m.GetPollCreationMessageV3(); p != nil {
		b.simpanPollBaru(chat, string(v.Info.ID), p)
		return true
	}
	if p := m.GetPollCreationMessageV5(); p != nil {
		b.simpanPollBaru(chat, string(v.Info.ID), p)
		return true
	}
	if p := m.GetPollCreationMessageV6(); p != nil {
		b.simpanPollBaru(chat, string(v.Info.ID), p)
		return true
	}

	// --- Suara polling ----------------------------------------
	if m.GetPollUpdateMessage() == nil {
		return false
	}

	c := b.klien()
	if c == nil {
		return true
	}
	vote, err := c.DecryptPollVote(context.Background(), v)
	if err != nil {
		b.catat("suara polling tidak bisa dibuka: " + pesanGalat(err))
		return true
	}

	// `SelectedOptions` berisi HASH tiap pilihan, bukan teksnya.
	// Untuk mencocokkan kembali ke indeks, tiap teks pilihan
	// di-hash dengan SHA-256 dan dibandingkan.
	pollID := m.GetPollUpdateMessage().GetPollCreationMessageKey().GetID()
	poll, err := b.store.pollUntuk(chat)
	if err != nil || poll[pollID] == nil {
		return true
	}
	p := poll[pollID]

	var indeks []int
	for _, hash := range vote.GetSelectedOptions() {
		for i, teks := range p.Pilihan {
			ringkas := sha256.Sum256([]byte(teks))
			if hmac.Equal(ringkas[:], hash) {
				indeks = append(indeks, i)
				break
			}
		}
	}

	// Hash yang tidak cocok dengan pilihan yang tersimpan berarti
	// data kita tentang pertanyaan polling tidak lengkap. Jangan
	// diperlakukan sebagai "suara dicabut" — `simpanPollSuara`
	// dengan daftar kosong MENGHAPUS suara orang.
	if len(vote.GetSelectedOptions()) > 0 && len(indeks) != len(vote.GetSelectedOptions()) {
		b.catat(fmt.Sprintf("suara polling %s: %d dari %d pilihan tidak dikenal, diabaikan",
			pollID, len(vote.GetSelectedOptions())-len(indeks), len(vote.GetSelectedOptions())))
		return true
	}

	if err := b.store.simpanPollSuara(chat, pollID, v.Info.Sender.String(), indeks); err != nil {
		b.catatGalat("simpan suara polling: " + pesanGalat(err))
		return true
	}
	b.emitUpdate(chat)
	return true
}

// simpanPollBaru mencatat pertanyaan polling yang baru masuk.
func (b *Bridge) simpanPollBaru(chat, id string, p *waE2E.PollCreationMessage) {
	pilihan := make([]string, 0, len(p.GetOptions()))
	for _, o := range p.GetOptions() {
		pilihan = append(pilihan, o.GetOptionName())
	}
	_ = b.store.simpanPoll(chat, id, Poll{
		Nama:       p.GetName(),
		Pilihan:    pilihan,
		BisaBanyak: p.GetSelectableOptionsCount() > 1,
	})
	b.emitUpdate(chat)
}

// jidNomor mengubah JID jadi nomor telepon tanpa akhiran server.
func jidNomor(j types.JID) string {
	if j.Server == types.DefaultUserServer || j.Server == types.HiddenUserServer {
		return j.User
	}
	return j.String()
}

// apakahGrup melaporkan apakah sebuah JID adalah grup.
func apakahGrup(jid string) bool {
	return strings.HasSuffix(jid, "@g.us")
}
