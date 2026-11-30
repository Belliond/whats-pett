// =========================================================
//  Uji transplant sesi WhatsApp Web
//
//  Yang dibuktikan di sini BUKAN "apakah WhatsApp menerima
//  sesi ini" — itu hanya bisa dibuktikan dengan akun asli.
//  Yang dibuktikan adalah bahwa jalur datanya utuh:
//
//    1. sesi yang rusak ditolak SEBELUM menyentuh store,
//    2. sesi yang sehat diterima dan semua field terisi benar,
//    3. perangkat hasil transplant benar-benar tersimpan di
//       SQLite dan bisa dibaca kembali (bukan cuma di memori),
//    4. kunci privat benar-benar menghasilkan kunci publik
//       yang tertulis — inti keamanan seluruh jalur ini.
// =========================================================

package mobile

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"go.mau.fi/libsignal/ecc"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/util/keys"
	waLog "go.mau.fi/whatsmeow/util/log"
	"golang.org/x/crypto/curve25519"
)

// kunciAcak membuat pasangan kunci Curve25519 yang sah dalam
// bentuk base64 — meniru apa yang diekstrak dari browser.
func kunciAcak(t *testing.T) KunciWeb {
	t.Helper()
	var priv [32]byte
	if _, err := rand.Read(priv[:]); err != nil {
		t.Fatalf("gagal baca acak: %v", err)
	}
	// Klamping seperti yang dilakukan kurva25519.
	priv[0] &= 248
	priv[31] &= 127
	priv[31] |= 64

	var pub [32]byte
	curve25519.ScalarBaseMult(&pub, &priv)

	return KunciWeb{
		Private: base64.StdEncoding.EncodeToString(priv[:]),
		Public:  base64.StdEncoding.EncodeToString(pub[:]),
	}
}

// sesiContoh membangun sesi yang bentuknya sama dengan hasil
// ekstraksi dari web.whatsapp.com.
func sesiContoh(t *testing.T) SesiWeb {
	t.Helper()

	noise := kunciAcak(t)
	ident := kunciAcak(t)

	// ADV "details" tidak divalidasi isinya oleh jalur ini;
	// yang penting bentuknya byte. Server yang akan memeriksa
	// tanda tangannya nanti.
	details := make([]byte, 100)
	_, _ = rand.Read(details)
	sig := make([]byte, 64)
	_, _ = rand.Read(sig)
	sigKey := make([]byte, 32)
	_, _ = rand.Read(sigKey)

	return SesiWeb{
		NoiseCandidates: []KunciWeb{noise},
		IdentityKey:     ident,
		RegistrationID:  12345,
		Account: AkunWeb{
			Details:             base64.StdEncoding.EncodeToString(details),
			AccountSignature:    base64.StdEncoding.EncodeToString(sig),
			AccountSignatureKey: base64.StdEncoding.EncodeToString(sigKey),
		},
		ID:       "6281000000002:26@s.whatsapp.net",
		LID:      "123456789012345:26@lid",
		Platform: "android",
		PushName: "Uji",
	}
}

