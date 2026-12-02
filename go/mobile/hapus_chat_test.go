package mobile

import "testing"

// Hapus chat: seluruh isi percakapan itu hilang (pesan, reaksi, tanda
// terima, semat, chat), percakapan lain tetap utuh, dan nama berkas
// media dikembalikan supaya bisa dibersihkan.
func TestHapusChat(t *testing.T) {
	st := storeUji(t)

	for _, c := range []string{"g1", "g2"} {
		if err := st.simpanChat(c, c, "", 1); err != nil {
			t.Fatalf("simpanChat: %v", err)
		}
	}
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "g1", ID: "m1", Jenis: "gambar", Teks: "x", Waktu: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "g2", ID: "m2", Jenis: "teks", Teks: "y", Waktu: 2,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}
	// simpanPesan tidak menulis kolom media; isi langsung untuk uji.
	if _, err := st.db.Exec(
		`update pesan set media_berkas = 'a.jpg' where chat_jid = 'g1' and id = 'm1'`,
	); err != nil {
		t.Fatalf("set media: %v", err)
	}
	_ = st.simpanTandaTerima("g1", "m1", "a", 2)
	_ = st.simpanSemat("g1", "m1")

	media, err := st.hapusChat([]string{"g1"})
	if err != nil {
		t.Fatalf("hapusChat: %v", err)
	}
	if len(media) != 1 || media[0] != "a.jpg" {
		t.Fatalf("berkas media salah: %v", media)
	}

	if n, _ := st.jumlahPesan(); n != 1 {
		t.Fatalf("harap 1 pesan tersisa, dapat %d", n)
	}
	chats, _ := st.daftarChat()
	if len(chats) != 1 || chats[0].JID != "g2" {
		t.Fatalf("chat tersisa salah: %+v", chats)
	}
	if got := st.daftarSemat("g1"); len(got) != 0 {
		t.Fatal("sematan g1 seharusnya ikut terhapus")
	}
	if tt, _ := st.daftarTandaTerima("g1", "m1"); len(tt) != 0 {
		t.Fatalf("tanda terima g1 seharusnya hilang: %+v", tt)
	}
}

// Hapus banyak chat sekaligus, termasuk bentuk gabungan nomor↔LID
// satu orang: menghapus lewat JID LID juga membuang baris PN-nya.
func TestHapusChatBanyak(t *testing.T) {
	st := storeUji(t)

	const pn = "111@s.whatsapp.net"
	const lid = "222@lid"
	if err := st.simpanPasanganLID(lid, pn, "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	for _, c := range []string{pn, lid, "333@s.whatsapp.net"} {
		if err := st.simpanChat(c, c, "", 1); err != nil {
			t.Fatalf("simpanChat %s: %v", c, err)
		}
		if _, err := st.simpanPesan(Pesan{ChatJID: c, ID: "m", Teks: "x", Waktu: 1}, false); err != nil {
			t.Fatalf("simpanPesan %s: %v", c, err)
		}
	}

	gab := st.jidGabungan(lid)
	if len(gab) < 2 {
		t.Fatalf("jidGabungan(%s) harap >= 2 bentuk, dapat %v", lid, gab)
	}
	if _, err := st.hapusChat(append(gab, "333@s.whatsapp.net")); err != nil {
		t.Fatalf("hapusChat: %v", err)
	}

	if n, _ := st.jumlahPesan(); n != 0 {
		t.Fatalf("semua pesan seharusnya hilang, tersisa %d", n)
	}
	if chats, _ := st.daftarChat(); len(chats) != 0 {
		t.Fatalf("semua chat seharusnya hilang: %+v", chats)
	}
}
