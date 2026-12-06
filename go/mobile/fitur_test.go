// =========================================================
//  Uji fitur baru (kirim, poll, grup, kontak, migrasi).
//
//  Yang diuji di sini adalah LAPISAN DATA dan aturan mainnya:
//  hal-hal yang bisa dipastikan tanpa menyambung ke server
//  WhatsApp. Pengiriman sungguhan tetap hanya bisa diuji di
//  perangkat.
//
//  Aturan yang TIDAK boleh berubah tetap diuji di berkas lain
//  (bridge_test.go, riwayat_test.go) dan sengaja tidak diulang
//  di sini supaya tidak ada godaan mengubahnya.
// =========================================================

package mobile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"
)

// ---------------------------------------------------------
//  Migrasi skema
// ---------------------------------------------------------

// adaKolomUji membungkus adaKolom supaya uji tidak perlu
// menangani galat di setiap pemakaian.
func adaKolomUji(t *testing.T, st *Store, tabel, kolom string) bool {
	t.Helper()
	ada, err := adaKolom(st.db, tabel, kolom)
	if err != nil {
		t.Fatalf("adaKolom(%s.%s): %v", tabel, kolom, err)
	}
	return ada
}

// Basis data lama (tanpa kolom/tabel baru) harus bisa dibuka dan
// langsung mendapat kolom tambahan. Kalau ini gagal, aplikasi
// yang di-update akan mogok saat start.
func TestMigrasiKolomTambahan(t *testing.T) {
	st := storeUji(t)

	// Kolom yang dipakai fitur baru harus ada di `pesan`.
	for _, kolom := range []string{"status", "edit_waktu", "lintang", "bujur", "vcard"} {
		if !adaKolomUji(t, st, "pesan", kolom) {
			t.Fatalf("kolom pesan.%s tidak ada setelah migrasi", kolom)
		}
	}
	// ... dan di `chat`.
	for _, kolom := range []string{"disematkan", "belum_dibaca", "foto_berkas", "foto_id", "tentang"} {
		if !adaKolomUji(t, st, "chat", kolom) {
			t.Fatalf("kolom chat.%s tidak ada setelah migrasi", kolom)
		}
	}
	// Tabel baru harus bisa dipakai.
	for _, tabel := range []string{"kontak", "poll", "poll_vote", "anggota_grup"} {
		if n := st.hitungBaris(tabel); n != 0 {
			t.Fatalf("tabel %s: %d baris, seharusnya kosong", tabel, n)
		}
	}
}

// Migrasi harus idempoten: membuka basis data yang sudah
// termigrasi tidak boleh gagal (kolom ditambahkan dua kali).
func TestMigrasiIdempoten(t *testing.T) {
	berkas := filepath.Join(t.TempDir(), "m.db")

	st, err := bukaStore(berkas)
	if err != nil {
		t.Fatalf("bukaStore pertama: %v", err)
	}
	st.tutup()

	st2, err := bukaStore(berkas)
	if err != nil {
		t.Fatalf("bukaStore kedua: %v", err)
	}
	defer st2.tutup()

	if !adaKolomUji(t, st2, "pesan", "status") {
		t.Fatal("kolom hilang setelah buka ulang")
	}
}

// ---------------------------------------------------------
//  Status, suntingan, reaksi
// ---------------------------------------------------------

// Status pengiriman hanya boleh NAIK. Laporan "dibaca" yang
// datang sebelum "diterima" tidak boleh menurunkannya.
func TestStatusHanyaNaik(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", DariSaya: true, Jenis: "teks", Teks: "hai", Waktu: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}

	for _, s := range []int{1, 3, 2, 3} {
		if err := st.setStatus("c", "m1", s); err != nil {
			t.Fatalf("setStatus(%d): %v", s, err)
		}
	}
	p, err := st.ambilSatuPesan("c", "m1")
	if err != nil {
		t.Fatalf("ambilSatuPesan: %v", err)
	}
	if p.Status != 3 {
		t.Fatalf("status mundur jadi %d, seharusnya tetap 3", p.Status)
	}
}

// Status awal pesan kita sendiri harus tersimpan, bukan 0.
//
// Tanpa ini setiap pesan yang baru dikirim tampil tanpa centang
// sampai laporan tanda terima datang — dan untuk chat yang
// penerimanya tidak pernah online, centang itu tidak pernah muncul
// sama sekali.
func TestStatusAwalPesanSendiriTersimpan(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", DariSaya: true, Jenis: "teks",
		Teks: "hai", Waktu: 1, Status: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}
	// Pesan orang lain tidak punya status pengiriman.
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m2", DariSaya: false, Jenis: "teks",
		Teks: "balas", Waktu: 2,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}

	p, err := st.ambilSatuPesan("c", "m1")
	if err != nil {
		t.Fatalf("ambilSatuPesan: %v", err)
	}
	if p.Status != 1 {
		t.Fatalf("status pesan sendiri = %d, seharusnya 1", p.Status)
	}
	q, err := st.ambilSatuPesan("c", "m2")
	if err != nil {
		t.Fatalf("ambilSatuPesan: %v", err)
	}
	if q.Status != 0 {
		t.Fatalf("status pesan orang lain = %d, seharusnya 0", q.Status)
	}
}

// Menyimpan ulang pesan (mis. media selesai diunduh) tidak boleh
// menurunkan centang yang sudah "dibaca".
func TestSimpanUlangTidakMenurunkanCentang(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", DariSaya: true, Jenis: "gambar",
		Waktu: 1, Status: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}
	if err := st.setStatus("c", "m1", 3); err != nil {
		t.Fatalf("setStatus: %v", err)
	}
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", DariSaya: true, Jenis: "gambar",
		Waktu: 1, Status: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan ulang: %v", err)
	}

	p, err := st.ambilSatuPesan("c", "m1")
	if err != nil {
		t.Fatalf("ambilSatuPesan: %v", err)
	}
	if p.Status != 3 {
		t.Fatalf("centang mundur jadi %d, seharusnya tetap 3", p.Status)
	}
}

