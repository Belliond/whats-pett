// =========================================================
//  Uji penggabungan percakapan satu orang
//
//  Latar belakang: WhatsApp memakai dua bentuk alamat untuk orang
//  yang sama — nomor telepon (`6281@s.whatsapp.net`) dan LID
//  (`1041@lid`). Tanpa penggabungan, satu orang tampil DUA KALI di
//  daftar chat dengan riwayat yang terbelah.
//
//  Uji di sini mengunci janji-janji berikut:
//
//   1. Dua baris chat satu orang menjadi SATU baris.
//   2. Baris yang dipertahankan memakai JID nomor telepon.
//   3. Pesan dari kedua JID terbaca dalam satu percakapan.
//   4. Aksi per pesan tetap menemukan baris yang benar.
//   5. Pasangan yang tidak sah TIDAK dicatat (jangan sampai dua
//      orang berbeda ikut tersatukan).
//
//  Yang TIDAK boleh berubah: kolom sekali_* dan cadangan_*/ditahan
//  tidak disentuh sama sekali oleh berkas gabung.go. Uji tahan-tarik
//  dan sekali lihat tetap di bridge_test.go / fitur_test.go.
// =========================================================

package mobile

import (
	"testing"
)

// chatUji menyiapkan satu baris chat.
func chatUji(t *testing.T, st *Store, jid, nama, terakhir string, waktu int64) {
	t.Helper()
	if err := st.simpanChat(jid, nama, terakhir, waktu); err != nil {
		t.Fatalf("simpanChat(%s): %v", jid, err)
	}
}

// pesanUji menyimpan satu pesan dan mengembalikan galatnya.
func pesanUji(t *testing.T, st *Store, chat, id, teks string, waktu int64, dariSaya bool) {
	t.Helper()
	if _, err := st.simpanPesan(Pesan{
		ChatJID: chat, ID: id, Pengirim: chat, Teks: teks,
		Jenis: "teks", Waktu: waktu, DariSaya: dariSaya,
	}, false); err != nil {
		t.Fatalf("simpanPesan(%s/%s): %v", chat, id, err)
	}
}

// ---------------------------------------------------------
//  Pencatatan pasangan
// ---------------------------------------------------------

// Pasangan LID↔nomor harus tersimpan dan bisa dibaca dua arah.
func TestSimpanPasanganLIDDuaArah(t *testing.T) {
	st := storeUji(t)

	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	if got := st.pasanganPN("1041@lid"); got != "6281234@s.whatsapp.net" {
		t.Fatalf("pasanganPN = %q", got)
	}
	if got := st.pasanganLID("6281234@s.whatsapp.net"); got != "1041@lid" {
		t.Fatalf("pasanganLID = %q", got)
	}
}

