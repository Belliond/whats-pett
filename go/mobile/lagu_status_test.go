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
