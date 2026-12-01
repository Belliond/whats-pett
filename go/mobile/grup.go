// =========================================================
//  WhatsPett — grup, profil, kontak, blokir, polling, saluran
//
//  Semua fungsi di berkas ini adalah "permukaan" tambahan di atas
//  whatsmeow. Tidak satu pun menyentuh logika tahan-tarik atau
//  sekali-lihat; pesan yang dikirim lewat sini disimpan sebagai
//  pesan biasa.
// =========================================================

package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/appstate"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

// ---------------------------------------------------------
//  Info grup
// ---------------------------------------------------------

// InfoGrup adalah bentuk yang dipakai UI untuk layar info grup.
type InfoGrup struct {
	JID         string        `json:"jid"`
	Nama        string        `json:"nama"`
	Deskripsi   string        `json:"deskripsi,omitempty"`
	Pemilik     string        `json:"pemilik,omitempty"`
	Dibuat      int64         `json:"dibuat,omitempty"`
	HanyaAdmin  bool          `json:"hanyaAdmin"`
	Terkunci    bool          `json:"terkunci"`
	Anggota     []AnggotaGrup `json:"anggota"`
	Jumlah      int           `json:"jumlah"`
	Tautan      string        `json:"tautan,omitempty"`
	SayaAdmin   bool          `json:"sayaAdmin"`
	SayaPemilik bool          `json:"sayaPemilik"`
}

// MuatInfoGrup mengambil info grup dari server dan menyimpannya.
//
// Dipanggil saat layar info grup dibuka, dan juga dari kejadian
// perubahan grup (lihat kejadian.go).
func (b *Bridge) MuatInfoGrup(jid string) error {
	c, tujuan, err := b.siapkanKirim(jid)
	if err != nil {
		return err
	}
	info, err := c.GetGroupInfo(context.Background(), tujuan)
	if err != nil {
		return err
	}
	b.simpanInfoGrup(info)
	b.emitUpdate(jid)
	return nil
}

// simpanInfoGrup menyimpan info grup ke basis data.
func (b *Bridge) simpanInfoGrup(info *types.GroupInfo) {
	if info == nil {
		return
	}
	jid := info.JID.String()
	_ = b.store.simpanChat(jid, info.Name, "", 0)
	_ = b.store.setTentangChat(jid, info.Topic)
	b.simpanAnggotaGrup(jid, info.Participants)
}

// DaftarTagGrup mengembalikan anggota grup untuk saran "@sebutan".
//
// Dibaca dari basis data saja supaya saran muncul seketika (tanpa
// menunggu jaringan). Kalau basis data belum pernah terisi, daftar
// ditarik sekali dari server lalu dibaca ulang.
func (b *Bridge) DaftarTagGrup(chat string) (string, error) {
	if b.store == nil {
		return "[]", nil
	}
	anggota, err := b.store.daftarAnggota(chat)
	if err != nil {
		return "", err
	}
	if len(anggota) == 0 {
		if c := b.klien(); c != nil && c.IsLoggedIn() {
			if tujuan, err := types.ParseJID(chat); err == nil {
				if info, err := c.GetGroupInfo(context.Background(), tujuan); err == nil {
					b.simpanAnggotaGrup(chat, info.Participants)
					anggota, _ = b.store.daftarAnggota(chat)
				}
			}
		}
	}
	saya := b.MyJID()
	for i := range anggota {
		anggota[i].DariSaya = samaJID(anggota[i].JID, saya)
	}
	return jadian(anggota)
}

// InfoGrupJSON mengembalikan info grup dalam bentuk JSON untuk UI.
func (b *Bridge) InfoGrupJSON(jid string) (string, error) {
	c, tujuan, err := b.siapkanKirim(jid)
	if err != nil {
		return "", err
	}

	out := InfoGrup{JID: jid}

	// Info dari server; kalau gagal (mis. sedang offline) kita
	// tetap tampilkan data lokal supaya layar tidak kosong.
	info, errServer := c.GetGroupInfo(context.Background(), tujuan)
	if errServer == nil {
		b.simpanInfoGrup(info)
		out.Nama = info.Name
		out.Deskripsi = info.Topic
		out.Pemilik = info.OwnerJID.String()
		out.Dibuat = info.GroupCreated.UnixMilli()
		out.HanyaAdmin = info.IsAnnounce
		out.Terkunci = info.IsLocked
		out.Jumlah = info.ParticipantCount

		saya := b.MyJID()
		for _, p := range info.Participants {
			jidP := p.JID.String()
			if p.PhoneNumber.Server != "" {
				jidP = p.PhoneNumber.String()
			}
			if samaJID(jidP, saya) || samaJID(p.JID.String(), saya) {
				out.SayaAdmin = p.IsAdmin || p.IsSuperAdmin
				out.SayaPemilik = p.IsSuperAdmin
			}
		}
	} else {
		out.Nama = b.namaChatLokal(jid)
		// Jangan telan galatnya diam-diam: tanpa catatan ini,
		// grup yang tidak dijawab server tampak sama dengan grup
		// kosong, dan tidak ada cara mengetahui penyebabnya.
		b.catat("info grup " + jid + " gagal: " + errServer.Error())
	}

	anggota, err := b.store.daftarAnggota(jid)
	if err != nil {
		return "", err
	}
	saya := b.MyJID()
	for i := range anggota {
		anggota[i].DariSaya = samaJID(anggota[i].JID, saya)
	}
	out.Anggota = anggota
	if out.Jumlah == 0 {
		out.Jumlah = len(anggota)
	}

	// Tautan undangan hanya bisa diminta admin; kegagalan di sini
	// tidak boleh menggagalkan seluruh layar info.
	if tautan, err := c.GetGroupInviteLink(context.Background(), tujuan, false); err == nil {
		out.Tautan = tautan
	}

	return jadian(out)
}

// namaChatLokal mengembalikan nama percakapan dari basis data.
func (b *Bridge) namaChatLokal(jid string) string {
	cs, err := b.store.daftarChat()
	if err != nil {
		return ""
	}
	for _, c := range cs {
		if c.JID == jid {
			return c.Nama
		}
	}
	return ""
}

