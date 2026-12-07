package mobile

// Penonton status: memastikan tanda terima "dibaca" untuk status KITA
// benar-benar tercatat, baik yang datang lewat status@broadcast maupun
// lewat JID penonton, dan tampil terbaru lebih dulu.

import (
	"encoding/json"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

func TestPenontonStatusDariTandaTerima(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanStatus(Pesan{
		ID: "s1", Pengirim: "me@s.whatsapp.net", DariSaya: true,
		Jenis: "teks", Teks: "hai", Waktu: 1,
	}); err != nil {
		t.Fatalf("simpanStatus: %v", err)
	}

	b := &Bridge{store: st}
	lid := types.NewJID("1111", types.HiddenUserServer)
	pn := types.NewJID("2222", types.DefaultUserServer)

	// Jalur status@broadcast, persis bentuk grouped receipt whatsmeow:
	// `Chat` = status@broadcast, `IsGroup` = true, `Sender` = penonton.
	// Cabang grup di kejadian.go harus MENGABAIKAN bentuk ini, kalau
	// tidak satu kali menonton tercatat dua kali dan "dilihat N×" jadi
	// dobel.
	b.tanganiTandaTerima(&events.Receipt{
		MessageSource: types.MessageSource{Chat: types.StatusBroadcastJID, Sender: lid, IsGroup: true},
		Type:          types.ReceiptTypeRead,
		MessageIDs:    []types.MessageID{"s1"},
	})
	// Dua laporan dalam milidetik yang sama akan seri; beri jarak
	// supaya urutan terbaru-dulu benar-benar bisa diperiksa.
	time.Sleep(5 * time.Millisecond)
	// Jalur JID penonton.
	b.tanganiTandaTerima(&events.Receipt{
		MessageSource: types.MessageSource{Chat: pn, Sender: pn},
		Type:          types.ReceiptTypePlayed,
		MessageIDs:    []types.MessageID{"s1"},
	})

	keluar, err := b.PenontonStatus("s1")
	if err != nil {
		t.Fatalf("PenontonStatus: %v", err)
	}
	var ts []TandaTerima
	if err := json.Unmarshal([]byte(keluar), &ts); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(ts) != 2 {
		t.Fatalf("penonton = %d, mau 2: %s", len(ts), keluar)
	}
	if ts[0].JID != pn.String() {
		t.Fatalf("urutan salah, terbaru seharusnya %s: %+v", pn, ts)
	}
	for _, x := range ts {
		if x.Status != 3 {
			t.Fatalf("status penonton = %d, mau 3", x.Status)
		}
		// Satu kali menonton = satu laporan. Kalau cabang grup di
		// kejadian.go ikut menyimpannya, nilainya jadi 2.
		if x.Kali != 1 {
			t.Fatalf("dilihat %d× untuk %s, mau 1×: %+v", x.Kali, x.JID, x)
		}
	}
}

// Satu orang bisa melapor dari dua alamat (LID dan nomor). Keduanya
// harus DIGABUNG (dijumlah), bukan diambil yang terbesar — kalau tidak,
// "dilihat N×" mentok di 1× walau laporannya lebih dari satu.
func TestPenontonStatusKembarDijumlahkan(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanStatus(Pesan{
		ID: "s1", Pengirim: "me@s.whatsapp.net", DariSaya: true,
		Jenis: "teks", Teks: "hai", Waktu: 1,
	}); err != nil {
		t.Fatalf("simpanStatus: %v", err)
	}
	lid := types.NewJID("1111", types.HiddenUserServer).String()
	pn := types.NewJID("2222", types.DefaultUserServer).String()
	// Dua alamat, satu orang: yang menyatukan keduanya adalah pasangan
	// LID↔nomor, bukan nama yang kebetulan sama. Justru nama yang sama
	// BUKAN bukti orang yang sama, jadi tes ini sengaja memakai dua nama
	// berbeda supaya penggabungan tidak lolos karena kebetulan nama.
	if err := st.simpanPasanganLID(lid, pn, "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	for i, j := range []string{lid, pn} {
		if err := st.simpanNamaBukuTelepon(j, []string{"Budi Santoso", "Budi S."}[i]); err != nil {
			t.Fatalf("simpanNamaBukuTelepon: %v", err)
		}
		if err := st.simpanTandaTerima(chatStatus, "s1", j, 3); err != nil {
			t.Fatalf("simpanTandaTerima: %v", err)
		}
	}

	b := &Bridge{store: st}
	keluar, err := b.PenontonStatus("s1")
	if err != nil {
		t.Fatalf("PenontonStatus: %v", err)
	}
	var ts []TandaTerima
	if err := json.Unmarshal([]byte(keluar), &ts); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(ts) != 1 {
		t.Fatalf("penonton = %d, mau 1 (satu orang): %s", len(ts), keluar)
	}
	if ts[0].Kali != 2 {
		t.Fatalf("dilihat %d×, mau 2× (laporan dua alamat dijumlahkan): %s", ts[0].Kali, keluar)
	}
}

// Laporan "dibaca di perangkat ini" (ReadSelf/PlayedSelf) adalah
// perangkat KITA sendiri, bukan penonton lain. Dulu laporan ini ikut
// dicatat sehingga satu orang yang membuka status dari dua HP-nya
// tampil "dilihat 2×" padahal baru sekali.
func TestPenontonStatusAbaikanReadSelf(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanStatus(Pesan{
		ID: "s1", Pengirim: "me@s.whatsapp.net", DariSaya: true,
		Jenis: "teks", Teks: "hai", Waktu: 1,
	}); err != nil {
		t.Fatalf("simpanStatus: %v", err)
	}
	b := &Bridge{store: st}
	pn := types.NewJID("2222", types.DefaultUserServer)
	// Laporan sungguhan dari penonton.
	b.tanganiTandaTerima(&events.Receipt{
		MessageSource: types.MessageSource{Chat: pn, Sender: pn},
		Type:          types.ReceiptTypeRead,
		MessageIDs:    []types.MessageID{"s1"},
	})
	// Laporan dari perangkat penonton itu sendiri: tidak boleh menambah.
	b.tanganiTandaTerima(&events.Receipt{
		MessageSource: types.MessageSource{Chat: pn, Sender: pn},
		Type:          types.ReceiptTypeReadSelf,
		MessageIDs:    []types.MessageID{"s1"},
	})

	keluar, err := b.PenontonStatus("s1")
	if err != nil {
		t.Fatalf("PenontonStatus: %v", err)
	}
	var ts []TandaTerima
	if err := json.Unmarshal([]byte(keluar), &ts); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(ts) != 1 || ts[0].Kali != 1 {
		t.Fatalf("ReadSelf tidak boleh dihitung: %s", keluar)
	}
}

// Penonton status hampir selalu datang sebagai LID, sedangkan nama
// kontaknya menempel di baris nomor telepon. Daftar "Dilihat oleh"
// harus memakai nama TERKUAT untuk orang itu (buku telepon / kustom),
// bukan push name yang cuma ada di baris LID.
func TestPenontonStatusPakaiNamaKontakBukanPushName(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanStatus(Pesan{
		ID: "s1", Pengirim: "me@s.whatsapp.net", DariSaya: true,
		Jenis: "teks", Teks: "hai", Waktu: 1,
	}); err != nil {
		t.Fatalf("simpanStatus: %v", err)
	}
	lid := types.NewJID("1111", types.HiddenUserServer).String()
	pn := types.NewJID("2222", types.DefaultUserServer).String()
	if err := st.simpanPasanganLID(lid, pn, "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	if err := st.simpanNamaBukuTelepon(pn, "Maalik anak deni"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	// Push name hanya di baris LID-nya. Dulu baris ini dianggap "sudah
	// punya nama", jadi nama kontaknya tidak pernah dipakai.
	if err := st.simpanKontak(Kontak{JID: lid, Nama: "c"}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}
	if err := st.simpanTandaTerima(chatStatus, "s1", lid, 3); err != nil {
		t.Fatalf("simpanTandaTerima: %v", err)
	}

	b := &Bridge{store: st}
	keluar, err := b.PenontonStatus("s1")
	if err != nil {
		t.Fatalf("PenontonStatus: %v", err)
	}
	var ts []TandaTerima
	if err := json.Unmarshal([]byte(keluar), &ts); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(ts) != 1 || ts[0].Nama != "Maalik anak deni" {
		t.Fatalf("nama penonton bukan nama buku telepon: %s", keluar)
	}
}

// Nama kustom (diketik pengguna) harus menang atas nama buku telepon.
func TestPenontonStatusNamaKustomMenang(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanStatus(Pesan{
		ID: "s1", Pengirim: "me@s.whatsapp.net", DariSaya: true,
		Jenis: "teks", Teks: "hai", Waktu: 1,
	}); err != nil {
		t.Fatalf("simpanStatus: %v", err)
	}
	lid := types.NewJID("1111", types.HiddenUserServer).String()
	pn := types.NewJID("2222", types.DefaultUserServer).String()
	if err := st.simpanPasanganLID(lid, pn, "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	if err := st.simpanNamaBukuTelepon(pn, "Maalik anak deni"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	if err := st.setNamaKontak(pn, "Malik"); err != nil {
		t.Fatalf("setNamaKontak: %v", err)
	}
	if err := st.simpanTandaTerima(chatStatus, "s1", lid, 3); err != nil {
		t.Fatalf("simpanTandaTerima: %v", err)
	}

	b := &Bridge{store: st}
	keluar, err := b.PenontonStatus("s1")
	if err != nil {
		t.Fatalf("PenontonStatus: %v", err)
	}
	var ts []TandaTerima
	if err := json.Unmarshal([]byte(keluar), &ts); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(ts) != 1 || ts[0].Nama != "Malik" {
		t.Fatalf("nama kustom tidak menang: %s", keluar)
	}
}

// Status orang lain tidak boleh punya daftar penonton.
func TestPenontonStatusMilikOrangLainKosong(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanStatus(Pesan{
		ID: "s2", Pengirim: "dia@s.whatsapp.net", Jenis: "teks",
		Teks: "hai", Waktu: 1,
	}); err != nil {
		t.Fatalf("simpanStatus: %v", err)
	}
	b := &Bridge{store: st}
	lid := types.NewJID("3333", types.HiddenUserServer)
	b.tanganiTandaTerima(&events.Receipt{
		MessageSource: types.MessageSource{Chat: types.StatusBroadcastJID, Sender: lid},
		Type:          types.ReceiptTypeRead,
		MessageIDs:    []types.MessageID{"s2"},
	})
	keluar, err := b.PenontonStatus("s2")
	if err != nil {
		t.Fatalf("PenontonStatus: %v", err)
	}
	if keluar != "[]" {
		t.Fatalf("status orang lain dapat penonton: %s", keluar)
	}
}
