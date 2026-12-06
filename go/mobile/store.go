// =========================================================
//  WhatsPett — penyimpanan (SQLite)
//
//  Skema ini adalah padanan Go dari `Project 1.1/server/db.mjs`.
//  Yang dipindah: riwayat pesan, daftar chat, reaksi, media,
//  dan dua fitur yang paling dijaga:
//
//    - TAHAN pesan ditarik (kolom `ditahan` + `cadangan_*`)
//    - pesan SEKALI LIHAT (kolom `sekali_*`)
//
//  Alasan tiap kolom ada dijelaskan di db.mjs; di sini hanya
//  ringkasnya supaya kode tetap terbaca.
// =========================================================

package mobile

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Chat adalah satu baris daftar percakapan.
type Chat struct {
	JID         string `json:"jid"`
	Nama        string `json:"nama"`
	Terakhir    string `json:"terakhir"`
	Waktu       int64  `json:"waktu"`
	Diarsip     bool   `json:"diarsip"`
	Dibisukan   bool   `json:"dibisukan"`
	Grup        bool   `json:"grup"`
	Disematkan  bool   `json:"disematkan"`
	BelumDibaca int    `json:"belumDibaca"`
	FotoBerkas  string `json:"fotoBerkas,omitempty"`
	Tentang     string `json:"tentang,omitempty"`
	Anggota     int    `json:"anggota,omitempty"`

	// Nomor adalah nomor telepon orang ini (digit, tanpa "+"), dipakai
	// UI saat judul tidak punya nama. Percakapan yang tersimpan sebagai
	// LID tidak punya nomor di JID-nya, jadi digit LID sempat tampil
	// sebagai "nomor" chat; nilainya diisi `segarkanNamaChatDaftar`
	// lewat pasangan LID↔nomor.
	Nomor string `json:"nomor,omitempty"`

	// NamaKustom adalah nama percakapan yang DIKETIK PENGGUNA.
	//
	// Tidak ikut dikirim ke UI (`json:"-"`), hanya dipakai di dalam
	// Go untuk memutuskan apakah nama boleh disegarkan dari tabel
	// `kontak`. Tanpa penanda ini, penyegaran nama akan menimpa nama
	// pilihan pengguna sendiri.
	NamaKustom string `json:"-"`
}

// Pesan adalah satu gelembung percakapan, sudah dalam bentuk
// TAMPILAN: pesan yang ditahan memakai isi cadangan, dan isi
// pesan sekali lihat disembunyikan sampai dibuka.
type Pesan struct {
	ChatJID       string `json:"chatJid"`
	ID            string `json:"id"`
	Pengirim      string `json:"pengirim"`
	Nama          string `json:"nama"`
	// NomorPengirim diisi HANYA saat nama pengirim masih push name
	// (orangnya tidak ada di buku telepon). UI menampilkannya di kanan
	// baris nama gelembung grup, seperti WhatsApp.
	NomorPengirim string `json:"nomorPengirim,omitempty"`
	DariSaya      bool   `json:"dariSaya"`
	Waktu         int64  `json:"waktu"`
	Jenis         string `json:"jenis"`
	Teks          string `json:"teks"`
	BalasID       string `json:"balasId,omitempty"`
	BalasPengirim string `json:"balasPengirim,omitempty"`
	BalasTeks     string `json:"balasTeks,omitempty"`
	MediaMime     string `json:"mediaMime,omitempty"`
	MediaBerkas   string `json:"mediaBerkas,omitempty"`
	MediaNama     string `json:"mediaNama,omitempty"`
	MediaUkuran   int64  `json:"mediaUkuran,omitempty"`
	PTT           bool   `json:"ptt"`
	Durasi        int64  `json:"durasi,omitempty"`
	Bintang       bool   `json:"bintang"`
	Diteruskan    bool   `json:"diteruskan"`
	Dihapus       bool   `json:"dihapus"`
	Ditahan       bool   `json:"ditahan"`
	SekaliLihat   bool   `json:"sekaliLihat"`
	SekaliIsi     bool   `json:"sekaliIsi"`
	SekaliDibuka  bool   `json:"sekaliDibuka"`

	// --- Fitur WhatsApp yang lebih luas ---------------------
	//
	// Semua field di bawah ini bersifat tambahan. Tidak ada yang
	// mengubah cara sekali-lihat atau tahan-tarik dibaca/ditulis.

	// Status pengiriman: 0=menunggu, 1=terkirim, 2=diterima,
	// 3=dibaca. Hanya bermakna untuk pesan kita sendiri.
	Status int `json:"status,omitempty"`
	// Waktu pesan diedit; 0 berarti belum pernah.
	EditWaktu int64 `json:"editWaktu,omitempty"`
	// Reaksi yang menempel di pesan ini.
	Reaksi []Reaksi `json:"reaksi,omitempty"`
	// Titik peta untuk pesan lokasi.
	Lintang float64 `json:"lintang,omitempty"`
	Bujur   float64 `json:"bujur,omitempty"`
	// Isi vCard untuk pesan kontak.
	VCard string `json:"vcard,omitempty"`
	// Pertanyaan polling; kosong untuk pesan biasa.
	Poll *Poll `json:"poll,omitempty"`
	// Pratinjau tautan yang dikirim WhatsApp bersama pesannya. Isinya
	// metadata yang SUDAH disiapkan server (judul/deskripsi/URL),
	// bukan hasil mengambil halaman web sendiri — jadi tidak ada
	// permintaan jaringan yang bisa disalahgunakan (SSRF).
	Pratinjau *Pratinjau `json:"pratinjau,omitempty"`
	// Orang yang DI-TAG di teks ("@nama"). JID dipakai UI untuk
	// membuka kontaknya, Nama untuk menandai bagian teks yang
	// disorot biru. Disimpan supaya sorotan tetap ada setelah
	// aplikasi dibuka ulang.
	Sebutan []Sebutan `json:"sebutan,omitempty"`
	// Dibaca menandai pembaruan status yang sudah dilihat. Hanya
	// bermakna untuk baris ber-chat_jid `status@broadcast`.
	Dibaca bool `json:"dibaca,omitempty"`
	// Warna latar status teks (ARGB) dan gaya hurufnya. Hanya
	// bermakna untuk status; dikirim WhatsApp di ExtendedTextMessage.
	Warna int64 `json:"warna,omitempty"`
	Font  int64 `json:"font,omitempty"`

	// Stiker bersuara: WhatsApp mengirim audio bersama beberapa
	// stiker (StickerMessage.audioMessage). AudioStiker adalah nama
	// berkas audio di folder media, AudioMime penanda bahwa stiker
	// ini memang bersuara. AudioMime sengaja tetap terisi walau
	// berkasnya belum diunduh, supaya UI bisa menampilkan ikon
	// suara dan tombol putar sejak awal.
	AudioStiker string `json:"audioStiker,omitempty"`
	AudioMime   string `json:"audioMime,omitempty"`

	// Lagu yang dipakai pembuat status (ExtendedTextMessage /
	// ImageMessage.MusicMetadata → EmbeddedMusic). Hanya bermakna
	// untuk baris status; judul + artisnya ditampilkan di bawah
	// nama pembuat status, seperti di WhatsApp.
	Lagu      string `json:"lagu,omitempty"`
	LaguArtis string `json:"laguArtis,omitempty"`

	// suaraMuMuat menyimpan bahan mentah audio stiker untuk
	// diunduh. Tidak pernah dikirim ke UI (json:"-"), hanya
	// dipakai di dalam Go saat pesan baru disimpan.
	suaraMuat any `json:"-"`
}

// Sebutan adalah satu orang yang di-tag di dalam teks pesan.
type Sebutan struct {
	JID  string `json:"jid"`
	Nama string `json:"nama,omitempty"`
}

// Pratinjau adalah kartu tautan yang menempel di pesan teks.
type Pratinjau struct {
	URL       string `json:"url,omitempty"`
	Judul     string `json:"judul,omitempty"`
	Deskripsi string `json:"deskripsi,omitempty"`
}

// Reaksi adalah satu emoji dari satu pengirim.
type Reaksi struct {
	Pengirim string `json:"pengirim"`
	Nama     string `json:"nama,omitempty"`
	Emoji    string `json:"emoji"`
	DariSaya bool   `json:"dariSaya,omitempty"`
}

// Poll adalah pertanyaan polling beserta pilihan dan suaranya.
type Poll struct {
	Nama       string      `json:"nama"`
	Pilihan    []string    `json:"pilihan"`
	BisaBanyak bool        `json:"bisaBanyak"`
	Suara      []PollSuara `json:"suara,omitempty"`
}

// PollSuara adalah suara satu orang. `Pilihan` berisi indeks
// (0-based) pilihan yang dipilih.
type PollSuara struct {
	Pemilih string `json:"pemilih"`
	Pilihan []int  `json:"pilihan"`
}

// AnggotaGrup adalah satu baris keanggotaan grup.
type AnggotaGrup struct {
	JID      string `json:"jid"`
	Nama     string `json:"nama,omitempty"`
	Admin    bool   `json:"admin"`
	DariSaya bool   `json:"dariSaya,omitempty"`
}

// HasilSekaliLihat dikembalikan saat pemakai menekan "buka".
// `Sebab` kosong berarti berhasil; kalau tidak kosong, isinya
// menjelaskan kenapa tidak bisa dibuka.
type HasilSekaliLihat struct {
	Sebab  string `json:"sebab"`
	Jenis  string `json:"jenis"`
	Teks   string `json:"teks"`
	Mime   string `json:"mediaMime"`
	Berkas string `json:"mediaBerkas"`
	Nama   string `json:"mediaNama"`
}