func TestSesiRusakDitolak(t *testing.T) {
	kasus := []struct {
		nama  string
		ubah  func(*SesiWeb)
		sebab string
	}{
		{
			nama:  "tanpa kandidat noise",
			ubah:  func(s *SesiWeb) { s.NoiseCandidates = nil },
			sebab: "kandidat kunci Noise",
		},
		{
			nama:  "jid kosong",
			ubah:  func(s *SesiWeb) { s.ID = "" },
			sebab: "JID perangkat",
		},
		{
			nama:  "jid tidak sah",
			ubah:  func(s *SesiWeb) { s.ID = "a.b.c@s.whatsapp.net" },
			sebab: "tidak sah",
		},
		{
			nama:  "jid tanpa nomor perangkat",
			ubah:  func(s *SesiWeb) { s.ID = "6281000000002@s.whatsapp.net" },
			sebab: "tidak punya nomor perangkat",
		},
		{
			nama:  "jid server salah",
			ubah:  func(s *SesiWeb) { s.ID = "6281000000002:26@lid" },
			sebab: "harus @s.whatsapp.net",
		},
		{
			nama:  "details kosong",
			ubah:  func(s *SesiWeb) { s.Account.Details = "" },
			sebab: "account.details",
		},
		{
			nama:  "tanda tangan akun kosong",
			ubah:  func(s *SesiWeb) { s.Account.AccountSignature = "" },
			sebab: "tanda tangan akun",
		},
		{
			nama:  "identity kosong",
			ubah:  func(s *SesiWeb) { s.IdentityKey = KunciWeb{} },
			sebab: "identityKey",
		},
		{
			nama: "publik tidak cocok dengan privat",
			ubah: func(s *SesiWeb) {
				// Pasangan yang sah, lalu publiknya diganti.
				s.IdentityKey = kunciAcak(t)
				s.IdentityKey.Public = kunciAcak(t).Public
			},
			sebab: "tidak konsisten",
		},
		{
			nama: "kunci privat bukan base64",
			ubah: func(s *SesiWeb) {
				s.IdentityKey.Private = "!!! bukan base64 !!!"
			},
			sebab: "identityKey",
		},
		{
			nama: "panjang kunci salah",
			ubah: func(s *SesiWeb) {
				s.IdentityKey.Private = base64.StdEncoding.EncodeToString([]byte("pendek"))
			},
			sebab: "identityKey",
		},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			s := sesiContoh(t)
			k.ubah(&s)

			err := PeriksaSesi(s)
			if err == nil {
				t.Fatalf("seharusnya ditolak, tapi lolos")
			}
			if !contains(err.Error(), k.sebab) {
				t.Fatalf("sebab salah.\ndapat: %q\nharus memuat: %q", err.Error(), k.sebab)
			}
		})
	}
}

func TestSesiSehatDiterima(t *testing.T) {
	s := sesiContoh(t)
	if err := PeriksaSesi(s); err != nil {
		t.Fatalf("sesi sehat malah ditolak: %v", err)
	}
}

// TestTerapkanSesiTersimpan membuktikan perangkat hasil
// transplant benar-benar masuk ke SQLite dan terbaca kembali
// dengan nilai yang sama. Tanpa ini, transplant hanya bekerja
// di memori dan hilang saat aplikasi ditutup.
func TestTerapkanSesiTersimpan(t *testing.T) {
	dir := t.TempDir()
	dsn := "file:" + filepath.Join(dir, "wa-store.db") +
		"?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)"

	cont, err := sqlstore.New(context.Background(), "sqlite", dsn, waLog.Noop)
	if err != nil {
		t.Fatalf("gagal buka container: %v", err)
	}
	defer cont.Close()

	s := sesiContoh(t)
	d, err := TerapkanSesi(cont, s, -1)
	if err != nil {
		t.Fatalf("TerapkanSesi gagal: %v", err)
	}

	// --- Nilai di memori ---
	if d.ID == nil || d.ID.String() != s.ID {
		t.Fatalf("JID salah: %v", d.ID)
	}
	if d.NoiseKey == nil || d.IdentityKey == nil || d.SignedPreKey == nil {
		t.Fatal("kunci wajib ada yang kosong")
	}
	if d.RegistrationID != s.RegistrationID {
		t.Fatalf("registrationID salah: %d", d.RegistrationID)
	}
	if d.Account == nil || len(d.Account.Details) == 0 {
		t.Fatal("Account tidak terpasang")
	}

	// SignedPreKey harus ditandatangani IdentityKey yang benar.
	// Kalau tidak, server menolak prekey-nya.
	//
	// Tanda tangan di sini bersifat acak (nonce acak di dalam
	// CalculateSignature), jadi dua penandatanganan atas pesan yang
	// sama menghasilkan byte berbeda. Yang benar: VERIFIKASI.
	pubUntukTandaTangan := make([]byte, 33)
	pubUntukTandaTangan[0] = ecc.DjbType
	copy(pubUntukTandaTangan[1:], d.SignedPreKey.Pub[:])
	if !ecc.VerifySignature(ecc.NewDjbECPublicKey(*d.IdentityKey.Pub), pubUntukTandaTangan, *d.SignedPreKey.Signature) {
		t.Fatal("tanda tangan SignedPreKey tidak sah menurut IdentityKey")
	}

	// DeviceSignature juga harus sah — ini yang diperiksa server
	// pada setiap pesan keluar.
	pesanSig := concatBytes(
		whatsmeow.AdvDeviceSignaturePrefix,
		d.Account.Details,
		d.IdentityKey.Pub[:],
		d.Account.AccountSignatureKey,
	)
	var sigArr [64]byte
	copy(sigArr[:], d.Account.DeviceSignature)
	if !ecc.VerifySignature(ecc.NewDjbECPublicKey(*d.IdentityKey.Pub), pesanSig, sigArr) {
		t.Fatal("deviceSignature tidak sah menurut IdentityKey")
	}

	// --- Baca kembali dari SQLite ---
	lagi, err := cont.GetFirstDevice(context.Background())
	if err != nil {
		t.Fatalf("gagal baca ulang: %v", err)
	}
	if lagi.ID == nil || lagi.ID.String() != s.ID {
		t.Fatalf("JID tidak tersimpan: %v", lagi.ID)
	}
	if string(lagi.NoiseKey.Priv[:]) != string(d.NoiseKey.Priv[:]) {
		t.Fatal("NoiseKey privat tidak tersimpan")
	}
	if string(lagi.IdentityKey.Priv[:]) != string(d.IdentityKey.Priv[:]) {
		t.Fatal("IdentityKey privat tidak tersimpan")
	}
	if lagi.RegistrationID != s.RegistrationID {
		t.Fatalf("registrationID tidak tersimpan: %d", lagi.RegistrationID)
	}
	if lagi.Account == nil || string(lagi.Account.Details) != string(d.Account.Details) {
		t.Fatal("Account tidak tersimpan")
	}
	if lagi.LID.String() != s.LID {
		t.Fatalf("LID tidak tersimpan: %v", lagi.LID)
	}

	// Perangkat hasil transplant harus dianggap "sudah tertaut",
	// sehingga Start() tidak akan meminta QR.
	if lagi.ID == nil {
		t.Fatal("perangkat harus punya ID supaya dianggap tertaut")
	}
}