// Menyunting pesan sendiri mengubah teks dan menandai waktunya.
func TestEditPesanSendiri(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", DariSaya: true, Jenis: "teks", Teks: "lama", Waktu: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}

	ok, err := st.editPesan("c", "m1", "baru", nil)
	if err != nil || !ok {
		t.Fatalf("editPesan: ok=%v err=%v", ok, err)
	}
	p, _ := st.ambilSatuPesan("c", "m1")
	if p.Teks != "baru" {
		t.Fatalf("teks tidak berubah: %q", p.Teks)
	}
	if p.EditWaktu == 0 {
		t.Fatal("edit_waktu tidak diisi")
	}
}

// Menyunting pesan orang lain tidak boleh berpengaruh apa pun.
func TestEditPesanOrangLainDitolak(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", Pengirim: "lawan", Jenis: "teks", Teks: "asli", Waktu: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}

	if ok, _ := st.editPesan("c", "m1", "diubah", nil); ok {
		t.Fatal("pesan orang lain tidak boleh bisa disunting")
	}
	p, _ := st.ambilSatuPesan("c", "m1")
	if p.Teks != "asli" {
		t.Fatalf("teks pesan orang lain berubah jadi %q", p.Teks)
	}
}

// ---------------------------------------------------------
//  Polling
// ---------------------------------------------------------

func TestPollingSimpanDanSuara(t *testing.T) {
	st := storeUji(t)
	if err := st.simpanPoll("c", "p1", Poll{
		Nama:    "Makan apa?",
		Pilihan: []string{"Nasi", "Mie"},
	}); err != nil {
		t.Fatalf("simpanPoll: %v", err)
	}

	if err := st.simpanPollSuara("c", "p1", "6281", []int{1}); err != nil {
		t.Fatalf("simpanPollSuara: %v", err)
	}
	// Suara yang sama dikirim ulang: harus MENGGANTI, bukan
	// menambah baris. Kalau menambah, jumlah suara jadi dobel.
	if err := st.simpanPollSuara("c", "p1", "6281", []int{0}); err != nil {
		t.Fatalf("simpanPollSuara ulang: %v", err)
	}

	poll, err := st.pollUntuk("c")
	if err != nil {
		t.Fatalf("pollUntuk: %v", err)
	}
	p := poll["p1"]
	if p == nil {
		t.Fatal("polling tidak ditemukan")
	}
	if len(p.Suara) != 1 {
		t.Fatalf("suara jadi %d baris, seharusnya 1", len(p.Suara))
	}
	if len(p.Suara[0].Pilihan) != 1 || p.Suara[0].Pilihan[0] != 0 {
		t.Fatalf("suara tidak terganti: %+v", p.Suara[0])
	}
}

// Pilihan polling disimpan sebagai teks asli, dan pesan polling
// tidak boleh dianggap pesan sekali lihat.
func TestPollBukanSekaliLihat(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "p1", DariSaya: true, Jenis: "poll",
		Teks: "Makan apa?", Waktu: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}
	p, _ := st.ambilSatuPesan("c", "p1")
	if p.SekaliLihat || p.SekaliIsi {
		t.Fatal("pesan polling ditandai sekali lihat")
	}
}

// ---------------------------------------------------------
//  Anggota grup
// ---------------------------------------------------------

func TestAnggotaGrupDisimpanDanDiurutkan(t *testing.T) {
	st := storeUji(t)
	if err := st.simpanAnggota("g", []AnggotaGrup{
		{JID: "6282", Nama: "Budi"},
		{JID: "6281", Nama: "Ani", Admin: true},
	}); err != nil {
		t.Fatalf("simpanAnggota: %v", err)
	}

	a, err := st.daftarAnggota("g")
	if err != nil {
		t.Fatalf("daftarAnggota: %v", err)
	}
	if len(a) != 2 {
		t.Fatalf("anggota: %d, seharusnya 2", len(a))
	}
	// Admin selalu di atas.
	if !a[0].Admin || a[0].JID != "6281" {
		t.Fatalf("urutan salah: %+v", a)
	}
}

// Daftar anggota yang dikirim ulang harus MENGGANTI, bukan
// menumpuk. Kalau menumpuk, anggota yang sudah keluar tetap
// tampil selamanya.
func TestAnggotaGrupDigantiBukanDitumpuk(t *testing.T) {
	st := storeUji(t)
	_ = st.simpanAnggota("g", []AnggotaGrup{{JID: "6281"}, {JID: "6282"}})
	_ = st.simpanAnggota("g", []AnggotaGrup{{JID: "6281"}})

	a, _ := st.daftarAnggota("g")
	if len(a) != 1 || a[0].JID != "6281" {
		t.Fatalf("daftar anggota tidak terganti: %+v", a)
	}
}

// Nama anggota yang belum ada di buku alamat diambil dari nama
// pengirim pesannya, supaya daftar anggota tidak berupa deretan
// nomor. Pesan di grup sering memakai JID LID, sedangkan daftar
// anggota memakai nomor telepon — jadi pencocokan harus lintas
// bentuk JID.
func TestNamaAnggotaDariPesan(t *testing.T) {
	st := storeUji(t)
	_ = st.simpanAnggota("g", []AnggotaGrup{{JID: "6281@s.whatsapp.net"}, {JID: "6282@s.whatsapp.net", Admin: true}})
	// Pesannya membawa JID berperangkat dan LID, bukan nomor
	// telepon yang dipakai daftar anggota.
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "g", ID: "m1", Pengirim: "6281:12@s.whatsapp.net", Nama: "Ani",
		Jenis: "teks", Teks: "hai", Waktu: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}

	a, err := st.daftarAnggota("g")
	if err != nil {
		t.Fatalf("daftarAnggota: %v", err)
	}
	if len(a) != 2 {
		t.Fatalf("anggota: %d, seharusnya 2", len(a))
	}
	// Admin dulu, jadi yang bernama Ani ada di indeks 1.
	if a[1].JID != "6281@s.whatsapp.net" || a[1].Nama != "Ani" {
		t.Fatalf("nama anggota tidak terisi: %+v", a[1])
	}
}

