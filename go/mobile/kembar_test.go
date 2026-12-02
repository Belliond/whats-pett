package mobile

import "testing"

// Satu pesan yang tersimpan di bawah dua bentuk JID (nomor & LID)
// hanya tampil SEKALI. Tanpa ini, kuncinya kembar dan `LazyColumn`
// melempar "Key ... was already used".
func TestPesanGabunganTanpaKembar(t *testing.T) {
	st := storeUji(t)
	nomor := "628000@s.whatsapp.net"
	lid := "123@lid"
	for _, j := range []string{nomor, lid} {
		if _, err := st.simpanPesan(Pesan{
			ChatJID: j, ID: "3EB0KEMBAR", Jenis: "teks", Teks: "halo", Waktu: 5,
		}, false); err != nil {
			t.Fatalf("simpanPesan %s: %v", j, err)
		}
	}

	ps, err := st.ambilPesanDariJids([]string{nomor, lid}, 10)
	if err != nil {
		t.Fatalf("ambilPesanDariJids: %v", err)
	}
	if len(ps) != 1 {
		t.Fatalf("baris kembar tidak dibuang: dapat %d", len(ps))
	}
}