// Store memegang koneksi SQLite.
type Store struct{ db *sql.DB }

// Skema. Satu migrasi saja: aplikasi baru, tidak ada basis data
// lama yang harus di-upgrade.
var skema = []string{
	`create table if not exists chat (
		jid            text primary key,
		nama           text not null default '',
		nama_kustom    text,
		terakhir       text,
		terakhir_waktu integer not null default 0,
		diarsip        integer not null default 0,
		dibisukan      integer not null default 0
	)`,

	`create table if not exists pesan (
		chat_jid             text not null,
		id                   text not null,
		pengirim             text not null default '',
		pengirim_nama        text,
		dari_saya            integer not null default 0,
		waktu                integer not null default 0,
		jenis                text not null default 'teks',
		teks                 text,
		media_mime           text,
		media_berkas         text,
		media_ukuran         integer,
		media_nama           text,
		media_path           text,
		media_kunci          blob,
		media_sha            blob,
		media_enc_sha        blob,
		ptt                  integer not null default 0,
		media_durasi         integer,
		balas_id             text,
		balas_pengirim       text,
		balas_teks           text,
		dihapus              integer not null default 0,
		bintang              integer not null default 0,
		diteruskan           integer not null default 0,
		sementara_ms         integer,
		ditahan              integer not null default 0,
		cadangan_teks        text,
		cadangan_jenis       text,
		cadangan_media_berkas text,
		cadangan_media_mime  text,
		cadangan_media_ukuran integer,
		cadangan_media_nama  text,
		ditahan_waktu        integer,
		sekali_lihat         integer not null default 0,
		sekali_isi           integer not null default 0,
		sekali_dibuka        integer not null default 0,
		sekali_dibuka_waktu  integer,
		pernah_sekali_lihat  integer not null default 0,
		primary key (chat_jid, id)
	)`,

	`create index if not exists idx_pesan_waktu on pesan (chat_jid, waktu desc)`,
	`create index if not exists idx_pesan_bintang on pesan (bintang, waktu desc)`,

	`create table if not exists reaksi (
		chat_jid text not null,
		pesan_id text not null,
		pengirim text not null,
		emoji    text not null,
		waktu    integer not null,
		primary key (chat_jid, pesan_id, pengirim)
	)`,

	// Siapa saja yang sudah membaca pesan KITA di grup. Tabel baru dan
	// berdiri sendiri; tidak menyentuh data pesan.
	`create table if not exists tanda_terima (
		chat_jid text not null,
		pesan_id text not null,
		jid      text not null,
		status   integer not null default 0,
		waktu    integer not null default 0,
		primary key (chat_jid, pesan_id, jid)
	)`,

	`create index if not exists idx_tanda_terima on tanda_terima (chat_jid, pesan_id)`,

	// Riwayat panggilan akun (terlihat dari perangkat tertaut).
	// Tabel baru, tidak menyentuh data pesan.
	`create table if not exists panggilan (
		id     text primary key,
		jid    text not null default '',
		nama   text not null default '',
		media  text not null default 'suara',
		arah   text not null default 'masuk',
		status text not null default 'berdering',
		waktu  integer not null default 0,
		durasi integer not null default 0
	)`,

	`create index if not exists idx_panggilan_waktu on panggilan (waktu desc)`,

	// Pesan tersemat per percakapan ("Sematkan pesan"). WhatsApp
	// mengizinkan sampai tiga pesan tersemat sekaligus; kuncinya
	// gabungan (chat, pesan) supaya beberapa sematan bisa hidup
	// berdampingan. Tabel `semat` yang lama tetap dibiarkan: isinya
	// disalin sekali ke tabel ini oleh `pindahkanSematLama`.
	`create table if not exists semat_pesan (
		chat_jid text not null,
		pesan_id text not null,
		waktu    integer not null default 0,
		primary key (chat_jid, pesan_id)
	)`,

	`create table if not exists nama_pengirim (
		jid           text primary key,
		nama          text not null,
		nama_whatsapp text,
		kustom        integer not null default 0,
		diperbarui    integer
	)`,

	// ---------------------------------------------------------
	//  Tabel untuk fitur WhatsApp yang lebih luas.
	//
	//  Semuanya BARU dan berdiri sendiri: tidak ada satu pun yang
	//  menyentuh kolom sekali-lihat atau cadangan_* milik fitur
	//  tahan-tarik. Kalau tabel ini rusak, fitur inti tetap utuh.
	// ---------------------------------------------------------

	// kontak menyimpan buku alamat: nama, status, foto, blokir.
	`create table if not exists kontak (
		jid           text primary key,
		nama          text not null default '',
		nama_whatsapp text,
		kustom        integer not null default 0,
		tentang       text,
		foto_id       text,
		foto_berkas   text,
		foto_diperbarui integer,
		diblokir      integer not null default 0,
		diperbarui    integer
	)`,

	// poll menyimpan pertanyaan; pilihannya JSON array.
	`create table if not exists poll (
		chat_jid    text not null,
		pesan_id    text not null,
		nama        text not null default '',
		pilihan     text not null default '[]',
		pilih_banyak integer not null default 0,
		primary key (chat_jid, pesan_id)
	)`,

	// poll_vote menyimpan suara; `pilihan` JSON array indeks.
	`create table if not exists poll_vote (
		chat_jid text not null,
		pesan_id text not null,
		pemilih  text not null,
		pilihan  text not null default '[]',
		waktu    integer not null default 0,
		primary key (chat_jid, pesan_id, pemilih)
	)`,

	// anggota_grup menyimpan keanggotaan + status admin.
	`create table if not exists anggota_grup (
		chat_jid text not null,
		jid      text not null,
		admin    integer not null default 0,
		primary key (chat_jid, jid)
	)`,

	`create index if not exists idx_poll_vote on poll_vote (chat_jid, pesan_id)`,
	`create index if not exists idx_anggota on anggota_grup (chat_jid)`,

	// pasangan_jid mencatat bahwa dua bentuk JID adalah ORANG YANG
	// SAMA: nomor telepon (`6281@s.whatsapp.net`) dan LID
	// (`1041@lid`).
	//
	// Mengapa perlu tabel sendiri: WhatsApp makin sering memakai LID
	// sebagai alamat percakapan. Satu orang lalu punya DUA baris chat
	// — satu dari masa pesan memakai nomor, satu dari masa pesan
	// memakai LID — dan daftar percakapan menampilkan orang yang sama
	// dua kali. whatsmeow punya peta LID↔nomor, tapi isinya hanya
	// terisi dari metadata yang kebetulan lewat; pesan yang datang
	// membawa pasangannya sendiri di `SenderAlt`/`RecipientAlt`, dan
	// itu kita simpan di sini supaya penggabungan tidak bergantung
	// pada kelengkapan peta pihak lain.
	//
	// `lid` dan `pn` disimpan dalam bentuk TANPA akhiran perangkat
	// (`:63`) dan tanpa server, karena nomor perangkat bukan orang
	// lain.
	`create table if not exists pasangan_jid (
		lid     text primary key,
		pn      text not null,
		sumber  text not null default '',
		dibuat  integer not null default 0
	)`,
	`create index if not exists idx_pasangan_pn on pasangan_jid (pn)`,

	// setelan menyimpan preferensi LOKAL yang tidak dikirim ke
	// WhatsApp (mis. indikator mengetik). Tabel kecil kunci/nilai:
	// tanpa ini, preferensi yang hanya berlaku di perangkat ini tidak
	// punya tempat menetap dan hilang tiap aplikasi dibuka ulang.
	`create table if not exists setelan (
		kunci text primary key,
		nilai text not null
	)`,

	// auto_balas mencatat chat mana yang dibalas otomatis oleh
	// asisten AI. Hanya chat yang AKTIF yang punya baris di sini;
	// menghapus baris berarti mematikan balasan otomatis untuk chat
	// itu. Pilihan disimpan per perangkat, tidak dikirim ke WhatsApp.
	`create table if not exists auto_balas (
		chat_jid text primary key,
		dibuat   integer not null default 0
	)`,
}

// migrasi dijalankan SETELAH skema, setiap kali basis data dibuka.
// Semua perintah di sini WAJIB idempoten: aplikasi membukanya
// berulang kali sepanjang umur basis data.
var migrasi = []string{
	// Dulu pesan teks biasa tersimpan berjenis 'lain', karena
	// pemetaan hanya mengenali media dan sisanya jatuh ke nilai
	// bawaan. Akibatnya daftar chat menampilkan "[media]" untuk
	// percakapan yang isinya teks, dan UI tidak bisa membedakan
	// pesan teks dari jenis yang belum dikenal.
	`update pesan set jenis = 'teks'
	  where jenis = 'lain' and coalesce(teks, '') <> ''`,

	// Status (pembaruan) kini disimpan di tabel `pesan` dengan
	// chat_jid`status@broadcast`, tanpa baris `chat`. Dulu baris
	// status dipindahkan ke tabel `status` dan DIHAPUS dari `pesan`
	// pada setiap pembukaan basis data; akibatnya media status tidak
	// pernah punya bahan unduhan dan status yang baru masuk ikut
	// terhapus saat aplikasi dibuka ulang. Migrasi itu dihapus.
	//
	// Baris `chat` semu sisa versi lama tetap dibuang supaya tidak
	// muncul di daftar percakapan.
	`delete from chat where jid = 'status@broadcast'`,
}