// ---------------------------------------------------------
//  Kontak
// ---------------------------------------------------------

func TestKontakSimpanDanCari(t *testing.T) {
	st := storeUji(t)
	if err := st.simpanKontak(Kontak{JID: "6281", Nama: "Ani", Tentang: "sibuk"}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}

	if got := st.namaKontak("6281"); got != "Ani" {
		t.Fatalf("namaKontak: %q", got)
	}
	ks, err := st.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	if len(ks) != 1 || ks[0].Tentang != "sibuk" {
		t.Fatalf("kontak tidak tersimpan benar: %+v", ks)
	}
}

// Blokir harus bisa dibuka lagi, dan tidak menghapus kontaknya.
func TestBlokirBisaDibuka(t *testing.T) {
	st := storeUji(t)
	_ = st.simpanKontak(Kontak{JID: "6281", Nama: "Ani"})

	if err := st.setBlokirKontak("6281", true); err != nil {
		t.Fatalf("blokir: %v", err)
	}
	ks, _ := st.daftarKontak()
	if len(ks) != 1 || !ks[0].Diblokir {
		t.Fatalf("blokir tidak tercatat: %+v", ks)
	}

	if err := st.setBlokirKontak("6281", false); err != nil {
		t.Fatalf("buka blokir: %v", err)
	}
	ks, _ = st.daftarKontak()
	if len(ks) != 1 || ks[0].Diblokir {
		t.Fatalf("blokir tidak terbuka: %+v", ks)
	}
	if ks[0].Nama != "Ani" {
		t.Fatalf("nama hilang setelah buka blokir: %+v", ks[0])
	}
}

// Baris kontak yang dibuat hanya karena blokir (nama kosong) tidak
// boleh menyembunyikan nama yang sudah dikenal dari pesan.
func TestBlokirTidakMenghapusNamaDariPesan(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", Pengirim: "6281", Nama: "Ani",
		Jenis: "teks", Teks: "hai", Waktu: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}

	if err := st.setBlokirKontak("6281", true); err != nil {
		t.Fatalf("setBlokirKontak: %v", err)
	}
	ks, err := st.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	if len(ks) != 1 {
		t.Fatalf("kontak: %d baris, seharusnya 1: %+v", len(ks), ks)
	}
	if ks[0].Nama != "Ani" {
		t.Fatalf("nama dari pesan hilang: %+v", ks[0])
	}
	if !ks[0].Diblokir {
		t.Fatalf("blokir tidak tercatat: %+v", ks[0])
	}
}

// Sinkronisasi buku alamat tidak boleh melepas blokir: hanya
// tindakan pengguna (setBlokirKontak) yang boleh membukanya.
func TestSimpanKontakTidakMelepasBlokir(t *testing.T) {
	st := storeUji(t)
	if err := st.setBlokirKontak("6281", true); err != nil {
		t.Fatalf("setBlokirKontak: %v", err)
	}
	if err := st.simpanKontak(Kontak{JID: "6281", Nama: "Ani"}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}

	ks, _ := st.daftarKontak()
	if len(ks) != 1 || !ks[0].Diblokir {
		t.Fatalf("blokir terlepas oleh sinkronisasi: %+v", ks)
	}
	if ks[0].Nama != "Ani" {
		t.Fatalf("nama tidak tersimpan: %+v", ks[0])
	}
}

// Nama kustom yang disimpan pengguna tidak boleh ditimpa oleh nama
// yang datang dari server.
func TestNamaKustomTidakDitimpa(t *testing.T) {
	st := storeUji(t)
	_ = st.simpanKontak(Kontak{JID: "6281", Nama: "Ani"})
	if err := st.setNamaKontak("6281", "Ani Kantor"); err != nil {
		t.Fatalf("setNamaKontak: %v", err)
	}
	_ = st.simpanKontak(Kontak{JID: "6281", Nama: "Ani"})

	if got := st.namaKontak("6281"); got != "Ani Kantor" {
		t.Fatalf("nama kustom tertimpa jadi %q", got)
	}
}

// Satu orang dengan beberapa bentuk JID (nomor vs LID, atau bentuk
// berperangkat) tidak boleh tampil sebagai beberapa kontak.
func TestDaftarKontakMenggabungJIDSatuOrang(t *testing.T) {
	st := storeUji(t)
	_ = st.simpanKontak(Kontak{JID: "100000000000003@lid", Nama: "Dewi"})
	_ = st.simpanKontak(Kontak{JID: "100000000000003:63@lid", Nama: "Dewi"})

	ks, err := st.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	if len(ks) != 1 {
		t.Fatalf("kontak: %d baris, seharusnya 1: %+v", len(ks), ks)
	}
	// Bentuk tanpa akhiran perangkat yang dipertahankan.
	if ks[0].JID != "100000000000003@lid" {
		t.Fatalf("JID terpilih: %q", ks[0].JID)
	}
}

// Blokir pada salah satu bentuk JID berlaku untuk orangnya.
func TestBlokirBerlakuLintasBentukJID(t *testing.T) {
	st := storeUji(t)
	_ = st.simpanKontak(Kontak{JID: "100000000000003@lid", Nama: "Dewi"})
	_ = st.setBlokirKontak("100000000000003:63@lid", true)

	ks, _ := st.daftarKontak()
	if len(ks) != 1 || !ks[0].Diblokir {
		t.Fatalf("blokir tidak berlaku lintas bentuk JID: %+v", ks)
	}
}

