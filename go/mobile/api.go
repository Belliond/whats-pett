// =========================================================
//  WhatsPett — endpoint HTTP untuk fitur baru
//
//  Server kecil di 127.0.0.1:8770 semula hanya untuk QR. Sekarang
//  dipakai juga sebagai "meja kerja" untuk memeriksa fitur baru
//  dari laptop, karena aplikasi rilis tidak bisa diperiksa lewat
//  run-as dan logcat tidak menampilkan apa pun dari Go.
//
//  Semua endpoint di sini HANYA mendengar di localhost; tidak ada
//  yang terbuka ke jaringan.
// =========================================================

package mobile

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/types"
)

// daftarkanAPI memasang seluruh endpoint fitur baru.
func (b *Bridge) daftarkanAPI(mux *http.ServeMux) {
	mux.HandleFunc("/api/chats", b.apiChats)
	mux.HandleFunc("/api/pesan", b.apiPesan)
	mux.HandleFunc("/api/kontak", b.apiKontak)
	mux.HandleFunc("/api/nama-kontak", b.apiNamaKontak)
	mux.HandleFunc("/api/semat-kontak", b.apiSematKontak)
	mux.HandleFunc("/api/profil", b.apiProfil)
	mux.HandleFunc("/api/grup", b.apiGrup)
	mux.HandleFunc("/api/saluran", b.apiSaluran)
	mux.HandleFunc("/api/blokir", b.apiBlokir)
	mux.HandleFunc("/api/foto-chat", b.apiFotoChat)

	mux.HandleFunc("/api/kirim", b.apiKirim)
	mux.HandleFunc("/api/media", b.apiMedia)
	mux.HandleFunc("/api/lokasi", b.apiLokasi)
	mux.HandleFunc("/api/kartu-kontak", b.apiKartuKontak)
	mux.HandleFunc("/api/teruskan", b.apiTeruskan)
	mux.HandleFunc("/api/hapus", b.apiHapus)
	mux.HandleFunc("/api/baca", b.apiBaca)
	mux.HandleFunc("/api/ketik", b.apiKetik)
	mux.HandleFunc("/api/poll", b.apiPoll)
	mux.HandleFunc("/api/grup-ubah", b.apiGrupUbah)
	mux.HandleFunc("/api/blokir-ubah", b.apiBlokirUbah)
	mux.HandleFunc("/api/status-saya", b.apiStatusSaya)
	mux.HandleFunc("/api/status", b.apiStatus)
	mux.HandleFunc("/api/kirim-status", b.apiKirimStatus)
	mux.HandleFunc("/api/kirim-status-media", b.apiKirimStatusMedia)
	mux.HandleFunc("/api/status-dibaca", b.apiStatusDibaca)
	mux.HandleFunc("/api/cek-nomor", b.apiCekNomor)
	mux.HandleFunc("/api/cari", b.apiCari)
	mux.HandleFunc("/api/berbintang", b.apiBerbintang)
	mux.HandleFunc("/api/bintang", b.apiBintang)
	mux.HandleFunc("/api/nama-saya", b.apiNamaSaya)
	mux.HandleFunc("/api/riwayat", b.apiRiwayat)
	mux.HandleFunc("/api/kehadiran", b.apiKehadiran)
	mux.HandleFunc("/api/foto-grup", b.apiFotoGrup)
	mux.HandleFunc("/api/cadangan", b.apiCadangan)
	mux.HandleFunc("/api/diag-nama", b.apiDiagNama)
	mux.HandleFunc("/api/diag-pasangan", b.apiDiagPasangan)
	mux.HandleFunc("/api/diag-penonton", b.apiDiagPenonton)
	mux.HandleFunc("/api/sinkron-kontak", b.apiSinkronKontak)
	mux.HandleFunc("/api/buku-telepon", b.apiBukuTelepon)
	mux.HandleFunc("/api/unduh-media", b.apiUnduhMedia)
	mux.HandleFunc("/api/media-tertunda", b.apiMediaTertunda)
}