// samaJID membandingkan dua JID dengan mengabaikan akhiran
// perangkat (:79) dan server LID/PN.
func samaJID(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	potong := func(s string) string {
		if i := strings.IndexByte(s, '@'); i >= 0 {
			s = s[:i]
		}
		if i := strings.IndexByte(s, ':'); i >= 0 {
			s = s[:i]
		}
		if i := strings.IndexByte(s, '.'); i >= 0 {
			s = s[:i]
		}
		return s
	}
	return potong(a) == potong(b)
}

// BuatGrup membuat grup baru.
func (b *Bridge) BuatGrup(nama string, pesertaJSON string) (string, error) {
	if strings.TrimSpace(nama) == "" {
		return "", errors.New("nama grup harus diisi")
	}
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return "", errors.New("belum tertaut")
	}

	nama = strings.TrimSpace(nama)
	if len([]rune(nama)) > 25 {
		return "", errors.New("nama grup maksimal 25 karakter")
	}

	peserta, err := uraiDaftarJID(pesertaJSON)
	if err != nil {
		return "", err
	}
	if len(peserta) == 0 {
		return "", errors.New("pilih minimal satu anggota")
	}

	info, err := c.CreateGroup(context.Background(), whatsmeow.ReqCreateGroup{
		Name:         nama,
		Participants: peserta,
	})
	if err != nil {
		return "", err
	}
	b.simpanInfoGrup(info)
	b.emitUpdate(info.JID.String())
	return info.JID.String(), nil
}

// uraiDaftarJID membaca array JSON berisi JID atau nomor telepon.
func uraiDaftarJID(s string) ([]types.JID, error) {
	var mentah []string
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	if err := json.Unmarshal([]byte(s), &mentah); err != nil {
		return nil, fmt.Errorf("daftar peserta tidak sah: %w", err)
	}

	out := make([]types.JID, 0, len(mentah))
	for _, m := range mentah {
		j, err := jidDariNomor(m)
		if err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, nil
}

// jidDariNomor menerima "6281234", "+6281234", atau JID penuh.
func jidDariNomor(s string) (types.JID, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return types.EmptyJID, errors.New("nomor kosong")
	}
	if strings.Contains(s, "@") {
		return types.ParseJID(s)
	}
	s = strings.TrimPrefix(s, "+")
	// Nomor Indonesia sering ditulis 08xx; WhatsApp memakai 628xx.
	if strings.HasPrefix(s, "0") {
		s = "62" + s[1:]
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return types.EmptyJID, fmt.Errorf("nomor tidak sah: %q", s)
		}
	}
	return types.NewJID(s, types.DefaultUserServer), nil
}

// UbahPesertaGrup menambah/mengeluarkan/menaikkan/menurunkan
// anggota grup.
//
//	aksi: tambah | keluarkan | naikkan | turunkan
func (b *Bridge) UbahPesertaGrup(jid string, aksi string, pesertaJSON string) error {
	c, tujuan, err := b.siapkanKirim(jid)
	if err != nil {
		return err
	}
	peserta, err := uraiDaftarJID(pesertaJSON)
	if err != nil {
		return err
	}
	if len(peserta) == 0 {
		return errors.New("tidak ada anggota yang dipilih")
	}

	var ubah whatsmeow.ParticipantChange
	switch aksi {
	case "tambah":
		ubah = whatsmeow.ParticipantChangeAdd
	case "keluarkan":
		ubah = whatsmeow.ParticipantChangeRemove
	case "naikkan":
		ubah = whatsmeow.ParticipantChangePromote
	case "turunkan":
		ubah = whatsmeow.ParticipantChangeDemote
	default:
		return fmt.Errorf("aksi tidak dikenal: %q", aksi)
	}

	hasil, err := c.UpdateGroupParticipants(context.Background(), tujuan, peserta, ubah)
	if err != nil {
		return err
	}
	// Peserta yang gagal ditambahkan dilaporkan apa adanya.
	for _, h := range hasil {
		if h.Error != 0 {
			b.catat(fmt.Sprintf("grup %s: peserta %s gagal (kode %d)",
				jid, h.JID, h.Error))
		}
	}

	if err := b.MuatInfoGrup(jid); err != nil {
		b.catatGalat("muat info grup setelah ubah peserta: " + err.Error())
	}
	return nil
}

// UbahGrup mengubah pengaturan grup.
//
//	apa: nama | deskripsi | hanya-admin | terkunci
func (b *Bridge) UbahGrup(jid string, apa string, nilai string) error {
	c, tujuan, err := b.siapkanKirim(jid)
	if err != nil {
		return err
	}
	ctx := context.Background()

	switch apa {
	case "nama":
		if strings.TrimSpace(nilai) == "" {
			return errors.New("nama grup tidak boleh kosong")
		}
		if len([]rune(nilai)) > 25 {
			return errors.New("nama grup maksimal 25 karakter")
		}
		if err := c.SetGroupName(ctx, tujuan, nilai); err != nil {
			return err
		}
		_ = b.store.simpanChat(jid, nilai, "", 0)
	case "deskripsi":
		if err := c.SetGroupDescription(ctx, tujuan, nilai); err != nil {
			return err
		}
		_ = b.store.setTentangChat(jid, nilai)
	case "hanya-admin":
		if err := c.SetGroupAnnounce(ctx, tujuan, nilai == "1"); err != nil {
			return err
		}
	case "terkunci":
		if err := c.SetGroupLocked(ctx, tujuan, nilai == "1"); err != nil {
			return err
		}
	default:
		return fmt.Errorf("pengaturan tidak dikenal: %q", apa)
	}

	b.emitUpdate(jid)
	return nil
}

// SetFotoGrup memasang foto grup dari berkas di perangkat.
func (b *Bridge) SetFotoGrup(jid string, berkas string) (string, error) {
	c, tujuan, err := b.siapkanKirim(jid)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(berkas)
	if err != nil {
		return "", fmt.Errorf("gagal membaca berkas: %w", err)
	}
	id, err := c.SetGroupPhoto(context.Background(), tujuan, data)
	if err != nil {
		return "", err
	}
	b.emitUpdate(jid)
	return id, nil
}

