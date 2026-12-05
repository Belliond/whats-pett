package mobile

// Judul lagu yang dipakai pembuat status harus terbaca dari DUA tempat:
// MusicMetadata (EmbeddedMusic) untuk status teks, dan
// ContextInfo.StatusAttributions untuk SEMUA jenis status termasuk media.
// Sebelumnya hanya bentuk pertama yang dibaca, sehingga "judul musik di
// bawah profil status" tidak pernah muncul di status bersuara berbentuk
// gambar/video.

import (
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
	waStatusAttributions "go.mau.fi/whatsmeow/proto/waStatusAttributions"
	"google.golang.org/protobuf/proto"
)

func TestLaguStatusDariMusicMetadata(t *testing.T) {
	p := petakanPesan(pesanMasukUji(&waE2E.Message{
		ExtendedTextMessage: &waE2E.ExtendedTextMessage{
			Text: proto.String("malam ini"),
			MusicMetadata: &waE2E.EmbeddedMusic{
				Title:  proto.String("Titik Nadir"),
				Author: proto.String("Nadin Amizah"),
			},
		},
	}, false))
	if p == nil {
		t.Fatal("status teks tidak terpetakan")
	}
	if p.pesan.Lagu != "Titik Nadir" || p.pesan.LaguArtis != "Nadin Amizah" {
		t.Fatalf("lagu = %q / %q", p.pesan.Lagu, p.pesan.LaguArtis)
	}
}

func TestLaguStatusDariAtribusiMedia(t *testing.T) {
	p := petakanPesan(pesanMasukUji(&waE2E.Message{
		ImageMessage: &waE2E.ImageMessage{
			Caption: proto.String("senja"),
			ContextInfo: &waE2E.ContextInfo{
				StatusAttributions: []*waStatusAttributions.StatusAttribution{{
					AttributionData: &waStatusAttributions.StatusAttribution_Music_{
						Music: &waStatusAttributions.StatusAttribution_Music{
							Title: proto.String("Hati-Hati di Jalan"),
							// Sebagian klien hanya mengisi authorName.
							AuthorName: proto.String("Tulus"),
						},
					},
				}},
			},
		},
	}, false))
	if p == nil {
		t.Fatal("status gambar tidak terpetakan")
	}
	if p.pesan.Lagu != "Hati-Hati di Jalan" || p.pesan.LaguArtis != "Tulus" {
		t.Fatalf("lagu = %q / %q", p.pesan.Lagu, p.pesan.LaguArtis)
	}
}

func TestLaguKosongBilaTidakAda(t *testing.T) {
	p := petakanPesan(pesanMasukUji(&waE2E.Message{Conversation: proto.String("hai")}, false))
	if p == nil {
		t.Fatal("pesan teks tidak terpetakan")
	}
	if p.pesan.Lagu != "" || p.pesan.LaguArtis != "" {
		t.Fatalf("lagu = %q / %q, mau kosong", p.pesan.Lagu, p.pesan.LaguArtis)
	}
}

// Status yang sama bisa datang lebih dari sekali: pertama tanpa metadata
// lagu, lalu lagi membawa atribusi lagunya (mis. setelah media/atribusi
// selesai diurai). Barisnya sudah ada, jadi judul lagu susulan tidak
// boleh hilang di telan upsert yang dibatasi `where`.
func TestLaguStatusMenyusulTersimpan(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanStatus(Pesan{
		ID: "s1", Pengirim: "orang", Jenis: "video", Waktu: 1,
	}); err != nil {
		t.Fatalf("simpanStatus pertama: %v", err)
	}
	if _, err := st.simpanStatus(Pesan{
		ID: "s1", Pengirim: "orang", Jenis: "video", Waktu: 1,
		Lagu: "Hati-Hati di Jalan", LaguArtis: "Tulus",
	}); err != nil {
		t.Fatalf("simpanStatus kedua: %v", err)
	}
	ps, err := st.daftarStatus(0)
	if err != nil || len(ps) != 1 {
		t.Fatalf("daftarStatus: n=%d err=%v", len(ps), err)
	}
	if ps[0].Lagu != "Hati-Hati di Jalan" || ps[0].LaguArtis != "Tulus" {
		t.Fatalf("lagu susulan hilang: %q / %q", ps[0].Lagu, ps[0].LaguArtis)
	}
}