// apiUnduhMedia mengunduh berkas media yang sebelumnya hanya
// tercatat keterangannya (mis. stiker dari riwayat).
//
// Endpoint ini sengaja POST: mengunduh berkas adalah tindakan yang
// menghabiskan kuota, jadi tidak boleh terjadi karena peramban
// kebetulan membuka tautan.
func (b *Bridge) apiUnduhMedia(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	hasil, err := b.UnduhMedia(r.FormValue("chat"), r.FormValue("id"))
	if err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(hasil))
}

// apiMediaTertunda melaporkan berapa media yang tercatat tetapi
// berkasnya belum ada, dikelompokkan per jenis. Dipakai untuk
// diagnosa: angka besar berarti unduhan belum pernah berjalan.
func (b *Bridge) apiMediaTertunda(w http.ResponseWriter, r *http.Request) {
	hasil, err := b.MediaTertunda()
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(hasil))
}

// apiBukuTelepon menerima nama dari buku telepon HP (dikirim Kotlin
// lewat ContactsContract) lalu mencocokkannya dengan JID yang sudah
// dikenal.
func (b *Bridge) apiBukuTelepon(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	s, err := b.ImporBukuTelepon(r.FormValue("daftar"))
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(s))
}

// apiSinkronKontak meminta ulang buku alamat ke server lalu menyalin
// nama yang ditemukan ke tabel `kontak`.
//
// Ini jalur pemulihan untuk nama yang dulu tertimpa nomor tersamar:
// tanpa diminta ulang, nama asli tidak akan pernah kembali karena
// barisnya sudah dikosongkan oleh pembersihan.
func (b *Bridge) apiSinkronKontak(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	s, err := b.SinkronKontak()
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(s))
}

// apiDiagPasangan melaporkan isi tabel `pasangan_jid` dan bagaimana
// baris LID dipetakan ke baris nomor telepon.
//
// Hanya membaca: tidak ada yang ditulis. Dipakai untuk memastikan
// penggabungan buku alamat menyatukan orang yang BENAR, bukan sekadar
// mengurangi jumlah baris.
func (b *Bridge) apiDiagPasangan(w http.ResponseWriter, _ *http.Request) {
	peta := b.store.petaPasangan()

	// Kumpulkan JID lebih dulu, JANGAN query di dalam loop: basis
	// data dibuka dengan satu koneksi saja, jadi query bersarang
	// saat `rows` masih terbuka akan menggantung selamanya.
	rows, err := b.store.db.Query(`select jid from kontak where jid like '%@lid'`)
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	var jids []string
	for rows.Next() {
		var jid string
		if err := rows.Scan(&jid); err != nil {
			rows.Close()
			jawabGalat(w, http.StatusInternalServerError, err)
			return
		}
		jids = append(jids, jid)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}

	type hasil struct {
		LID   string `json:"lid"`
		PN    string `json:"pn"`
		NamaL string `json:"namaLid"`
		NamaP string `json:"namaPn"`
	}
	out := make([]hasil, 0, len(jids))
	for _, jid := range jids {
		k := kunciKontak(jid)
		pn := peta[k]
		out = append(out, hasil{
			LID:   jid,
			PN:    pn,
			NamaL: b.store.namaKontak(jid),
			NamaP: b.store.namaKontak(pn),
		})
	}
	jawabOK(w, map[string]any{
		"jumlahPasangan": len(peta),
		"jumlahLid":      len(out),
		"baris":          out,
	})
}