// MintaGabung adalah satu permintaan bergabung ke grup.
type MintaGabung struct {
	JID   string `json:"jid"`
	Nama  string `json:"nama,omitempty"`
	Waktu int64  `json:"waktu,omitempty"`
}

// MintaGabungJSON mengembalikan daftar orang yang menunggu persetujuan
// untuk masuk ke grup. Hanya admin yang bisa melihat/menyetujui.
func (b *Bridge) MintaGabungJSON(jid string) (string, error) {
	c, tujuan, err := b.siapkanKirim(jid)
	if err != nil {
		return "", err
	}
	daftar, err := c.GetGroupRequestParticipants(context.Background(), tujuan)
	if err != nil {
		return "", err
	}
	out := make([]MintaGabung, 0, len(daftar))
	for _, p := range daftar {
		out = append(out, MintaGabung{
			JID:   p.JID.String(),
			Nama:  b.namaTerbaik(p.JID.String()),
			Waktu: p.RequestedAt.UnixMilli(),
		})
	}
	return jadian(out)
}

// PutuskanGabung menyetujui atau menolak permintaan bergabung.
func (b *Bridge) PutuskanGabung(jid string, pesertaJSON string, setuju bool) error {
	c, tujuan, err := b.siapkanKirim(jid)
	if err != nil {
		return err
	}
	peserta, err := uraiDaftarJID(pesertaJSON)
	if err != nil {
		return err
	}
	if len(peserta) == 0 {
		return errors.New("tidak ada permintaan yang dipilih")
	}
	aksi := whatsmeow.ParticipantChangeReject
	if setuju {
		aksi = whatsmeow.ParticipantChangeApprove
	}
	if _, err := c.UpdateGroupRequestParticipants(context.Background(), tujuan, peserta, aksi); err != nil {
		return err
	}
	if setuju {
		if err := b.MuatInfoGrup(jid); err != nil {
			b.catatGalat("muat info grup setelah setujui gabung: " + err.Error())
		}
	}
	b.emitUpdate(jid)
	return nil
}

// TautanGrup mengambil (atau membuat ulang) tautan undangan grup.
func (b *Bridge) TautanGrup(jid string, buatUlang bool) (string, error) {
	c, tujuan, err := b.siapkanKirim(jid)
	if err != nil {
		return "", err
	}
	return c.GetGroupInviteLink(context.Background(), tujuan, buatUlang)
}

// GabungGrup lewat tautan undangan.
func (b *Bridge) GabungGrup(tautan string) (string, error) {
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return "", errors.New("belum tertaut")
	}
	// Terima tautan penuh maupun kodenya saja.
	kode := strings.TrimSpace(tautan)
	if i := strings.LastIndexByte(kode, '/'); i >= 0 {
		kode = kode[i+1:]
	}
	if kode == "" {
		return "", errors.New("tautan undangan kosong")
	}

	jid, err := c.JoinGroupWithLink(context.Background(), kode)
	if err != nil {
		return "", galatGabungGrup(err)
	}
	if err := b.MuatInfoGrup(jid.String()); err != nil {
		b.catatGalat("muat info grup setelah gabung: " + err.Error())
	}
	b.emitUpdate(jid.String())
	return jid.String(), nil
}

// galatGabungGrup menerjemahkan galat server saat bergabung lewat
// tautan menjadi kalimat yang bisa ditindaklanjuti.
//
// Galat aslinya berbahasa Inggris dan menyebut istilah teknis
// ("invite link has been revoked") yang tidak menjelaskan apa yang
// harus dilakukan pengguna.
func galatGabungGrup(err error) error {
	if err == nil {
		return nil
	}
	pesan := strings.ToLower(err.Error())
	switch {
	case strings.Contains(pesan, "revoked"):
		return errors.New("tautan undangan ini sudah tidak berlaku; minta tautan baru ke admin grup")
	case strings.Contains(pesan, "expired"):
		return errors.New("tautan undangan ini sudah kedaluwarsa; minta tautan baru ke admin grup")
	case strings.Contains(pesan, "already"):
		return errors.New("kamu sudah menjadi anggota grup ini")
	case strings.Contains(pesan, "not-authorized"), strings.Contains(pesan, "forbidden"),
		strings.Contains(pesan, "403"):
		return errors.New("kamu tidak diizinkan bergabung ke grup ini")
	case strings.Contains(pesan, "invalid"), strings.Contains(pesan, "malformed"):
		return errors.New("tautan undangan tidak sah; periksa kembali tautannya")
	}
	return err
}

// KeluarGrup keluar dari grup.
func (b *Bridge) KeluarGrup(jid string) error {
	c, tujuan, err := b.siapkanKirim(jid)
	if err != nil {
		return err
	}
	if err := c.LeaveGroup(context.Background(), tujuan); err != nil {
		return err
	}
	b.emitUpdate(jid)
	return nil
}

// ---------------------------------------------------------
//  Privasi akun
// ---------------------------------------------------------

// SetelanPrivasi adalah satu baris pengaturan privasi untuk UI.
type SetelanPrivasi struct {
	Kunci   string   `json:"kunci"`
	Judul   string   `json:"judul"`
	Nilai   string   `json:"nilai"`
	Pilihan []string `json:"pilihan"`
}

// susunPrivasi menerjemahkan setelan whatsmeow menjadi daftar yang
// bisa ditampilkan UI. Dipisah dari klien supaya bisa diuji.
//
// `ketikan` datang dari penyimpanan lokal, bukan dari server: itu
// satu-satunya baris yang tidak punya padanan di whatsmeow.
func susunPrivasi(s types.PrivacySettings, ketikan string) []SetelanPrivasi {
	if ketikan != "all" {
		ketikan = "none"
	}
	return []SetelanPrivasi{
		{"last", "Terakhir dilihat", string(s.LastSeen), []string{"all", "contacts", "contact_blacklist", "none"}},
		{"profile", "Foto profil", string(s.Profile), []string{"all", "contacts", "contact_blacklist", "none"}},
		{"status", "Status", string(s.Status), []string{"all", "contacts", "contact_blacklist", "none"}},
		{"groupadd", "Tambah ke grup", string(s.GroupAdd), []string{"all", "contacts", "contact_blacklist", "none"}},
		{"readreceipts", "Centang dibaca", string(s.ReadReceipts), []string{"all", "none"}},
		{"online", "Terakhir online", string(s.Online), []string{"all", "match_last_seen"}},
		{"messages", "Pesan", string(s.Messages), []string{"all", "contacts"}},
		{"calladd", "Panggilan", string(s.CallAdd), []string{"all", "known"}},
		{"stickers", "Stiker", string(s.Stickers), []string{"contacts", "contact_allowlist", "none"}},
		{"ketikan", "Kirim indikator mengetik", ketikan, []string{"all", "none"}},
	}
}