// kolomTambahan adalah kolom yang ditambahkan setelah rilis pertama.
// `create table if not exists` tidak menambah kolom ke tabel yang
// sudah ada, jadi tiap kolom baru harus lewat ALTER TABLE — dan
// ALTER TABLE menolak kolom yang sudah ada, maka kita periksa dulu.
//
// Bentuk: {tabel, kolom, definisi}
var kolomTambahan = []struct{ tabel, kolom, definisi string }{
	// Status pengiriman untuk centang: 0=menunggu, 1=terkirim,
	// 2=diterima, 3=dibaca.
	{"pesan", "status", "integer not null default 0"},
	// Judul & artis lagu yang dipakai pembuat status.
	{"pesan", "lagu", "text"},
	{"pesan", "lagu_artis", "text"},
	// Berapa kali satu orang membuka status yang sama.
	{"tanda_terima", "kali", "integer not null default 0"},
	// Waktu pesan diedit (0 = belum pernah).
	{"pesan", "edit_waktu", "integer not null default 0"},
	// Titik peta untuk pesan lokasi.
	{"pesan", "lintang", "real"},
	{"pesan", "bujur", "real"},
	// Isi vCard untuk pesan kontak.
	{"pesan", "vcard", "text"},
	// Penanda pesan suara (PTT) dan durasinya dalam detik.
	// Keduanya ditambahkan bersama fitur rekam suara; tanpa baris
	// di sini, basis data lama tetap tanpa kolom `ptt` dan SETIAP
	// query pesan gagal ("no such column: p.ptt") sehingga semua
	// percakapan tampil kosong setelah pembaruan aplikasi.
	{"pesan", "ptt", "integer not null default 0"},
	{"pesan", "media_durasi", "integer"},

	// Stiker bersuara: audio yang dikirim bersama stiker. Kolom
	// aplikasi (`audio_stiker`, `audio_mime`) dipisah dari kolom
	// kunci unduhan supaya stiker dari riwayat tetap bisa
	// mengunduh suaranya belakangan, seperti media lain.
	{"pesan", "audio_mime", "text"},
	{"pesan", "audio_stiker", "text"},
	{"pesan", "audio_path", "text"},
	{"pesan", "audio_kunci", "blob"},
	{"pesan", "audio_sha", "blob"},
	{"pesan", "audio_enc_sha", "blob"},

	// Percakapan disematkan di atas daftar.
	{"chat", "disematkan", "integer not null default 0"},
	// Jumlah pesan belum dibaca.
	{"chat", "belum_dibaca", "integer not null default 0"},
	// Foto profil percakapan/grup yang sudah diunduh.
	{"chat", "foto_berkas", "text"},
	{"chat", "foto_id", "text"},
	// Deskripsi grup.
	{"chat", "tentang", "text"},

	// Nama dari buku telepon HP. Dipisah dari `nama` dan
	// `nama_whatsapp` karena sumbernya berbeda dan prioritasnya
	// berbeda: WhatsApp sendiri menampilkan nama buku telepon,
	// bukan push name. Tanpa kolom ini, sinkronisasi buku telepon
	// akan langsung tertimpa lagi setiap kali WhatsApp mengirim
	// push name — persis bug yang membuat nama kontak berbeda dari
	// WhatsApp asli.
	{"kontak", "nama_hp", "text"},

	// Kontak disematkan di atas daftar buku alamat. Sama seperti
	// `chat.disematkan`, tetapi berlaku per baris `kontak`: tanpa
	// kolom ini pilihan pengguna hilang tiap aplikasi dibuka ulang.
	{"kontak", "disematkan", "integer not null default 0"},

	// Bahan mentah untuk MENGUNDUH media yang belum tersimpan.
	//
	// Riwayat sengaja tidak mengunduh media (satu potongan bisa
	// berisi ratusan berkas), jadi barisnya tersimpan tanpa
	// `media_berkas`. Sebelum kolom ini ada, kunci unduhannya ikut
	// terbuang: `petakanPesan` hanya menyimpan jenis, MIME, dan
	// ukuran. Akibatnya media dari riwayat TIDAK PERNAH bisa
	// diunduh — bukan gagal, memang tidak ada bahannya. Itulah
	// sebab stiker tampil "belum terunduh" selamanya.
	{"pesan", "media_path", "text"},
	{"pesan", "media_kunci", "blob"},
	{"pesan", "media_sha", "blob"},
	{"pesan", "media_enc_sha", "blob"},

	// Kartu pratinjau tautan (JSON: url/judul/deskripsi) yang
	// menempel di pesan teks.
	{"pesan", "pratinjau", "text"},
	// Orang yang di-tag di teks (JSON: [{jid,nama}]). Tanpa kolom
	// ini, "@nama" hanya bisa ditampilkan sebagai teks biasa —
	// tidak bisa disorot biru atau dibuka kontaknya.
	{"pesan", "sebutan", "text"},
	// Sudah dilihat untuk baris status (`status@broadcast`). Cincin
	// di tab Status memakai ini untuk membedakan pembaruan baru dan
	// yang sudah ditonton.
	{"pesan", "status_dibaca", "integer not null default 0"},
	// Warna latar dan gaya huruf status teks. WhatsApp mengirimnya
	// di ExtendedTextMessage; tanpa kolom ini status teks orang
	// selalu tampil di atas gradasi bawaan.
	{"pesan", "status_warna", "integer"},
	{"pesan", "status_font", "integer"},
}

// adaKolom melaporkan apakah `tabel`.`kolom` sudah ada.
func adaKolom(db *sql.DB, tabel, kolom string) (bool, error) {
	rows, err := db.Query(`select name from pragma_table_info(?)`, tabel)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var nama string
		if err := rows.Scan(&nama); err != nil {
			return false, err
		}
		if nama == kolom {
			return true, nil
		}
	}
	return false, rows.Err()
}

// tambahKolomBaru menjalankan ALTER TABLE hanya untuk kolom yang
// belum ada. Aman dipanggil setiap kali basis data dibuka.
func tambahKolomBaru(db *sql.DB) error {
	for _, k := range kolomTambahan {
		ada, err := adaKolom(db, k.tabel, k.kolom)
		if err != nil {
			return fmt.Errorf("periksa kolom %s.%s: %w", k.tabel, k.kolom, err)
		}
		if ada {
			continue
		}
		_, err = db.Exec(fmt.Sprintf(
			`alter table %s add column %s %s`, k.tabel, k.kolom, k.definisi))
		if err != nil {
			return fmt.Errorf("tambah kolom %s.%s: %w", k.tabel, k.kolom, err)
		}
	}
	return nil
}

// bukaStore membuka (atau membuat) basis data aplikasi.
func bukaStore(berkas string) (*Store, error) {
	dsn := "file:" + berkas +
		"?_pragma=busy_timeout(10000)" +
		"&_pragma=foreign_keys(1)" +
		"&_pragma=journal_mode(WAL)" +
		"&_pragma=synchronous(NORMAL)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("buka store: %w", err)
	}

	// Satu koneksi: SQLite hanya punya satu penulis, dan dengan
	// satu koneksi urutan tulis pasti terjaga.
	db.SetMaxOpenConns(1)

	for _, s := range skema {
		if _, err := db.Exec(s); err != nil {
			db.Close()
			return nil, fmt.Errorf("skema: %w", err)
		}
	}

	for _, m := range migrasi {
		if _, err := db.Exec(m); err != nil {
			db.Close()
			return nil, fmt.Errorf("migrasi: %w", err)
		}
	}

	if err := tambahKolomBaru(db); err != nil {
		db.Close()
		return nil, err
	}

	// Tabel `semat` lama hanya menyimpan satu sematan per percakapan.
	// Pindahkan isinya ke `semat_pesan` sekali, lalu sisakan tabel lama
	// (tidak di-drop karena berkas ini juga membuka basis data versi
	// lama). Aman dipanggil berulang: baris yang sudah pindah diabaikan.
	if err := (&Store{db: db}).pindahkanSematLama(); err != nil {
		db.Close()
		return nil, fmt.Errorf("pindah semat lama: %w", err)
	}

	// Buang nama tersamar yang terlanjur tersimpan sebelum bug ini
	// diperbaiki. Dijalankan di sini (bukan di `migrasi`) karena
	// aturannya ada di Go: yang dinilai "tersamar" adalah deretan
	// karakter yang mustahil ada di nomor telepon, dan itu tidak bisa
	// dinyatakan sebagai perintah SQL biasa.
	if err := (&Store{db: db}).bersihkanNamaSamar(); err != nil {
		db.Close()
		return nil, fmt.Errorf("bersihkan nama tersamar: %w", err)
	}

	return &Store{db: db}, nil
}

func (s *Store) tutup() { _ = s.db.Close() }

func sekar() int64 { return time.Now().UnixMilli() }

// ---------------------------------------------------------
//  Daftar chat
// ---------------------------------------------------------

func (s *Store) simpanChat(jid, nama, terakhir string, waktu int64) error {
	_, err := s.db.Exec(`
		insert into chat (jid, nama, terakhir, terakhir_waktu) values (?, ?, ?, ?)
		on conflict(jid) do update set
			nama = case
				when coalesce(chat.nama_kustom, '') = '' and excluded.nama <> '' then excluded.nama
				else chat.nama end,
			terakhir = case
				when excluded.terakhir_waktu >= chat.terakhir_waktu then excluded.terakhir
				else chat.terakhir end,
			terakhir_waktu = case
				when excluded.terakhir_waktu >= chat.terakhir_waktu then excluded.terakhir_waktu
				else chat.terakhir_waktu end`,
		jid, nama, terakhir, waktu)
	return err
}