// apiDiagPenonton melaporkan isi tabel `tanda_terima` untuk status
// KITA: siapa saja penontonnya dan berapa kali tiap orang tercatat
// membuka tiap status (`kali`).
//
// Hanya membaca. Dipakai untuk memastikan laporan "dibaca" benar-benar
// tersimpan sebelum menyalahkan tampilan, dan untuk menjawab "berapa
// kali orang yang sama melihat status saya".
//
// Parameter `id` (opsional) membatasi ke satu status.
func (b *Bridge) apiDiagPenonton(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	rows, err := b.store.db.Query(`
		select pesan_id, jid, status, coalesce(kali, 0), waktu
		  from tanda_terima
		 where chat_jid = ? and (? = '' or pesan_id = ?)
		 order by pesan_id, waktu`, chatStatus, id, id)
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	defer rows.Close()

	type baris struct {
		Pesan  string `json:"pesan"`
		JID    string `json:"jid"`
		Status int    `json:"status"`
		Kali   int    `json:"kali"`
		Waktu  int64  `json:"waktu"`
	}
	type ringkas struct {
		Pesan    string `json:"pesan"`
		Orang    int    `json:"orang"`
		Tayangan int    `json:"tayangan"`
		KaliMaks int    `json:"kaliMaks"`
	}
	out := make([]baris, 0, 64)
	var ringkasan []ringkas
	for rows.Next() {
		var t baris
		if err := rows.Scan(&t.Pesan, &t.JID, &t.Status, &t.Kali, &t.Waktu); err != nil {
			jawabGalat(w, http.StatusInternalServerError, err)
			return
		}
		out = append(out, t)
		if n := len(ringkasan); n == 0 || ringkasan[n-1].Pesan != t.Pesan {
			ringkasan = append(ringkasan, ringkas{Pesan: t.Pesan})
		}
		s := &ringkasan[len(ringkasan)-1]
		s.Orang++
		s.Tayangan += t.Kali
		if t.Kali > s.KaliMaks {
			s.KaliMaks = t.Kali
		}
	}
	if err := rows.Err(); err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	jawabOK(w, map[string]any{"jumlah": len(out), "ringkas": ringkasan, "baris": out})
}

// apiDiagNama melaporkan seberapa banyak nama yang masih bisa
// dipulihkan dari basis data whatsmeow sendiri.
//
// Hanya membaca: tidak ada yang ditulis ke tabel mana pun. Dipakai
// untuk menjawab "apakah nama yang hilang masih ada di suatu tempat?"
// sebelum memutuskan perlu tidaknya pemulihan otomatis.
func (b *Bridge) apiDiagNama(w http.ResponseWriter, r *http.Request) {
	c := b.klien()
	if c == nil || c.Store == nil || c.Store.Contacts == nil {
		jawabGalat(w, http.StatusServiceUnavailable, errString("belum tertaut"))
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// Satu JID bisa ditanyakan langsung: dipakai untuk memastikan dari
	// mana nama sebuah percakapan berasal (buku alamat vs push name).
	if jid := r.FormValue("jid"); jid != "" {
		j, err := types.ParseJID(jid)
		if err != nil {
			jawabGalat(w, http.StatusBadRequest, err)
			return
		}
		info, err := c.Store.Contacts.GetContact(ctx, j)
		if err != nil {
			jawabGalat(w, http.StatusInternalServerError, err)
			return
		}
		jawabJSON(w, map[string]any{
			"jid":       jid,
			"ada":       info.Found,
			"fullName":  info.FullName,
			"firstName": info.FirstName,
			"pushName":  info.PushName,
			"bisnis":    info.BusinessName,
		})
		return
	}

	semua, err := c.Store.Contacts.GetAllContacts(ctx)
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}

	var penuh, pertama, push, bisnis, hanyaNomor int
	contoh := make([]map[string]string, 0, 15)
	for jid, info := range semua {
		switch {
		case info.FullName != "":
			penuh++
		case info.FirstName != "":
			pertama++
		case info.PushName != "" && info.PushName != "-":
			push++
		case info.BusinessName != "":
			bisnis++
		default:
			hanyaNomor++
		}
		if (info.FullName != "" || info.FirstName != "" || info.PushName != "") && len(contoh) < 15 {
			contoh = append(contoh, map[string]string{
				"jid":       jid.String(),
				"fullName":  info.FullName,
				"firstName": info.FirstName,
				"pushName":  info.PushName,
			})
		}
	}

	jawabJSON(w, map[string]any{
		"jumlahStoreWA":  len(semua),
		"punyaFullName":  penuh,
		"punyaFirstName": pertama,
		"punyaPushName":  push,
		"punyaBisnis":    bisnis,
		"tanpaNama":      hanyaNomor,
		"contoh":         contoh,
	})
}