// Urutan argumen tidak boleh penting: pemanggil kadang menerima
// nomor lebih dulu.
func TestSimpanPasanganLIDUrutanBebas(t *testing.T) {
	st := storeUji(t)

	if err := st.simpanPasanganLID("6281234@s.whatsapp.net", "1041@lid", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	if got := st.pasanganPN("1041@lid"); got != "6281234@s.whatsapp.net" {
		t.Fatalf("pasanganPN = %q", got)
	}
}

// Akhiran perangkat (`:63`) dibuang: nomor perangkat bukan orang lain.
func TestSimpanPasanganLIDBuangPerangkat(t *testing.T) {
	st := storeUji(t)

	if err := st.simpanPasanganLID("1041:63@lid", "6281234:12@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	if got := st.pasanganPN("1041@lid"); got != "6281234@s.whatsapp.net" {
		t.Fatalf("pasanganPN = %q", got)
	}
}

// Pasangan yang tidak terdiri dari satu LID dan satu nomor DITOLAK.
// Menerimanya berarti menyatukan dua orang yang berbeda.
func TestSimpanPasanganLIDTolakTakSah(t *testing.T) {
	st := storeUji(t)

	kasus := []struct{ a, b string }{
		{"1041@lid", "1042@lid"},                              // dua LID
		{"6281234@s.whatsapp.net", "6285678@s.whatsapp.net"},  // dua nomor
		{"120363184701671730@newsletter", "1041@lid"},         // bukan orang
		{"1041@lid", ""},                                      // kosong
		{"1041@lid", "1041@lid"},                              // diri sendiri
		{"120363000000000002@g.us", "6281234@s.whatsapp.net"}, // grup
	}
	for _, k := range kasus {
		if err := st.simpanPasanganLID(k.a, k.b, "uji"); err != nil {
			t.Fatalf("simpanPasanganLID(%q,%q): %v", k.a, k.b, err)
		}
	}
	if n := st.hitungBaris("pasangan_jid"); n != 0 {
		t.Fatalf("pasangan tak sah tersimpan: %d baris", n)
	}
}

// ---------------------------------------------------------
//  Penggabungan daftar chat
// ---------------------------------------------------------

// Dua baris chat milik satu orang harus menjadi satu baris, dan
// baris yang bertahan memakai JID nomor telepon.
func TestGabungChatSatuOrang(t *testing.T) {
	st := storeUji(t)
	chatUji(t, st, "1041@lid", "Dewi", "halo", 2000)
	chatUji(t, st, "6281234@s.whatsapp.net", "Dewi", "hai", 1000)
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}

	cs, err := st.daftarChat()
	if err != nil {
		t.Fatalf("daftarChat: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("chat ganda tidak tergabung: %d baris", len(cs))
	}
	if cs[0].JID != "6281234@s.whatsapp.net" {
		t.Fatalf("baris utama harus JID nomor, dapat %q", cs[0].JID)
	}
	// Cuplikan mengikuti pesan terbaru, yang kebetulan ada di LID.
	if cs[0].Terakhir != "halo" {
		t.Fatalf("cuplikan harus dari pesan terbaru, dapat %q", cs[0].Terakhir)
	}
	if cs[0].Waktu != 2000 {
		t.Fatalf("waktu harus dari pesan terbaru, dapat %d", cs[0].Waktu)
	}
}

// Tanpa pasangan yang diketahui, dua baris TIDAK boleh digabung:
// lebih baik tampil dua kali daripada menyatukan dua orang berbeda.
func TestGabungChatTanpaPasanganTetapTerpisah(t *testing.T) {
	st := storeUji(t)
	chatUji(t, st, "1041@lid", "Dewi", "halo", 2000)
	chatUji(t, st, "6281234@s.whatsapp.net", "Ani", "hai", 1000)

	cs, err := st.daftarChat()
	if err != nil {
		t.Fatalf("daftarChat: %v", err)
	}
	if len(cs) != 2 {
		t.Fatalf("chat berbeda orang tidak boleh digabung: %d baris", len(cs))
	}
}

// Lencana belum-dibaca dari kedua baris harus dijumlahkan, supaya
// angkanya tidak hilang saat disatukan.
func TestGabungChatJumlahkanBelumDibaca(t *testing.T) {
	st := storeUji(t)
	chatUji(t, st, "1041@lid", "Dewi", "halo", 2000)
	chatUji(t, st, "6281234@s.whatsapp.net", "Dewi", "hai", 1000)
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	if err := st.tambahBelumDibaca("1041@lid"); err != nil {
		t.Fatalf("tambahBelumDibaca lid: %v", err)
	}
	if err := st.tambahBelumDibaca("6281234@s.whatsapp.net"); err != nil {
		t.Fatalf("tambahBelumDibaca pn: %v", err)
	}
	if err := st.tambahBelumDibaca("6281234@s.whatsapp.net"); err != nil {
		t.Fatalf("tambahBelumDibaca pn: %v", err)
	}

	cs, err := st.daftarChat()
	if err != nil {
		t.Fatalf("daftarChat: %v", err)
	}
	if len(cs) != 1 {
		t.Fatalf("harus satu baris, dapat %d", len(cs))
	}
	if cs[0].BelumDibaca != 3 {
		t.Fatalf("belum dibaca harus 3, dapat %d", cs[0].BelumDibaca)
	}
}

// Baris grup dan saluran tidak boleh ikut tersentuh penggabungan.
func TestGabungChatTidakSentuhGrup(t *testing.T) {
	st := storeUji(t)
	chatUji(t, st, "120363000000000002@g.us", "Grup", "halo", 3000)
	chatUji(t, st, "1041@lid", "Dewi", "yo", 2000)
	chatUji(t, st, "6281234@s.whatsapp.net", "Dewi", "hai", 1000)
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}

	cs, err := st.daftarChat()
	if err != nil {
		t.Fatalf("daftarChat: %v", err)
	}
	if len(cs) != 2 {
		t.Fatalf("harus 2 baris (grup + orang), dapat %d", len(cs))
	}
	// Grup paling baru, jadi harus di urutan pertama.
	if cs[0].JID != "120363000000000002@g.us" {
		t.Fatalf("urutan salah: %q di depan", cs[0].JID)
	}
}

