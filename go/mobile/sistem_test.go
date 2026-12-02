package mobile

import (
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

// Kejadian grup tercatat sebagai pesan sistem, dan event yang sama
// tidak boleh tersimpan dua kali saat diputar ulang.
func TestSimpanSistemGrup(t *testing.T) {
	st := storeUji(t)
	b := &Bridge{store: st}

	ts := time.Unix(1700000000, 0)
	sender := types.JID{User: "628111", Server: types.DefaultUserServer}
	anggota := types.JID{User: "628222", Server: types.DefaultUserServer}
	grup := types.JID{User: "123-456", Server: types.GroupServer}

	v := &events.GroupInfo{
		JID:       grup,
		Sender:    &sender,
		Timestamp: ts,
		Join:      []types.JID{anggota},
	}

	b.simpanSistemGrup(v)
	ps, err := st.ambilPesan(grup.String(), 10)
	if err != nil {
		t.Fatalf("ambilPesan: %v", err)
	}
	if len(ps) != 1 {
		t.Fatalf("ingin 1 pesan sistem, dapat %d", len(ps))
	}
	if ps[0].Jenis != "sistem" {
		t.Fatalf("jenis salah: %q", ps[0].Jenis)
	}
	// Nama aktor + anggota tidak dikenal, jadi nomor telepon dipakai.
	if ps[0].Teks != "+628111 menambahkan +628222" {
		t.Fatalf("teks salah: %q", ps[0].Teks)
	}

	// Event yang sama datang lagi: tidak boleh jadi baris kedua.
	b.simpanSistemGrup(v)
	ulang, err := st.ambilPesan(grup.String(), 10)
	if err != nil {
		t.Fatalf("ambilPesan ulang: %v", err)
	}
	if len(ulang) != 1 {
		t.Fatalf("event kembar membuat %d baris", len(ulang))
	}
}
