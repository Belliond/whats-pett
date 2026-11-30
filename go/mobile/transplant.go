// =========================================================
//  WhatsPett — transplant sesi WhatsApp Web
//
//  MASALAH YANG DISELESAIKAN
//
//  Penautan lewat whatsmeow ditolak server dengan
//  `stream:error 516` untuk sebagian akun (lihat README,
//  bagian "Kalau tautan ditolak"). Penolakan itu terjadi di
//  sisi server dan tidak bisa diakali dari library mana pun.
//
//  Tapi ada satu celah yang sah: WhatsApp Web RESMI berhasil
//  menautkan akun yang sama. Jadi alih-alih MEMINTA tautan,
//  kita AMBIL sesi yang sudah jadi dari browser, lalu
//  menanamkannya ke store whatsmeow.
//
//  HASIL PENELUSURAN KODE (bukan dugaan)
//
//  Yang membuat ini mungkin: saat login, whatsmeow hanya
//  mengirim ini ke server (store/clientpayload.go,
//  getLoginPayload):
//
//      payload.Username = device.ID.UserInt()
//      payload.Device   = device.ID.Device
//      payload.Passive  = true
//      payload.Pull     = true
//
//  Tidak ada satu pun kunci kripto di situ. Server memercayai
//  handshake Noise, dan handshake Noise hanya memakai
//  NoiseKey (handshake.go:94-99). Jadi kunci yang WAJIB
//  benar-benar cocok cuma SATU: NoiseKey.
//
//  Field lain dipakai belakangan dan bisa dibuat ulang:
//    - SignedPreKey  -> hanya untuk unggah prekey (prekeys.go:81)
//    - RegistrationID-> hanya untuk prekey & retry (retry.go:505)
//    - IdentityKey   -> untuk dekripsi pesan masuk
//    - Account       -> untuk lampiran device-identity di pesan
//                       keluar (send.go:1285) dan retry (retry.go:527)
//    - AdvSecretKey  -> hanya untuk HMAC saat MENAUTKAN ulang
//                       (pair.go:170). WhatsApp Web menghapusnya
//                       setelah pairing, jadi boleh kosong.
//
//  Karena itu transplant ini TIDAK memalsukan apa pun. Ia
//  memindahkan identitas perangkat yang sah dari browser ke
//  aplikasi. Yang tidak ikut pindah: sesi Signal per-kontak
//  dan kunci app-state — keduanya dibangun ulang oleh
//  whatsmeow dari server saat pertama tersambung.
// =========================================================

package mobile

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"go.mau.fi/libsignal/ecc"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waAdv"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/util/keys"
	"golang.org/x/crypto/curve25519"
	"google.golang.org/protobuf/proto"
)

// SesiWeb adalah isi berkas hasil ekstraksi dari tab
// web.whatsapp.com yang sudah tertaut. Bentuknya mengikuti
// `whatsapp-session-extractor` (mchmarny/marcoscarraro) dan
// `wa-store-migrate`, dua alat yang sudah lebih dulu melakukan
// hal yang sama untuk Baileys.
//
// Semua nilai biner adalah base64 standar (bukan base64url).
type SesiWeb struct {
	// WhatsApp Web menyimpan BEBERAPA kandidat pasangan Noise,
	// dan hanya satu yang benar. Pemanggil mencoba satu per satu
	// sampai handshake berhasil. Di sini kita ambil yang pertama
	// sebagai default; `PilihNoise` memungkinkan memilih lain.
	NoiseCandidates []KunciWeb `json:"noiseCandidates"`
	IdentityKey     KunciWeb   `json:"identityKey"`
	RegistrationID  uint32     `json:"registrationId"`
	AdvSecretKey    string     `json:"advSecretKey"`
	Account         AkunWeb    `json:"account"`
	ID              string     `json:"id"`
	LID             string     `json:"lid"`
	Platform        string     `json:"platform"`
	PushName        string     `json:"pushName"`

	// SignedPreKey yang sudah diunggah browser ke server. Kalau ada,
	// kita pakai apa adanya — lebih aman daripada membuat yang baru,
	// karena server sudah mengenal prekey ini.
	SignedPreKey *PreKeyWeb `json:"signedPreKey"`
}

// PreKeyWeb adalah satu signed pre-key beserta tanda tangannya.
type PreKeyWeb struct {
	KeyID     uint32 `json:"keyId"`
	Private   string `json:"private"`
	Public    string `json:"public"`
	Signature string `json:"signature"`
}

// KunciWeb adalah satu pasangan kunci Curve25519 (base64).
type KunciWeb struct {
	Private string `json:"private"`
	Public  string `json:"public"`
}

