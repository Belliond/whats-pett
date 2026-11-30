// =========================================================
//  WhatsPett — perbaikan kontainer Ogg Opus
//
//  Perekam bawaan Android (MediaRecorder dengan OGG/Opus) menulis
//  granula tiap page sebagai "jumlah sampel SEBELUM page itu",
//  padahal spesifikasi Ogg Opus minta "pre-skip + jumlah sampel
//  sampai AKHIR page". Klien WhatsApp memakai libopusfile, dan
//  libopusfile menolak page audio pertama yang granularanya lebih
//  kecil daripada sampel di page itu (op_find_initial_pcm_offset ->
//  OP_EBADTIMESTAMP). Akibatnya pesan suara terkirim tapi penerima
//  melihat "terjadi kesalahan di file audio".
//
//  Fungsi di berkas ini menulis ulang granula dan CRC tiap page
//  supaya patuh spesifikasi. Isi paket Opus tidak disentuh.
// =========================================================

package mobile

import "encoding/binary"

// perbaikiOggOpus mengembalikan salinan `data` dengan granula tiap
// page audio diperbaiki. Kalau `data` bukan Ogg, dikembalikan apa
// adanya supaya pemanggil tidak perlu memeriksa jenis lebih dulu.
func perbaikiOggOpus(data []byte) []byte {
	if len(data) < 47 || string(data[:4]) != "OggS" {
		return data
	}
	preSkip := preSkipOgg(data)
	// Hanya berkas Opus yang boleh ditulis ulang. Ogg Vorbis/FLAC
	// memakai aturan granula yang berbeda; menimpanya justru merusak
	// berkas. `preSkipOgg` mengembalikan -1 kalau OpusHead tak ada.
	if preSkip < 0 {
		return data
	}

	out := make([]byte, len(data))
	copy(out, data)

	// Sampel kumulatif 48 kHz sampai akhir page terakhir yang dibaca.
	var total int64
	// `lanjut` menandai paket yang dimulai di page sebelumnya, dan
	// `sampelPaket` menyimpan durasinya yang sudah dihitung dari TOC.
	// Dulu keduanya tidak ada: page lanjutan dihitung sebagai paket
	// baru sehingga granula membengkak, dan paket yang menyambung
	// antar-page bisa hilang sama sekali dari hitungan.
	var lanjut bool
	var sampelPaket int
	for off := 0; off+27 <= len(out); {
		if string(out[off:off+4]) != "OggS" {
			break
		}
		ht := out[off+5]
		nseg := int(out[off+26])
		if off+27+nseg > len(out) {
			break
		}
		seg := out[off+27 : off+27+nseg]
		dl := 0
		for _, s := range seg {
			dl += int(s)
		}
		end := off + 27 + nseg + dl
		if end > len(out) {
			break
		}
		body := out[off+27+nseg : end]

		// Page BOS (bit 0x02) berisi OpusHead, dan OpusTags bukan
		// audio: keduanya memang bergranula 0 menurut spesifikasi.
		if ht&0x02 == 0 && !pageHeader(body) {
			// Satu paket Opus = rangkaian segmen sampai ada yang < 255;
			// segmen 255 di akhir page berarti paketnya menyambung.
			awal := 0
			akhir := 0
			for _, s := range seg {
				akhir += int(s)
				if !lanjut {
					// Awal paket selalu memuat TOC (dan byte kedua
					// untuk code 3), jadi durasinya bisa dihitung
					// dari potongan pertama ini saja.
					sampelPaket = sampelOpus(body[awal:akhir])
				}
				if s < 255 {
					total += int64(sampelPaket)
					lanjut = false
					sampelPaket = 0
					awal = akhir
				} else {
					lanjut = true
				}
			}
			if lanjut {
				// Page yang berakhir di tengah paket: spesifikasi minta
				// granula -1, bukan granula page sebelumnya.
				binary.LittleEndian.PutUint64(out[off+6:off+14], ^uint64(0))
			} else {
				// Semua paket di page ini utuh (atau page memang tidak
				// berisi segmen): granula = sampel sampai akhir page.
				binary.LittleEndian.PutUint64(out[off+6:off+14], uint64(total+preSkip))
			}
		}

		// CRC Ogg dihitung dengan medan CRC-nya dinolkan dulu.
		for i := off + 22; i < off+26; i++ {
			out[i] = 0
		}
		binary.LittleEndian.PutUint32(out[off+22:off+26], crcOgg(out[off:end]))
		off = end
	}
	return out
}

