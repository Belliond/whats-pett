package mobile

import (
	"os"
	"path/filepath"
	"testing"
)

// Bersihkan chat: seluruh pesan, reaksi, semat, dan hitungan
// belum-dibaca hilang, tetapi baris chat TETAP ADA (kosong) supaya
// percakapan masih tampil di daftar. Media yang dibuang dikembalikan
// agar pemanggil bisa menghapus berkasnya.
func TestBersihkanChat(t *testing.T) {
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
	if _, err := st.db.Exec(
		`update pesan set media_berkas = 'a.jpg' where chat_jid = 'g1' and id = 'm1'`,
	); err != nil {
		t.Fatalf("set media: %v", err)
	}
	_ = st.simpanTandaTerima("g1", "m1", "a", 2)
	_ = st.simpanSemat("g1", "m1")
	if _, err := st.db.Exec(
		`update chat set terakhir = 'x', belum_dibaca = 3 where jid = 'g1'`,
	); err != nil {
		t.Fatalf("set chat: %v", err)
	}

	media, err := st.bersihkanChat([]string{"g1"})
	if err != nil {
		t.Fatalf("bersihkanChat: %v", err)
	}
	if len(media) != 1 || media[0] != "a.jpg" {
		t.Fatalf("berkas media salah: %v", media)
	}

	if n, _ := st.jumlahPesan(); n != 1 {
		t.Fatalf("harap 1 pesan tersisa (g2), dapat %d", n)
	}
	chats, _ := st.daftarChat()
	if len(chats) != 2 {
		t.Fatalf("kedua chat harus tetap ada, dapat %+v", chats)
	}
	for _, c := range chats {
		if c.JID != "g1" {
			continue
		}
		if c.Terakhir != "" {
			t.Fatalf("cuplikan g1 harus kosong, dapat %q", c.Terakhir)
		}
		if c.BelumDibaca != 0 {
			t.Fatalf("belum-dibaca g1 harus 0, dapat %d", c.BelumDibaca)
		}
	}
	if got := st.daftarSemat("g1"); len(got) != 0 {
		t.Fatal("sematan g1 seharusnya ikut terhapus")
	}
	if tt, _ := st.daftarTandaTerima("g1", "m1"); len(tt) != 0 {
		t.Fatalf("tanda terima g1 seharusnya hilang: %+v", tt)
	}
}

// Bersihkan SEMUA chat: semua pesan, reaksi, semat, dan media hilang,
// tetapi setiap baris chat tetap ada di daftar chat (kosong) dengan
// nama orang/grupnya.
func TestBersihkanSemuaChat(t *testing.T) {
	b := bridgeUji(t)
	st := b.store

	for _, c := range []string{"g1", "g2"} {
		if err := st.simpanChat(c, "Nama "+c, "", 1); err != nil {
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
	if _, err := st.db.Exec(
		`update pesan set media_berkas = 'a.jpg' where chat_jid = 'g1' and id = 'm1'`,
	); err != nil {
		t.Fatalf("set media: %v", err)
	}
	if _, err := st.db.Exec(
		`update chat set terakhir = 'x', belum_dibaca = 3`,
	); err != nil {
		t.Fatalf("set chat: %v", err)
	}
	berkas := b.MediaPath("a.jpg")
	if err := os.MkdirAll(filepath.Dir(berkas), 0o755); err != nil {
		t.Fatalf("mkdir media: %v", err)
	}
	if err := os.WriteFile(berkas, []byte("x"), 0o644); err != nil {
		t.Fatalf("tulis media: %v", err)
	}

	if err := b.BersihkanSemuaChat(); err != nil {
		t.Fatalf("BersihkanSemuaChat: %v", err)
	}

	if n, _ := st.jumlahPesan(); n != 0 {
		t.Fatalf("harap 0 pesan tersisa, dapat %d", n)
	}
	if _, err := os.Stat(berkas); !os.IsNotExist(err) {
		t.Fatalf("berkas media seharusnya ikut dihapus: %v", err)
	}
	chats, _ := st.daftarChat()
	if len(chats) != 2 {
		t.Fatalf("semua baris chat harus tetap ada, dapat %+v", chats)
	}
	for _, c := range chats {
		if c.Nama == "" {
			t.Fatalf("nama chat hilang: %+v", c)
		}
		if c.Terakhir != "" || c.BelumDibaca != 0 {
			t.Fatalf("chat %s belum bersih: %+v", c.JID, c)
		}
	}
}