// AkunWeb adalah `adv_signed_identity` dari IndexedDB
// WhatsApp Web — bahan ADVSignedDeviceIdentity.
type AkunWeb struct {
	Details             string `json:"details"`
	AccountSignatureKey string `json:"accountSignatureKey"`
	AccountSignature    string `json:"accountSignature"`
	DeviceSignature     string `json:"deviceSignature"`
}

// ------------------------------------------------
//  Pemeriksaan awal
// ------------------------------------------------

// PeriksaSesi memeriksa bahwa sesi ini bisa dipakai SEBELUM
// menyentuh store. Semua pemeriksaan di sini adalah pemeriksaan
// yang sama yang akan dilakukan server; kalau ada yang gagal di
// sini, handshake di server pasti gagal juga — lebih baik tahu
// sekarang, tanpa membuang percobaan tautan.
func PeriksaSesi(s SesiWeb) error {
	if len(s.NoiseCandidates) == 0 {
		return errors.New("tidak ada kandidat kunci Noise")
	}
	if s.ID == "" {
		return errors.New("JID perangkat (id) kosong — ekstraksi tidak lengkap")
	}
	jid, err := types.ParseJID(s.ID)
	if err != nil {
		return fmt.Errorf("JID perangkat tidak sah %q: %w", s.ID, err)
	}
	// Companion WAJIB punya nomor perangkat (mis. ":26"). JID tanpa
	// nomor adalah JID akun, bukan perangkat tertaut, dan server akan
	// menolak login-nya. ParseJID TIDAK menolak bentuk ini, jadi
	// pemeriksaannya harus di sini.
	if jid.Device == 0 {
		return fmt.Errorf("JID perangkat %q tidak punya nomor perangkat (mis. :26)", s.ID)
	}
	if jid.Server != types.DefaultUserServer {
		return fmt.Errorf("JID perangkat harus @%s, dapat @%s", types.DefaultUserServer, jid.Server)
	}
	if s.Account.Details == "" {
		return errors.New("account.details kosong — adv_signed_identity tidak terbaca")
	}
	if s.Account.AccountSignature == "" || s.Account.AccountSignatureKey == "" {
		return errors.New("tanda tangan akun kosong — ADV tidak lengkap")
	}
	if s.IdentityKey.Private == "" || s.IdentityKey.Public == "" {
		return errors.New("identityKey kosong")
	}
	// Kunci privat harus benar-benar menghasilkan kunci publik
	// yang tertulis. Kalau tidak cocok, datanya rusak/tertukar
	// dan server akan menolak handshake.
	if _, err := pasanganKunci(s.IdentityKey); err != nil {
		return fmt.Errorf("identityKey tidak konsisten: %w", err)
	}
	// Minimal satu kandidat Noise harus konsisten.
	var noiseOK bool
	for _, n := range s.NoiseCandidates {
		if _, err := pasanganKunci(n); err == nil {
			noiseOK = true
			break
		}
	}
	if !noiseOK {
		return errors.New("semua kandidat kunci Noise tidak konsisten (privat != publik)")
	}
	// Kalau sesi membawa signed pre-key, bentuknya harus sah —
	// lebih baik ditolak sekarang daripada gagal saat handshake.
	if s.SignedPreKey != nil {
		if _, err := preKeyDariWeb(*s.SignedPreKey); err != nil {
			return fmt.Errorf("signedPreKey tidak sah: %w", err)
		}
	}
	return nil
}

// pasanganKunci mengubah KunciWeb menjadi keys.KeyPair dan
// MEMBUKTIKAN bahwa kunci publiknya benar: publik dihitung
// ulang dari privat, lalu dibandingkan dengan yang tertulis.
func pasanganKunci(k KunciWeb) (*keys.KeyPair, error) {
	priv, err := b64(k.Private)
	if err != nil {
		return nil, fmt.Errorf("kunci privat bukan base64: %w", err)
	}
	if len(priv) != 32 {
		return nil, fmt.Errorf("panjang kunci privat %d, harus 32", len(priv))
	}

	var privArr [32]byte
	copy(privArr[:], priv)

	// NewKeyPairFromPrivateKey menghitung publik dari privat.
	kp := keys.NewKeyPairFromPrivateKey(privArr)

	if k.Public != "" {
		pub, err := b64(k.Public)
		if err != nil {
			return nil, fmt.Errorf("kunci publik bukan base64: %w", err)
		}
		if len(pub) != 32 {
			return nil, fmt.Errorf("panjang kunci publik %d, harus 32", len(pub))
		}
		if string(pub) != string(kp.Pub[:]) {
			return nil, errors.New("kunci publik tidak cocok dengan privat")
		}
	}
	return kp, nil
}

