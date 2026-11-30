package mobile

import "testing"

// Pesan suara hanya boleh jadi PTT kalau berbentuk Opus/OGG; kalau
// tidak, penerima tidak bisa memutarnya. Format lain tetap terkirim
// sebagai audio biasa.
func TestMimeSuara(t *testing.T) {
	headOpus := append([]byte("OggS"), make([]byte, 23)...)
	headOpus = append(headOpus, "OpusHead"...)
	headVorbis := append([]byte("OggS"), make([]byte, 23)...)
	headVorbis = append(headVorbis, "\x01vorbis"...)

	kasus := []struct {
		jenis, nama string
		mime        string
		data        []byte
		ptt         bool
		hasil       string
	}{
		{"suara", "suara_1.ogg", "audio/ogg", headOpus, true, "audio/ogg; codecs=opus"},
		{"suara", "suara_1.OGG", "audio/ogg", headOpus, true, "audio/ogg; codecs=opus"},
		{"suara", "suara_1.m4a", "audio/mp4", []byte("ftypM4A "), false, "audio/mp4"},
		{"audio", "lagu.ogg", "audio/ogg", headOpus, false, "audio/ogg"},
		// Ogg Vorbis (bukan Opus) tidak boleh jadi PTT: klien
		// penerima akan menolak memutarnya.
		{"suara", "suara_2.ogg", "audio/ogg", headVorbis, false, "audio/ogg"},
		// Berkas kosong/rusak juga bukan PTT.
		{"suara", "suara_3.ogg", "audio/ogg", nil, false, "audio/ogg"},
	}
	for _, k := range kasus {
		ptt, hasil := mimeSuara(k.jenis, k.mime, k.nama, k.data)
		if ptt != k.ptt || hasil != k.hasil {
			t.Fatalf("mimeSuara(%q,%q,%q) = (%v,%q), mau (%v,%q)",
				k.jenis, k.mime, k.nama, ptt, hasil, k.ptt, k.hasil)
		}
	}
}

// opusDiDalamOgg hanya mengenali page header Opus di awal berkas.
func TestOpusDiDalamOgg(t *testing.T) {
	opus := append([]byte("OggS"), make([]byte, 23)...)
	opus = append(opus, "OpusHead"...)
	if !opusDiDalamOgg(opus) {
		t.Error("OpusHead tidak dikenali")
	}
	if opusDiDalamOgg([]byte("bukan ogg")) {
		t.Error("berkas bukan Ogg dianggap Opus")
	}
	if opusDiDalamOgg(nil) {
		t.Error("data kosong dianggap Opus")
	}
}
