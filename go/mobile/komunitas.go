// =========================================================
//  WhatsPett — komunitas
//
//  Komunitas WhatsApp adalah grup INDUK; isinya subgrup. whatsmeow
//  hanya bisa MELIHAT struktur ini (baca), tidak bisa membuat atau
//  mengelola komunitas, jadi berkas ini sengaja hanya-baca.
// =========================================================

package mobile

import (
	"context"
	"errors"
)

// Komunitas adalah satu komunitas yang diikuti.
type Komunitas struct {
	JID       string    `json:"jid"`
	Nama      string    `json:"nama"`
	Deskripsi string    `json:"deskripsi,omitempty"`
	Jumlah    int       `json:"jumlah,omitempty"`
	Sub       []SubGrup `json:"sub,omitempty"`
}

// SubGrup adalah satu subgrup di dalam komunitas.
type SubGrup struct {
	JID   string `json:"jid"`
	Nama  string `json:"nama"`
	Utama bool   `json:"utama,omitempty"`
}

// DaftarKomunitas mengembalikan komunitas yang diikuti beserta
// subgrupnya sebagai JSON. Gagal mengambil subgrup satu komunitas
// tidak membatalkan komunitas lain: daftarnya tetap tampil.
func (b *Bridge) DaftarKomunitas() (string, error) {
	c := b.klien()
	if c == nil || !c.IsLoggedIn() {
		return "", errors.New("belum tertaut")
	}
	grup, err := c.GetJoinedGroups(context.Background())
	if err != nil {
		return "", err
	}

	hasil := make([]Komunitas, 0)
	for _, g := range grup {
		// Hanya grup bertanda induk yang merupakan komunitas.
		if g == nil || !g.IsParent {
			continue
		}
		k := Komunitas{
			JID:       g.JID.String(),
			Nama:      g.Name,
			Deskripsi: g.Topic,
			Jumlah:    g.ParticipantCount,
		}
		if sub, err := c.GetSubGroups(context.Background(), g.JID); err == nil {
			for _, s := range sub {
				if s == nil {
					continue
				}
				k.Sub = append(k.Sub, SubGrup{
					JID:   s.JID.String(),
					Nama:  s.Name,
					Utama: s.IsDefaultSubGroup,
				})
			}
		}
		hasil = append(hasil, k)
	}
	return jadian(hasil)
}