// jumlahPesan menghitung seluruh pesan tersimpan. Dipakai /diagnosa
// untuk membuktikan riwayat benar-benar masuk, bukan hanya chat-nya.
func (s *Store) jumlahPesan() (int, error) {
	var n int
	err := s.db.QueryRow(`select count(*) from pesan`).Scan(&n)
	return n, err
}

// pesanTertua mengembalikan pesan paling lama yang tersimpan di
// sebuah percakapan. Dipakai sebagai titik mundur saat meminta
// riwayat: HP primer akan mengirim pesan yang LEBIH LAMA dari ini.
//
// Catatan: ambilPesan() TIDAK bisa dipakai untuk ini — ia mengurutkan
// dari yang terbaru, jadi ps[0] adalah pesan paling BARU. Memakai
// pesan terbaru sebagai titik mundur membuat permintaan riwayat
// dijawab kosong.
func (s *Store) pesanTertua(chat string) (Pesan, bool) {
	rows, err := s.db.Query(`select `+kolomTampil+`
		  from pesan p where p.chat_jid = ? order by p.waktu asc limit 1`, chat)
	if err != nil {
		return Pesan{}, false
	}
	defer rows.Close()
	if !rows.Next() {
		return Pesan{}, false
	}
	p, err := bacaPesan(rows)
	if err != nil {
		return Pesan{}, false
	}
	p.ChatJID = chat
	return p, true
}