// kunciSetelanLokal adalah baris privasi yang hanya tersimpan di
// perangkat dan tidak punya tipe whatsmeow. Daftar ini yang dipakai
// test untuk membedakan baris server dari baris lokal.
var kunciSetelanLokal = map[string]bool{"ketikan": true}

// tipePrivasi memetakan kunci UI ke tipe whatsmeow.
var tipePrivasi = map[string]types.PrivacySettingType{
	"last":         types.PrivacySettingTypeLastSeen,
	"profile":      types.PrivacySettingTypeProfile,
	"status":       types.PrivacySettingTypeStatus,
	"groupadd":     types.PrivacySettingTypeGroupAdd,
	"readreceipts": types.PrivacySettingTypeReadReceipts,
	"online":       types.PrivacySettingTypeOnline,
	"messages":     types.PrivacySettingTypeMessages,
	"calladd":      types.PrivacySettingTypeCallAdd,
	"stickers":     types.PrivacySettingTypeStickers,
}

// PrivasiJSON membaca pengaturan privasi akun dari server.
func (b *Bridge) PrivasiJSON() (string, error) {
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return "", errors.New("belum tertaut")
	}
	return jadian(susunPrivasi(c.GetPrivacySettings(context.Background()),
		b.store.bacaSetelan("ketikan", "none")))
}

// SetPrivasi mengubah satu pengaturan privasi akun.
//
// `ketikan` khusus: ia hanya hidup di perangkat ini, jadi tidak
// pernah dikirim ke WhatsApp dan tetap bisa diubah saat belum
// tertaut.
func (b *Bridge) SetPrivasi(kunci, nilai string) error {
	if kunci == "ketikan" {
		if nilai != "all" {
			nilai = "none"
		}
		return b.store.tulisSetelan("ketikan", nilai)
	}
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return errors.New("belum tertaut")
	}
	tipe, ok := tipePrivasi[kunci]
	if !ok {
		return fmt.Errorf("setelan tidak dikenal: %q", kunci)
	}
	_, err := c.SetPrivacySetting(context.Background(), tipe, types.PrivacySetting(nilai))
	return err
}

// ---------------------------------------------------------
//  Profil & kontak
// ---------------------------------------------------------

// ProfilSaya mengembalikan identitas pemilik akun.
func (b *Bridge) ProfilSaya() (string, error) {
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return "", errors.New("belum tertaut")
	}

	out := Profil{JID: b.MyJID()}

	// Nama sendiri tersimpan di store whatsmeow.
	if pushName := c.Store.PushName; pushName != "" {
		out.Nama = pushName
	}

	if jid, err := types.ParseJID(out.JID); err == nil {
		if info, err := c.GetUserInfo(context.Background(), []types.JID{jid.ToNonAD()}); err == nil {
			if u, ok := info[jid.ToNonAD()]; ok {
				out.Tentang = u.Status
				if foto, err := b.unduhFotoProfil(jid, u.PictureID); err == nil {
					out.FotoBerkas = foto
				}
			}
		}
	}
	return jadian(out)
}

// FotoProfil mengambil foto profil satu JID dan menyimpannya.
// Mengembalikan nama berkas lokal, atau "" kalau tidak ada foto.
func (b *Bridge) FotoProfil(jid string) (string, error) {
	c, tujuan, err := b.siapkanKirim(jid)
	if err != nil {
		return "", err
	}
	info, err := c.GetProfilePictureInfo(context.Background(), tujuan, nil)
	if err != nil {
		if errors.Is(err, whatsmeow.ErrProfilePictureNotSet) ||
			errors.Is(err, whatsmeow.ErrProfilePictureUnauthorized) {
			return "", nil
		}
		return "", err
	}
	return b.unduhFotoProfil(tujuan, info.ID)
}

// MuatFotoChat mengunduh foto profil sebuah percakapan dan
// menyimpannya di kolom `foto_berkas`.
//
// Mengembalikan nama berkas lokal ("" kalau percakapan itu memang
// tidak punya foto). Dipanggil dari UI satu per satu, bukan
// sekaligus: mengunduh puluhan foto saat aplikasi dibuka akan
// membanjiri sambungan dan membuat daftar chat terasa berat.
func (b *Bridge) MuatFotoChat(jid string) (string, error) {
	c, tujuan, err := b.siapkanKirim(jid)
	if err != nil {
		return "", err
	}

	info, err := c.GetProfilePictureInfo(context.Background(), tujuan, nil)
	if err != nil {
		if errors.Is(err, whatsmeow.ErrProfilePictureNotSet) ||
			errors.Is(err, whatsmeow.ErrProfilePictureUnauthorized) {
			// Tidak punya foto (atau disembunyikan). Simpan
			// penanda kosong supaya UI tidak meminta berulang.
			_ = b.store.setFotoChat(jid, "", "")
			return "", nil
		}
		return "", err
	}
	if info == nil || info.ID == "" {
		_ = b.store.setFotoChat(jid, "", "")
		return "", nil
	}

	berkas, err := b.unduhFotoProfil(tujuan, info.ID)
	if err != nil {
		return "", err
	}
	if err := b.store.setFotoChat(jid, berkas, info.ID); err != nil {
		return "", err
	}
	return berkas, nil
}

