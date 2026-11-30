// =========================================================
//  WhatsPett — pemulihan nama dari basis data whatsmeow
//
//  Latar belakang: sebelum perbaikan nama tersamar, tabel `kontak`
//  diisi dari atribut `display_name` daftar anggota grup — yang
//  isinya nomor tersamar, bukan nama. Nama-nama itu sudah dibuang
//  (lihat bersihkanNamaSamar), tetapi nama ASLI yang dulu tertimpa
//  tidak ikut kembali dengan sendirinya: barisnya sekarang kosong.
//
//  Berkas ini menyediakan dua sumber pemulihan:
//
//   1. Basis data whatsmeow sendiri. Ia menyimpan nama buku alamat
//      (`FullName`/`FirstName`) dan push name per JID. Di perangkat
//      ini isinya masih kosong untuk buku alamat, tetapi push name
//      ada — dan push name itulah yang juga ditampilkan WhatsApp
//      untuk orang yang tidak ada di buku telepon.
//
//   2. Sinkron ulang app state `critical_unblock_low`. Itulah kanal
//      tempat WhatsApp mengirim daftar buku alamat ke perangkat
//      tertaut. Kalau sinkronisasi awal gagal (mis. saat sesi
//      ditanam ulang lewat transplant), daftar itu tidak pernah
//      masuk — dan nama asli tidak akan pernah muncul kembali tanpa
//      diminta ulang.
//
//  Berkas ini TIDAK menyentuh logika sekali-lihat maupun tahan-tarik.
//  Semua penulisan lewat `simpanKontak`, yang tidak pernah menimpa
//  nama pilihan pengguna (`kustom = 1`).
// =========================================================

package mobile

import (
	"context"
	"time"

	"go.mau.fi/whatsmeow/appstate"
)

// namaKontakDariInfo memilih nama terbaik dari satu baris
// `types.ContactInfo`.
//
// Urutannya meniru WhatsApp: nama buku alamat dulu, baru push name.
// Push name adalah nama yang dipilih pemilik akun sendiri, jadi ia
// tetap nama yang benar — bukan tebakan.
func namaKontakDariInfo(info namaInfo) string {
	for _, n := range []string{info.FullName, info.FirstName, info.PushName, info.BusinessName} {
		if n == "" || n == "-" {
			continue
		}
		// Nomor tersamar bukan nama; jangan pernah dipakai.
		if namaTersamar(n) {
			continue
		}
		return n
	}
	return ""
}

// namaInfo adalah salinan datar dari types.ContactInfo. Dipisah
// begini supaya berkas ini tidak perlu mengimpor paket store hanya
// untuk membaca empat string.
type namaInfo struct {
	FullName     string
	FirstName    string
	PushName     string
	BusinessName string
}

// imporNamaDariStoreWA menyalin nama yang sudah ada di basis data
// whatsmeow ke tabel `kontak` milik WhatsPett.
//
// Hanya baris yang punya nama yang ditulis; baris tanpa nama
// dilewati supaya tidak membuat ratusan baris kosong baru.
func (b *Bridge) imporNamaDariStoreWA(ctx context.Context) (int, error) {
	c := b.klien()
	if c == nil || c.Store == nil || c.Store.Contacts == nil {
		return 0, errString("belum tertaut")
	}

	semua, err := c.Store.Contacts.GetAllContacts(ctx)
	if err != nil {
		return 0, err
	}

	jumlah := 0
	for jid, info := range semua {
		nama := namaKontakDariInfo(namaInfo{
			FullName:     info.FullName,
			FirstName:    info.FirstName,
			PushName:     info.PushName,
			BusinessName: info.BusinessName,
		})
		if nama == "" {
			continue
		}
		if err := b.store.simpanKontak(Kontak{JID: jid.String(), Nama: nama}); err != nil {
			continue
		}
		jumlah++
	}
	return jumlah, nil
}

// SinkronKontak meminta ulang daftar buku alamat ke server lalu
// menyalin hasilnya ke tabel `kontak`.
//
// Dipakai untuk memulihkan nama yang dulu tertimpa nomor tersamar.
// Aman dipanggil berulang: `simpanKontak` tidak menimpa nama kustom,
// dan nama yang sudah benar tidak berubah.
//
// Kegagalan sinkron TIDAK menggagalkan seluruh operasi: sebagian nama
// mungkin sudah ada di basis data whatsmeow, dan itu tetap disalin.
func (b *Bridge) SinkronKontak() (string, error) {
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return "", errString("belum tertaut")
	}

	// Sinkron ulang penuh kanal buku alamat. `fullSync = true`
	// membuat whatsmeow membuang versi tersimpan lalu meminta
	// snapshot dari server — inilah yang terjadi saat perangkat
	// baru pertama kali tertaut.
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	galatSinkron := ""
	if err := c.FetchAppState(ctx, appstate.WAPatchCriticalUnblockLow, true, false); err != nil {
		galatSinkron = pesanGalat(err)
		b.catatGalat("sinkron buku alamat: " + galatSinkron)
	}

	// Setelah snapshot masuk, whatsmeow menyimpannya di tabelnya
	// sendiri. Salin ke buku alamat WhatsPett.
	jumlah, err := b.imporNamaDariStoreWA(ctx)
	if err != nil {
		return "", err
	}

	out := map[string]any{
		"ok":           true,
		"namaDisalin":  jumlah,
		"galatSinkron": galatSinkron,
		"jumlahKontak": b.store.hitungBaris("kontak"),
	}
	if galatSinkron == "" {
		out["tersinkron"] = true
	}
	return jadian(out)
}