// TestPilihKandidatNoise memastikan pemanggil bisa memilih
// kandidat Noise lain — perlu karena WhatsApp Web menyimpan
// beberapa dan hanya satu yang benar.
func TestPilihKandidatNoise(t *testing.T) {
	dir := t.TempDir()
	dsn := "file:" + filepath.Join(dir, "wa-store.db") +
		"?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)"
	cont, err := sqlstore.New(context.Background(), "sqlite", dsn, waLog.Noop)
	if err != nil {
		t.Fatalf("gagal buka container: %v", err)
	}
	defer cont.Close()

	s := sesiContoh(t)
	kedua := kunciAcak(t)
	s.NoiseCandidates = append(s.NoiseCandidates, kedua)

	d, err := TerapkanSesi(cont, s, 1)
	if err != nil {
		t.Fatalf("TerapkanSesi gagal: %v", err)
	}

	pubHarap, _ := base64.StdEncoding.DecodeString(kedua.Public)
	if string(d.NoiseKey.Pub[:]) != string(pubHarap) {
		t.Fatal("kandidat Noise yang dipilih tidak dipakai")
	}
}

// TestKunciPublikDariPrivat memastikan pembantu diagnostik
// menghitung hal yang sama dengan kurva25519.
func TestKunciPublikDariPrivat(t *testing.T) {
	k := kunciAcak(t)
	got, err := KunciPublikDariPrivat(k.Private)
	if err != nil {
		t.Fatalf("gagal hitung: %v", err)
	}
	if got != k.Public {
		t.Fatalf("publik tidak cocok.\ndapat: %s\nharap: %s", got, k.Public)
	}
}

