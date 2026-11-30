// =========================================================
//  Uji: judul chat harus memakai nama buku telepon
//
//  Latar belakang: judul percakapan dibaca dari tabel `chat`, yang
//  diisi push name SAAT PESAN MASUK dan tidak pernah diperbarui.
//  Akibatnya percakapan tetap berjudul "Bot" padahal buku telepon HP
//  berisi "Bot Saya" — terukur di perangkat ini pada chat
//  `10000000000001@lid`.
//
//  Uji di sini mengunci janji-janji berikut:
//
//   1. Nama buku telepon menang atas push name lama di judul chat.
//   2. Nama kustom (diketik pengguna) TIDAK PERNAH ditimpa.
//   3. Judul grup tidak disentuh (nama grup bukan nama orang).
//   4. Nama dikenal lewat pasangan LID↔nomor tetap terbawa.
//   5. Nama sampah ("." / "?") tidak menimpa judul yang berguna.
//   6. Penyegaran tidak menulis apa pun ke basis data.
// =========================================================

package mobile

import "testing"

// Inti perbaikan: judul chat "Bot" harus menjadi "Bot Saya" karena
// buku telepon HP menyimpan nama itu.
func TestJudulChatPakaiNamaBukuTelepon(t *testing.T) {
	st := storeUji(t)

	// Judul chat tersimpan dari push name saat pesan masuk.
	chatUji(t, st, "10000000000001@lid", "Bot", "foto", 1)
	// Buku telepon HP menyimpan nama yang benar, pada baris nomor.
	if err := st.simpanNamaBukuTelepon("6281000000003@s.whatsapp.net", "Bot Saya"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	if err := st.simpanPasanganLID("10000000000001@lid", "6281000000003@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}

	cs, err := st.daftarChat()
	if err != nil {
		t.Fatalf("daftarChat: %v", err)
	}
	cs = st.segarkanNamaChatDaftar(cs)
	if len(cs) != 1 {
		t.Fatalf("harus 1 chat, dapat %d", len(cs))
	}
	if cs[0].Nama != "Bot Saya" {
		t.Fatalf("judul chat harus memakai nama buku telepon, dapat %q", cs[0].Nama)
	}
}

// Nama kustom yang diketik pengguna tidak boleh ditimpa penyegaran.
func TestJudulChatNamaKustomTidakDitimpa(t *testing.T) {
	st := storeUji(t)

	chatUji(t, st, "10000000000001@lid", "Bot", "foto", 1)
	if err := st.simpanNamaBukuTelepon("6281000000003@s.whatsapp.net", "Bot Saya"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	if err := st.simpanPasanganLID("10000000000001@lid", "6281000000003@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	// Pengguna mengetik nama sendiri untuk percakapan ini.
	if _, err := st.db.Exec(`update chat set nama_kustom = ?, nama = ? where jid = ?`,
		"Robot Saya", "Robot Saya", "10000000000001@lid"); err != nil {
		t.Fatalf("set nama_kustom: %v", err)
	}

	cs, _ := st.daftarChat()
	cs = st.segarkanNamaChatDaftar(cs)
	if len(cs) != 1 {
		t.Fatalf("harus 1 chat, dapat %d", len(cs))
	}
	if cs[0].Nama != "Robot Saya" {
		t.Fatalf("nama kustom tidak boleh ditimpa, dapat %q", cs[0].Nama)
	}
}

// Judul grup tidak boleh diisi nama orang dari tabel kontak.
func TestJudulChatGrupTidakDisentuh(t *testing.T) {
	st := storeUji(t)

	chatUji(t, st, "120363000000000001@g.us", "Grup Uji B", "halo", 1)
	// Kalau sampai grup ikut dipetakan, nama ini yang akan menang.
	if err := st.simpanNamaBukuTelepon("120363000000000001@g.us", "Nama Salah"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}

	cs, _ := st.daftarChat()
	cs = st.segarkanNamaChatDaftar(cs)
	if len(cs) != 1 {
		t.Fatalf("harus 1 chat, dapat %d", len(cs))
	}
	if cs[0].Nama != "Grup Uji B" {
		t.Fatalf("judul grup tidak boleh diubah, dapat %q", cs[0].Nama)
	}
}

// Nama sampah ("." atau "?") tidak boleh menimpa judul yang berguna.
func TestJudulChatSampahTidakMenimpa(t *testing.T) {
	st := storeUji(t)

	chatUji(t, st, "10000000000001@lid", "Bot Saya", "foto", 1)
	if err := st.simpanKontak(Kontak{JID: "10000000000001@lid", Nama: "."}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}

	cs, _ := st.daftarChat()
	cs = st.segarkanNamaChatDaftar(cs)
	if len(cs) != 1 {
		t.Fatalf("harus 1 chat, dapat %d", len(cs))
	}
	if cs[0].Nama != "Bot Saya" {
		t.Fatalf("nama sampah tidak boleh menimpa judul berguna, dapat %q", cs[0].Nama)
	}
}

// Penyegaran judul TIDAK boleh menulis apa pun ke basis data: judul
// baru hanya ada di memori, sehingga pesan/penanda tidak tersentuh.
func TestJudulChatTidakMenulisDatabase(t *testing.T) {
	st := storeUji(t)

	chatUji(t, st, "10000000000001@lid", "Bot", "foto", 1)
	if err := st.simpanNamaBukuTelepon("6281000000003@s.whatsapp.net", "Bot Saya"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}
	if err := st.simpanPasanganLID("10000000000001@lid", "6281000000003@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	pesanUji(t, st, "10000000000001@lid", "m1", "isi", 1, false)
	if _, err := st.db.Exec(`
		update pesan set ditahan = 1, dihapus = 1, cadangan_teks = ? where id = ?`,
		"isi cadangan", "m1"); err != nil {
		t.Fatalf("tandai tahanan: %v", err)
	}

	cs, _ := st.daftarChat()
	cs = st.segarkanNamaChatDaftar(cs)
	if len(cs) != 1 || cs[0].Nama != "Bot Saya" {
		t.Fatalf("judul harus tersegarkan: %+v", cs)
	}

	// Judul di DB harus TETAP "Bot" — penyegaran hanya di memori.
	var namaDB string
	if err := st.db.QueryRow(`select nama from chat where jid = ?`,
		"10000000000001@lid").Scan(&namaDB); err != nil {
		t.Fatalf("baca chat: %v", err)
	}
	if namaDB != "Bot" {
		t.Fatalf("segarkanNamaChatDaftar tidak boleh menulis DB, dapat %q", namaDB)
	}

	// Penanda tahanan harus utuh.
	var ditahan, dihapus int
	var cadangan string
	if err := st.db.QueryRow(`select ditahan, dihapus, coalesce(cadangan_teks, '')
		  from pesan where id = ?`, "m1").Scan(&ditahan, &dihapus, &cadangan); err != nil {
		t.Fatalf("baca pesan: %v", err)
	}
	if ditahan != 1 || dihapus != 1 || cadangan != "isi cadangan" {
		t.Fatalf("penanda berubah: ditahan=%d dihapus=%d cadangan=%q", ditahan, dihapus, cadangan)
	}
}