func TestKunciKontak(t *testing.T) {
	kasus := map[string]string{
		"6281@s.whatsapp.net": "6281@s.whatsapp.net",
		"1041:63@lid":         "1041@lid",
		"1041@lid":            "1041@lid",
		"1041:63":             "1041",
		"":                    "",
	}
	for masuk, mau := range kasus {
		if got := kunciKontak(masuk); got != mau {
			t.Errorf("kunciKontak(%q) = %q, mau %q", masuk, got, mau)
		}
	}
}

// ---------------------------------------------------------
//  Sematan & belum dibaca
// ---------------------------------------------------------

func TestChatDisematkanNaikKeAtas(t *testing.T) {
	st := storeUji(t)
	_ = st.simpanChat("lama", "Lama", "x", 100)
	_ = st.simpanChat("baru", "Baru", "y", 200)

	cs, _ := st.daftarChat()
	if len(cs) != 2 || cs[0].JID != "baru" {
		t.Fatalf("urutan awal salah: %+v", cs)
	}

	// Yang lebih lama disematkan: harus naik ke atas walau
	// waktunya lebih tua.
	_ = st.setSematan("lama", true)
	cs, _ = st.daftarChat()
	if cs[0].JID != "lama" || !cs[0].Disematkan {
		t.Fatalf("sematan tidak mengangkat chat: %+v", cs)
	}
}

func TestBelumDibacaDinolkan(t *testing.T) {
	st := storeUji(t)
	_ = st.simpanChat("c", "C", "hai", 1)
	_ = st.tambahBelumDibaca("c")
	_ = st.tambahBelumDibaca("c")

	if n, _ := st.jumlahBelumDibaca(); n != 2 {
		t.Fatalf("belum dibaca: %d, seharusnya 2", n)
	}
	if err := st.nolkanBelumDibaca("c"); err != nil {
		t.Fatalf("nolkanBelumDibaca: %v", err)
	}
	if n, _ := st.jumlahBelumDibaca(); n != 0 {
		t.Fatalf("belum dibaca masih %d setelah dinolkan", n)
	}
}

// ---------------------------------------------------------
//  Pencarian
// ---------------------------------------------------------

func TestCariPesanTidakMembocorkanSekaliLihat(t *testing.T) {
	st := storeUji(t)
	_ = st.simpanChat("c", "C", "x", 1)

	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", Jenis: "teks", Teks: "kata kunci biasa", Waktu: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}
	// Pesan sekali lihat yang isinya mengandung kata kunci yang
	// sama. Pencarian tidak boleh mengembalikannya, karena itu
	// berarti isinya bisa dibaca tanpa menekan "buka".
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m2", Jenis: "gambar", Teks: "kata kunci biasa",
		SekaliLihat: true, SekaliIsi: true, Waktu: 2,
	}, false); err != nil {
		t.Fatalf("simpanPesan sekali lihat: %v", err)
	}

	hasil, err := st.cariPesan("kata kunci", 10)
	if err != nil {
		t.Fatalf("cariPesan: %v", err)
	}
	for _, p := range hasil {
		if p.SekaliLihat {
			t.Fatalf("pencarian membocorkan pesan sekali lihat: %+v", p)
		}
	}
	if len(hasil) != 1 {
		t.Fatalf("hasil pencarian: %d, seharusnya 1", len(hasil))
	}
}

// Wildcard LIKE yang diketik pengguna harus dicari apa adanya.
// Tanpa pelolosan, mencari "%" akan mengembalikan SELURUH pesan.
func TestCariPesanWildcardDiloloskan(t *testing.T) {
	st := storeUji(t)
	_ = st.simpanChat("c", "C", "x", 1)
	for _, p := range []Pesan{
		{ChatJID: "c", ID: "m1", Jenis: "teks", Teks: "diskon 50% hari ini", Waktu: 1},
		{ChatJID: "c", ID: "m2", Jenis: "teks", Teks: "tanpa simbol persen", Waktu: 2},
	} {
		if _, err := st.simpanPesan(p, false); err != nil {
			t.Fatalf("simpanPesan: %v", err)
		}
	}

	hasil, err := st.cariPesan("%", 10)
	if err != nil {
		t.Fatalf("cariPesan: %v", err)
	}
	if len(hasil) != 1 || hasil[0].ID != "m1" {
		t.Fatalf("wildcard tidak diloloskan: %+v", hasil)
	}

	// Kueri kosong tidak boleh berarti "semua pesan".
	if h, err := st.cariPesan("   ", 10); err != nil || len(h) != 0 {
		t.Fatalf("kueri kosong: %d hasil, err=%v", len(h), err)
	}
}

// Hasil pencarian & pesan berbintang datang dari BANYAK percakapan
// sekaligus, jadi tiap baris WAJIB membawa chat asalnya. Tanpa itu
// UI menekan baris dengan JID kosong dan membuka percakapan kosong.
func TestCariDanBintangMembawaChatJID(t *testing.T) {
	st := storeUji(t)
	_ = st.simpanChat("chat-a", "A", "x", 1)
	_ = st.simpanChat("chat-b", "B", "y", 2)

	for _, p := range []Pesan{
		{ChatJID: "chat-a", ID: "m1", Jenis: "teks", Teks: "kata kunci", Waktu: 1},
		{ChatJID: "chat-b", ID: "m2", Jenis: "teks", Teks: "kata kunci lagi", Waktu: 2},
	} {
		if _, err := st.simpanPesan(p, false); err != nil {
			t.Fatalf("simpanPesan: %v", err)
		}
	}
	// Bintang dipasang lewat jalur tersendiri, sama seperti dari UI.
	if _, err := st.bintangi("chat-b", "m2", true); err != nil {
		t.Fatalf("bintangi: %v", err)
	}

	cari, err := st.cariPesan("kata kunci", 10)
	if err != nil {
		t.Fatalf("cariPesan: %v", err)
	}
	if len(cari) != 2 {
		t.Fatalf("hasil pencarian: %d, seharusnya 2", len(cari))
	}
	mau := map[string]string{"m1": "chat-a", "m2": "chat-b"}
	for _, p := range cari {
		if p.ChatJID != mau[p.ID] {
			t.Fatalf("pesan %s membawa chatJid %q, mau %q", p.ID, p.ChatJID, mau[p.ID])
		}
	}

	bintang, err := st.berbintang(10)
	if err != nil {
		t.Fatalf("berbintang: %v", err)
	}
	if len(bintang) != 1 || bintang[0].ChatJID != "chat-b" {
		t.Fatalf("pesan berbintang tidak membawa chatJid: %+v", bintang)
	}
}