// unduhFotoProfil mengunduh foto profil ke folder media.
//
// `fotoID` dipakai sebagai nama berkas supaya foto yang sama tidak
// diunduh berulang kali.
//
// whatsmeow tidak menyediakan fungsi unduh foto profil; yang
// diberikan hanyalah URL publiknya (GetProfilePictureInfo), jadi
// berkasnya diambil lewat HTTP biasa.
func (b *Bridge) unduhFotoProfil(jid types.JID, fotoID string) (string, error) {
	if fotoID == "" {
		return "", nil
	}
	c := b.klien()
	if c == nil {
		return "", errors.New("klien belum siap")
	}

	dir := filepath.Join(b.dataDir, "media")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	nama := "foto_" + amanNama(fotoID) + ".jpg"
	jalur := filepath.Join(dir, nama)

	// Sudah pernah diunduh: pakai berkas yang ada.
	if _, err := os.Stat(jalur); err == nil {
		return nama, nil
	}

	info, err := c.GetProfilePictureInfo(context.Background(), jid, nil)
	if err != nil {
		return "", err
	}
	if info.URL == "" {
		return "", nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, info.URL, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unduh foto profil: server menjawab %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(jalur, data, 0o600); err != nil {
		return "", err
	}
	return nama, nil
}

// SetStatus sendiri (teks "about").
func (b *Bridge) SetStatus(teks string) error {
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return errors.New("belum tertaut")
	}
	return c.SetStatusMessage(context.Background(), types.SetStatusInput{
		Text: proto.String(teks),
	})
}

// SetNamaSaya mengubah nama tampilan akun.
// SetNamaSaya mengganti nama tampilan (push name) milik akun ini.
//
// Dulu fungsi ini hanya mengirim presence "available" — nama tidak
// pernah berubah, dan pengguna tidak tahu kenapa. Push name
// sebenarnya disebarkan lewat app state, jadi itulah yang dikirim.
func (b *Bridge) SetNamaSaya(nama string) error {
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return errors.New("belum tertaut")
	}
	nama = strings.TrimSpace(nama)
	if nama == "" {
		return errors.New("nama tidak boleh kosong")
	}
	if len([]rune(nama)) > 25 {
		return errors.New("nama maksimal 25 karakter")
	}
	if err := c.SendAppState(context.Background(),
		appstate.BuildSettingPushName(nama)); err != nil {
		return fmt.Errorf("gagal menyimpan nama: %w", err)
	}
	// Simpan lokal supaya tampilan langsung berubah walau
	// gema dari server belum datang.
	c.Store.PushName = nama
	b.emitUpdate("")
	return nil
}

// CekNomor memeriksa apakah nomor-nomor terdaftar di WhatsApp.
func (b *Bridge) CekNomor(nomorJSON string) (string, error) {
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return "", errors.New("belum tertaut")
	}
	var nomor []string
	if err := json.Unmarshal([]byte(nomorJSON), &nomor); err != nil {
		return "", fmt.Errorf("daftar nomor tidak sah: %w", err)
	}
	if len(nomor) == 0 {
		return "[]", nil
	}

	hasil, err := c.IsOnWhatsApp(context.Background(), nomor)
	if err != nil {
		return "", err
	}

	type baris struct {
		Nomor string `json:"nomor"`
		JID   string `json:"jid,omitempty"`
		Nama  string `json:"nama,omitempty"`
		Ada   bool   `json:"ada"`
	}
	out := make([]baris, 0, len(hasil))
	for _, h := range hasil {
		jid := h.JID.String()
		// Nama dicari dari semua sumber lokal. Tanpa ini, dialog
		// "Chat baru" menampilkan angka LID mentah padahal
		// orangnya sudah dikenal.
		nama := ""
		if h.IsIn {
			nama = b.namaTerbaik(jid)
		}
		out = append(out, baris{Nomor: h.Query, JID: jid, Nama: nama, Ada: h.IsIn})
	}
	return jadian(out)
}

// CariPesan mencari teks di seluruh percakapan.
//
// Hasilnya TIDAK pernah memuat pesan sekali lihat: isi pesan itu
// hanya boleh keluar lewat tombol "buka", bukan lewat pencarian.
func (b *Bridge) CariPesan(kueri string, batas int64) (string, error) {
	if batas <= 0 {
		batas = 100
	}
	ps, err := b.store.cariPesan(kueri, int(batas))
	if err != nil {
		return "", err
	}
	ps = b.store.segarkanNamaPengirim(ps)
	return jadian(ps)
}

// InfoPesan mengembalikan anggota grup yang sudah membaca pesan KITA.
// Untuk pesan orang lain hasilnya kosong: "dibaca oleh" hanya masuk
// akal untuk pesan yang kita kirim sendiri.
func (b *Bridge) InfoPesan(chat, id string) (string, error) {
	if !b.store.pesanMilikSaya(chat, id) {
		return jadian([]TandaTerima{})
	}
	terima, err := b.store.daftarTandaTerima(chat, id)
	if err != nil {
		return "", err
	}
	return jadian(terima)
}

// InfoPengguna mengambil status & foto beberapa JID sekaligus.
func (b *Bridge) InfoPengguna(jidJSON string) (string, error) {
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return "", errors.New("belum tertaut")
	}
	daftar, err := uraiDaftarJID(jidJSON)
	if err != nil {
		return "", err
	}
	if len(daftar) == 0 {
		return "[]", nil
	}

	info, err := c.GetUserInfo(context.Background(), daftar)
	if err != nil {
		return "", err
	}

	type baris struct {
		JID     string `json:"jid"`
		Tentang string `json:"tentang,omitempty"`
		FotoID  string `json:"fotoId,omitempty"`
	}
	out := make([]baris, 0, len(info))
	for jid, u := range info {
		out = append(out, baris{
			JID:     jid.String(),
			Tentang: u.Status,
			FotoID:  u.PictureID,
		})
	}
	return jadian(out)
}

