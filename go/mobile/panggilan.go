// =========================================================
//  WhatsPett — log panggilan WhatsApp
//
//  Aplikasi ini perangkat tertaut (linked device), jadi ia TIDAK
//  bisa memulai panggilan. Panggilan tetap terlihat: whatsmeow
//  memancarkan kejadian CallOffer / CallAccept / CallTerminate /
//  CallReject untuk setiap panggilan akun, dan berkas ini
//  menyimpannya ke SQLite supaya tab Panggilan punya isi nyata —
//  bukan layar kosong "belum didukung".
//
//  Media panggilan tidak ada di metadata kejadian CallOffer;
//  jenisnya dibaca dari anak node "offer" (<audio/> atau <video/>).
// =========================================================

package mobile

import (
	"sync"
	"time"

	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/types/events"
)

// Panggilan adalah satu baris riwayat panggilan.
//
// Media: "suara" atau "video".
// Arah:  "masuk" (orang lain menelepon) atau "keluar" (dipanggil
//
//	dari HP utama — perangkat tertaut ikut melihatnya).
//
// Status: "berdering" (masih berlangsung), "diterima", "terlewat",
//
//	"ditolak", "dibatalkan".
type Panggilan struct {
	ID     string `json:"id"`
	JID    string `json:"jid"`
	Nama   string `json:"nama"`
	Media  string `json:"media"`
	Arah   string `json:"arah"`
	Status string `json:"status"`
	Waktu  int64  `json:"waktu"`
	Durasi int64  `json:"durasi"`
}

// waktuTerimaPanggilan mengingat kapan panggilan diterima supaya
// durasinya bisa dihitung saat CallTerminate tiba. Kuncinya call-id.
var waktuTerimaPanggilan sync.Map

// mediaPanggilan membaca jenis panggilan dari anak node offer.
// Anak <video/> berarti panggilan video; selain itu suara.
func mediaPanggilan(n *waBinary.Node) string {
	if n == nil {
		return "suara"
	}
	for _, c := range n.GetChildren() {
		if c.Tag == "video" {
			return "video"
		}
	}
	return "suara"
}

// simpanPanggilan mencatat panggilan baru atau memperbarui statusnya.
func (s *Store) simpanPanggilan(p Panggilan) error {
	_, err := s.db.Exec(`
		insert into panggilan (id, jid, nama, media, arah, status, waktu, durasi)
		values (?, ?, ?, ?, ?, ?, ?, ?)
		on conflict(id) do update set
			status = excluded.status,
			durasi = excluded.durasi,
			nama   = case when excluded.nama <> '' then excluded.nama else panggilan.nama end`,
		p.ID, p.JID, p.Nama, p.Media, p.Arah, p.Status, p.Waktu, p.Durasi)
	return err
}

// ubahPanggilan memperbarui status & durasi panggilan yang sudah ada.
func (s *Store) ubahPanggilan(id, status string, durasi int64) error {
	_, err := s.db.Exec(`update panggilan set status = ?, durasi = ? where id = ?`,
		status, durasi, id)
	return err
}

// daftarPanggilan mengembalikan riwayat panggilan terbaru dulu.
func (s *Store) daftarPanggilan(batas int) ([]Panggilan, error) {
	rows, err := s.db.Query(`
		select id, jid, nama, media, arah, status, waktu, durasi
		from panggilan order by waktu desc limit ?`, batas)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Panggilan, 0, 16)
	for rows.Next() {
		var p Panggilan
		if err := rows.Scan(&p.ID, &p.JID, &p.Nama, &p.Media, &p.Arah, &p.Status, &p.Waktu, &p.Durasi); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// tanganiTawaranPanggilan mencatat panggilan masuk (CallOffer).
func (b *Bridge) tanganiTawaranPanggilan(v *events.CallOffer) {
	// Panggilan yang dibuat dari HP utama tetap tercatat, tapi
	// arahnya "keluar": pemanggilnya akun kita sendiri.
	arah := "masuk"
	if samaJID(v.CallCreator.String(), b.MyJID()) {
		arah = "keluar"
	}
	p := Panggilan{
		ID:     v.CallID,
		JID:    v.From.String(),
		Media:  mediaPanggilan(v.Data),
		Arah:   arah,
		Status: "berdering",
		Waktu:  v.Timestamp.UnixMilli(),
	}
	if nama := b.namaTerbaik(p.JID); nama != "" {
		p.Nama = nama
	}
	if err := b.store.simpanPanggilan(p); err != nil {
		b.catatGalat("simpan panggilan: " + pesanGalat(err))
	}
	// JID kosong: UI memuat ulang riwayat panggilan. Kalau memakai p.JID
	// (percakapan), tab Panggilan tidak ikut menyegarkan dan panggilan
	// yang masih berdering tidak muncul sampai ditutup.
	b.emitUpdate("")
}

// tanganiPanggilanDiterima menandai panggilan yang diangkat
// (dari perangkat mana pun di akun) dan mencatat waktunya.
func (b *Bridge) tanganiPanggilanDiterima(v *events.CallAccept) {
	waktuTerimaPanggilan.Store(v.CallID, time.Now())
	if err := b.store.ubahPanggilan(v.CallID, "diterima", 0); err != nil {
		b.catatGalat("ubah panggilan: " + pesanGalat(err))
	}
	b.emitUpdate("")
}

// tanganiPanggilanSelesai menutup panggilan. Sebab dari WhatsApp:
// "timeout"/"busy"/"unavailable" berarti terlewat, "reject" ditolak
// penerima, "cancel" dibatalkan pemanggil.
func (b *Bridge) tanganiPanggilanSelesai(v *events.CallTerminate) {
	status := "diterima"
	switch v.Reason {
	case "timeout", "busy", "unavailable":
		status = "terlewat"
	case "reject":
		status = "ditolak"
	case "cancel":
		status = "dibatalkan"
	}
	var durasi int64
	if mulai, ok := waktuTerimaPanggilan.LoadAndDelete(v.CallID); ok {
		durasi = time.Since(mulai.(time.Time)).Milliseconds()
	}
	if err := b.store.ubahPanggilan(v.CallID, status, durasi); err != nil {
		b.catatGalat("ubah panggilan: " + pesanGalat(err))
	}
	b.emitUpdate("")
}

// tanganiPanggilanDitolak menutup panggilan yang ditolak penerima.
func (b *Bridge) tanganiPanggilanDitolak(v *events.CallReject) {
	if err := b.store.ubahPanggilan(v.CallID, "ditolak", 0); err != nil {
		b.catatGalat("ubah panggilan: " + pesanGalat(err))
	}
	b.emitUpdate("")
}

// DaftarPanggilan mengembalikan riwayat panggilan untuk tab Panggilan.
func (b *Bridge) DaftarPanggilan() (string, error) {
	ps, err := b.store.daftarPanggilan(300)
	if err != nil {
		return "", err
	}
	for i := range ps {
		if ps[i].Nama == "" {
			ps[i].Nama = b.namaTerbaik(ps[i].JID)
		}
	}
	return jadian(ps)
}
