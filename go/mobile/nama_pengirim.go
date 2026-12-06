// =========================================================
//  Nama pengirim di gelembung pesan
//
//  Latar belakang: nama yang tampil di gelembung pesan grup
//  DIAMBIL DARI PESAN ITU SENDIRI (`pesan.pengirim_nama`), yang
//  diisi `v.Info.PushName` saat pesan masuk — yaitu nama yang
//  dipilih pemilik akun (username WhatsApp). Daftar anggota grup
//  memakai jalur lain (`namaTerbaik` → buku alamat), jadi kedua
//  tempat itu bisa menampilkan nama berbeda untuk orang yang sama.
//
//  Terukur di perangkat ini, grup "Grup Uji B":
//
//      info grup          gelembung pesan
//      Budi Santoso  →  Budi S.
//      dr. Citra      →  Siti Aminah
//      Timmy → ㅇ
//      (tanpa nama)    →  .
//
//  WhatsApp asli menampilkan nama BUKU ALAMAT di kedua tempat.
//  Perbaikan ini menyamakan sumbernya: nama pengirim pada daftar
//  pesan ditimpa dengan nama terkuat yang dikenal untuk orang itu,
//  memakai urutan prioritas yang sama dengan buku alamat.
//
//  Yang TIDAK diubah: kolom `sekali_*`, `cadangan_*`, `ditahan`,
//  dan `dihapus` tidak disentuh sama sekali. Berkas ini hanya
//  membaca tabel `kontak` lalu mengganti field tampilan `Pesan.Nama`
//  di memori — tidak ada yang ditulis ke basis data.
// =========================================================

package mobile

import "strings"

// namaTerkuat memilih nama dengan sumber terkuat, mengikuti urutan
// yang sama dengan `daftarKontak` dan README:
//
//  3. kustom    — diketik pengguna sendiri di WhatsPett
//  2. nama_hp   — buku telepon HP (inilah yang dipakai WhatsApp)
//  1. nama WhatsApp (full/first/push name), kalau isinya berguna
//  0. tidak berguna (kosong, ".", "?")
//
// `pakaiNamaWA` memutuskan apakah jenjang 1 boleh dipakai. Jalur
// JUDUL CHAT memakai false: push name adalah username pilihan
// pemilik akun, bukan nama kontak, sehingga percakapan 1:1 yang belum
// disimpan harus tampil sebagai nomor. Jalur nama pengirim (gelembung
// grup, buku alamat, panggilan) tetap boleh memakai push name.
func namaTerkuat(nama, namaWA, namaHP string, kustom, pakaiNamaWA bool) (string, int) {
	switch {
	case kustom && strings.TrimSpace(nama) != "":
		return strings.TrimSpace(nama), 3
	case strings.TrimSpace(namaHP) != "":
		return strings.TrimSpace(namaHP), 2
	case !pakaiNamaWA:
		return "", 0
	case strings.TrimSpace(nama) != "" && namaBerguna(nama):
		return strings.TrimSpace(nama), 1
	case strings.TrimSpace(namaWA) != "" && namaBerguna(namaWA):
		return strings.TrimSpace(namaWA), 1
	case strings.TrimSpace(nama) != "":
		return strings.TrimSpace(nama), 0
	}
	return "", 0
}

// jidOrang melaporkan apakah sebuah JID adalah percakapan PRIBADI
// (orang), bukan grup, saluran, atau siaran. Dipakai untuk memutuskan
// apakah judul chat boleh dikosongkan menjadi nomor.
func jidOrang(jid string) bool {
	return strings.HasSuffix(jid, "@s.whatsapp.net") || strings.HasSuffix(jid, "@lid")
}

// petaNamaOrang mengembalikan nama terbaik per ORANG, bukan per JID.
//
// Satu orang bisa punya beberapa baris di tabel `kontak` (nomor
// telepon, LID, bentuk berperangkat). Semuanya dipetakan ke satu
// kunci lewat `petaPasangan`, lalu nama dengan peringkat tertinggi
// yang dipakai. Tanpa ini, baris LID yang hanya berisi push name
// bisa menang atas baris nomor telepon yang berisi nama buku
// telepon — persis bug yang membuat gelembung grup menampilkan
// "Budi S." padahal buku alamat berisi "Budi Santoso".
func (s *Store) petaNamaOrang(peta map[string]string, pakaiNamaWA bool) (map[string]string, map[string]int) {
	kunciOrang := func(jid string) string {
		k := kunciKontak(jid)
		if pn, ada := peta[k]; ada {
			return pn
		}
		return k
	}

	rows, err := s.db.Query(`
		select jid,
		       coalesce(nama, ''), coalesce(nama_whatsapp, ''),
		       coalesce(nama_hp, ''), kustom
		  from kontak`)
	if err != nil {
		return nil, nil
	}
	defer rows.Close()

	type nilai struct {
		nama    string
		pangkat int
	}
	perOrang := make(map[string]nilai, 64)
	for rows.Next() {
		var jid, nama, namaWA, namaHP string
		var kustom int
		if err := rows.Scan(&jid, &nama, &namaWA, &namaHP, &kustom); err != nil {
			return nil, nil
		}
		n, pangkat := namaTerkuat(nama, namaWA, namaHP, kustom == 1, pakaiNamaWA)
		if n == "" {
			continue
		}
		k := kunciOrang(jid)
		lama, ada := perOrang[k]
		// Peringkat lebih tinggi menang; kalau sama kuat, nama yang
		// lebih panjang dipakai supaya "Budi Santoso" tidak
		// tergeser oleh "Arya".
		if !ada || pangkat > lama.pangkat ||
			(pangkat == lama.pangkat && len(n) > len(lama.nama)) {
			perOrang[k] = nilai{nama: n, pangkat: pangkat}
		}
	}

	out := make(map[string]string, len(perOrang))
	pangkat := make(map[string]int, len(perOrang))
	for k, v := range perOrang {
		out[k] = v.nama
		pangkat[k] = v.pangkat
	}
	return out, pangkat
}