// ---------------------------------------------------------
//  Membaca pesan lintas JID
// ---------------------------------------------------------

// Pesan dari kedua JID harus terbaca dalam satu percakapan, urut
// menurut waktu.
func TestPesanGabunganBacaDuaJID(t *testing.T) {
	st := storeUji(t)
	pesanUji(t, st, "1041@lid", "m1", "dari LID", 2000, false)
	pesanUji(t, st, "6281234@s.whatsapp.net", "m2", "dari nomor", 1000, false)
	pesanUji(t, st, "1041@lid", "m3", "lagi dari LID", 3000, false)
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}

	ps, err := st.ambilPesanGabungan("6281234@s.whatsapp.net", 10)
	if err != nil {
		t.Fatalf("ambilPesanGabungan: %v", err)
	}
	if len(ps) != 3 {
		t.Fatalf("harus 3 pesan, dapat %d", len(ps))
	}
	mau := []string{"dari nomor", "dari LID", "lagi dari LID"}
	for i, teks := range mau {
		if ps[i].Teks != teks {
			t.Fatalf("pesan %d = %q, mau %q", i, ps[i].Teks, teks)
		}
	}
	// ChatJID harus tetap JID ASLI, bukan JID percakapan yang
	// ditampilkan — aksi per pesan bergantung pada ini.
	if ps[1].ChatJID != "1041@lid" {
		t.Fatalf("ChatJID pesan LID tertimpa: %q", ps[1].ChatJID)
	}
	if ps[0].ChatJID != "6281234@s.whatsapp.net" {
		t.Fatalf("ChatJID pesan nomor salah: %q", ps[0].ChatJID)
	}
}

// Membaca lewat JID LID juga harus mendapat pesan dari JID nomor.
func TestPesanGabunganDariSisiLID(t *testing.T) {
	st := storeUji(t)
	pesanUji(t, st, "1041@lid", "m1", "dari LID", 1000, false)
	pesanUji(t, st, "6281234@s.whatsapp.net", "m2", "dari nomor", 2000, false)
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}

	ps, err := st.ambilPesanGabungan("1041@lid", 10)
	if err != nil {
		t.Fatalf("ambilPesanGabungan: %v", err)
	}
	if len(ps) != 2 {
		t.Fatalf("harus 2 pesan, dapat %d", len(ps))
	}
}

// Tanpa pasangan, pembacaan pesan tetap persis seperti dulu.
func TestPesanTanpaPasanganTetapSatuJID(t *testing.T) {
	st := storeUji(t)
	pesanUji(t, st, "1041@lid", "m1", "hanya LID", 1000, false)
	pesanUji(t, st, "6281234@s.whatsapp.net", "m2", "hanya nomor", 2000, false)

	ps, err := st.ambilPesanGabungan("1041@lid", 10)
	if err != nil {
		t.Fatalf("ambilPesanGabungan: %v", err)
	}
	if len(ps) != 1 || ps[0].Teks != "hanya LID" {
		t.Fatalf("tanpa pasangan harus 1 pesan, dapat %d", len(ps))
	}
}

// ---------------------------------------------------------
//  Aksi per pesan setelah penggabungan
// ---------------------------------------------------------

// Pesan yang tampil di percakapan JID nomor tapi tersimpan di LID
// harus tetap bisa dibintangi.
func TestBintangiPesanLIDLewatJIDNomor(t *testing.T) {
	st := storeUji(t)
	pesanUji(t, st, "1041@lid", "m1", "dari LID", 1000, false)
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}

	asal := st.jidPesan("6281234@s.whatsapp.net", "m1")
	if asal != "1041@lid" {
		t.Fatalf("jidPesan = %q, mau 1041@lid", asal)
	}
	ok, err := st.bintangi(asal, "m1", true)
	if err != nil || !ok {
		t.Fatalf("bintangi: ok=%v err=%v", ok, err)
	}
}