// jawabJSON mengirim satu objek JSON.
func jawabJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

// jawabGalat mengirim galat dengan kode status.
func jawabGalat(w http.ResponseWriter, kode int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(kode)
	_ = json.NewEncoder(w).Encode(map[string]string{"galat": pesanGalat(err)})
}

// jawabOK mengirim {"ok":true} beserta isi tambahan.
func jawabOK(w http.ResponseWriter, isi map[string]any) {
	if isi == nil {
		isi = map[string]any{}
	}
	isi["ok"] = true
	jawabJSON(w, isi)
}

// butuhPost menolak metode selain POST.
func butuhPost(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		jawabGalat(w, http.StatusMethodNotAllowed, errString("pakai POST"))
		return false
	}
	return true
}

// errString adalah galat sederhana tanpa impor errors di tiap
// pemakaian.
type errString string

func (e errString) Error() string { return string(e) }

// apiCadangan melayani GET dan POST /api/cadangan.
//
//	GET  /api/cadangan              daftar salinan + keadaan basis data
//	POST /api/cadangan              buat salinan sekarang
//
// Cadangan dipakai untuk memulihkan riwayat kalau data aplikasi
// terhapus dari luar (mis. lewat Setelan Android). Lihat cadangan.go.
func (b *Bridge) apiCadangan(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		daftar, err := daftarCadangan(b.dataDir)
		if err != nil {
			jawabGalat(w, http.StatusInternalServerError, err)
			return
		}
		isi := make([]map[string]any, 0, len(daftar))
		for _, c := range daftar {
			isi = append(isi, map[string]any{
				"nama":   c.Nama,
				"ukuran": c.Ukuran,
				"waktu":  c.Waktu.UnixMilli(),
			})
		}
		jawabOK(w, map[string]any{
			"cadangan":  isi,
			"basisData": b.infoBasisData(),
			"maksimal":  maksCadangan,
			"jedaJam":   int(jedaCadangan.Hours()),
		})

	case http.MethodPost:
		berkas, err := b.cadangkanBasisData(time.Time{})
		if err != nil {
			jawabGalat(w, http.StatusInternalServerError, err)
			return
		}
		b.catat("cadangan manual dibuat: " + filepath.Base(berkas))
		jawabOK(w, map[string]any{
			"berkas": filepath.Base(berkas),
			"ukuran": ukuranBerkas(berkas),
		})

	default:
		jawabGalat(w, http.StatusMethodNotAllowed, errString("pakai GET atau POST"))
	}
}

// angka membaca parameter angka dengan nilai bawaan.
func angka(r *http.Request, nama string, bawaan int64) int64 {
	v := strings.TrimSpace(r.FormValue(nama))
	if v == "" {
		return bawaan
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return bawaan
	}
	return n
}

// ---------------------------------------------------------
//  Pembacaan
// ---------------------------------------------------------

func (b *Bridge) apiChats(w http.ResponseWriter, _ *http.Request) {
	s, err := b.ListChats()
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(s))
}

func (b *Bridge) apiPesan(w http.ResponseWriter, r *http.Request) {
	chat := r.FormValue("chat")
	if chat == "" {
		jawabGalat(w, http.StatusBadRequest, errString("parameter chat wajib"))
		return
	}
	s, err := b.ListMessages(chat, angka(r, "batas", 100))
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(s))
}