// segarkanNamaChatDaftar mengganti judul percakapan pada daftar chat
// dengan nama terbaik yang dikenal untuk orang itu.
//
// Latar belakang: judul chat dibaca dari tabel `chat`, yang diisi
// `namaChatUntuk(p)` saat pesan masuk — yaitu push name pada saat
// itu. Nama itu tidak pernah diperbarui lagi, jadi percakapan bisa
// tetap berjudul "Bot" padahal buku telepon HP berisi "Bot Saya".
// Terukur di perangkat ini: chat `10000000000001@lid` berjudul "Bot"
// sementara `kontak` dan buku telepon berisi "Bot Saya".
//
// Aturan yang dijaga:
//   - nama kustom (diketik pengguna) TIDAK PERNAH ditimpa;
//   - grup tidak disentuh: judul grup adalah nama grup, bukan nama
//     orang, dan tidak ada di peta nama orang;
//   - judul hanya memakai nama KONTAK (kustom atau buku telepon HP),
//     bukan push name WhatsApp. Percakapan 1:1 yang belum disimpan
//     dikosongkan supaya UI menampilkan nomor;
//   - hanya mengubah field tampilan di memori, tidak menulis DB.
func (s *Store) segarkanNamaChatDaftar(cs []Chat) []Chat {
	if len(cs) == 0 {
		return cs
	}
	peta := s.petaPasangan()
	nama, _ := s.petaNamaOrang(peta, false)
	for i := range cs {
		if !jidOrang(cs[i].JID) {
			continue
		}
		// Nomor orangnya ikut dikirim: percakapan berbentuk LID tidak
		// memuat nomor di JID-nya, sehingga UI hanya bisa menampilkan
		// digit LID kalau tidak ada nama kontak.
		k := kunciKontak(cs[i].JID)
		if pn, ada := peta[k]; ada {
			k = pn
		}
		if strings.HasSuffix(k, "@"+serverPN) {
			cs[i].Nomor = penggunaJID(k)
		}
		if cs[i].NamaKustom != "" {
			continue
		}
		n, ada := nama[k]
		if ada && n != "" && !namaBerguna(n) && namaBerguna(cs[i].Nama) {
			// Nama sampah ("." / "?") tidak boleh menimpa judul
			// yang sudah berguna.
			continue
		}
		if !ada || !namaBerguna(n) {
			// Bukan nama kontak yang sah: kosongkan supaya UI
			// menampilkan NOMOR, bukan username WhatsApp (push name)
			// yang tersimpan dari pesan masuk.
			cs[i].Nama = ""
			continue
		}
		cs[i].Nama = n
	}
	return cs
}

// segarkanNamaPengirim mengganti nama pengirim pada daftar pesan
// dengan nama terbaik yang dikenal untuk orang itu.
//
// Hanya MEMBACA basis data lalu mengubah field tampilan di memori.
// Tidak ada pesan yang disalin, dihapus, atau ditulis ulang; kolom
// sekali-lihat dan tahanan tidak pernah disentuh.
func (s *Store) segarkanNamaPengirim(ps []Pesan) []Pesan {
	if len(ps) == 0 {
		return ps
	}
	peta := s.petaPasangan()
	nama, pangkat := s.petaNamaOrang(peta, true)
	for i := range ps {
		if ps[i].DariSaya || ps[i].Pengirim == "" {
			continue
		}
		kunci := kunciKontak(ps[i].Pengirim)
		k := kunci
		if pn, ada := peta[kunci]; ada {
			k = pn
		}
		// Orang yang belum ada di buku telepon tetap dikenali lewat
		// nomornya; UI menaruhnya di kanan nama (khusus grup).
		if pangkat[k] < 2 {
			if pn, ada := peta[kunci]; ada && strings.HasSuffix(pn, "@"+serverPN) {
				ps[i].NomorPengirim = penggunaJID(pn)
			} else if strings.HasSuffix(ps[i].Pengirim, "@"+serverPN) {
				ps[i].NomorPengirim = penggunaJID(ps[i].Pengirim)
			}
		}
		n, ada := nama[k]
		if !ada || n == "" || n == ps[i].Nama {
			continue
		}
		// Nama sampah ("." atau "?") tidak boleh menimpa nama yang
		// berguna, walau letaknya di baris yang peringkatnya lebih
		// tinggi.
		if !namaBerguna(n) && namaBerguna(ps[i].Nama) {
			continue
		}
		ps[i].Nama = n
	}
	return ps
}