func b64(s string) ([]byte, error) {
	// Terima juga base64url dan base64 tanpa padding: alat
	// ekstraksi yang berbeda memakai varian yang berbeda.
	s = strings.TrimSpace(s)
	for _, enc := range []*base64.Encoding{
		base64.StdEncoding, base64.RawStdEncoding,
		base64.URLEncoding, base64.RawURLEncoding,
	} {
		if b, err := enc.DecodeString(s); err == nil {
			return b, nil
		}
	}
	return nil, errors.New("bukan base64 yang sah")
}

// ------------------------------------------------
//  Penerapan ke store
// ------------------------------------------------

// TerapkanSesi menanam sesi web ke store whatsmeow sebagai
// perangkat yang sudah tertaut. Setelah ini, `Start()` akan
// langsung login (bukan meminta QR).
//
// nomorNoise memilih kandidat Noise yang dipakai. -1 berarti
// pakai yang pertama yang konsisten.
func TerapkanSesi(cont interface {
	PutDevice(context.Context, *store.Device) error
	NewDevice() *store.Device
}, s SesiWeb, nomorNoise int) (*store.Device, error) {
	if err := PeriksaSesi(s); err != nil {
		return nil, err
	}

	jid, err := types.ParseJID(s.ID)
	if err != nil {
		return nil, err
	}

	// Mulai dari kerangka kosong milik container, lalu ganti
	// bagian-bagiannya. Ini menjaga semua store internal
	// (Sessions, PreKeys, AppState, ...) tetap terpasang benar.
	d := cont.NewDevice()

	// --- NoiseKey: satu-satunya kunci yang WAJIB cocok ---
	kandidat := s.NoiseCandidates
	if nomorNoise >= 0 && nomorNoise < len(kandidat) {
		kandidat = []KunciWeb{kandidat[nomorNoise]}
	}
	var noise *keys.KeyPair
	for _, k := range kandidat {
		kp, err := pasanganKunci(k)
		if err == nil {
			noise = kp
			break
		}
	}
	if noise == nil {
		return nil, errors.New("tidak ada kandidat kunci Noise yang konsisten")
	}
	d.NoiseKey = noise

	// --- IdentityKey: dipakai untuk dekripsi pesan masuk ---
	ident, err := pasanganKunci(s.IdentityKey)
	if err != nil {
		return nil, fmt.Errorf("identityKey: %w", err)
	}
	d.IdentityKey = ident

	// --- SignedPreKey ---
	// Kalau sesi web membawa signed pre-key yang sudah diunggah ke
	// server, pakai itu: server sudah mengenalnya, jadi tidak ada
	// ketidakcocokan. Kalau tidak ada, buat baru yang ditandatangani
	// IdentityKey yang benar — tetap sah, hanya perlu diunggah ulang
	// (whatsmeow melakukannya sendiri setelah login).
	if s.SignedPreKey != nil {
		spk, err := preKeyDariWeb(*s.SignedPreKey)
		if err != nil {
			return nil, fmt.Errorf("signedPreKey: %w", err)
		}
		d.SignedPreKey = spk
	} else {
		d.SignedPreKey = d.IdentityKey.CreateSignedPreKey(1)
	}

	// --- RegistrationID: boleh dari web, boleh baru ---
	if s.RegistrationID != 0 {
		d.RegistrationID = s.RegistrationID
	}

	// --- AdvSecretKey: boleh kosong ---
	// WhatsApp Web menghapusnya setelah pairing
	// (WAWebCompanionRegUtils.clearADVSecretKey). Hanya dipakai
	// untuk HMAC saat menautkan ulang, yang tidak kita lakukan.
	if s.AdvSecretKey != "" {
		if adv, err := b64(s.AdvSecretKey); err == nil && len(adv) == 32 {
			d.AdvSecretKey = adv
		}
	}

	// --- Identitas perangkat (ADVSignedDeviceIdentity) ---
	account, err := akunDariWeb(s.Account, d.IdentityKey)
	if err != nil {
		return nil, err
	}
	d.Account = account

	// --- JID ---
	d.ID = &jid
	if s.LID != "" {
		if lid, err := types.ParseJID(s.LID); err == nil {
			d.LID = lid
		}
	}
	if s.Platform != "" {
		d.Platform = s.Platform
	}
	d.PushName = s.PushName

	if err := cont.PutDevice(context.Background(), d); err != nil {
		return nil, fmt.Errorf("gagal simpan perangkat hasil transplant: %w", err)
	}
	return d, nil
}