func (b *Bridge) apiKontak(w http.ResponseWriter, _ *http.Request) {
	s, err := b.DaftarKontak()
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(s))
}

// apiNamaKontak mengganti nama tampilan satu kontak.
func (b *Bridge) apiNamaKontak(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	if err := b.UbahNamaKontak(r.FormValue("jid"), r.FormValue("nama")); err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, nil)
}

// apiSematKontak menyematkan kontak di puncak buku alamat.
func (b *Bridge) apiSematKontak(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	if err := b.SematkanKontak(r.FormValue("jid"), r.FormValue("semat") != "0"); err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, nil)
}

func (b *Bridge) apiProfil(w http.ResponseWriter, _ *http.Request) {
	s, err := b.ProfilSaya()
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(s))
}

func (b *Bridge) apiGrup(w http.ResponseWriter, r *http.Request) {
	jid := r.FormValue("jid")
	if jid == "" {
		jawabGalat(w, http.StatusBadRequest, errString("parameter jid wajib"))
		return
	}
	s, err := b.InfoGrupJSON(jid)
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(s))
}

func (b *Bridge) apiSaluran(w http.ResponseWriter, r *http.Request) {
	// Dengan parameter jid: ambil pesan kanal. Tanpa: daftar kanal.
	if jid := r.FormValue("jid"); jid != "" {
		s, err := b.PesanSaluran(jid, angka(r, "jumlah", 30))
		if err != nil {
			jawabGalat(w, http.StatusInternalServerError, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(s))
		return
	}
	s, err := b.DaftarSaluran()
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(s))
}

func (b *Bridge) apiBlokir(w http.ResponseWriter, _ *http.Request) {
	s, err := b.DaftarBlokir()
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(s))
}

// apiFotoChat mengunduh foto profil satu percakapan.
func (b *Bridge) apiFotoChat(w http.ResponseWriter, r *http.Request) {
	jid := r.FormValue("jid")
	if jid == "" {
		jawabGalat(w, http.StatusBadRequest, errString("parameter jid wajib"))
		return
	}
	berkas, err := b.MuatFotoChat(jid)
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	jawabOK(w, map[string]any{"berkas": berkas})
}

// ---------------------------------------------------------
//  Pengiriman
// ---------------------------------------------------------

func (b *Bridge) apiKirim(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	id, err := b.KirimTeks(r.FormValue("chat"), r.FormValue("teks"), r.FormValue("konteks"))
	if err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, map[string]any{"id": id})
}

func (b *Bridge) apiMedia(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	id, err := b.KirimMedia(
		r.FormValue("chat"),
		r.FormValue("jenis"),
		r.FormValue("berkas"),
		r.FormValue("teks"),
		r.FormValue("konteks"),
	)
	if err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, map[string]any{"id": id})
}

func (b *Bridge) apiLokasi(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	lintang, _ := strconv.ParseFloat(r.FormValue("lintang"), 64)
	bujur, _ := strconv.ParseFloat(r.FormValue("bujur"), 64)
	id, err := b.KirimLokasi(r.FormValue("chat"), lintang, bujur,
		r.FormValue("teks"), r.FormValue("konteks"))
	if err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, map[string]any{"id": id})
}

func (b *Bridge) apiKartuKontak(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	id, err := b.KirimKontak(r.FormValue("chat"), r.FormValue("nama"),
		r.FormValue("nomor"), r.FormValue("konteks"))
	if err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, map[string]any{"id": id})
}

func (b *Bridge) apiTeruskan(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	id, err := b.TeruskanPesan(r.FormValue("dari"), r.FormValue("id"), r.FormValue("ke"))
	if err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, map[string]any{"id": id})
}

func (b *Bridge) apiHapus(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	if err := b.HapusUntukSemua(r.FormValue("chat"), r.FormValue("id")); err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, nil)
}