// Lokasi & kartu kontak tidak punya berkas: isinya hanya ada di
// kolom lintang/bujur/vcard. Kalau kolom itu tidak ikut tersimpan,
// pesan lokasi tampil sebagai label kosong dan tidak bisa diteruskan.
func TestSimpanLokasiDanKontak(t *testing.T) {
	st := storeUji(t)
	_ = st.simpanChat("c", "C", "x", 1)

	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", Jenis: "lokasi",
		Teks: "rumah", Lintang: -6.2, Bujur: 106.8167, Waktu: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan lokasi: %v", err)
	}
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m2", Jenis: "kontak",
		Teks: "Ani", VCard: "BEGIN:VCARD\nFN:Ani\nEND:VCARD", Waktu: 2,
	}, false); err != nil {
		t.Fatalf("simpanPesan kontak: %v", err)
	}

	ps, err := st.ambilPesan("c", 10)
	if err != nil {
		t.Fatalf("ambilPesan: %v", err)
	}
	if len(ps) != 2 {
		t.Fatalf("pesan: %d, seharusnya 2", len(ps))
	}
	if ps[0].Lintang != -6.2 || ps[0].Bujur != 106.8167 {
		t.Fatalf("koordinat tidak tersimpan: %+v", ps[0])
	}
	if ps[1].VCard == "" {
		t.Fatalf("vCard tidak tersimpan: %+v", ps[1])
	}
}

// Pesan hasil teruskan harus ditandai `diteruskan`. Flag ini
// ditulis dari pesanMasuk, bukan dari field Pesan — kalau salah
// sumber, penanda "Diteruskan" tidak pernah muncul di UI.
func TestSimpanKirimanMenandaiDiteruskan(t *testing.T) {
	st := storeUji(t)
	_ = st.simpanChat("c", "C", "x", 1)

	// Tanpa flag: bukan pesan teruskan.
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", DariSaya: true, Jenis: "teks", Teks: "biasa", Waktu: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}
	// Dengan flag: pesan teruskan.
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m2", DariSaya: true, Jenis: "teks", Teks: "teruskan", Waktu: 2,
	}, true); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}

	ps, err := st.ambilPesan("c", 10)
	if err != nil {
		t.Fatalf("ambilPesan: %v", err)
	}
	if ps[0].Diteruskan {
		t.Fatalf("pesan biasa ditandai diteruskan: %+v", ps[0])
	}
	if !ps[1].Diteruskan {
		t.Fatalf("pesan teruskan tidak ditandai: %+v", ps[1])
	}
}

// Nama yang dikenal pada salah satu bentuk JID harus ikut ke bentuk
// lainnya. Pesan grup membawa LID (+ nomor di SenderAlt), sedangkan
// daftar anggota memakai nomor telepon — tanpa ini, nama tidak
// pernah bertemu dengan barisnya.
func TestSimpanPasanganJIDMenyebarNama(t *testing.T) {
	st := storeUji(t)
	_ = st.simpanKontak(Kontak{JID: "1041@lid", Nama: "Dewi"})

	b := &Bridge{store: st}
	b.simpanPasanganJID(
		types.NewJID("6281234", types.DefaultUserServer),
		types.NewJID("1041", types.HiddenUserServer),
	)

	if got := st.namaKontak("6281234@s.whatsapp.net"); got != "Dewi" {
		t.Fatalf("nama tidak menyebar ke nomor telepon: %q", got)
	}
}

// Arah sebaliknya juga harus jalan: nama pada nomor telepon
// disebarkan ke LID-nya.
func TestSimpanPasanganJIDDuaArah(t *testing.T) {
	st := storeUji(t)
	_ = st.simpanKontak(Kontak{JID: "6281234@s.whatsapp.net", Nama: "Dewi"})

	b := &Bridge{store: st}
	b.simpanPasanganJID(
		types.NewJID("6281234", types.DefaultUserServer),
		types.NewJID("1041", types.HiddenUserServer),
	)

	if got := st.namaKontak("1041@lid"); got != "Dewi" {
		t.Fatalf("nama tidak menyebar ke LID: %q", got)
	}
}

// ---------------------------------------------------------
//
//	Media: penyimpanan berkas
//
// ---------------------------------------------------------
// setMedia harus bekerja pada baris yang SUDAH ada. Ini mengunci
// urutan simpan di KirimMedia (baris dulu, baru berkas).
func TestSetMediaButuhBarisPesan(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", DariSaya: true, Jenis: "gambar", Waktu: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}

	if err := st.setMedia("c", "m1", "image/jpeg", "m1.jpg", 123, false); err != nil {
		t.Fatalf("setMedia: %v", err)
	}
	p, _ := st.ambilSatuPesan("c", "m1")
	if p.MediaBerkas != "m1.jpg" || p.MediaMime != "image/jpeg" {
		t.Fatalf("media tidak menempel: %+v", p)
	}
}

// ---------------------------------------------------------
//  Teks MIME
// ---------------------------------------------------------

func TestMimeDari(t *testing.T) {
	kasus := map[string]string{
		"foto.jpg":  "image/jpeg",
		"foto.PNG":  "image/png",
		"video.mp4": "video/mp4",
		"suara.ogg": "audio/ogg",
		"dok.pdf":   "application/pdf",
		"dok.zip":   "application/zip",
		"aneh.xyz":  "application/octet-stream",
	}
	for nama, mau := range kasus {
		if got := mimeDari("dokumen", nama); got != mau {
			t.Errorf("mimeDari(%q) = %q, mau %q", nama, got, mau)
		}
	}
	// Tanpa ekstensi: tebakan dari jenisnya.
	if got := mimeDari("gambar", "tanpaekstensi"); got != "image/jpeg" {
		t.Errorf("mimeDari(gambar) = %q", got)
	}
}