// pageHeader melaporkan apakah page ini page header Opus (granulanya
// memang 0 menurut spesifikasi).
func pageHeader(body []byte) bool {
	return len(body) >= 8 &&
		(string(body[:8]) == "OpusHead" || string(body[:8]) == "OpusTags")
}

// preSkipOgg membaca pre-skip (sampel 48 kHz) dari paket OpusHead.
// Mengembalikan -1 kalau berkas ini bukan Ogg Opus (mis. Ogg Vorbis),
// supaya pemanggil tidak menulis ulang granula berkas asing.
//
// Dulu nilainya dibaca langsung di `data[38:40]`, yang hanya benar
// kalau page pertama punya tepat satu segmen (susunan MediaRecorder).
// Berkas dari sumber lain bisa punya tabel segmen lain panjangnya,
// dan pre-skip yang salah membuat granula semua page meleset.
func preSkipOgg(data []byte) int64 {
	// Cari "OpusHead" di dalam page pertama. Batas pencariannya
	// 27 (header page) + 255 (tabel segmen maksimum) + 8, karena
	// isi page dimulai setelah tabel segmen yang panjangnya bebas.
	batas := len(data)
	if batas > 27+255+8 {
		batas = 27 + 255 + 8
	}
	awal := -1
	for i := 0; i+8 <= batas; i++ {
		if string(data[i:i+8]) == "OpusHead" {
			awal = i
			break
		}
	}
	if awal < 0 || awal+12 > len(data) {
		return -1
	}
	return int64(binary.LittleEndian.Uint16(data[awal+10 : awal+12]))
}

// sampelOpus menghitung durasi paket Opus dalam sampel 48 kHz dari
// byte TOC-nya. Nilai tak dikenal dianggap 0 supaya granula tidak
// melompat.
func sampelOpus(p []byte) int {
	if len(p) == 0 {
		return 0
	}
	config := int(p[0]) >> 3
	code := int(p[0]) & 3

	var perFrame int
	switch {
	case config < 12: // SILK: 10/20/40/60 ms
		perFrame = [4]int{480, 960, 1920, 2880}[config%4]
	case config < 16: // Hibrida: 10/20 ms
		perFrame = [2]int{480, 960}[config%2]
	default: // CELT: 2,5/5/10/20 ms
		perFrame = [4]int{120, 240, 480, 960}[config%4]
	}

	// Jumlah frame menurut RFC 6716 §3.2.5 (TOC):
	//   code 0 = 1 frame
	//   code 1 = 2 frame, ukuran sama
	//   code 2 = 2 frame, ukuran berbeda (ada tabel ukuran)
	//   code 3 = jumlah frame ada di p[1] & 0x3F (1..48)
	// Dulu di sini dipakai `code+1`, sehingga code 2 dihitung 3 frame
	// dan durasi paketnya kelebihan 50% - granula Ogg jadi melompat
	// dan sebagian pemutar menganggap berkasnya rusak.
	n := 1
	switch code {
	case 1, 2:
		n = 2
	case 3:
		if len(p) > 1 {
			n = int(p[1] & 0x3F)
		}
		// RFC 6716: code 3 hanya sah untuk 1..48 frame. Nilai lain
		// (0 atau >48) menandakan paket rusak; dijepit supaya granula
		// tidak melompat jauh.
		if n < 1 {
			n = 1
		}
		if n > 48 {
			n = 48
		}
	}
	if n < 1 {
		n = 1
	}
	return n * perFrame
}

var tabelCrc [256]uint32

func init() {
	for i := range tabelCrc {
		r := uint32(i) << 24
		for b := 0; b < 8; b++ {
			if r&0x80000000 != 0 {
				r = r<<1 ^ 0x04c11db7
			} else {
				r <<= 1
			}
		}
		tabelCrc[i] = r
	}
}

// crcOgg menghitung CRC halaman Ogg (polinomial 0x04c11db7, tanpa
// pembalikan bit) atas byte dengan medan CRC-nya sudah dinolkan.
func crcOgg(p []byte) uint32 {
	var r uint32
	for _, b := range p {
		r = r<<8 ^ tabelCrc[byte(r>>24)^b]
	}
	return r
}