// DaftarKontak mengembalikan buku alamat lokal.
func (b *Bridge) DaftarKontak() (string, error) {
	// Lengkapi pasangan LID↔nomor untuk baris buku alamat di latar.
	// Tanpa ini, orang yang belum pernah bertukar pesan tidak punya
	// catatan pasangan dan tetap tampil dua kali (nomor + LID).
	b.selaraskanPasanganKontakSekali()

	ks, err := b.store.daftarKontak()
	if err != nil {
		return "", err
	}
	saya := b.MyJID()
	bersih := make([]Kontak, 0, len(ks))
	for i := range ks {
		ks[i].DariSaya = samaJID(ks[i].JID, saya)

		// Baris yang namanya kosong dicoba dilengkapi dari basis
		// data whatsmeow dan pasangan nomor↔LID.
		if strings.TrimSpace(ks[i].Nama) == "" {
			ks[i].Nama = b.namaTerbaik(ks[i].JID)
		}

		// LID tanpa nama tidak berguna di buku alamat: yang
		// tampil hanya deretan angka, dan orangnya biasanya
		// sudah muncul lewat bentuk nomor teleponnya. Baris
		// blokir tetap ditampilkan supaya daftar blokir utuh.
		if strings.TrimSpace(ks[i].Nama) == "" &&
			strings.HasSuffix(ks[i].JID, "@lid") &&
			!ks[i].Diblokir {
			continue
		}
		bersih = append(bersih, ks[i])
	}
	return jadian(bersih)
}

// SimpanKontak menambah kontak baru ke buku alamat.
func (b *Bridge) SimpanKontak(nama string, nomor string) (string, error) {
	jid, err := jidDariNomor(nomor)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(nama) == "" {
		return "", errors.New("nama tidak boleh kosong")
	}
	if err := b.store.setNamaKontak(jid.String(), strings.TrimSpace(nama)); err != nil {
		return "", err
	}
	b.emitUpdate(jid.String())
	return jid.String(), nil
}

// UbahNamaKontak mengganti nama tampilan satu kontak.
func (b *Bridge) UbahNamaKontak(jid string, nama string) error {
	if strings.TrimSpace(nama) == "" {
		return errors.New("nama tidak boleh kosong")
	}
	nama = strings.TrimSpace(nama)
	if err := b.store.setNamaKontak(jid, nama); err != nil {
		return err
	}
	// Nama di daftar chat dibaca dari tabel chat, bukan dari
	// kontak. Tanpa baris ini, mengganti nama kontak hanya
	// terlihat di buku alamat sementara judul chat tetap lama.
	_ = b.store.setNamaChatKustom(jid, nama)
	b.emitUpdate(jid)
	return nil
}

// DaftarBlokir mengambil daftar kontak yang diblokir.
//
// Server mengirim DUA entri untuk orang yang sama: satu dengan
// nomor telepon dan satu dengan LID. Keduanya kita petakan ke
// bentuk yang sama (nomor telepon kalau ada), jadi tanpa
// penyaringan daftar ini tampil ganda.
func (b *Bridge) DaftarBlokir() (string, error) {
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return "", errors.New("belum tertaut")
	}
	blok, err := c.GetBlocklist(context.Background(), "")
	if err != nil {
		return "", err
	}

	type baris struct {
		JID  string `json:"jid"`
		Nama string `json:"nama,omitempty"`
	}
	out := make([]baris, 0, len(blok.Items))
	sudah := make(map[string]bool, len(blok.Items))
	for _, it := range blok.Items {
		jid := it.PN
		if jid.Server == "" {
			jid = it.LID
		}
		if jid.IsEmpty() {
			continue
		}
		kunci := kunciKontak(jid.String())
		if sudah[kunci] {
			continue
		}
		sudah[kunci] = true

		out = append(out, baris{
			JID:  jid.String(),
			Nama: b.namaTerbaik(jid.String()),
		})
		// Tandai juga di basis data lokal. Kalau yang tersedia
		// hanya LID, tandai kedua bentuknya supaya tampilan
		// percakapan ikut tahu.
		_ = b.store.setBlokirKontak(jid.String(), true)
		if !it.PN.IsEmpty() && !it.LID.IsEmpty() {
			_ = b.store.setBlokirKontak(it.LID.String(), true)
		}
	}
	return jadian(out)
}

// BlokirKontak memblokir atau membuka blokir satu kontak.
func (b *Bridge) BlokirKontak(jid string, blokir bool) error {
	c, tujuan, err := b.siapkanKirim(jid)
	if err != nil {
		return err
	}
	if tujuan.String() == b.MyJID() || tujuan.ToNonAD().String() == b.MyJID() {
		return errors.New("nomor sendiri tidak bisa diblokir")
	}
	aksi := events.BlocklistChangeActionUnblock
	if blokir {
		aksi = events.BlocklistChangeActionBlock
	}
	if _, err := c.UpdateBlocklist(context.Background(), tujuan, aksi, ""); err != nil {
		return galatBlokir(err)
	}
	_ = b.store.setBlokirKontak(jid, blokir)
	b.emitUpdate(jid)
	return nil
}

// galatBlokir menerjemahkan galat server menjadi kalimat yang bisa
// dimengerti pengguna.
//
// whatsmeow menolak memblokir nomor yang pasangan LID-nya belum
// diketahui, dan server menolak permintaan atas nomor sendiri.
// Galat mentahnya ("info query returned status 403: forbidden")
// tidak memberi tahu apa yang harus dilakukan.
func galatBlokir(err error) error {
	if err == nil {
		return nil
	}
	pesan := err.Error()
	switch {
	case strings.Contains(pesan, "no LID found"):
		return errors.New("nomor ini belum dikenal WhatsApp sebagai kontak; buka percakapannya dulu, lalu coba lagi")
	case strings.Contains(pesan, "403"), strings.Contains(pesan, "forbidden"):
		return errors.New("WhatsApp menolak permintaan blokir ini (biasanya karena nomornya sendiri atau bukan kontak yang sah)")
	}
	return err
}

// ---------------------------------------------------------
//  Kehadiran & tanda dibaca
// ---------------------------------------------------------

// SetOnline memberi tahu server bahwa kita sedang online. Tanpa
// ini WhatsApp tidak mengirim indikator "mengetik" lawan bicara.
func (b *Bridge) SetOnline(online bool) error {
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return errors.New("belum tertaut")
	}
	status := types.PresenceUnavailable
	if online {
		status = types.PresenceAvailable
	}
	return c.SendPresence(context.Background(), status)
}

// BerlanggananKehadiran meminta pembaruan online lawan bicara.
func (b *Bridge) BerlanggananKehadiran(jid string) error {
	c, tujuan, err := b.siapkanKirim(jid)
	if err != nil {
		return err
	}
	return c.SubscribePresence(context.Background(), tujuan)
}