func (b *Bridge) apiBaca(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	if err := b.TandaiDibaca(r.FormValue("chat")); err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, nil)
}

func (b *Bridge) apiKetik(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	mengetik := r.FormValue("mengetik") != "0"
	if err := b.KirimKetik(r.FormValue("chat"), mengetik); err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, nil)
}

func (b *Bridge) apiPoll(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	// aksi=buat (bawaan) atau aksi=pilih
	if r.FormValue("aksi") == "pilih" {
		if err := b.PilihPoll(r.FormValue("chat"), r.FormValue("id"),
			r.FormValue("pilihan")); err != nil {
			jawabGalat(w, http.StatusBadRequest, err)
			return
		}
		jawabOK(w, nil)
		return
	}

	id, err := b.BuatPoll(r.FormValue("chat"), r.FormValue("pertanyaan"),
		r.FormValue("pilihan"), r.FormValue("banyak") == "1")
	if err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, map[string]any{"id": id})
}

func (b *Bridge) apiGrupUbah(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	jid := r.FormValue("jid")

	switch r.FormValue("aksi") {
	case "buat":
		id, err := b.BuatGrup(r.FormValue("nama"), r.FormValue("peserta"))
		if err != nil {
			jawabGalat(w, http.StatusBadRequest, err)
			return
		}
		jawabOK(w, map[string]any{"jid": id})
	case "peserta":
		if err := b.UbahPesertaGrup(jid, r.FormValue("ubah"),
			r.FormValue("peserta")); err != nil {
			jawabGalat(w, http.StatusBadRequest, err)
			return
		}
		jawabOK(w, nil)
	case "gabung":
		id, err := b.GabungGrup(r.FormValue("tautan"))
		if err != nil {
			jawabGalat(w, http.StatusBadRequest, err)
			return
		}
		jawabOK(w, map[string]any{"jid": id})
	case "keluar":
		if err := b.KeluarGrup(jid); err != nil {
			jawabGalat(w, http.StatusBadRequest, err)
			return
		}
		jawabOK(w, nil)
	case "tautan":
		tautan, err := b.TautanGrup(jid, r.FormValue("buat-ulang") == "1")
		if err != nil {
			jawabGalat(w, http.StatusBadRequest, err)
			return
		}
		jawabOK(w, map[string]any{"tautan": tautan})
	default:
		// nama | deskripsi | hanya-admin | terkunci
		if err := b.UbahGrup(jid, r.FormValue("aksi"), r.FormValue("nilai")); err != nil {
			jawabGalat(w, http.StatusBadRequest, err)
			return
		}
		jawabOK(w, nil)
	}
}

func (b *Bridge) apiBlokirUbah(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	if err := b.BlokirKontak(r.FormValue("jid"), r.FormValue("blokir") != "0"); err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, nil)
}

func (b *Bridge) apiStatusSaya(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	if err := b.SetStatus(r.FormValue("teks")); err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, nil)
}

// apiStatus mengembalikan pembaruan status yang belum kedaluwarsa.
func (b *Bridge) apiStatus(w http.ResponseWriter, _ *http.Request) {
	s, err := b.DaftarStatus()
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(s))
}

// apiKirimStatus mengunggah status teks. `warna` boleh heksadesimal
// ("#1FA15A" atau "0xFF1FA15A"); `font` angka gaya WhatsApp.
func (b *Bridge) apiKirimStatus(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	warna := uint32(0xFF1FA15A)
	if v := strings.TrimPrefix(r.FormValue("warna"), "#"); v != "" {
		if n, err := strconv.ParseUint(strings.TrimPrefix(v, "0x"), 16, 64); err == nil {
			warna = uint32(n)
		}
	}
	id, err := b.KirimStatusTeks(r.FormValue("teks"), int64(warna), angka(r, "font", 0))
	if err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, map[string]any{"id": id})
}