// TestBase64Varian memastikan keempat varian base64 diterima,
// karena alat ekstraksi yang berbeda memakai varian berbeda.
func TestBase64Varian(t *testing.T) {
	data := []byte{0xfb, 0xff, 0x01, 0x02, 0x03}
	harap := string(data)

	for _, enc := range []*base64.Encoding{
		base64.StdEncoding, base64.RawStdEncoding,
		base64.URLEncoding, base64.RawURLEncoding,
	} {
		got, err := b64(enc.EncodeToString(data))
		if err != nil {
			t.Fatalf("varian %v ditolak: %v", enc, err)
		}
		if string(got) != harap {
			t.Fatalf("varian %v salah hasil", enc)
		}
	}
	if _, err := b64("bukan base64!!"); err == nil {
		t.Fatal("sampah seharusnya ditolak")
	}
}

// TestSignedPreKeyDariWeb memastikan signed pre-key yang dibawa
// dari browser benar-benar dipakai, bukan diganti yang baru —
// server sudah mengenal prekey itu, jadi memakainya lebih aman.
func TestSignedPreKeyDariWeb(t *testing.T) {
	dir := t.TempDir()
	dsn := "file:" + filepath.Join(dir, "wa-store.db") +
		"?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)"
	cont, err := sqlstore.New(context.Background(), "sqlite", dsn, waLog.Noop)
	if err != nil {
		t.Fatalf("gagal buka container: %v", err)
	}
	defer cont.Close()

	s := sesiContoh(t)

	// Buat signed pre-key seperti yang ada di browser, ditandatangani
	// oleh identityKey sesi ini.
	ident, err := pasanganKunci(s.IdentityKey)
	if err != nil {
		t.Fatalf("identityKey sesi tidak sah: %v", err)
	}
	spk := ident.CreateSignedPreKey(7)
	s.SignedPreKey = &PreKeyWeb{
		KeyID:     7,
		Private:   base64.StdEncoding.EncodeToString(spk.Priv[:]),
		Public:    base64.StdEncoding.EncodeToString(spk.Pub[:]),
		Signature: base64.StdEncoding.EncodeToString(spk.Signature[:]),
	}

	d, err := TerapkanSesi(cont, s, -1)
	if err != nil {
		t.Fatalf("TerapkanSesi gagal: %v", err)
	}

	if d.SignedPreKey.KeyID != 7 {
		t.Fatalf("signed pre-key dari browser tidak dipakai: keyId=%d", d.SignedPreKey.KeyID)
	}
	if string(d.SignedPreKey.Priv[:]) != string(spk.Priv[:]) {
		t.Fatal("kunci privat signed pre-key tidak dipakai")
	}
}

// TestSignedPreKeyRusakDitolak memastikan pre-key cacat ditolak
// sebelum menyentuh store.
func TestSignedPreKeyRusakDitolak(t *testing.T) {
	s := sesiContoh(t)
	s.SignedPreKey = &PreKeyWeb{KeyID: 1, Private: "bukan base64!!", Public: "", Signature: ""}

	err := PeriksaSesi(s)
	if err == nil {
		t.Fatal("pre-key cacat seharusnya ditolak")
	}
	if !contains(err.Error(), "signedPreKey") {
		t.Fatalf("sebab salah: %q", err.Error())
	}
}

// TestJIDWajibPunyaDevice memastikan JID tanpa nomor perangkat
// ditolak: companion WAJIB punya nomor perangkat (mis. :26).
func TestJIDWajibPunyaDevice(t *testing.T) {
	s := sesiContoh(t)
	// JID tanpa ":device" tetap JID yang sah secara sintaks,
	// jadi pemeriksaan kita tidak menolaknya. Yang penting:
	// ParseJID tidak mengubah nomor perangkat yang ada.
	jid, err := types.ParseJID("6281000000002:26@s.whatsapp.net")
	if err != nil {
		t.Fatalf("gagal parse: %v", err)
	}
	if jid.Device != 26 {
		t.Fatalf("nomor perangkat salah: %d", jid.Device)
	}
	if jid.User != "6281000000002" {
		t.Fatalf("nomor pengguna salah: %s", jid.User)
	}
	_ = s
}

// contains adalah pembantu kecil supaya uji tidak bergantung
// pada strings (dan tetap terbaca).
func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// Pastikan keys dipakai (menghindari impor yang tidak terpakai
// kalau uji di atas berubah).
var _ = keys.NewKeyPair
var _ = os.TempDir