// Pesan dari LID harus tetap bisa dibuka sebagai sekali lihat lewat
// JID nomor — TANPA mengubah logika sekali lihatnya.
func TestSekaliLihatLIDLewatJIDNomor(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "1041@lid", ID: "m1", Pengirim: "1041@lid",
		Jenis: "gambar", Waktu: 1000, SekaliLihat: true,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}
	// `sekali_isi` HANYA diisi lewat setMedia, yaitu saat isinya
	// benar-benar sampai ke perangkat. Ini meniru alur nyatanya.
	if err := st.setMedia("1041@lid", "m1", "image/jpeg", "rahasia.jpg", 1234, true); err != nil {
		t.Fatalf("setMedia: %v", err)
	}
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}

	asal := st.jidPesan("6281234@s.whatsapp.net", "m1")
	h := st.bukaSekaliLihat(asal, "m1")
	if h.Sebab != "" {
		t.Fatalf("sekali lihat harus terbuka, sebab=%q", h.Sebab)
	}
	if h.Berkas != "rahasia.jpg" {
		t.Fatalf("berkas sekali lihat salah: %q", h.Berkas)
	}
}

// Menghapus pesan hanya di perangkat harus mengenai baris yang benar.
func TestBuangPesanLIDLewatJIDNomor(t *testing.T) {
	st := storeUji(t)
	pesanUji(t, st, "1041@lid", "m1", "dari LID", 1000, false)
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}

	asal := st.jidPesan("6281234@s.whatsapp.net", "m1")
	ok, err := st.buangPesan(asal, "m1")
	if err != nil || !ok {
		t.Fatalf("buangPesan: ok=%v err=%v", ok, err)
	}
	ps, _ := st.ambilPesan("1041@lid", 10)
	if len(ps) != 0 {
		t.Fatalf("pesan belum terbuang: %d baris", len(ps))
	}
}

// Satu pesan yang tersimpan di DUA bentuk JID (nomor & LID) harus
// hilang SELURUHNYA saat dibuang: jalur baca menggabungkan keduanya,
// jadi baris kembaran yang tertinggal membuat pesan "yang sudah
// dihapus" tetap tampil di percakapan.
func TestBuangPesanKembarNomorDanLID(t *testing.T) {
	st := storeUji(t)
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	for _, j := range []string{"1041@lid", "6281234@s.whatsapp.net"} {
		pesanUji(t, st, j, "m1", "halo", 1000, false)
	}

	// Dibuang lewat JID nomor; baris kembarannya (LID) harus ikut.
	ok, err := st.buangPesan("6281234@s.whatsapp.net", "m1")
	if err != nil || !ok {
		t.Fatalf("buangPesan: ok=%v err=%v", ok, err)
	}
	for _, j := range []string{"6281234@s.whatsapp.net", "1041@lid"} {
		ps, _ := st.ambilPesan(j, 10)
		if len(ps) != 0 {
			t.Fatalf("baris %s belum terbuang: %d", j, len(ps))
		}
	}
	ps, err := st.ambilPesanGabungan("6281234@s.whatsapp.net", 10)
	if err != nil {
		t.Fatalf("ambilPesanGabungan: %v", err)
	}
	if len(ps) != 0 {
		t.Fatalf("pesan kembar masih terbaca: %d baris", len(ps))
	}
}

