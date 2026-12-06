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
//   7. Tanpa nama kustom/buku telepon, judul dikosongkan supaya UI
//      menampilkan NOMOR, bukan username WhatsApp (push name).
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

// Nama sampah ("." atau "?") BUKAN nama kontak yang sah. Judul harus
// dikosongkan (UI menampilkan nomor), dan yang terpenting tidak boleh
// berisi ".".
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
	if cs[0].Nama != "" {
		t.Fatalf("nama sampah tidak boleh jadi judul, dapat %q", cs[0].Nama)
	}
}

// Percakapan pribadi yang TIDAK ada di buku telepon harus tampil
// sebagai NOMOR, bukan username WhatsApp. Judul dikosongkan supaya UI
// jatuh ke `nomorRapi(jid)`.
func TestJudulChatBelumDisimpanJadiNomor(t *testing.T) {
	st := storeUji(t)

	// Judul tersimpan dari push name; kontak hanya dikenal lewat
	// WhatsApp (tidak ada di buku telepon HP).
	chatUji(t, st, "6281000000009@s.whatsapp.net", "budi_keren", "hai", 1)
	if err := st.simpanKontak(Kontak{
		JID:  "6281000000009@s.whatsapp.net",
		Nama: "budi_keren",
	}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}

	cs, _ := st.daftarChat()
	cs = st.segarkanNamaChatDaftar(cs)
	if len(cs) != 1 {
		t.Fatalf("harus 1 chat, dapat %d", len(cs))
	}
	if cs[0].Nama != "" {
		t.Fatalf("judul harus kosong supaya jadi nomor, dapat %q", cs[0].Nama)
	}
	// Nomornya ikut dikirim supaya UI bisa menampilkan bentuk yang enak
	// dibaca ("+62 810-0000-0009"), bukan digit mentah.
	if cs[0].Nomor != "6281000000009" {
		t.Fatalf("nomor chat = %q, mau %q", cs[0].Nomor, "6281000000009")
	}
}

// Percakapan yang tersimpan sebagai LID tanpa nama kontak harus tetap
// tampil sebagai NOMOR TELEPON lewat pasangan LID↔nomor.
//
// Dulu baris seperti ini tampil sebagai deretan digit LID, bukan nomor 62....
func TestJudulChatLidTanpaNamaDapatNomor(t *testing.T) {
	st := storeUji(t)

	chatUji(t, st, "100000000000001@lid", "budi_keren", "oke kak", 1)
	if err := st.simpanPasanganLID(
		"100000000000001@lid", "6281200000001@s.whatsapp.net", "uji"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}

	cs, _ := st.daftarChat()
	cs = st.segarkanNamaChatDaftar(cs)
	if len(cs) != 1 {
		t.Fatalf("harus 1 chat, dapat %d", len(cs))
	}
	if cs[0].Nama != "" {
		t.Fatalf("judul harus kosong supaya jadi nomor, dapat %q", cs[0].Nama)
	}
	if cs[0].Nomor != "6281200000001" {
		t.Fatalf("nomor LID harus diterjemahkan, dapat %q", cs[0].Nomor)
	}
}

// Nomor yang ADA di buku telepon tetap memakai nama buku telepon,
// walau judul tersimpan masih berisi push name.
func TestJudulChatNomorLangsungPakaiBukuTelepon(t *testing.T) {
	st := storeUji(t)

	chatUji(t, st, "6281000000004@s.whatsapp.net", "budi_keren", "hai", 1)
	if err := st.simpanNamaBukuTelepon("6281000000004@s.whatsapp.net", "Budi Santoso"); err != nil {
		t.Fatalf("simpanNamaBukuTelepon: %v", err)
	}

	cs, _ := st.daftarChat()
	cs = st.segarkanNamaChatDaftar(cs)
	if len(cs) != 1 {
		t.Fatalf("harus 1 chat, dapat %d", len(cs))
	}
	if cs[0].Nama != "Budi Santoso" {
		t.Fatalf("judul harus memakai nama buku telepon, dapat %q", cs[0].Nama)
	}
}

// Judul chat tidak boleh disemai dari push name saat pesan masuk.
func TestNamaChatUntukTidakMemakaiPushName(t *testing.T) {
	kasus := []Pesan{
		{ChatJID: "6281000000001@s.whatsapp.net", Nama: "budi_keren"},
		{ChatJID: "10000000000001@lid", Nama: "budi_keren"},
		{ChatJID: "120363000000000001@g.us", Nama: "Budi"},
		{ChatJID: "6281000000001@s.whatsapp.net", Nama: "Budi", DariSaya: true},
	}
	for _, p := range kasus {
		if got := namaChatUntuk(p); got != "" {
			t.Fatalf("namaChatUntuk(%s) = %q, harus kosong", p.ChatJID, got)
		}
	}
	// Saluran/siaran tetap boleh memakai nama yang dibawa pesan.
	if got := namaChatUntuk(Pesan{ChatJID: "120363000000000001@newsletter", Nama: "Saluran Uji"}); got != "Saluran Uji" {
		t.Fatalf("nama saluran = %q", got)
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