// centangDibacaTersembunyi melaporkan apakah pengguna memilih
// "none" untuk centang dibaca.
//
// Dipakai bersama oleh TandaiDibaca dan TandaiStatusDibaca supaya
// aturannya cuma ada di satu tempat. whatsmeow versi ini tidak
// menyimpan PrivacySettings di c.Store, jadi GetPrivacySettings yang
// dipakai; ia membaca cache di memori lebih dulu sehingga panggilan
// ini tidak menambah permintaan jaringan di tiap pesan.
func (b *Bridge) centangDibacaTersembunyi() bool {
	c := b.klien()
	if c == nil {
		return false
	}
	return string(c.GetPrivacySettings(context.Background()).ReadReceipts) == "none"
}

// KirimKetik mengirim indikator "sedang mengetik".
func (b *Bridge) KirimKetik(jid string, mengetik bool) error {
	// Indikator mengetik dimatikan: jangan panggil server sama sekali.
	// Tanpa ini lawan bicara tetap melihat "sedang mengetik" walau
	// setelannya sudah "none".
	if b.store.bacaSetelan("ketikan", "none") != "all" {
		return nil
	}
	c, tujuan, err := b.siapkanKirim(jid)
	if err != nil {
		return err
	}
	status := types.ChatPresencePaused
	if mengetik {
		status = types.ChatPresenceComposing
	}
	return c.SendChatPresence(context.Background(), tujuan, status, types.ChatPresenceMediaText)
}

// TandaiDibaca mengirim tanda "sudah dibaca" untuk pesan-pesan
// terakhir di sebuah percakapan.
//
// Pesan dibaca dari GABUNGAN JID satu orang: percakapan yang tampil
// dengan JID nomor bisa punya pesan yang tersimpan di bawah LID-nya,
// dan tanpa ini pesan itu tidak pernah ditandai terbaca.
func (b *Bridge) TandaiDibaca(chat string) error {
	c, tujuan, err := b.siapkanKirim(chat)
	if err != nil {
		return err
	}

	// Centang dibaca dimatikan: jangan kirim MarkRead ke server,
	// tetapi lencana belum-dibaca tetap dibersihkan secara lokal.
	// Yang dilarang hanya memberi TAHU lawan bicara, bukan membaca
	// pesannya di perangkat ini.
	if b.centangDibacaTersembunyi() {
		b.store.nolkanBelumDibacaGabungan(chat)
		b.emitUpdate(chat)
		return nil
	}

	ps, err := b.store.ambilPesanGabungan(chat, 50)
	if err != nil {
		return err
	}
	var ids []types.MessageID
	var terakhir time.Time
	for _, p := range ps {
		if p.DariSaya {
			continue
		}
		ids = append(ids, types.MessageID(p.ID))
		if t := time.UnixMilli(p.Waktu); t.After(terakhir) {
			terakhir = t
		}
	}
	if len(ids) == 0 {
		b.store.nolkanBelumDibacaGabungan(chat)
		return nil
	}

	sender := tujuan
	if sender.Server == types.GroupServer {
		// Di grup, pengirim harus disebut; pakai pesan terakhir.
		for i := len(ps) - 1; i >= 0; i-- {
			if !ps[i].DariSaya && ps[i].Pengirim != "" {
				if j, err := types.ParseJID(ps[i].Pengirim); err == nil {
					sender = j
				}
				break
			}
		}
	}

	ctx, batal := konteksKirim()
	defer batal()
	if err := c.MarkRead(ctx, ids, terakhir, tujuan, sender); err != nil {
		return err
	}
	b.store.nolkanBelumDibacaGabungan(chat)
	b.emitUpdate(chat)
	return nil
}

// ---------------------------------------------------------
//  Polling
// ---------------------------------------------------------

// BuatPoll membuat polling baru.
func (b *Bridge) BuatPoll(chat string, pertanyaan string, pilihanJSON string, bisaBanyak bool) (string, error) {
	c, tujuan, err := b.siapkanKirim(chat)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(pertanyaan) == "" {
		return "", errors.New("pertanyaan polling harus diisi")
	}
	var pilihan []string
	if err := json.Unmarshal([]byte(pilihanJSON), &pilihan); err != nil {
		return "", fmt.Errorf("pilihan tidak sah: %w", err)
	}
	if len(pilihan) < 2 {
		return "", errors.New("polling butuh minimal dua pilihan")
	}

	pilih := 1
	if bisaBanyak {
		pilih = len(pilihan)
	}

	msg := c.BuildPollCreation(pertanyaan, pilihan, pilih)
	resp, err := kirimDenganBatas(c, tujuan, msg)
	if err != nil {
		return "", err
	}

	_ = b.store.simpanPoll(chat, string(resp.ID), Poll{
		Nama:       pertanyaan,
		Pilihan:    pilihan,
		BisaBanyak: bisaBanyak,
	})
	b.simpanKiriman(chat, string(resp.ID), Pesan{
		Jenis: "poll",
		Teks:  pertanyaan,
	}, KirimKonteks{})
	b.emitUpdate(chat)
	return string(resp.ID), nil
}

// PilihPoll mengirim suara untuk sebuah polling.
//
// `pilihanJSON` berisi array indeks (0-based) pilihan yang dipilih.
// Array kosong mencabut suara.
func (b *Bridge) PilihPoll(chat string, id string, pilihanJSON string) error {
	c, tujuan, err := b.siapkanKirim(chat)
	if err != nil {
		return err
	}

	var indeks []int
	if err := json.Unmarshal([]byte(pilihanJSON), &indeks); err != nil {
		return fmt.Errorf("pilihan tidak sah: %w", err)
	}

	// Polling dan pesannya bisa tersimpan di JID pasangan (LID atau
	// nomor) yang berbeda dari JID percakapan yang ditampilkan.
	asalJID := b.jidPesan(chat, id)

	poll, err := b.store.pollUntuk(asalJID)
	if err != nil {
		return err
	}
	p := poll[id]
	if p == nil {
		return errors.New("polling tidak ditemukan")
	}

	nama := make([]string, 0, len(indeks))
	for _, i := range indeks {
		if i < 0 || i >= len(p.Pilihan) {
			return fmt.Errorf("pilihan %d di luar jangkauan", i)
		}
		nama = append(nama, p.Pilihan[i])
	}

	asal, err := b.store.ambilSatuPesan(asalJID, id)
	if err != nil {
		return err
	}

	info := &types.MessageInfo{
		ID: types.MessageID(id),
		MessageSource: types.MessageSource{
			Chat:   tujuan,
			Sender: tujuan,
		},
		Timestamp: time.UnixMilli(asal.Waktu),
	}
	if c.Store.ID != nil {
		info.Sender = c.Store.ID.ToNonAD()
	}

	vote, err := c.BuildPollVote(context.Background(), info, nama)
	if err != nil {
		return err
	}
	if _, err := kirimDenganBatas(c, tujuan, vote); err != nil {
		return err
	}

	if err := b.store.simpanPollSuara(asalJID, id, b.MyJID(), indeks); err != nil {
		return err
	}
	b.emitUpdate(chat)
	return nil
}