// apiKirimStatusMedia mengunggah status gambar/video dari berkas
// lokal. Dipakai untuk pengujian; aplikasi memanggil jembatan
// langsung.
func (b *Bridge) apiKirimStatusMedia(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	id, err := b.KirimStatusMedia(
		r.FormValue("berkas"), r.FormValue("jenis"), r.FormValue("teks"))
	if err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, map[string]any{"id": id})
}

// apiStatusDibaca menandai satu pembaruan status sudah ditonton.
func (b *Bridge) apiStatusDibaca(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	if err := b.TandaiStatusDibaca(
		r.FormValue("pengirim"), r.FormValue("id")); err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, nil)
}

// apiNamaSaya mengganti nama tampilan (push name) akun ini.
func (b *Bridge) apiNamaSaya(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	if err := b.SetNamaSaya(r.FormValue("nama")); err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, nil)
}

// apiRiwayat meminta HP primer mengunggah potongan riwayat lama.
func (b *Bridge) apiRiwayat(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	if err := b.MintaRiwayat(r.FormValue("chat"), angka(r, "jumlah", 50)); err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, map[string]any{
		"catatan": "permintaan terkirim — HP primer akan mengunggah potongan riwayat; pantau /diagnosa",
	})
}

// apiKehadiran berlangganan indikator online/mengetik satu chat.
func (b *Bridge) apiKehadiran(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	if err := b.BerlanggananKehadiran(r.FormValue("jid")); err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, nil)
}

// apiFotoGrup mengganti foto profil grup.
func (b *Bridge) apiFotoGrup(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	id, err := b.SetFotoGrup(r.FormValue("jid"), r.FormValue("berkas"))
	if err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, map[string]any{"id": id})
}

// apiCari mencari teks di seluruh percakapan.
func (b *Bridge) apiCari(w http.ResponseWriter, r *http.Request) {
	kueri := strings.TrimSpace(r.FormValue("q"))
	if kueri == "" {
		jawabGalat(w, http.StatusBadRequest, errString("parameter q wajib"))
		return
	}
	s, err := b.CariPesan(kueri, angka(r, "batas", 100))
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(s))
}

// apiBerbintang mengembalikan pesan yang dibintangi.
func (b *Bridge) apiBerbintang(w http.ResponseWriter, r *http.Request) {
	s, err := b.ListBerbintang(angka(r, "batas", 200))
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(s))
}

// apiBintang memasang/melepas bintang pada satu pesan.
func (b *Bridge) apiBintang(w http.ResponseWriter, r *http.Request) {
	if !butuhPost(w, r) {
		return
	}
	chat := r.FormValue("chat")
	id := r.FormValue("id")
	if chat == "" || id == "" {
		jawabGalat(w, http.StatusBadRequest, errString("parameter chat dan id wajib"))
		return
	}
	on := r.FormValue("on") != "0" && r.FormValue("on") != "false"
	if err := b.Bintangi(chat, id, on); err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	jawabOK(w, nil)
}

// apiCekNomor memeriksa apakah nomor terdaftar di WhatsApp.
func (b *Bridge) apiCekNomor(w http.ResponseWriter, r *http.Request) {
	// Terima daftar dipisah koma, lebih ramah untuk dicoba manual.
	nomor := strings.TrimSpace(r.FormValue("nomor"))
	if nomor == "" {
		jawabGalat(w, http.StatusBadRequest, errString("parameter nomor wajib"))
		return
	}
	bagian := strings.Split(nomor, ",")
	bersih := make([]string, 0, len(bagian))
	for _, s := range bagian {
		if s = strings.TrimSpace(s); s != "" {
			bersih = append(bersih, s)
		}
	}
	data, err := json.Marshal(bersih)
	if err != nil {
		jawabGalat(w, http.StatusBadRequest, err)
		return
	}
	s, err := b.CekNomor(string(data))
	if err != nil {
		jawabGalat(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(s))
}
