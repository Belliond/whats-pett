package mobile

import (
	"path/filepath"
	"testing"
)

// Simulasi basis data LAMA: dibuat sebelum kolom `ptt` dan
// `media_durasi` ada. Setelah aplikasi baru dibuka, migrasi harus
// menambahkan kolom itu; kalau tidak, SEMUA query pesan gagal
// ("no such column: p.ptt") dan seluruh percakapan tampil kosong.
func TestMigrasiKolomPttDanDurasi(t *testing.T) {
	berkas := filepath.Join(t.TempDir(), "lama.db")

	st, err := bukaStore(berkas)
	if err != nil {
		t.Fatalf("bukaStore pertama: %v", err)
	}
	// Buang kolom yang di rilis lama belum ada.
	for _, kolom := range []string{"ptt", "media_durasi"} {
		if _, err := st.db.Exec(`alter table pesan drop column ` + kolom); err != nil {
			t.Fatalf("drop column %s: %v", kolom, err)
		}
	}
	st.tutup()

	// Buka ulang seperti aplikasi baru membuka basis data lama.
	st2, err := bukaStore(berkas)
	if err != nil {
		t.Fatalf("bukaStore kedua: %v", err)
	}
	defer st2.tutup()

	// Query pesan harus jalan. Inilah yang dipakai daftar percakapan.
	if _, err := st2.ambilPesan("c", 10); err != nil {
		t.Fatalf("ambilPesan setelah migrasi: %v", err)
	}
}

// Penjaga umum: SETIAP kolom di `kolomTambahan` dibuang, lalu basis
// data dibuka ulang. Semua query baca utama harus tetap jalan.
//
// Uji ini menangkap kelas bug yang sama dengan `ptt`: kolom baru
// ditambahkan ke CREATE TABLE dan dipakai query, tapi lupa didaftarkan
// di `kolomTambahan`. Basis data lama lalu melempar "no such column"
// dan seluruh percakapan tampil kosong setelah pembaruan aplikasi.
func TestMigrasiSemuaKolomTambahan(t *testing.T) {
	berkas := filepath.Join(t.TempDir(), "lama.db")

	st, err := bukaStore(berkas)
	if err != nil {
		t.Fatalf("bukaStore pertama: %v", err)
	}
	// Isi sedikit data supaya query benar-benar mengembalikan baris.
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", Pengirim: "lawan", Jenis: "teks",
		Teks: "halo", Waktu: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}

	// Buang semua kolom tambahan, seperti basis data dari rilis lama.
	for _, k := range kolomTambahan {
		if _, err := st.db.Exec(
			`alter table ` + k.tabel + ` drop column ` + k.kolom); err != nil {
			t.Fatalf("drop %s.%s: %v", k.tabel, k.kolom, err)
		}
	}
	st.tutup()

	st2, err := bukaStore(berkas)
	if err != nil {
		t.Fatalf("bukaStore kedua: %v", err)
	}
	defer st2.tutup()

	// Setiap kolom harus benar-benar kembali.
	for _, k := range kolomTambahan {
		ada, err := adaKolom(st2.db, k.tabel, k.kolom)
		if err != nil {
			t.Fatalf("adaKolom %s.%s: %v", k.tabel, k.kolom, err)
		}
		if !ada {
			t.Errorf("kolom %s.%s tidak dikembalikan migrasi", k.tabel, k.kolom)
		}
	}

	// Query baca yang dipakai layar utama.
	if _, err := st2.daftarChat(); err != nil {
		t.Errorf("daftarChat: %v", err)
	}
	ps, err := st2.ambilPesan("c", 10)
	if err != nil {
		t.Errorf("ambilPesan: %v", err)
	}
	if len(ps) != 1 || ps[0].Teks != "halo" {
		t.Errorf("isi pesan rusak setelah migrasi: %+v", ps)
	}
	if _, err := st2.daftarKontak(); err != nil {
		t.Errorf("daftarKontak: %v", err)
	}
	if _, err := st2.reaksiUntuk("c"); err != nil {
		t.Errorf("reaksiUntuk: %v", err)
	}
	if _, err := st2.cariPesan("halo", 10); err != nil {
		t.Errorf("cariPesan: %v", err)
	}
	if _, err := st2.berbintang(10); err != nil {
		t.Errorf("berbintang: %v", err)
	}
	if _, err := st2.daftarStatus(0); err != nil {
		t.Errorf("daftarStatus: %v", err)
	}
}
