// =========================================================
//  Uji "optimistic send" dan nama/semat kontak
//
//  Latar belakang: gelembung pesan yang kita kirim DULU baru muncul
//  setelah SendMessage (jaringan) selesai, jadi pengguna melihat jeda
//  kosong setelah menekan kirim. Sekarang baris sementara (status 0)
//  disimpan lebih dulu, lalu ID-nya diganti ID asli dari server.
//
//  Semua uji di sini murni lapisan data: tidak ada klien WhatsApp,
//  tidak ada login, tidak ada jaringan.
// =========================================================

package mobile

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// Baris sementara harus SUDAH ada di basis data sebelum pengiriman
// jaringan dimulai — itulah seluruh maksud optimistic send.
func TestKirimanLokalTersimpanSebelumJaringan(t *testing.T) {
	st := storeUji(t)
	b := &Bridge{store: st, dataDir: t.TempDir()}
	chat := "6281000000001@s.whatsapp.net"

	if c := b.klien(); c != nil {
		t.Fatal("uji ini tidak boleh punya klien")
	}

	lokal := b.simpanKirimanLokal(chat, Pesan{Jenis: "teks", Teks: "halo"}, KirimKonteks{})
	if !strings.HasPrefix(lokal, "lokal:") {
		t.Fatalf("ID sementara tidak berpola lokal: %q", lokal)
	}

	ps, err := st.ambilPesanGabungan(chat, 10)
	if err != nil {
		t.Fatalf("ambilPesanGabungan: %v", err)
	}
	if len(ps) != 1 {
		t.Fatalf("pesan lokal belum tersimpan: %d baris", len(ps))
	}
	if ps[0].Teks != "halo" || !ps[0].DariSaya {
		t.Fatalf("baris lokal salah: %+v", ps[0])
	}
	if ps[0].Status != 0 {
		t.Fatalf("status baris sementara = %d, mau 0 (sedang dikirim)", ps[0].Status)
	}
}

// Setelah server menerima, ID sementara diganti ID asli dan status
// naik ke "terkirim". Berkas media yang menempel ikut pindah.
func TestSelesaikanKirimanGantiID(t *testing.T) {
	st := storeUji(t)
	b := &Bridge{store: st, dataDir: t.TempDir()}
	chat := "6281000000001@s.whatsapp.net"

	lokal := b.simpanKirimanLokal(chat, Pesan{
		Jenis: "gambar", MediaMime: "image/jpeg", MediaNama: "a.jpg",
	}, KirimKonteks{})
	if err := st.setMedia(chat, lokal, "image/jpeg", "lokal.jpg", 10, false); err != nil {
		t.Fatalf("setMedia: %v", err)
	}

	b.selesaikanKiriman(chat, lokal, "ASLI123")

	if _, err := st.ambilSatuPesan(chat, lokal); err == nil {
		t.Fatal("baris ber-ID sementara seharusnya sudah hilang")
	}
	p, err := st.ambilSatuPesan(chat, "ASLI123")
	if err != nil {
		t.Fatalf("baris ber-ID asli tidak ada: %v", err)
	}
	if p.Status != 1 {
		t.Fatalf("status setelah terkirim = %d, mau 1", p.Status)
	}
	if p.MediaBerkas != "lokal.jpg" {
		t.Fatalf("berkas media hilang saat ID dipindah: %q", p.MediaBerkas)
	}
}

// Pengiriman yang gagal harus meninggalkan baris berstatus -1,
// bukan baris yang tampak "sedang dikirim" selamanya.
func TestGagalkanKirimanMenandaiGagal(t *testing.T) {
	st := storeUji(t)
	b := &Bridge{store: st, dataDir: t.TempDir()}
	chat := "6281000000001@s.whatsapp.net"

	lokal := b.simpanKirimanLokal(chat, Pesan{Jenis: "teks", Teks: "x"}, KirimKonteks{})
	b.gagalkanKiriman(chat, lokal)

	p, err := st.ambilSatuPesan(chat, lokal)
	if err != nil {
		t.Fatalf("ambilSatuPesan: %v", err)
	}
	if p.Status != -1 {
		t.Fatalf("status gagal = %d, mau -1", p.Status)
	}
}

// Kalau ID asli ternyata sudah ada (gema pesan kita sendiri datang
// duluan), baris sementara dibuang supaya tidak ada dua gelembung.
func TestGantiIDPesanBentrok(t *testing.T) {
	st := storeUji(t)
	chat := "6281000000001@s.whatsapp.net"

	for _, id := range []string{"lokal:ABC", "ASLI123"} {
		if _, err := st.simpanPesan(Pesan{
			ChatJID: chat, ID: id, Jenis: "teks", Teks: "satu", Waktu: 1,
		}, false); err != nil {
			t.Fatalf("simpanPesan(%s): %v", id, err)
		}
	}
	if err := st.gantiIDPesan(chat, "lokal:ABC", "ASLI123"); err != nil {
		t.Fatalf("gantiIDPesan: %v", err)
	}

	ps, err := st.ambilPesanGabungan(chat, 10)
	if err != nil {
		t.Fatalf("ambilPesanGabungan: %v", err)
	}
	if len(ps) != 1 || ps[0].ID != "ASLI123" {
		t.Fatalf("baris kembar tidak dibuang: %+v", ps)
	}
	if ps[0].Status != 1 {
		t.Fatalf("baris yang bertahan masih berstatus %d, mau 1", ps[0].Status)
	}
}