// Menarik pesan sendiri juga harus mengenai baris kembarannya, dan
// penunjuk berkasnya ikut dilepas supaya gelembungnya tidak menunjuk
// berkas yang sudah dibuang dari disk.
func TestHapusPesanKembarNomorDanLID(t *testing.T) {
	st := storeUji(t)
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	for _, j := range []string{"1041@lid", "6281234@s.whatsapp.net"} {
		if _, err := st.simpanPesan(Pesan{
			ChatJID: j, ID: "v1", DariSaya: true, Jenis: "video", Waktu: 1000,
		}, false); err != nil {
			t.Fatalf("simpanPesan %s: %v", j, err)
		}
		if err := st.setMedia(j, "v1", "video/mp4", "v1.mp4", 2048, false); err != nil {
			t.Fatalf("setMedia %s: %v", j, err)
		}
	}
	if got := st.berkasPesan("6281234@s.whatsapp.net", "v1"); got != "v1.mp4" {
		t.Fatalf("berkasPesan lewat JID nomor = %q, mau v1.mp4", got)
	}

	if err := st.lupakanMedia("6281234@s.whatsapp.net", "v1"); err != nil {
		t.Fatalf("lupakanMedia: %v", err)
	}
	if _, err := st.hapusPesan("6281234@s.whatsapp.net", "v1", false); err != nil {
		t.Fatalf("hapusPesan: %v", err)
	}
	for _, j := range []string{"6281234@s.whatsapp.net", "1041@lid"} {
		ps, _ := st.ambilPesan(j, 10)
		if len(ps) != 1 {
			t.Fatalf("%s: baris = %d, mau 1", j, len(ps))
		}
		if ps[0].Jenis != "dihapus" || ps[0].MediaBerkas != "" {
			t.Fatalf("%s: jenis=%q berkas=%q, mau 'dihapus' tanpa berkas",
				j, ps[0].Jenis, ps[0].MediaBerkas)
		}
	}
}

// Pesan yang memang tidak ada: jidPesan mengembalikan JID asal apa
// adanya, supaya galatnya jujur ("pesan tidak ditemukan").
func TestJidPesanTidakAdaMengembalikanAsal(t *testing.T) {	st := storeUji(t)
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	if got := st.jidPesan("6281234@s.whatsapp.net", "tidak-ada"); got != "6281234@s.whatsapp.net" {
		t.Fatalf("jidPesan = %q, mau JID asal", got)
	}
}

// ---------------------------------------------------------
//  Lencana belum dibaca
// ---------------------------------------------------------

// Membuka percakapan JID nomor harus membersihkan lencana di baris
// LID-nya juga.
func TestNolkanBelumDibacaGabungan(t *testing.T) {
	st := storeUji(t)
	chatUji(t, st, "1041@lid", "Dewi", "halo", 2000)
	chatUji(t, st, "6281234@s.whatsapp.net", "Dewi", "hai", 1000)
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	_ = st.tambahBelumDibaca("1041@lid")
	_ = st.tambahBelumDibaca("6281234@s.whatsapp.net")

	st.nolkanBelumDibacaGabungan("6281234@s.whatsapp.net")

	cs, err := st.daftarChat()
	if err != nil {
		t.Fatalf("daftarChat: %v", err)
	}
	if len(cs) != 1 || cs[0].BelumDibaca != 0 {
		t.Fatalf("lencana harus 0, dapat %d", cs[0].BelumDibaca)
	}
}

// ---------------------------------------------------------
//  Pemberitahuan ke UI
// ---------------------------------------------------------

// Pesan baru lewat LID harus diberitahukan dengan JID nomor, supaya
// UI tahu itu percakapan yang sedang terbuka.
func TestChatTampilMenyeragamkanJID(t *testing.T) {
	st := storeUji(t)
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	b := &Bridge{store: st}

	if got := b.chatTampil("1041@lid"); got != "6281234@s.whatsapp.net" {
		t.Fatalf("chatTampil(LID) = %q", got)
	}
	if got := b.chatTampil("6281234@s.whatsapp.net"); got != "6281234@s.whatsapp.net" {
		t.Fatalf("chatTampil(PN) = %q", got)
	}
	// Grup dan status tidak boleh diubah.
	if got := b.chatTampil("120363000000000002@g.us"); got != "120363000000000002@g.us" {
		t.Fatalf("chatTampil(grup) = %q", got)
	}
	if got := b.chatTampil("status@broadcast"); got != "status@broadcast" {
		t.Fatalf("chatTampil(status) = %q", got)
	}
}

// ---------------------------------------------------------
//  JID berperangkat
// ---------------------------------------------------------

// Pesan yang tersimpan dengan akhiran perangkat (`1041:63@lid`)
// harus ikut terbaca saat membuka percakapan LID-nya.
func TestPesanGabunganIkutJIDBerperangkat(t *testing.T) {
	st := storeUji(t)
	pesanUji(t, st, "1041:63@lid", "m1", "dari perangkat", 1000, false)
	pesanUji(t, st, "1041@lid", "m2", "dari LID utama", 2000, false)

	ps, err := st.ambilPesanGabungan("1041@lid", 10)
	if err != nil {
		t.Fatalf("ambilPesanGabungan: %v", err)
	}
	if len(ps) != 2 {
		t.Fatalf("pesan berperangkat harus ikut: %d pesan", len(ps))
	}
}

