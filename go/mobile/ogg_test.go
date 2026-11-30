package mobile

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// pageOgg merangkai satu halaman Ogg (header + tabel segmen + isi).
// Medan CRC dibiarkan nol; pengujian mengisinya sendiri.
func pageOgg(ht byte, seq uint32, body ...[]byte) []byte {
	var seg []byte
	dl := 0
	for _, b := range body {
		dl += len(b)
		for n := len(b); ; {
			if n >= 255 {
				seg = append(seg, 255)
				n -= 255
				continue
			}
			seg = append(seg, byte(n))
			break
		}
	}
	p := make([]byte, 27+len(seg)+dl)
	copy(p, "OggS")
	p[5] = ht
	binary.LittleEndian.PutUint32(p[14:18], 7)
	binary.LittleEndian.PutUint32(p[18:22], seq)
	p[26] = byte(len(seg))
	copy(p[27:], seg)
	off := 27 + len(seg)
	for _, b := range body {
		copy(p[off:], b)
		off += len(b)
	}
	return p
}

func halamanOgg(d []byte) [][]byte {
	var out [][]byte
	for off := 0; off+27 <= len(d); {
		nseg := int(d[off+26])
		dl := 0
		for _, s := range d[off+27 : off+27+nseg] {
			dl += int(s)
		}
		end := off + 27 + nseg + dl
		out = append(out, d[off:end])
		off = end
	}
	return out
}

func granulaOgg(p []byte) uint64 { return binary.LittleEndian.Uint64(p[6:14]) }

// pageOggSeg merangkai satu halaman Ogg dengan tabel segmen EKSPLISIT,
// supaya pengujian bisa membuat paket yang menyambung antar-page
// (tabel segmen berakhir dengan 255 tanpa penutup).
func pageOggSeg(ht byte, seq uint32, seg []byte, body []byte) []byte {
	p := make([]byte, 27+len(seg)+len(body))
	copy(p, "OggS")
	p[5] = ht
	binary.LittleEndian.PutUint32(p[14:18], 7)
	binary.LittleEndian.PutUint32(p[18:22], seq)
	p[26] = byte(len(seg))
	copy(p[27:], seg)
	copy(p[27+len(seg):], body)
	binary.LittleEndian.PutUint32(p[22:26], crcOgg(p))
	return p
}

// MediaRecorder menulis granula sebagai "sampel sebelum page"; klien
// WhatsApp (libopusfile) menolak berkas seperti itu. Granula hasil
// perbaikan harus "pre-skip + sampel sampai akhir page".
func TestPerbaikiOggOpus(t *testing.T) {
	head := append([]byte("OpusHead"), 1, 1, 0x38, 0x01, 0x80, 0xbb, 0, 0, 0, 0, 0)
	paket := []byte{0xf8, 0xff, 0xfe} // CELT FB 20 ms = 960 sampel

	asli := pageOgg(0x02, 0, head)
	asli = append(asli, pageOgg(0, 1, []byte("OpusTags"))...)
	for i, gp := range []uint64{0, 960, 1920} {
		p := pageOgg(0, uint32(i+2), paket)
		binary.LittleEndian.PutUint64(p[6:14], gp)
		binary.LittleEndian.PutUint32(p[22:26], crcOgg(p))
		asli = append(asli, p...)
	}

	pg := halamanOgg(perbaikiOggOpus(asli))
	if len(pg) != 5 {
		t.Fatalf("jumlah page %d, mau 5", len(pg))
	}
	// pre-skip 0x0138 = 312.
	mau := []uint64{312 + 960, 312 + 1920, 312 + 2880}
	for i, gp := range mau {
		if got := granulaOgg(pg[i+2]); got != gp {
			t.Errorf("granula page %d = %d, mau %d", i+2, got, gp)
		}
	}
	if granulaOgg(pg[0]) != 0 || granulaOgg(pg[1]) != 0 {
		t.Error("granula page header harus tetap 0")
	}
	for i, p := range pg {
		pv := append([]byte(nil), p...)
		stored := binary.LittleEndian.Uint32(pv[22:26])
		for j := 22; j < 26; j++ {
			pv[j] = 0
		}
		if crcOgg(pv) != stored {
			t.Errorf("CRC page %d tidak cocok dengan isinya", i)
		}
	}
}