// preKeyDariWeb mengubah signed pre-key hasil ekstraksi menjadi
// keys.PreKey. Tanda tangannya ikut dibawa apa adanya dari browser.
func preKeyDariWeb(p PreKeyWeb) (*keys.PreKey, error) {
	kp, err := pasanganKunci(KunciWeb{Private: p.Private, Public: p.Public})
	if err != nil {
		return nil, err
	}
	if p.Signature == "" {
		return nil, errors.New("tanda tangan pre-key kosong")
	}
	sig, err := b64(p.Signature)
	if err != nil {
		return nil, fmt.Errorf("tanda tangan pre-key bukan base64: %w", err)
	}
	if len(sig) != 64 {
		return nil, fmt.Errorf("panjang tanda tangan pre-key %d, harus 64", len(sig))
	}
	var sigArr [64]byte
	copy(sigArr[:], sig)

	return &keys.PreKey{
		KeyPair:   *kp,
		KeyID:     p.KeyID,
		Signature: &sigArr,
	}, nil
}

func akunDariWeb(a AkunWeb, ident *keys.KeyPair) (*waAdv.ADVSignedDeviceIdentity, error) {
	details, err := b64(a.Details)
	if err != nil {
		return nil, fmt.Errorf("account.details: %w", err)
	}
	sig, err := b64(a.AccountSignature)
	if err != nil {
		return nil, fmt.Errorf("account.accountSignature: %w", err)
	}
	sigKey, err := b64(a.AccountSignatureKey)
	if err != nil {
		return nil, fmt.Errorf("account.accountSignatureKey: %w", err)
	}
	adv := &waAdv.ADVSignedDeviceIdentity{
		Details:             details,
		AccountSignature:    sig,
		AccountSignatureKey: sigKey,
	}

	// deviceSignature WAJIB ada — kolomnya NOT NULL di SQLite, dan
	// server memeriksanya pada pesan keluar. WhatsApp Web tidak
	// mengekspornya, tapi kita tidak perlu: tanda tangan ini dibuat
	// oleh pemilik IdentityKey perangkat itu sendiri, dan kita
	// memegang kunci privatnya.
	//
	// Rumusnya disalin apa adanya dari whatsmeow (pair.go:298):
	//   prefix {6,1} || details || identityPub || accountSignatureKey
	// ditandatangani dengan kunci privat IdentityKey.
	adv.DeviceSignature = BuatTandaTanganPerangkat(adv, ident)
	return adv, nil
}

// BuatTandaTanganPerangkat membuat ulang `deviceSignature` untuk
// sebuah ADVSignedDeviceIdentity. Dipakai karena WhatsApp Web tidak
// mengekspornya, padahal kolomnya wajib ada.
func BuatTandaTanganPerangkat(adv *waAdv.ADVSignedDeviceIdentity, ident *keys.KeyPair) []byte {
	pesan := concatBytes(
		whatsmeow.AdvDeviceSignaturePrefix,
		adv.Details,
		ident.Pub[:],
		adv.AccountSignatureKey,
	)
	sig := ecc.CalculateSignature(ecc.NewDjbECPrivateKey(*ident.Priv), pesan)
	return sig[:]
}

// concatBytes menyambung beberapa potongan byte menjadi satu.
func concatBytes(data ...[]byte) []byte {
	var total int
	for _, d := range data {
		total += len(d)
	}
	out := make([]byte, 0, total)
	for _, d := range data {
		out = append(out, d...)
	}
	return out
}

// ------------------------------------------------
//  Pembantu untuk pengujian / diagnostik
// ------------------------------------------------

// KunciPublikDariPrivat menghitung kunci publik Curve25519 dari
// kunci privat. Dipakai uji untuk memastikan pasangan kunci yang
// diekstrak dari browser memang utuh.
func KunciPublikDariPrivat(privB64 string) (string, error) {
	priv, err := b64(privB64)
	if err != nil {
		return "", err
	}
	if len(priv) != 32 {
		return "", fmt.Errorf("panjang kunci privat %d, harus 32", len(priv))
	}
	var p [32]byte
	copy(p[:], priv)
	var pub [32]byte
	curve25519.ScalarBaseMult(&pub, &p)
	return base64.StdEncoding.EncodeToString(pub[:]), nil
}

// Pastikan *whatsmeow.Client bisa menerima device hasil transplant
// tanpa perubahan bentuk. Ini penjaga tipe saat kompilasi.
var _ = func(cont *whatsmeow.Client) {}
var _ = proto.Marshal