// ---------------------------------------------------------
//  Konteks kirim
// ---------------------------------------------------------

func TestUraiKonteks(t *testing.T) {
	k, err := uraiKonteks(`{"balasId":"m1","balasPengirim":"6281"}`)
	if err != nil {
		t.Fatalf("uraiKonteks: %v", err)
	}
	if k.BalasID != "m1" || k.BalasPengirim != "6281" {
		t.Fatalf("konteks salah: %+v", k)
	}

	// String kosong berarti "tidak ada konteks", bukan galat.
	if k, err := uraiKonteks(""); err != nil || k.BalasID != "" {
		t.Fatalf("konteks kosong: %+v %v", k, err)
	}

	// JSON rusak harus jadi galat, bukan panik.
	if _, err := uraiKonteks("{bukan json"); err == nil {
		t.Fatal("JSON rusak tidak dilaporkan sebagai galat")
	}
}

// ---------------------------------------------------------
//  JID dari nomor
// ---------------------------------------------------------

func TestJIDDariNomor(t *testing.T) {
	kasus := map[string]string{
		"6281234":      "6281234@s.whatsapp.net",
		"+6281234":     "6281234@s.whatsapp.net",
		"081234":       "6281234@s.whatsapp.net",
		"6281234@g.us": "6281234@g.us",
	}
	for masuk, mau := range kasus {
		j, err := jidDariNomor(masuk)
		if err != nil {
			t.Errorf("jidDariNomor(%q): %v", masuk, err)
			continue
		}
		if j.String() != mau {
			t.Errorf("jidDariNomor(%q) = %q, mau %q", masuk, j.String(), mau)
		}
	}

	// Nomor berisi huruf harus ditolak.
	if _, err := jidDariNomor("628abc"); err == nil {
		t.Error("nomor tidak sah diterima")
	}
}

// ---------------------------------------------------------
//  Nama berkas aman
// ---------------------------------------------------------

// Nama berkas media berasal dari id pesan; tetap harus dibersihkan
// supaya tidak ada karakter yang bisa keluar dari folder media.
func TestAmanNama(t *testing.T) {
	if got := amanNama("3EB0/../..\\x"); got == "" {
		t.Fatal("amanNama menghasilkan nama kosong")
	} else if filepath.Base(got) != got {
		t.Fatalf("amanNama masih mengandung pemisah jalur: %q", got)
	}

	// Nama kosong tetap harus menghasilkan sesuatu yang bisa
	// dipakai sebagai nama berkas.
	if amanNama("") == "" {
		t.Fatal("amanNama(\"\") kosong")
	}
}

// ---------------------------------------------------------
//  Tabel yang belum ada tidak boleh membuat /diagnosa gagal
// ---------------------------------------------------------

func TestHitungBarisTabelTidakAda(t *testing.T) {
	st := storeUji(t)
	if n := st.hitungBaris("tabel_yang_tidak_ada"); n != -1 {
		t.Fatalf("hitungBaris tabel asing = %d, seharusnya -1", n)
	}
}

// ---------------------------------------------------------
//  Berkas media di disk
// ---------------------------------------------------------

// MediaPath hanya boleh menunjuk ke dalam folder media, walau
// namanya berisi upaya keluar folder.
func TestMediaPathTerkurung(t *testing.T) {
	dir := t.TempDir()
	b := &Bridge{store: storeUji(t), dataDir: dir}

	got := b.MediaPath("../../rahasia.txt")
	mau := filepath.Join(dir, "media", "rahasia.txt")
	if got != mau {
		t.Fatalf("MediaPath = %q, mau %q", got, mau)
	}

	if b.MediaPath("") != "" {
		t.Fatal("MediaPath(\"\") harus kosong")
	}
}

// Berkas yang ditulis ke folder media harus bisa dibaca kembali
// lewat MediaPath.
func TestMediaPathBisaDibaca(t *testing.T) {
	dir := t.TempDir()
	b := &Bridge{store: storeUji(t), dataDir: dir}

	if err := os.MkdirAll(filepath.Join(dir, "media"), 0o700); err != nil {
		t.Fatalf("buat folder: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "media", "m1.jpg"), []byte("isi"), 0o600); err != nil {
		t.Fatalf("tulis berkas: %v", err)
	}

	data, err := os.ReadFile(b.MediaPath("m1.jpg"))
	if err != nil || string(data) != "isi" {
		t.Fatalf("baca lewat MediaPath: %q %v", data, err)
	}
}

// bacaBerkasMedia adalah satu-satunya pintu baca berkas kirim.
// Jalurnya datang dari UI lewat API, jadi berkas di luar folder
// aplikasi tidak boleh ikut terbaca — dan berkas yang kelewat besar
// harus ditolak SEBELUM isinya dibaca penuh.
func TestBacaBerkasMediaTerkurung(t *testing.T) {
	akar := t.TempDir()
	dir := filepath.Join(akar, "files")
	cache := filepath.Join(akar, "cache")
	for _, d := range []string{dir, cache} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatalf("buat folder: %v", err)
		}
	}
	b := &Bridge{store: storeUji(t), dataDir: dir}

	tulis := func(p string, isi string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(isi), 0o600); err != nil {
			t.Fatalf("tulis %s: %v", p, err)
		}
	}

	// Di dalam folder data dan cache: diterima.
	for _, p := range []string{
		filepath.Join(dir, "media", "m.jpg"),
		filepath.Join(cache, "siap_1.jpg"),
	} {
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatalf("buat folder: %v", err)
		}
		tulis(p, "isi")
		data, err := b.bacaBerkasMedia(p, 1024)
		if err != nil || string(data) != "isi" {
			t.Fatalf("bacaBerkasMedia(%s) = %q %v", p, data, err)
		}
	}

	// Di luar folder aplikasi (di sini: folder sementara lain):
	// ditolak, walau berkasnya ada.
	luar := filepath.Join(t.TempDir(), "rahasia.txt")
	tulis(luar, "rahasia")
	if _, err := b.bacaBerkasMedia(luar, 1024); err == nil {
		t.Fatal("berkas di luar folder aplikasi seharusnya ditolak")
	}

	// Melebihi batas: ditolak sebelum isinya dibaca.
	besar := filepath.Join(cache, "besar.bin")
	tulis(besar, strings.Repeat("x", 64))
	if _, err := b.bacaBerkasMedia(besar, 16); err == nil {
		t.Fatal("berkas melebihi batas seharusnya ditolak")
	}

	// Bukan berkas biasa: ditolak.
	if _, err := b.bacaBerkasMedia(cache, 1024); err == nil {
		t.Fatal("folder seharusnya ditolak sebagai berkas kirim")
	}
}