// Nama di tab Status diambil dari KONTAK, bukan PushName. Kontak
// yang sudah dinamai pengguna tidak boleh kalah oleh username.
func TestDaftarStatusPakaiNamaKontak(t *testing.T) {
	st := storeUji(t)
	b := &Bridge{store: st}
	jid := "6281000000001@s.whatsapp.net"

	if err := st.simpanKontak(Kontak{JID: jid, Nama: "Budi"}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}
	if _, err := st.simpanStatus(Pesan{
		ID: "s1", Pengirim: jid, Nama: "budi_keren", Jenis: "teks",
		Teks: "halo", Waktu: time.Now().UnixMilli(),
	}); err != nil {
		t.Fatalf("simpanStatus: %v", err)
	}

	s, err := b.DaftarStatus()
	if err != nil {
		t.Fatalf("DaftarStatus: %v", err)
	}
	var ps []Pesan
	if err := json.Unmarshal([]byte(s), &ps); err != nil {
		t.Fatalf("hasil bukan JSON pesan: %v", err)
	}
	if len(ps) != 1 {
		t.Fatalf("status: %d baris, mau 1", len(ps))
	}
	if ps[0].Nama != "Budi" {
		t.Fatalf("nama status = %q, mau \"Budi\" (PushName tidak boleh menang)", ps[0].Nama)
	}
}

// namaKontak harus membaca `nama_hp` dan menormalkan bentuk
// berperangkat lewat kunciKontak.
func TestNamaKontakBacaNamaHPDanKunci(t *testing.T) {
	st := storeUji(t)
	jid := "100000000000001@lid"

	// PushName menempel lebih dulu, nama buku telepon menyusul.
	if err := st.simpanKontak(Kontak{JID: jid, Nama: "budi_keren"}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}
	if err := st.simpanNamaBukuTelepon(jid, "Budi Santoso"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}

	// JID berperangkat harus menemukan baris orangnya.
	if got := st.namaKontak("100000000000001:63@lid"); got != "Budi Santoso" {
		t.Fatalf("namaKontak = %q, mau \"Budi Santoso\"", got)
	}
}

// Kontak yang disematkan tampil di puncak daftar, dan bisa dilepas.
func TestSematkanKontakDiPuncak(t *testing.T) {
	st := storeUji(t)
	ani := "6281000000001@s.whatsapp.net"
	zed := "6281000000002@s.whatsapp.net"

	_ = st.simpanKontak(Kontak{JID: ani, Nama: "Ani"})
	_ = st.simpanKontak(Kontak{JID: zed, Nama: "Zed"})
	if err := st.setSematkanKontak(zed, true); err != nil {
		t.Fatalf("setSematkanKontak: %v", err)
	}

	ks, err := st.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	if len(ks) != 2 || ks[0].JID != zed || !ks[0].Disematkan {
		t.Fatalf("kontak tersemat tidak di puncak: %+v", ks)
	}

	if err := st.setSematkanKontak(zed, false); err != nil {
		t.Fatalf("lepas semat: %v", err)
	}
	ks, _ = st.daftarKontak()
	if ks[0].JID != ani || ks[0].Disematkan {
		t.Fatalf("urutan setelah lepas semat salah: %+v", ks)
	}
}

// Kolom semat kontak harus ditambahkan lewat migrasi, bukan hanya
// lewat skema baru: basis data lama tidak di-create ulang.
func TestMigrasiKolomSematKontak(t *testing.T) {
	st := storeUji(t)
	if !adaKolomUji(t, st, "kontak", "disematkan") {
		t.Fatal("kolom kontak.disematkan tidak ada setelah migrasi")
	}
}

// Konteks JSON dari Kotlin harus terbaca untuk HD dan sekali lihat.
func TestUraiKonteksHDDanSekaliLihat(t *testing.T) {
	k, err := uraiKonteks(`{"hd":true,"sekaliLihat":true}`)
	if err != nil {
		t.Fatalf("uraiKonteks: %v", err)
	}
	if !k.HD || !k.SekaliLihat {
		t.Fatalf("konteks tidak terbaca: %+v", k)
	}
}

// Input yang jelas salah ditolak SEBELUM menyentuh jaringan. Tanpa
// ini, pengguna tanpa sesi hanya melihat "klien belum siap" walau
// pesannya memang kosong.
func TestSendTextTolakSebelumJaringan(t *testing.T) {
	b := &Bridge{store: storeUji(t), dataDir: t.TempDir()}
	chat := "6281000000001@s.whatsapp.net"

	err := b.SendText(chat, "   ")
	if err == nil || !strings.Contains(err.Error(), "teks kosong") {
		t.Fatalf("teks kosong = %v, mau galat 'teks kosong'", err)
	}
}

// Koordinat di luar jangkauan ditolak sebelum klien disiapkan; dulu
// nilainya diteruskan mentah ke WhatsApp.
func TestKirimLokasiTolakKoordinatSalah(t *testing.T) {
	b := &Bridge{store: storeUji(t), dataDir: t.TempDir()}
	chat := "6281000000001@s.whatsapp.net"

	for _, k := range [][2]float64{{91, 0}, {0, 181}, {-91, 0}, {0, -181}} {
		_, err := b.KirimLokasi(chat, k[0], k[1], "", "")
		if err == nil || !strings.Contains(err.Error(), "koordinat lokasi tidak sah") {
			t.Fatalf("koordinat %v = %v, mau galat koordinat", k, err)
		}
	}
}

// Meneruskan pesan yang tidak ada berhenti di basis data, bukan di
// "klien belum siap".
func TestTeruskanTolakSebelumJaringan(t *testing.T) {
	b := &Bridge{store: storeUji(t), dataDir: t.TempDir()}
	_, err := b.TeruskanPesan("6281000000001@s.whatsapp.net", "tidak-ada",
		"6281000000002@s.whatsapp.net")
	if err == nil || !strings.Contains(err.Error(), "pesan asal tidak ditemukan") {
		t.Fatalf("pesan asal hilang = %v, mau galat tidak ditemukan", err)
	}
}