// Paket Opus yang menyambung antar-page harus dihitung SEKALI.
// Dulu page lanjutan dianggap paket baru: granula membengkak, dan
// paket yang benar-benar menyambung bisa hilang dari hitungan.
func TestPerbaikiOggOpusPaketMenyambung(t *testing.T) {
	head := append([]byte("OpusHead"), 1, 1, 0x38, 0x01, 0x80, 0xbb, 0, 0, 0, 0, 0)
	paket := []byte{0xf8, 0xff, 0xfe} // CELT FB 20 ms = 960 sampel

	// Paket 400 byte: segmen 255 + 145, jadi page pertama berakhir
	// dengan 255 (paket menyambung) dan page kedua menutupnya.
	besar := make([]byte, 400)
	copy(besar, paket)
	p1 := pageOggSeg(0, 1, []byte{255}, besar[:255])
	p2 := pageOggSeg(0, 2, []byte{145}, besar[255:])

	asli := pageOgg(0x02, 0, head)
	asli = append(asli, p1...)
	asli = append(asli, p2...)

	pg := halamanOgg(perbaikiOggOpus(asli))
	if len(pg) != 3 {
		t.Fatalf("jumlah page %d, mau 3", len(pg))
	}
	// Page yang berakhir di tengah paket: granula -1 (semua bit 1).
	if got := granulaOgg(pg[1]); got != ^uint64(0) {
		t.Errorf("granula page sambung = %d, mau -1", got)
	}
	// Paket dihitung sekali saja: 312 + 960.
	if got := granulaOgg(pg[2]); got != 312+960 {
		t.Errorf("granula page akhir = %d, mau %d", got, 312+960)
	}
}

// Pre-skip dibaca dari paket OpusHead, bukan dari offset tetap:
// susunan tabel segmen boleh berbeda tanpa merusak granula.
func TestPreSkipOgg(t *testing.T) {
	head := append([]byte("OpusHead"), 1, 1, 0x38, 0x01, 0x80, 0xbb, 0, 0, 0, 0, 0)
	if got := preSkipOgg(pageOgg(0x02, 0, head)); got != 312 {
		t.Errorf("preSkipOgg = %d, mau 312", got)
	}
	// Bukan Opus: penanda -1 supaya pemanggil tidak menulis ulang.
	if got := preSkipOgg([]byte("bukan ogg")); got != -1 {
		t.Errorf("preSkipOgg bukan-Ogg = %d, mau -1", got)
	}
}

// Ogg non-Opus (mis. Vorbis) TIDAK boleh ditulis ulang: aturan
// granulanya berbeda, jadi "perbaikan" justru merusaknya.
func TestPerbaikiOggOpusBukanOpus(t *testing.T) {
	vorbis := pageOgg(0x02, 0, []byte("\x01vorbis"))
	vorbis = append(vorbis, pageOgg(0, 1, []byte("\x03vorbis"))...)
	asli := append([]byte(nil), vorbis...)
	hasil := perbaikiOggOpus(asli)
	if !bytes.Equal(hasil, asli) {
		t.Error("berkas Ogg non-Opus diubah; seharusnya dikembalikan apa adanya")
	}
}

// Page tanpa segmen sama sekali (nseg = 0) tidak berisi paket apa pun.
// Granulanya harus tetap "sampel sampai akhir page" (tidak berubah),
// bukan -1: dulu flag "selesai" tidak pernah terpasang untuk page
// kosong sehingga granula page berikutnya bisa meleset.
func TestPerbaikiOggOpusPageKosong(t *testing.T) {
	head := append([]byte("OpusHead"), 1, 1, 0x38, 0x01, 0x80, 0xbb, 0, 0, 0, 0, 0)
	paket := []byte{0xf8, 0xff, 0xfe} // CELT FB 20 ms = 960 sampel

	asli := pageOgg(0x02, 0, head)
	asli = append(asli, pageOggSeg(0, 1, nil, nil)...)
	asli = append(asli, pageOgg(0, 2, paket)...)

	pg := halamanOgg(perbaikiOggOpus(asli))
	if len(pg) != 3 {
		t.Fatalf("jumlah page %d, mau 3", len(pg))
	}
	if got := granulaOgg(pg[1]); got != 312 {
		t.Errorf("granula page kosong = %d, mau 312 (pre-skip saja)", got)
	}
	if got := granulaOgg(pg[2]); got != 312+960 {
		t.Errorf("granula page audio = %d, mau %d", got, 312+960)
	}
}

func TestSampelOpus(t *testing.T) {
	kasus := []struct {
		toc    byte
		p1     byte
		sampel int
	}{
		{0x00, 0xff, 480},   // SILK NB 10 ms
		{0x01, 0xff, 960},   // SILK NB 10 ms, 2 frame
		{0x02, 0xff, 960},   // SILK NB 10 ms, 2 frame BERBEDA ukuran
		{0x03, 0x05, 2400},  // SILK NB 10 ms, 5 frame (p[1] & 0x3F = 5)
		{0x03, 0x30, 23040}, // 48 frame = batas atas RFC 6716
		{0x03, 0xff, 23040}, // 63 tidak sah: dijepit ke 48
		{0x06, 0xff, 960},   // SILK NB 10 ms, code 2 (dulu salah jadi 1440)
		{0xfa, 0xff, 1920},  // CELT FB 20 ms, 2 frame
		{0x60, 0xff, 480},   // Hibrida SWB 10 ms
		{0x98, 0xff, 960},   // CELT NB 20 ms
		{0xe0, 0xff, 120},   // CELT FB 2,5 ms
		{0xf8, 0xff, 960},   // CELT FB 20 ms
	}
	for _, k := range kasus {
		if got := sampelOpus([]byte{k.toc, k.p1, 0xff}); got != k.sampel {
			t.Errorf("sampelOpus(%#x,%#x) = %d, mau %d", k.toc, k.p1, got, k.sampel)
		}
	}
}