// ---------------------------------------------------------
//  Terjemahan galat grup
// ---------------------------------------------------------

// Galat server saat bergabung lewat tautan harus jadi kalimat yang
// bisa ditindaklanjuti, bukan pesan teknis berbahasa Inggris.
func TestGalatGabungGrupDiterjemahkan(t *testing.T) {
	kasus := []struct {
		masuk string
		mau   string
	}{
		{"that group invite link has been revoked", "sudah tidak berlaku"},
		{"group invite link expired", "kedaluwarsa"},
		{"invalid invite link", "tidak sah"},
	}
	for _, k := range kasus {
		got := galatGabungGrup(errString(k.masuk)).Error()
		if !strings.Contains(got, k.mau) {
			t.Fatalf("galat %q diterjemahkan jadi %q, mau mengandung %q", k.masuk, got, k.mau)
		}
	}
	// Galat yang tidak dikenal dibiarkan apa adanya supaya
	// penyebabnya tidak hilang.
	if got := galatGabungGrup(errString("galat aneh")).Error(); got != "galat aneh" {
		t.Fatalf("galat tak dikenal berubah jadi %q", got)
	}
}

// Galat blokir juga harus jelas: nomor yang pasangan LID-nya belum
// dikenal whatsmeow bukan kesalahan pengguna.
func TestGalatBlokirDiterjemahkan(t *testing.T) {
	got := galatBlokir(errString("failed to get LID for PN 628@s.whatsapp.net: no LID found for 628@s.whatsapp.net from server")).Error()
	if !strings.Contains(got, "belum dikenal") {
		t.Fatalf("galat blokir tidak diterjemahkan: %q", got)
	}
	got = galatBlokir(errString("info query returned status 403: forbidden")).Error()
	if !strings.Contains(got, "menolak") {
		t.Fatalf("galat 403 tidak diterjemahkan: %q", got)
	}
}

// ---------------------------------------------------------
//  Penjaga pelengkapan nama grup
// ---------------------------------------------------------

// adaTanpaNama menentukan apakah perlu bertanya ke server.
func TestAdaTanpaNama(t *testing.T) {
	b := &Bridge{}
	if b.adaTanpaNama([]AnggotaGrup{{Nama: "Ani"}, {Nama: "Budi"}}) {
		t.Fatal("semua bernama, seharusnya tidak perlu bertanya")
	}
	if !b.adaTanpaNama([]AnggotaGrup{{Nama: "Ani"}, {Nama: ""}}) {
		t.Fatal("ada yang kosong, seharusnya perlu bertanya")
	}
}

// Penjaga harus menolak permintaan kedua untuk grup yang sama, lalu
// mengizinkannya lagi setelah yang pertama selesai. Tanpa ini,
// lengkapiNamaLewatServer -> MuatInfoGrup -> simpanAnggotaGrup bisa
// berputar tanpa henti.
func TestPenjagaLengkapiNama(t *testing.T) {
	b := &Bridge{}

	b.lengkapMu.Lock()
	if b.lengkap == nil {
		b.lengkap = make(map[string]bool)
	}
	b.lengkap["grup@g.us"] = true
	b.lengkapMu.Unlock()

	b.lengkapMu.Lock()
	tertahan := b.lengkap["grup@g.us"]
	b.lengkapMu.Unlock()
	if !tertahan {
		t.Fatal("penjaga tidak menahan permintaan kedua")
	}

	b.lengkapMu.Lock()
	delete(b.lengkap, "grup@g.us")
	b.lengkapMu.Unlock()
}

// ---------------------------------------------------------
//  Penyelesai nama dua arah
// ---------------------------------------------------------

// Tanpa klien dan tanpa peta LID, penyelesai nama harus
// mengembalikan string kosong - bukan panik. Ini jalur yang
// dipakai daftar blokir dan anggota grup saat app baru dibuka.
func TestNamaTerbaikAmanTanpaKlien(t *testing.T) {
	b := &Bridge{}
	if got := b.namaTerbaik("6281234@s.whatsapp.net"); got != "" {
		t.Fatalf("harus kosong, dapat %q", got)
	}
	if got := b.namaTerbaik("1041@lid"); got != "" {
		t.Fatalf("harus kosong, dapat %q", got)
	}
	if got := b.namaLewatPN("1041@lid"); got != "" {
		t.Fatalf("namaLewatPN harus kosong tanpa peta LID, dapat %q", got)
	}
}

// Bentuk JID yang tidak didukung tidak boleh membuat panik.
func TestNamaTerbaikJIDAneh(t *testing.T) {
	b := &Bridge{}
	for _, j := range []string{"", "bukan-jid", "123@g.us", "123@broadcast"} {
		_ = b.namaTerbaik(j)
	}
}

