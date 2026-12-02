package mobile

import (
	"testing"
	"time"
)

// Status menumpang tabel `pesan` tetapi tidak boleh membuat baris
// `chat` — kalau tidak, status orang muncul di daftar percakapan.
func TestStatusTersimpanTanpaBarisChat(t *testing.T) {
	st := storeUji(t)
	now := time.Now().UnixMilli()
	const pengirim = "6281@s.whatsapp.net"

	baru, err := st.simpanStatus(Pesan{
		ID: "s1", Pengirim: pengirim, Waktu: now, Jenis: "teks", Teks: "halo",
	})
	if err != nil {
		t.Fatalf("simpanStatus: %v", err)
	}
	if !baru {
		t.Fatalf("status pertama harus dihitung baru")
	}

	ps, err := st.daftarStatus(now - time.Hour.Milliseconds())
	if err != nil {
		t.Fatalf("daftarStatus: %v", err)
	}
	if len(ps) != 1 || ps[0].ChatJID != chatStatus || ps[0].Teks != "halo" {
		t.Fatalf("status tersimpan salah: %+v", ps)
	}

	// Tidak ada baris chat: tab Chat harus tetap kosong.
	cs, err := st.daftarChat()
	if err != nil {
		t.Fatalf("daftarChat: %v", err)
	}
	if len(cs) != 0 {
		t.Fatalf("status membocor ke daftar chat: %+v", cs)
	}

	// Lewat 24 jam: tidak lagi ditampilkan.
	lama, err := st.daftarStatus(now + 1)
	if err != nil {
		t.Fatalf("daftarStatus kedaluwarsa: %v", err)
	}
	if len(lama) != 0 {
		t.Fatalf("status kedaluwarsa masih muncul: %+v", lama)
	}

	// Tanda "sudah dilihat" tersimpan.
	if err := st.tandaiStatusDibaca(pengirim, "s1"); err != nil {
		t.Fatalf("tandaiStatusDibaca: %v", err)
	}
	ps, _ = st.daftarStatus(now - time.Hour.Milliseconds())
	if len(ps) != 1 || !ps[0].Dibaca {
		t.Fatalf("status belum ditandai dibaca: %+v", ps)
	}

	// Penyapuan membuang baris lama dan mengembalikan berkasnya.
	if _, err := st.hapusStatusKedaluwarsa(now + 1); err != nil {
		t.Fatalf("hapusStatusKedaluwarsa: %v", err)
	}
	ps, _ = st.daftarStatus(0)
	if len(ps) != 0 {
		t.Fatalf("status lama tidak tersapu: %+v", ps)
	}
}
