// =========================================================
//  WhatsPett — ekspor chat
//
//  Berkas ini hanya membaca. Ekspor tidak mengubah satu baris pun
//  di basis data; aturan tahan-tarik dan sekali-lihat tetap
//  ditegakkan oleh `kolomTampil`, jadi isi yang diekspor sama
//  dengan yang tampil di layar.
// =========================================================

package mobile

import (
	"fmt"
	"strings"
	"time"
)

// EksporChat mengembalikan seluruh percakapan sebagai teks biasa,
// urut lama→baru. Batas 200 ribu pesan jauh melebihi isi wajar;
// tujuannya hanya mencegah satu chat raksasa menghabiskan memori.
func (b *Bridge) EksporChat(chat string) (string, error) {
	jids := b.store.jidGabungan(chat)
	ps, err := b.store.ambilPesanDariJids(jids, 200000)
	if err != nil {
		return "", err
	}
	if ps, err = b.store.lengkapiPesanGabungan(jids, ps); err != nil {
		return "", err
	}
	ps = b.store.segarkanNamaPengirim(ps)

	var sb strings.Builder
	for _, p := range ps {
		waktu := time.UnixMilli(p.Waktu).Format("02/01/2006 15:04")
		nama := p.Nama
		if p.DariSaya {
			nama = "Saya"
		} else if nama == "" {
			nama = p.Pengirim
		}
		isi := p.Teks
		if isi == "" {
			isi = labelJenis(p.Jenis)
		}
		fmt.Fprintf(&sb, "[%s] %s: %s\n", waktu, nama, isi)
	}
	return sb.String(), nil
}