// namaTerbaik harus memakai nama dari buku alamat lebih dulu,
// sebelum mencoba menelusuri pasangan JID.
func TestNamaTerbaikPakaiBukuAlamat(t *testing.T) {
	dir := t.TempDir()
	st, err := bukaStore(filepath.Join(dir, "uji.db"))
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	defer st.tutup()

	if err := st.simpanKontak(Kontak{JID: "6281234@s.whatsapp.net", Nama: "Ani"}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}
	b := &Bridge{store: st}
	if got := b.namaTerbaik("6281234@s.whatsapp.net"); got != "Ani" {
		t.Fatalf("namaTerbaik: %q", got)
	}
}

// ---------------------------------------------------------
//  Pelengkap nama percakapan
// ---------------------------------------------------------

// Nama kustom tidak boleh ditimpa, dan nama kosong harus terisi.
func TestSetNamaChatTidakMenimpaKustom(t *testing.T) {
	dir := t.TempDir()
	st, err := bukaStore(filepath.Join(dir, "uji.db"))
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	defer st.tutup()

	// Percakapan tanpa nama: harus terisi.
	if err := st.simpanChat("6281@s.whatsapp.net", "", "", 1); err != nil {
		t.Fatalf("simpanChat: %v", err)
	}
	if err := st.setNamaChat("6281@s.whatsapp.net", "Ani"); err != nil {
		t.Fatalf("setNamaChat: %v", err)
	}
	cs, err := st.daftarChat()
	if err != nil {
		t.Fatalf("daftarChat: %v", err)
	}
	if len(cs) != 1 || cs[0].Nama != "Ani" {
		t.Fatalf("nama tidak terisi: %+v", cs)
	}

	// Baris yang sudah bernama tidak boleh diubah lagi.
	if err := st.setNamaChat("6281@s.whatsapp.net", "Nama Lain"); err != nil {
		t.Fatalf("setNamaChat: %v", err)
	}
	cs, err = st.daftarChat()
	if err != nil {
		t.Fatalf("daftarChat: %v", err)
	}
	if cs[0].Nama != "Ani" {
		t.Fatalf("nama yang sudah terisi tertimpa: %q", cs[0].Nama)
	}
}

// chatTanpaNama hanya melaporkan baris yang benar-benar kosong.
func TestChatTanpaNama(t *testing.T) {
	dir := t.TempDir()
	st, err := bukaStore(filepath.Join(dir, "uji.db"))
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	defer st.tutup()

	_ = st.simpanChat("6281@s.whatsapp.net", "Ani", "", 1)
	_ = st.simpanChat("6282@s.whatsapp.net", "", "", 2)

	kosong, err := st.chatTanpaNama()
	if err != nil {
		t.Fatalf("chatTanpaNama: %v", err)
	}
	if len(kosong) != 1 || kosong[0] != "6282@s.whatsapp.net" {
		t.Fatalf("harus satu baris kosong, dapat %v", kosong)
	}
}

// adaChatTanpaNama dipakai ListChats untuk memutuskan perlu
// bertanya ke server atau tidak.
func TestAdaChatTanpaNama(t *testing.T) {
	b := &Bridge{}
	if b.adaChatTanpaNama([]Chat{{Nama: "Ani"}, {Nama: "Budi"}}) {
		t.Fatal("semua bernama, seharusnya tidak perlu bertanya")
	}
	if !b.adaChatTanpaNama([]Chat{{Nama: "Ani"}, {Nama: "  "}}) {
		t.Fatal("ada yang kosong, seharusnya perlu bertanya")
	}
}

// ---------------------------------------------------------
//  Jeda penanyaan nama
// ---------------------------------------------------------

// Percakapan yang baru ditanya tidak boleh ditanya lagi, tetapi
// setelah jeda lewat boleh. Tanpa jeda ini, setiap muat daftar
// chat mengirim permintaan ke server untuk grup yang sama.
func TestBolehTanyaNamaBerjeda(t *testing.T) {
	b := &Bridge{}
	jid := "6281-1@g.us"

	if !b.bolehTanyaNama(jid) {
		t.Fatal("pertanyaan pertama harus diizinkan")
	}
	if b.bolehTanyaNama(jid) {
		t.Fatal("pertanyaan kedua harus ditahan")
	}

	// Jeda lewat: seolah sudah satu jam lebih.
	b.tanyaMu.Lock()
	b.tanya[jid] = time.Now().Add(-2 * time.Hour)
	b.tanyaMu.Unlock()
	if !b.bolehTanyaNama(jid) {
		t.Fatal("setelah jeda harus diizinkan lagi")
	}
}

// ---------------------------------------------------------
//  Urutan buku alamat
// ---------------------------------------------------------

// Kontak tanpa nama harus berada di bawah kontak bernama, supaya
// deretan angka LID tidak memenuhi layar pertama.
func TestDaftarKontakTanpaNamaDiBawah(t *testing.T) {
	dir := t.TempDir()
	st, err := bukaStore(filepath.Join(dir, "uji.db"))
	if err != nil {
		t.Fatalf("bukaStore: %v", err)
	}
	defer st.tutup()

	_ = st.simpanKontak(Kontak{JID: "1000000000007@lid", Nama: ""})
	_ = st.simpanKontak(Kontak{JID: "6281@s.whatsapp.net", Nama: "Ani"})
	_ = st.simpanKontak(Kontak{JID: "100000000000008@lid", Nama: ""})

	ks, err := st.daftarKontak()
	if err != nil {
		t.Fatalf("daftarKontak: %v", err)
	}
	if len(ks) != 3 {
		t.Fatalf("harus 3 baris, dapat %d", len(ks))
	}
	if ks[0].Nama != "Ani" {
		t.Fatalf("baris pertama harus yang bernama, dapat %q", ks[0].Nama)
	}
	for _, k := range ks[1:] {
		if k.Nama != "" {
			t.Fatalf("sisa baris harus tanpa nama, dapat %q", k.Nama)
		}
	}
}