// chatTerbaru mengembalikan JID percakapan yang paling akhir
// aktif, atau string kosong kalau belum ada.
func (s *Store) chatTerbaru() (string, error) {
	var jid string
	err := s.db.QueryRow(
		`select jid from chat order by terakhir_waktu desc limit 1`).Scan(&jid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return jid, nil
}

// daftarChat mengembalikan percakapan terurut dari yang terbaru.
func (s *Store) daftarChat() ([]Chat, error) {
	peta := s.petaPasangan()
	// Awalan cuplikan memakai nama KONTAK (buku telepon), sama seperti
	// gelembung pesan — bukan username WhatsApp yang menempel di pesan.
	namaPengirim, _ := s.petaNamaOrang(peta, true)
	rows, err := s.db.Query(`
		select c.jid,
		       coalesce(nullif(coalesce(c.nama_kustom, ''), ''), c.nama, ''),
		       coalesce(c.terakhir, ''),
		       c.terakhir_waktu,
		       c.diarsip, c.dibisukan,
		       coalesce(c.disematkan, 0), coalesce(c.belum_dibaca, 0),
		       coalesce(c.foto_berkas, ''), coalesce(c.tentang, ''),
		       (select count(*) from anggota_grup a where a.chat_jid = c.jid),
		       coalesce(c.nama_kustom, ''),
		       coalesce((
		           select p.pengirim
		             from pesan p
		            where p.chat_jid = c.jid
		            order by p.waktu desc, p.rowid desc
		            limit 1), ''),
		       coalesce((
		           select p.pengirim_nama
		             from pesan p
		            where p.chat_jid = c.jid
		            order by p.waktu desc, p.rowid desc
		            limit 1), ''),
		       coalesce((
		           select p.dari_saya
		             from pesan p
		            where p.chat_jid = c.jid
		            order by p.waktu desc, p.rowid desc
		            limit 1), 0)
		  from chat c
		 order by c.disematkan desc, c.terakhir_waktu desc`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Chat, 0, 16)
	for rows.Next() {
		var c Chat
		var diarsip, dibisukan, disematkan, dariSaya int
		var pengirimJID, pengirimNama string
		if err := rows.Scan(&c.JID, &c.Nama, &c.Terakhir, &c.Waktu,
			&diarsip, &dibisukan, &disematkan, &c.BelumDibaca,
			&c.FotoBerkas, &c.Tentang, &c.Anggota, &c.NamaKustom,
			&pengirimJID, &pengirimNama, &dariSaya); err != nil {
			return nil, err
		}
		// Daftar chat menampilkan "Pengirim: cuplikan", sama seperti
		// WhatsApp untuk grup. Chat pribadi tidak perlu awalan: judul
		// barisnya sudah nama orang itu.
		pengirim := ""
		switch {
		case dariSaya == 1:
			pengirim = "Anda"
		case strings.HasSuffix(c.JID, "@g.us"):
			k := kunciKontak(pengirimJID)
			if pn, ada := peta[k]; ada {
				k = pn
			}
			if n, ada := namaPengirim[k]; ada && namaBerguna(n) {
				pengirim = n
			}
			// Belum ada di buku telepon: pakai nama yang dibawa
			// pesannya, seperti WhatsApp.
			if pengirim == "" {
				pengirim = pengirimNama
			}
		}
		if c.Terakhir != "" && pengirim != "" {
			c.Terakhir = pengirim + ": " + c.Terakhir
		}
		c.Diarsip = diarsip == 1
		c.Dibisukan = dibisukan == 1
		c.Disematkan = disematkan == 1
		c.Grup = strings.HasSuffix(c.JID, "@g.us")
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Satu orang bisa punya dua baris chat (nomor telepon dan LID).
	// Satukan supaya daftar percakapan tidak menampilkannya dua kali.
	// Lihat gabung.go.
	return gabungChat(out, peta), nil
}

// simpanStatus mencatat satu pembaruan status di tabel `pesan`
// dengan chat_jid `status@broadcast`.
//
// Status sengaja TIDAK membuat baris `chat`, jadi tidak pernah muncul
// di daftar percakapan. Menumpang tabel `pesan` membuat semua mesin
// media (kunci unduhan, berkas lokal, MIME) langsung bekerja untuk
// status tanpa jalur kedua yang harus dijaga terpisah.
func (s *Store) simpanStatus(p Pesan) (bool, error) {
	p.ChatJID = chatStatus
	ubah, err := s.simpanPesan(p, p.Diteruskan)
	if err != nil {
		return ubah, err
	}
	// `simpanPesan` sengaja MENAHAN pembaruan baris yang sudah ada
	// (penjaga sekali-lihat / pesan belum terbaca). Untuk status, itu
	// ikut menutup pintu bagi metadata lagu yang baru menyusul pada
	// kedatangan berikutnya — akibatnya judul musik status tidak
	// pernah muncul walau lagunya ada. Dua kolom ini diperbarui
	// langsung, di luar penjaga itu.
	if p.Lagu != "" || p.LaguArtis != "" {
		if _, err := s.db.Exec(`
			update pesan
			   set lagu = coalesce(nullif(?, ''), lagu),
			       lagu_artis = coalesce(nullif(?, ''), lagu_artis)
			 where chat_jid = ? and id = ?`,
			p.Lagu, p.LaguArtis, chatStatus, p.ID); err != nil {
			return ubah, err
		}
	}
	return ubah, nil
}

// chatStatus adalah ID percakapan semu tempat WhatsApp mengirim
// pembaruan status.
const chatStatus = "status@broadcast"

// daftarStatus mengembalikan status yang belum kedaluwarsa, urut
// LAMA->BARU supaya pemutar menampilkan dari yang paling tua.
func (s *Store) daftarStatus(sejak int64) ([]Pesan, error) {
	rows, err := s.db.Query(`select `+kolomTampil+`
		  from pesan p
		 where p.chat_jid = ? and p.waktu >= ?
		 order by p.waktu asc
		 limit 1000`, chatStatus, sejak)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Pesan, 0, 32)
	for rows.Next() {
		p, err := bacaPesan(rows)
		if err != nil {
			return nil, err
		}
		p.ChatJID = chatStatus
		out = append(out, p)
	}
	return out, rows.Err()
}

// tandaiStatusDibaca menandai satu pembaruan sudah ditonton.
func (s *Store) tandaiStatusDibaca(pengirim, id string) error {
	_, err := s.db.Exec(`
		update pesan set status_dibaca = 1
		 where chat_jid = ? and id = ? and pengirim = ?`, chatStatus, id, pengirim)
	return err
}

// hapusStatusKedaluwarsa membuang baris status yang lebih tua dari
// batas, lalu mengembalikan nama berkas medianya supaya pemanggil
// bisa ikut menghapusnya dari disk.
func (s *Store) hapusStatusKedaluwarsa(sejak int64) ([]string, error) {
	rows, err := s.db.Query(`
		select coalesce(media_berkas, '')
		  from pesan
		 where chat_jid = ? and waktu < ?`, chatStatus, sejak)
	if err != nil {
		return nil, err
	}
	var berkas []string
	for rows.Next() {
		var b string
		if err := rows.Scan(&b); err != nil {
			rows.Close()
			return nil, err
		}
		if b != "" {
			berkas = append(berkas, b)
		}
	}
	rows.Close()
	_, err = s.db.Exec(`delete from pesan where chat_jid = ? and waktu < ?`, chatStatus, sejak)
	return berkas, err
}

// setSematan menyematkan percakapan di atas daftar chat.
func (s *Store) setSematan(jid string, on bool) error {
	_, err := s.db.Exec(`update chat set disematkan = ? where jid = ?`, b2i(on), jid)
	return err
}

// setBelumDibaca menyimpan jumlah pesan belum dibaca.
func (s *Store) setBelumDibaca(jid string, n int) error {
	_, err := s.db.Exec(`update chat set belum_dibaca = ? where jid = ?`, n, jid)
	return err
}

// nolkanBelumDibaca dipanggil saat percakapan dibuka.
func (s *Store) nolkanBelumDibaca(jid string) error {
	_, err := s.db.Exec(`update chat set belum_dibaca = 0 where jid = ?`, jid)
	return err
}

// tambahBelumDibaca menaikkan hitungan untuk satu pesan masuk.
func (s *Store) tambahBelumDibaca(jid string) error {
	_, err := s.db.Exec(
		`update chat set belum_dibaca = coalesce(belum_dibaca, 0) + 1 where jid = ?`, jid)
	return err
}

func (s *Store) setArsip(jid string, on bool) error {
	_, err := s.db.Exec(`update chat set diarsip = ? where jid = ?`, b2i(on), jid)
	return err
}

func (s *Store) setBisu(jid string, on bool) error {
	_, err := s.db.Exec(`update chat set dibisukan = ? where jid = ?`, b2i(on), jid)
	return err
}

// ---------------------------------------------------------
//  Setelan lokal
// ---------------------------------------------------------

// bacaSetelan mengembalikan nilai satu preferensi lokal, atau
// `bawaan` kalau kuncinya belum pernah disimpan.
func (s *Store) bacaSetelan(kunci, bawaan string) string {
	var nilai string
	if err := s.db.QueryRow(
		`select nilai from setelan where kunci = ?`, kunci).Scan(&nilai); err != nil || nilai == "" {
		return bawaan
	}
	return nilai
}

// HapusSetelan membuang satu preferensi lokal (kembali ke bawaannya).
func (s *Store) HapusSetelan(kunci string) error {
	_, err := s.db.Exec(`delete from setelan where kunci = ?`, kunci)
	return err
}

// tulisSetelan menyimpan satu preferensi lokal; kunci yang sama
// ditimpa.
func (s *Store) tulisSetelan(kunci, nilai string) error {
	_, err := s.db.Exec(`
		insert into setelan (kunci, nilai) values (?, ?)
		on conflict(kunci) do update set nilai = excluded.nilai`, kunci, nilai)
	return err
}

// ---------------------------------------------------------
//  Pesan
// ---------------------------------------------------------

// simpanPesan mencatat pesan baru. Kalau barisnya sudah ada
// (kiriman ulang dari antrean), isinya dibiarkan -- terutama
// penanda sekali-lihat dan tahanan.
func (s *Store) simpanPesan(p Pesan, diteruskan bool) (bool, error) {
	res, err := s.db.Exec(`
		insert into pesan (
			chat_jid, id, pengirim, pengirim_nama, dari_saya, waktu,
			jenis, teks, ptt, media_durasi,
			balas_id, balas_pengirim, balas_teks, diteruskan,
			sekali_lihat, pernah_sekali_lihat,
			lintang, bujur, vcard, status, pratinjau, sebutan,
			status_warna, status_font, lagu, lagu_artis)
		values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		on conflict(chat_jid, id) do update set
			pengirim = excluded.pengirim,
			pengirim_nama = excluded.pengirim_nama,
			dari_saya = excluded.dari_saya,
			waktu = excluded.waktu,
			jenis = excluded.jenis,
			teks = excluded.teks,
			ptt = excluded.ptt,
			media_durasi = excluded.media_durasi,
			balas_id = excluded.balas_id,
			balas_pengirim = excluded.balas_pengirim,
			balas_teks = excluded.balas_teks,
			diteruskan = excluded.diteruskan,
			-- Lokasi & kartu kontak tidak punya berkas: isinya
			-- hanya ada di kolom-kolom ini. Tanpa ikut diperbarui,
			-- pesan hasil teruskan kehilangan koordinat/vCard-nya.
			lintang = coalesce(excluded.lintang, pesan.lintang),
			bujur = coalesce(excluded.bujur, pesan.bujur),
			vcard = coalesce(nullif(excluded.vcard, ''), pesan.vcard),
			-- Centang hanya boleh NAIK. Pesan yang sudah ditandai
			-- "dibaca" tidak boleh mundur ke "terkirim" hanya
			-- karena barisnya disimpan ulang (mis. media selesai
			-- diunduh).
			status = max(pesan.status, excluded.status),
			status_warna = coalesce(excluded.status_warna, pesan.status_warna),
			status_font = coalesce(excluded.status_font, pesan.status_font),
			lagu = coalesce(nullif(excluded.lagu, ''), pesan.lagu),
			lagu_artis = coalesce(nullif(excluded.lagu_artis, ''), pesan.lagu_artis),
			sebutan = coalesce(excluded.sebutan, pesan.sebutan)
		where (pesan.sekali_lihat = 1 and pesan.sekali_isi = 0)
		   or pesan.jenis = 'tak-terbaca'`,
		p.ChatJID, p.ID, p.Pengirim, p.Nama, b2i(p.DariSaya), p.Waktu,
		p.Jenis, nullStr(p.Teks), b2i(p.PTT), nullInt(p.Durasi),
		nullStr(p.BalasID), nullStr(p.BalasPengirim), nullStr(p.BalasTeks),
		b2i(diteruskan),
		b2i(p.SekaliLihat), b2i(p.SekaliLihat),
		nullLintang(p.Lintang), nullLintang(p.Bujur), nullStr(p.VCard),
		p.Status, pratinjauTeks(p.Pratinjau), sebutanTeks(p.Sebutan),
		nullInt(p.Warna), nullInt(p.Font),
		nullStr(p.Lagu), nullStr(p.LaguArtis))
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// gantiIDPesan memindahkan satu baris pesan dari ID sementara ke ID
// asli dari server (pola optimistic send). Baris media ikut
// berpindah karena masih baris yang sama.
//
// Kalau ID asli SUDAH ada (mis. gema pesan kita sendiri datang lebih
// dulu), baris sementara dibuang: dua baris untuk satu pesan tampil
// sebagai dua gelembung kembar.
func (s *Store) gantiIDPesan(chat, dari, ke string) error {
	if dari == "" || ke == "" || dari == ke {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var ada int
	if err := tx.QueryRow(
		`select count(1) from pesan where chat_jid = ? and id = ?`, chat, ke,
	).Scan(&ada); err != nil {
		return err
	}
	if ada > 0 {
		_, err = tx.Exec(`
			delete from pesan where chat_jid = ? and id = ?`, chat, dari)
		if err == nil {
			// Baris yang tersisa tetap harus berstatus terkirim.
			_, err = tx.Exec(`
				update pesan set status = max(status, 1)
				 where chat_jid = ? and id = ?`, chat, ke)
		}
	} else {
		_, err = tx.Exec(`
			update pesan set id = ?, status = max(status, 1)
			 where chat_jid = ? and id = ?`, ke, chat, dari)
	}
	if err != nil {
		return err
	}
	// Reaksi menempel pada ID pesan: tanpa ikut dipindah, reaksi yang
	// sempat masuk ke baris sementara jadi yatim.
	if _, err := tx.Exec(
		`update reaksi set pesan_id = ? where chat_jid = ? and pesan_id = ?`,
		ke, chat, dari); err != nil {
		return err
	}
	return tx.Commit()
}

// tandaiGagalKirim menandai baris sementara yang tidak jadi terkirim
// sebagai GAGAL (status -1). Hanya baris berstatus 0 yang disentuh
// supaya centang yang sudah naik tidak mundur.
func (s *Store) tandaiGagalKirim(chat, id string) error {
	_, err := s.db.Exec(`
		update pesan set status = -1
		 where chat_jid = ? and id = ? and status = 0`, chat, id)
	return err
}

// perbaruiSebutan menulis ulang teks pesan lama beserta daftar
// orang yang di-tag. Hanya baris yang belum punya `sebutan` yang
// disentuh, supaya pesan baru tidak tertimpa.
func (s *Store) perbaruiSebutan(chat, id, teks string, sebutan []Sebutan) error {
	_, err := s.db.Exec(`
		update pesan set teks = ?, sebutan = ?
		 where chat_jid = ? and id = ? and sebutan is null`,
		teks, sebutanTeks(sebutan), chat, id)
	return err
}

// perbaruiBalas menulis ulang teks pesan yang DIKUTIP saja.
//
// `perbaruiSebutan` tidak menyentuh kolom `balas_teks`, sehingga
// kutipan balasan lama tetap menampilkan "@<nomor>". Kolom itu juga
// tidak memberi tahu apakah baris sudah pernah dirapikan, jadi
// pemanggil yang memastikan tidak ada token angka yang tersisa.
func (s *Store) perbaruiBalas(chat, id, balas string) error {
	_, err := s.db.Exec(`
		update pesan set balas_teks = ?
		 where chat_jid = ? and id = ?`, balas, chat, id)
	return err
}

// setMedia menempelkan berkas hasil unduhan ke pesannya.
//
// Unduhan bisa selesai SESUDAH pesannya ditarik pengirim. Kalau
// begitu, isinya ditulis ke kolom `cadangan_*` -- di sanalah
// pesan yang ditahan membaca isinya -- supaya isi yang sudah
// diselamatkan tidak tertinggal di kolom yang salah.
func (s *Store) setMedia(chat, id, mime, nama string, ukuran int64, sekaliLihat bool) error {
	if _, err := s.db.Exec(`
		update pesan
		   set media_mime = ?, media_berkas = ?, media_ukuran = ?,
		       media_nama = coalesce(media_nama, ?),
		       sekali_isi = case when sekali_lihat = 1 then 1 else sekali_isi end
		 where chat_jid = ? and id = ? and ditahan = 0`,
		mime, nama, ukuran, nama, chat, id); err != nil {
		return err
	}
	if _, err := s.db.Exec(`
		update pesan
		   set cadangan_media_mime = ?, cadangan_media_berkas = ?,
		       cadangan_media_ukuran = ?, cadangan_media_nama = coalesce(cadangan_media_nama, ?)
		 where chat_jid = ? and id = ? and ditahan = 1`,
		mime, nama, ukuran, nama, chat, id); err != nil {
		return err
	}
	return nil
}

// simpanMediaInfo mencatat KETERANGAN media tanpa mengunduh
// berkasnya. Dipakai saat menyerap riwayat: satu potongan bisa
// berisi ratusan media, dan mengunduh semuanya sekaligus menghabiskan
// kuota. Barisnya tetap tahu ini gambar/video apa dan berapa
// ukurannya; isinya diunduh hanya kalau dibuka.
//
// Kolom `media_berkas` sengaja TIDAK disentuh — masih kosong berarti
// "belum diunduh", dan UI memakai itu untuk menampilkan placeholder.
//
// Yang WAJIB ikut disimpan adalah `kunci`: jalur langsung, media key,
// dan kedua hash-nya. Tanpa itu media dari riwayat tidak akan pernah
// bisa diunduh — bukan karena gagal, tetapi karena tidak ada bahan
// untuk meminta berkasnya ke server. Dulu hanya jenis/MIME/ukuran
// yang disimpan, sehingga stiker dan foto dari riwayat tampil
// "belum terunduh" selamanya.
func (s *Store) simpanMediaInfo(chat, id, mime, nama string, ukuran int64, kunci *mediaKunci) error {
	if mime == "" && nama == "" && ukuran <= 0 && (kunci == nil || kunci.kosong()) {
		return nil
	}
	var path any
	var mk, sha, encSha any
	if kunci != nil && !kunci.kosong() {
		path = nullStr(kunci.Path)
		mk = kosongJadiNil(kunci.Kunci)
		sha = kosongJadiNil(kunci.SHA)
		encSha = kosongJadiNil(kunci.EncSHA)
	}
	_, err := s.db.Exec(`
		update pesan
		   set media_mime   = coalesce(nullif(media_mime, ''), ?),
		       media_nama   = coalesce(nullif(media_nama, ''), ?),
		       media_ukuran = case when media_ukuran is null or media_ukuran = 0
		                           then ? else media_ukuran end,
		       -- Kunci unduhan hanya diisi kalau masih kosong: yang
		       -- sudah ada berasal dari pesan langsung (paling segar)
		       -- dan tidak boleh ditimpa riwayat yang lebih tua.
		       media_path    = coalesce(nullif(media_path, ''), ?),
		       media_kunci   = coalesce(media_kunci, ?),
		       media_sha     = coalesce(media_sha, ?),
		       media_enc_sha = coalesce(media_enc_sha, ?)
		 where chat_jid = ? and id = ? and ditahan = 0`,
		mime, nama, ukuran, path, mk, sha, encSha, chat, id)
	return err
}

// kosongJadiNil mengubah slice kosong menjadi NULL, supaya
// `coalesce` memperlakukannya sebagai "belum ada" dan tidak menimpa
// nilai lama dengan nilai kosong.
func kosongJadiNil(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return b
}

// simpanAudioStiker mencatat bahan unduhan audio yang dikirim
// bersama sebuah stiker.
//
// Stiker bersuara datang sebagai StickerMessage.audioMessage; audio
// itu media tersendiri, jadi kuncinya disimpan di kolom `audio_*`
// yang terpisah dari kolom media stiker. Tanpa ini, audio hanya bisa
// diunduh pada saat pesan baru masuk dan hilang setelah aplikasi
// dibuka ulang.
func (s *Store) simpanAudioStiker(chat, id, mime string, kunci *mediaKunci) error {
	if mime == "" && (kunci == nil || kunci.kosong()) {
		return nil
	}
	var path any
	var mk, sha, encSha any
	if kunci != nil && !kunci.kosong() {
		path = nullStr(kunci.Path)
		mk = kosongJadiNil(kunci.Kunci)
		sha = kosongJadiNil(kunci.SHA)
		encSha = kosongJadiNil(kunci.EncSHA)
	}
	_, err := s.db.Exec(`
		update pesan
		   set audio_mime    = coalesce(nullif(audio_mime, ''), ?),
		       audio_path    = coalesce(nullif(audio_path, ''), ?),
		       audio_kunci   = coalesce(audio_kunci, ?),
		       audio_sha     = coalesce(audio_sha, ?),
		       audio_enc_sha = coalesce(audio_enc_sha, ?)
		 where chat_jid = ? and id = ? and ditahan = 0`,
		mime, path, mk, sha, encSha, chat, id)
	return err
}

// setAudioStiker mencatat berkas audio stiker yang sudah tersimpan
// di folder media.
func (s *Store) setAudioStiker(chat, id, mime, nama string) error {
	_, err := s.db.Exec(`
		update pesan
		   set audio_mime = coalesce(nullif(audio_mime, ''), ?),
		       audio_stiker = ?
		 where chat_jid = ? and id = ?`, mime, nama, chat, id)
	return err
}

// kunciAudioStiker mengembalikan bahan unduhan audio stiker yang
// tersimpan, dipakai saat pengguna menekan tombol putar sebelum
// audionya pernah diunduh (mis. stiker dari riwayat).
func (s *Store) kunciAudioStiker(chat, id string) (*mediaKunci, string, error) {
	var path, mime sql.NullString
	var mk, sha, encSha []byte
	err := s.db.QueryRow(`
		select coalesce(audio_path, ''), coalesce(audio_mime, ''),
		       audio_kunci, audio_sha, audio_enc_sha
		  from pesan where chat_jid = ? and id = ? and ditahan = 0`,
		chat, id).Scan(&path, &mime, &mk, &sha, &encSha)
	if err != nil {
		return nil, "", err
	}
	return &mediaKunci{Path: path.String, Kunci: mk, SHA: sha, EncSHA: encSha}, mime.String, nil
}

// hapusPesan menandai pesan ditarik pengirim.
//
//	tahan = true   pesan ORANG LAIN: isinya disalin ke cadangan
//	               dulu, jadi tetap bisa dibaca walau tampilannya
//	               "pesan ini telah dihapus".
//	tahan = false  pesan KITA sendiri: teksnya memang dibuang,
//	               tetapi berkas medianya TETAP ditunjuk supaya foto/
//	               video yang kita hapus masih bisa dibuka layar penuh.
//	               Berkasnya sendiri tidak pernah dihapus dari disk.
func (s *Store) hapusPesan(chat, id string, tahan bool) (bool, error) {
	jids, args := s.argsJidGabungan(chat, id)
	if jids == "" {
		return false, nil
	}
	if !tahan {
		res, err := s.db.Exec(`
			update pesan
			   set dihapus = 1, teks = null,
			       jenis = case when coalesce(media_berkas, '') <> ''
			                    then jenis else 'dihapus' end
			 where chat_jid in (`+jids+`) and id = ?`, args...)
		if err != nil {
			return false, err
		}
		n, _ := res.RowsAffected()
		return n > 0, nil
	}

	res, err := s.db.Exec(`
		update pesan
		   set ditahan = 1,
		       ditahan_waktu = coalesce(ditahan_waktu, ?),
		       cadangan_teks = coalesce(cadangan_teks, teks),
		       cadangan_jenis = coalesce(cadangan_jenis, jenis),
		       cadangan_media_berkas = coalesce(cadangan_media_berkas, media_berkas),
		       cadangan_media_mime = coalesce(cadangan_media_mime, media_mime),
		       cadangan_media_ukuran = coalesce(cadangan_media_ukuran, media_ukuran),
		       cadangan_media_nama = coalesce(cadangan_media_nama, media_nama),
		       dihapus = 1, teks = null, jenis = 'dihapus',
		       media_berkas = null, media_mime = null,
		       media_ukuran = null, media_nama = null
		 where chat_jid in (`+jids+`) and id = ?`, append([]any{sekar()}, args...)...)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// lupakanMedia melepas penunjuk berkas media pesan tanpa menghapus
// barisnya. Dipakai kalau berkasnya memang akan dibuang dari disk:
// baris yang masih menunjuk berkas tiada membuat gelembung medianya
// rusak, sedangkan `hapusPesan(..., false)` sengaja MEMPERTAHANKAN
// penunjuk itu supaya foto sendiri yang ditarik masih bisa dibuka.
func (s *Store) lupakanMedia(chat, id string) error {
	jids, args := s.argsJidGabungan(chat, id)
	if jids == "" {
		return nil
	}
	_, err := s.db.Exec(`
		update pesan
		   set media_berkas = null, media_mime = null,
		       media_ukuran = null, media_nama = null
		 where chat_jid in (`+jids+`) and id = ?`, args...)
	return err
}

// arahPesan melaporkan apakah pesan sudah tersimpan dan apakah itu
// kiriman kita sendiri. Dipakai saat pesan ditarik: arah yang benar
// adalah yang tercatat di perangkat ini, bukan `fromMe` bawaan
// protokol yang mengikuti sudut pandang pengirim.
func (s *Store) arahPesan(chat, id string) (ada bool, dariSaya bool) {
	var d int
	if err := s.db.QueryRow(
		`select dari_saya from pesan where chat_jid = ? and id = ?`, chat, id,
	).Scan(&d); err != nil {
		return false, false
	}
	return true, d == 1
}

// punyaIsi melaporkan apakah isi pesan sekali lihat sudah tersimpan.
// Baris yang sudah tidak ada juga dianggap "selesai": tidak ada lagi
// yang perlu diminta ulang.
func (s *Store) punyaIsi(chat, id string) bool {
	var isi int
	if err := s.db.QueryRow(
		`select sekali_isi from pesan where chat_jid = ? and id = ?`, chat, id,
	).Scan(&isi); err != nil {
		return true
	}
	return isi == 1
}

// berkasPesan mengembalikan nama berkas media pesan itu, baik dari
// kolom utama maupun cadangan. Barisnya bisa tersimpan di JID kembaran
// (LID/nomor), jadi seluruh bentuk JID dicari.
func (s *Store) berkasPesan(chat, id string) string {
	jids, args := s.argsJidGabungan(chat, id)
	if jids == "" {
		return ""
	}
	var b sql.NullString
	_ = s.db.QueryRow(`
		select coalesce(cadangan_media_berkas, media_berkas)
		  from pesan where chat_jid in (`+jids+`) and id = ?`, args...).Scan(&b)
	return b.String
}

// buangPesan benar-benar membuang barisnya ("hapus untuk saya").
//
// Berlaku untuk SEMUA bentuk JID satu orang: kalau baris kembarannya
// (nomor & LID) tidak ikut dibuang, pesan yang sudah dihapus tetap
// tampil di percakapan karena jalur baca menggabungkan keduanya.
func (s *Store) buangPesan(chat, id string) (bool, error) {
	jids, args := s.argsJidGabungan(chat, id)
	if jids == "" {
		return false, nil
	}
	if _, err := s.db.Exec(`delete from reaksi where chat_jid in (`+jids+`) and pesan_id = ?`, args...); err != nil {
		return false, err
	}
	res, err := s.db.Exec(`delete from pesan where chat_jid in (`+jids+`) and id = ?`, args...)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// hapusChat membuang percakapan beserta seluruh isinya dari basis
// data LOKAL. Tidak ada yang dikirim ke WhatsApp: percakapan tetap
// ada di HP primer dan akan muncul lagi kalau ada pesan baru.
//
// Isi yang ditahan/sekali-lihat ikut terhapus karena pengguna memang
// meminta percakapannya dibuang — bukan karena pesan ditarik.
func (s *Store) hapusChat(jids []string) ([]string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var media []string
	for _, j := range jids {
		rows, err := tx.Query(`
			select media_berkas, cadangan_media_berkas
			  from pesan where chat_jid = ?`, j)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var a, b sql.NullString
			if err := rows.Scan(&a, &b); err != nil {
				rows.Close()
				return nil, err
			}
			if a.String != "" {
				media = append(media, a.String)
			}
			if b.String != "" {
				media = append(media, b.String)
			}
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}

		for _, tabel := range []string{
			"reaksi", "tanda_terima", "semat_pesan", "poll_vote", "poll",
			"anggota_grup", "pesan",
		} {
			if _, err := tx.Exec(`delete from `+tabel+` where chat_jid = ?`, j); err != nil {
				return nil, err
			}
		}
		if _, err := tx.Exec(`delete from chat where jid = ?`, j); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return media, nil
}

// bersihkanChat membuang SELURUH isi sebuah percakapan dari basis
// data LOKAL, tetapi baris chat-nya DIPERTAHANKAN supaya percakapan
// tetap tampil di daftar (kosong) — seperti "Bersihkan chat" di
// WhatsApp. Tidak ada yang dikirim ke WhatsApp, jadi HP primer tidak
// terpengaruh. Keanggotaan grup tidak ikut dibuang: itu bukan pesan.
//
// Mengembalikan nama berkas media supaya pemanggil bisa menghapusnya.
func (s *Store) bersihkanChat(jids []string) ([]string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var media []string
	for _, j := range jids {
		rows, err := tx.Query(`
			select media_berkas, cadangan_media_berkas
			  from pesan where chat_jid = ?`, j)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var a, b sql.NullString
			if err := rows.Scan(&a, &b); err != nil {
				rows.Close()
				return nil, err
			}
			if a.String != "" {
				media = append(media, a.String)
			}
			if b.String != "" {
				media = append(media, b.String)
			}
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}

		for _, tabel := range []string{
			"reaksi", "tanda_terima", "semat_pesan", "poll_vote", "poll", "pesan",
		} {
			if _, err := tx.Exec(`delete from `+tabel+` where chat_jid = ?`, j); err != nil {
				return nil, err
			}
		}
		// Cuplikan terakhir dan hitungan belum-dibaca masih menunjuk
		// pesan yang baru dibuang.
		if _, err := tx.Exec(
			`update chat set terakhir = '', belum_dibaca = 0 where jid = ?`, j,
		); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return media, nil
}

// editPesanLokal menyimpan isi baru sebuah pesan yang SUDAH ada,
// untuk suntingan yang datang dari ORANG LAIN (jalur pesan masuk).
//
// Bedanya dengan `editPesan` (pesan sendiri): di sini tidak ada
// syarat `dari_saya`, karena suntingan memang datang dari pengirim.
// Yang tetap dijaga: pesan yang ditahan/dihapus/telah ditarik, pesan
// sekali lihat, dan MEDIA. Dulu kolom `jenis` selalu ditimpa 'teks',
// sehingga menyunting keterangan foto menghapus fotonya dari
// gelembung. Sekarang hanya pesan teks yang berubah jenisnya.
func (s *Store) editPesanLokal(chat, id, teks string) (bool, error) {
	res, err := s.db.Exec(`
		update pesan set
			teks = ?,
			jenis = case when jenis in ('teks', 'lain', '') then 'teks' else jenis end,
			edit_waktu = ?
		 where chat_jid = ? and id = ?
		   and ditahan = 0 and dihapus = 0
		   and sekali_lihat = 0`, teks, sekar(), chat, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// setCuplikan mengganti teks cuplikan daftar chat TANPA menyentuh
// urutan/waktunya.
//
// Diperlukan setelah pesan TERBARU dibuang ("hapus untuk saya"):
// pesan yang tersisa waktunya lebih lama, sedangkan `simpanChat`
// menolak menurunkan waktu — jadi tanpa ini cuplikan lama (isi pesan
// yang baru dibuang) tetap tertinggal di daftar chat.
func (s *Store) setCuplikan(jid, teks string) error {
	_, err := s.db.Exec(`update chat set terakhir = ? where jid = ?`, teks, jid)
	return err
}

func (s *Store) bintangi(chat, id string, on bool) (bool, error) {
	res, err := s.db.Exec(`update pesan set bintang = ? where chat_jid = ? and id = ?`, b2i(on), chat, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *Store) simpanReaksi(chat, id, pengirim, emoji string) error {
	if emoji == "" {
		_, err := s.db.Exec(`delete from reaksi where chat_jid = ? and pesan_id = ? and pengirim = ?`, chat, id, pengirim)
		return err
	}
	_, err := s.db.Exec(`
		insert into reaksi (chat_jid, pesan_id, pengirim, emoji, waktu) values (?, ?, ?, ?, ?)
		on conflict(chat_jid, pesan_id, pengirim) do update set
			emoji = excluded.emoji, waktu = excluded.waktu`,
		chat, id, pengirim, emoji, sekar())
	return err
}

// kolomTampil adalah ekspresi TAMPILAN yang dipakai daftar pesan.
//
// Di sini tiga hal ditegakkan sekaligus:
//   - pesan yang DITAHAN menampilkan isi `cadangan_*`;
//   - pesan yang SUDAH ditarik (tanpa tahanan) menampilkan
//     "pesan ini telah dihapus";
//   - isi pesan SEKALI LIHAT tidak pernah keluar sebelum dibuka.
//
// `chat_jid` ikut dibawa supaya hasil yang berasal dari BANYAK
// percakapan sekaligus (pencarian, pesan berbintang) tahu persis
// percakapan mana yang harus dibuka saat barisnya ditekan. Dulu
// kolom ini tidak ada, dan pemanggil yang tidak tahu chat-nya
// mengisinya dengan string kosong — menekan hasil pencarian lalu
// membuka percakapan kosong.
const kolomTampil = `
	p.chat_jid,
	p.id, p.pengirim, coalesce(p.pengirim_nama, ''), p.dari_saya, p.waktu,
	-- Pesan DITAHAN diperiksa lebih dulu daripada sekali-lihat: status
	-- sekali lihat yang lalu ditarik pengirim tetap harus tampil sebagai
	-- media (gambar/video) beserta lencana, bukan kotak "sekali lihat".
	case
		when p.ditahan = 1 then coalesce(p.cadangan_jenis, p.jenis)
		when p.sekali_lihat = 1 then
			case when p.sekali_isi = 0 then 'sekali-lihat-gagal'
			     else p.jenis end
		else p.jenis end as jenis,
	case
		when p.ditahan = 1 then coalesce(p.cadangan_teks, '')
		when p.sekali_lihat = 1 then
			case when p.sekali_isi = 0 then '[sekali lihat — isi tidak bisa diambil]'
			     else coalesce(p.teks, '') end
		when p.dihapus = 1 then '[pesan ini telah dihapus]'
		else coalesce(p.teks, '') end as teks,
	coalesce(p.balas_id, ''), coalesce(p.balas_pengirim, ''), coalesce(p.balas_teks, ''),
	-- Media sekali lihat kini ditampilkan seperti media biasa (lencana
	-- "1x" di UI), jadi berkasnya TIDAK lagi dikosongkan. Dulu kolom ini
	-- null untuk sekali lihat, sehingga aplikasi selalu jatuh ke kotak
	-- gembok walaupun isinya sudah diunduh.
	case when p.ditahan = 1 then p.cadangan_media_berkas else p.media_berkas end,
	case when p.ditahan = 1 then p.cadangan_media_mime else p.media_mime end,
	case when p.ditahan = 1 then p.cadangan_media_nama else p.media_nama end,
	case when p.ditahan = 1 then p.cadangan_media_ukuran else p.media_ukuran end,
	p.ptt, p.media_durasi, p.bintang, p.diteruskan, p.dihapus, p.ditahan,
	p.sekali_lihat, p.sekali_isi, p.sekali_dibuka,
	p.status, p.edit_waktu,
	coalesce(p.lintang, 0), coalesce(p.bujur, 0), coalesce(p.vcard, ''),
	case when p.dihapus = 1 or p.sekali_lihat = 1 then null
	     else p.pratinjau end,
	p.sebutan, p.status_dibaca,
	coalesce(p.status_warna, 0), coalesce(p.status_font, 0),
	case when p.ditahan = 1 or p.dihapus = 1 then ''
	     else coalesce(p.audio_stiker, '') end,
	case when p.ditahan = 1 or p.dihapus = 1 then ''
	     else coalesce(p.audio_mime, '') end,
	coalesce(p.lagu, ''), coalesce(p.lagu_artis, '')`

func bacaPesan(rows *sql.Rows) (Pesan, error) {
	var p Pesan
	var dariSaya, ptt, bintang, diteruskan, dihapus, ditahan int
	var sekaliLihat, sekaliIsi, sekaliDibuka int
	var mime, berkas, nama sql.NullString
	var ukuran, durasi sql.NullInt64
	var status, editWaktu int
	var lintang, bujur float64
	var vcard string
	var pratinjau sql.NullString
	var sebutan sql.NullString
	var dibaca int
	var warna, font sql.NullInt64
	var audioStiker, audioMime sql.NullString
	var lagu, laguArtis sql.NullString

	err := rows.Scan(&p.ChatJID, &p.ID, &p.Pengirim, &p.Nama, &dariSaya, &p.Waktu,
		&p.Jenis, &p.Teks,
		&p.BalasID, &p.BalasPengirim, &p.BalasTeks,
		&berkas, &mime, &nama, &ukuran,
		&ptt, &durasi, &bintang, &diteruskan, &dihapus, &ditahan,
		&sekaliLihat, &sekaliIsi, &sekaliDibuka,
		&status, &editWaktu, &lintang, &bujur, &vcard, &pratinjau, &sebutan, &dibaca,
		&warna, &font, &audioStiker, &audioMime, &lagu, &laguArtis)
	if err != nil {
		return p, err
	}
	p.Lagu = lagu.String
	p.LaguArtis = laguArtis.String

	p.DariSaya = dariSaya == 1
	p.MediaBerkas = berkas.String
	p.MediaMime = mime.String
	p.MediaNama = nama.String
	p.MediaUkuran = ukuran.Int64
	p.PTT = ptt == 1
	p.Durasi = durasi.Int64
	p.Bintang = bintang == 1
	p.Diteruskan = diteruskan == 1
	p.Dihapus = dihapus == 1
	p.Ditahan = ditahan == 1
	p.SekaliLihat = sekaliLihat == 1
	p.SekaliIsi = sekaliIsi == 1
	p.SekaliDibuka = sekaliDibuka == 1
	p.Status = status
	p.EditWaktu = int64(editWaktu)
	p.Lintang = lintang
	p.Bujur = bujur
	p.VCard = vcard
	if pratinjau.Valid && pratinjau.String != "" {
		var pv Pratinjau
		if err := json.Unmarshal([]byte(pratinjau.String), &pv); err == nil {
			p.Pratinjau = &pv
		}
	}
	if sebutan.Valid && sebutan.String != "" {
		_ = json.Unmarshal([]byte(sebutan.String), &p.Sebutan)
	}
	p.Dibaca = dibaca == 1
	p.Warna = warna.Int64
	p.Font = font.Int64
	p.AudioStiker = audioStiker.String
	p.AudioMime = audioMime.String
	return p, nil
}

// ambilPesan mengembalikan `batas` pesan TERBARU, urut lama->baru.
func (s *Store) ambilPesan(chat string, batas int) ([]Pesan, error) {
	rows, err := s.db.Query(`select `+kolomTampil+`
		  from pesan p where p.chat_jid = ? order by p.waktu desc limit ?`, chat, batas)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Pesan, 0, 64)
	for rows.Next() {
		p, err := bacaPesan(rows)
		if err != nil {
			return nil, err
		}
		p.ChatJID = chat
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Balik supaya lama->baru.
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

func (s *Store) berbintang(batas int) ([]Pesan, error) {
	rows, err := s.db.Query(`select `+kolomTampil+`
		  from pesan p where p.bintang = 1 order by p.waktu desc limit ?`, batas)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Pesan, 0, 64)
	for rows.Next() {
		p, err := bacaPesan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ---------------------------------------------------------
//  Sekali lihat (view-once)
// ---------------------------------------------------------

// bukaSekaliLihat mengembalikan isi pesan sekali lihat. Isinya TIDAK
// dibuang sesudah dibuka, jadi pesan yang sama bisa dibuka berkali-kali.
func (s *Store) bukaSekaliLihat(chat, id string) HasilSekaliLihat {
	row := s.db.QueryRow(`
		select sekali_lihat, sekali_isi, ditahan,
		       case when ditahan = 1 then coalesce(cadangan_jenis, jenis) else jenis end,
		       case when ditahan = 1 then cadangan_teks else teks end,
		       case when ditahan = 1 then cadangan_media_mime else media_mime end,
		       case when ditahan = 1 then cadangan_media_berkas else media_berkas end,
		       case when ditahan = 1 then cadangan_media_nama else media_nama end
		  from pesan where chat_jid = ? and id = ?`, chat, id)

	var sekaliLihat, sekaliIsi, ditahan int
	var jenis string
	var teks, mime, berkas, nama sql.NullString

	err := row.Scan(&sekaliLihat, &sekaliIsi, &ditahan, &jenis, &teks, &mime, &berkas, &nama)
	switch {
	case err == sql.ErrNoRows:
		return HasilSekaliLihat{Sebab: "tidak-ada"}
	case err != nil:
		return HasilSekaliLihat{Sebab: "galat"}
	case sekaliLihat == 0:
		return HasilSekaliLihat{Sebab: "bukan-sekali-lihat"}
	case sekaliIsi == 0 && ditahan == 0:
		return HasilSekaliLihat{Sebab: "isi-tidak-pernah-sampai"}
	}

	hasil := HasilSekaliLihat{
		Jenis: jenis, Teks: teks.String,
		Mime: mime.String, Berkas: berkas.String, Nama: nama.String,
	}

	// Buka berkali-kali: isinya tidak pernah dikosongkan lagi.
	// Yang dicatat hanya bahwa pesan pernah dibuka.
	_, err = s.db.Exec(`
		update pesan
		   set sekali_dibuka = 1, sekali_dibuka_waktu = ?
		 where chat_jid = ? and id = ? and sekali_lihat = 1`, sekar(), chat, id)
	if err != nil {
		return HasilSekaliLihat{Sebab: "galat"}
	}
	return hasil
}

// tutupSekaliLihat tidak membuang apa pun lagi: isi view-once
// DIPERTAHANKAN supaya bisa dibuka berkali-kali.
func (s *Store) tutupSekaliLihat(chat, id string) string {
	return ""
}

// ---------------------------------------------------------
//  Pembantu
// ---------------------------------------------------------

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullInt(n int64) any {
	if n == 0 {
		return nil
	}
	return n
}

// pratinjauTeks menyimpan kartu tautan sebagai JSON. Pratinjau
// kosong disimpan sebagai NULL supaya pesan biasa tidak membawa
// beban tambahan.
func pratinjauTeks(p *Pratinjau) any {
	if p == nil || (p.URL == "" && p.Judul == "" && p.Deskripsi == "") {
		return nil
	}
	b, err := json.Marshal(p)
	if err != nil {
		return nil
	}
	return string(b)
}

// sebutanTeks menyimpan daftar orang yang di-tag sebagai JSON.
// Kosong disimpan sebagai NULL supaya pesan biasa tanpa tag tidak
// membawa beban tambahan.
func sebutanTeks(s []Sebutan) any {
	if len(s) == 0 {
		return nil
	}
	b, err := json.Marshal(s)
	if err != nil {
		return nil
	}
	return string(b)
}

// nullLintang mengubah 0 menjadi NULL untuk koordinat. Koordinat
// 0,0 memang sah secara teori, tapi WhatsApp tidak memakai titik
// itu untuk pesan lokasi biasa; membedakan "tidak ada" dari "0"
// lebih berguna daripada menyimpan angka yang menyesatkan.
func nullLintang(f float64) any {
	if f == 0 {
		return nil
	}
	return f
}