// ---------------------------------------------------------
//  Reaksi & polling lintas JID
// ---------------------------------------------------------

// Reaksi yang menempel di pesan LID harus tetap tampil saat
// percakapan dibaca lewat JID nomor.
func TestReaksiGabunganLintasJID(t *testing.T) {
	st := storeUji(t)
	pesanUji(t, st, "1041@lid", "m1", "dari LID", 1000, false)
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	if err := st.simpanReaksi("1041@lid", "m1", "6285678@s.whatsapp.net", "?"); err != nil {
		t.Fatalf("simpanReaksi: %v", err)
	}

	jids := st.jidGabungan("6281234@s.whatsapp.net")
	ps, err := st.ambilPesanDariJids(jids, 10)
	if err != nil {
		t.Fatalf("ambilPesanDariJids: %v", err)
	}
	ps, err = st.lengkapiPesanGabungan(jids, ps)
	if err != nil {
		t.Fatalf("lengkapiPesanGabungan: %v", err)
	}
	if len(ps) != 1 {
		t.Fatalf("harus 1 pesan, dapat %d", len(ps))
	}
	if len(ps[0].Reaksi) != 1 || ps[0].Reaksi[0].Emoji != "?" {
		t.Fatalf("reaksi tidak ikut tergabung: %+v", ps[0].Reaksi)
	}
}

// ---------------------------------------------------------
//  Tahan-tarik & sekali lihat tidak boleh berubah
// ---------------------------------------------------------

// Penggabungan tidak boleh MENGUBAH perilaku tahan-tarik: pesan
// orang lain yang ditarik tetap terbaca isinya (itu fiturnya), dan
// penandanya tetap `dihapus`+`ditahan` supaya UI bisa memberi label
// "ditarik pengirim". Yang diuji di sini: penggabungan tidak
// menghilangkan penanda itu dan tidak mengubah isi cadangan.
func TestGabunganTidakUbahTahanTarik(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "1041@lid", ID: "m1", Pengirim: "1041@lid",
		Teks: "isi asli", Jenis: "teks", Waktu: 1000,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}
	if _, err := st.hapusPesan("1041@lid", "m1", true); err != nil {
		t.Fatalf("hapusPesan: %v", err)
	}
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}

	ps, err := st.ambilPesanGabungan("6281234@s.whatsapp.net", 10)
	if err != nil {
		t.Fatalf("ambilPesanGabungan: %v", err)
	}
	if len(ps) != 1 {
		t.Fatalf("harus 1 pesan, dapat %d", len(ps))
	}
	// Tahan-tarik: penanda tetap ada, isi asli tetap tersimpan di
	// cadangan (perilaku yang sengaja TIDAK diubah).
	if !ps[0].Dihapus || !ps[0].Ditahan {
		t.Fatalf("penanda tahan-tarik hilang: dihapus=%v ditahan=%v",
			ps[0].Dihapus, ps[0].Ditahan)
	}
	if ps[0].Teks != "isi asli" {
		t.Fatalf("cadangan tahan-tarik berubah: %q", ps[0].Teks)
	}
}

func TestOrangSamaLidDanNomor(t *testing.T) {
	st := storeUji(t)
	if err := st.simpanPasanganLID("1041@lid", "6281234@s.whatsapp.net", "pesan"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	b := &Bridge{store: st}

	bentuk := []string{
		"1041@lid",
		"6281234@s.whatsapp.net",
		"6281234:12@s.whatsapp.net",
	}
	for _, x := range bentuk {
		for _, y := range bentuk {
			if !b.OrangSama(x, y) {
				t.Fatalf("%q dan %q harus orang yang sama", x, y)
			}
		}
	}

	if b.OrangSama("6281234@s.whatsapp.net", "6289999@s.whatsapp.net") {
		t.Fatal("dua orang berbeda dilaporkan sama")
	}
	if b.OrangSama("", "6281234@s.whatsapp.net") {
		t.Fatal("JID kosong tidak boleh cocok dengan siapa pun")
	}
}