// ---------------------------------------------------------
//  Saluran (Newsletter)
// ---------------------------------------------------------

// Saluran adalah satu kanal yang diikuti.
type Saluran struct {
	JID       string `json:"jid"`
	Nama      string `json:"nama"`
	Deskripsi string `json:"deskripsi,omitempty"`
	Pengikut  int    `json:"pengikut,omitempty"`
	FotoURL   string `json:"fotoUrl,omitempty"`
}

// DaftarSaluran mengembalikan kanal yang diikuti.
func (b *Bridge) DaftarSaluran() (string, error) {
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return "", errors.New("belum tertaut")
	}
	daftar, err := c.GetSubscribedNewsletters(context.Background())
	if err != nil {
		return "", galatSaluran(err)
	}

	out := make([]Saluran, 0, len(daftar))
	for _, n := range daftar {
		if n == nil {
			continue
		}
		s := Saluran{
			JID:       n.ID.String(),
			Nama:      n.ThreadMeta.Name.Text,
			Deskripsi: n.ThreadMeta.Description.Text,
			Pengikut:  n.ThreadMeta.SubscriberCount,
		}
		if n.ThreadMeta.Picture != nil {
			s.FotoURL = n.ThreadMeta.Picture.URL
		}
		// Nama saluran hanya datang dari server; `chatTanpaNama`
		// sengaja tidak menanyakannya. Tanpa disimpan di sini, baris
		// saluran tampil sebagai deretan angka sampai ada pesan masuk.
		// Waktu 0 tidak menimpa cuplikan pesan yang sudah tercatat.
		if b.store != nil && s.Nama != "" {
			if err := b.store.simpanChat(s.JID, s.Nama, "", 0); err == nil {
				_ = b.store.setTentangChat(s.JID, s.Deskripsi)
			}
		}
		out = append(out, s)
	}
	return jadian(out)
}

// galatSaluran menerjemahkan kegagalan pustaka WhatsApp pada
// saluran menjadi kalimat yang bisa dibaca pengguna.
//
// whatsmeow saat ini belum bisa mengurai balasan berformat "argo"
// (lihat newsletter.go: `argo decoding is currently broken`).
// Itu batas pustaka, bukan kesalahan nomor atau sambungan, jadi
// pesan mentahnya tidak diteruskan apa adanya.
func galatSaluran(err error) error {
	if err == nil {
		return nil
	}
	if strings.Contains(err.Error(), "argo decoding") {
		return errors.New("saluran belum bisa dimuat: pustaka WhatsApp " +
			"(whatsmeow) belum mendukung balasan jenis ini")
	}
	return err
}

// IkutiSaluran mengikuti kanal lewat tautan undangan.
func (b *Bridge) IkutiSaluran(tautan string) (string, error) {
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return "", errors.New("belum tertaut")
	}
	kode := strings.TrimSpace(tautan)
	if i := strings.LastIndexByte(kode, '/'); i >= 0 {
		kode = kode[i+1:]
	}
	if kode == "" {
		return "", errors.New("tautan saluran kosong")
	}
	// Kanal diidentifikasi lewat JID yang dibentuk dari kode
	// undangannya; whatsmeow menerima bentuk ini di FollowNewsletter.
	jid := types.NewJID(kode, types.NewsletterServer)
	if err := c.FollowNewsletter(context.Background(), jid); err != nil {
		return "", galatSaluran(err)
	}
	return jid.String(), nil
}

// PesanSaluran mengambil pesan terbaru sebuah kanal.
func (b *Bridge) PesanSaluran(jid string, jumlah int64) (string, error) {
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return "", errors.New("belum tertaut")
	}
	tujuan, err := types.ParseJID(jid)
	if err != nil {
		return "", fmt.Errorf("jid saluran tidak sah: %w", err)
	}
	if jumlah <= 0 {
		jumlah = 30
	}

	pesan, err := c.GetNewsletterMessages(context.Background(), tujuan,
		&whatsmeow.GetNewsletterMessagesParams{Count: int(jumlah)})
	if err != nil {
		return "", galatSaluran(err)
	}

	type baris struct {
		ID      string `json:"id"`
		Waktu   int64  `json:"waktu"`
		Teks    string `json:"teks,omitempty"`
		Jenis   string `json:"jenis"`
		Mime    string `json:"mediaMime,omitempty"`
		Media   string `json:"mediaUrl,omitempty"`
		Dilihat int    `json:"dilihat,omitempty"`
	}
	out := make([]baris, 0, len(pesan))
	for _, p := range pesan {
		if p == nil {
			continue
		}
		b := baris{
			ID:      p.MessageID,
			Waktu:   p.Timestamp.UnixMilli(),
			Jenis:   jenisMediaDari(p.Message),
			Dilihat: p.ViewsCount,
		}
		if p.Message != nil {
			b.Teks = teksDari(p.Message)
			switch {
			case p.Message.GetImageMessage() != nil:
				b.Mime = p.Message.GetImageMessage().GetMimetype()
				b.Media = p.Message.GetImageMessage().GetURL()
			case p.Message.GetVideoMessage() != nil:
				b.Mime = p.Message.GetVideoMessage().GetMimetype()
				b.Media = p.Message.GetVideoMessage().GetURL()
			}
		}
		out = append(out, b)
	}
	return jadian(out)
}
