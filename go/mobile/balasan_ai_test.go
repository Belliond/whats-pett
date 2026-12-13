package mobile

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Alamat API di luar perangkat wajib https: http biasa mengirim kunci
// API dan isi percakapan tanpa enkripsi.
func TestPeriksaURLAMenolakHTTPBukanLoopback(t *testing.T) {
	for _, alamat := range []string{
		"http://api.contoh.com/v1",
		"http://192.168.1.9:8080/v1",
	} {
		if err := periksaURLAI(alamat); err == nil {
			t.Fatalf("%s seharusnya ditolak", alamat)
		}
	}
	for _, alamat := range []string{
		"",
		"http://127.0.0.1:34131/v1",
		"http://localhost:34131/v1",
		"https://api.contoh.com/v1",
	} {
		if err := periksaURLAI(alamat); err != nil {
			t.Fatalf("%s seharusnya diterima: %v", alamat, err)
		}
	}
	// SimpanSetelanAI menolak sebelum menulis apa pun.
	st := storeUji(t)
	b := &Bridge{store: st}
	if err := b.SimpanSetelanAI("http://api.contoh.com/v1", "m", "R", "santai", "", "", ""); err == nil {
		t.Fatal("setelan http non-loopback seharusnya ditolak")
	}
	if got := st.bacaSetelan("ai_url", ""); got != "" {
		t.Fatalf("ai_url terlanjur tersimpan: %q", got)
	}
}

func TestAutoBalasAktifPerChat(t *testing.T) {
	st := storeUji(t)
	if st.autoBalasAktif("a@s.whatsapp.net") {
		t.Fatal("chat baru seharusnya belum aktif")
	}
	if err := st.aturAutoBalas("a@s.whatsapp.net", true); err != nil {
		t.Fatalf("aturAutoBalas(on): %v", err)
	}
	if !st.autoBalasAktif("a@s.whatsapp.net") {
		t.Fatal("chat seharusnya aktif")
	}
	if st.autoBalasAktif("b@s.whatsapp.net") {
		t.Fatal("chat lain ikut aktif")
	}
	// Menyalakan dua kali tidak boleh menggandakan baris.
	if err := st.aturAutoBalas("a@s.whatsapp.net", true); err != nil {
		t.Fatalf("aturAutoBalas(on, ulang): %v", err)
	}
	daftar, err := st.daftarAutoBalas()
	if err != nil || len(daftar) != 1 {
		t.Fatalf("daftarAutoBalas: %v (%d)", err, len(daftar))
	}
	if err := st.aturAutoBalas("a@s.whatsapp.net", false); err != nil {
		t.Fatalf("aturAutoBalas(off): %v", err)
	}
	if st.autoBalasAktif("a@s.whatsapp.net") {
		t.Fatal("chat seharusnya mati setelah dimatikan")
	}
}

func TestAutoBalasMenyeberangLIDdanNomor(t *testing.T) {
	st := storeUji(t)
	lid := "100000000000002@lid"
	pn := "6281000000002@s.whatsapp.net"
	if err := st.simpanPasanganLID(lid, pn, "pesan"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	// Sakelar disimpan dari baris nomor, pesan masuk datang sebagai LID.
	if err := st.aturAutoBalas(pn, true); err != nil {
		t.Fatal(err)
	}
	if !st.autoBalasAktif(lid) {
		t.Fatal("balasan otomatis harus aktif untuk LID pasangannya")
	}
	// Mematikan dari LID ikut mematikan baris nomor.
	if err := st.aturAutoBalas(lid, false); err != nil {
		t.Fatal(err)
	}
	if st.autoBalasAktif(pn) {
		t.Fatal("baris nomor seharusnya ikut mati")
	}
	// Menyalakan dari dua bentuk tidak menggandakan baris.
	_ = st.aturAutoBalas(pn, true)
	_ = st.aturAutoBalas(lid, true)
	daftar, err := st.daftarAutoBalas()
	if err != nil || len(daftar) != 1 {
		t.Fatalf("daftarAutoBalas: %v (%d)", err, len(daftar))
	}
}

func TestPromptAIMemuatStatusDanNama(t *testing.T) {
	st := storeUji(t)
	chat := "628111@s.whatsapp.net"
	if err := st.simpanKontak(Kontak{JID: chat, Nama: "Budi"}); err != nil {
		t.Fatalf("simpanKontak: %v", err)
	}
	for i, isi := range []string{"halo", "ada?"} {
		_, err := st.simpanPesan(Pesan{
			ChatJID: chat, ID: "m" + string(rune('1'+i)), Pengirim: chat, Nama: "Budi",
			DariSaya: false, Teks: isi, Jenis: "teks", Waktu: sekar() - int64(100-i),
		}, false)
		if err != nil {
			t.Fatalf("simpanPesan: %v", err)
		}
	}
	if err := st.tulisSetelan("nama_saya", "Arya"); err != nil {
		t.Fatalf("tulisSetelan: %v", err)
	}
	b := &Bridge{store: st}
	s := SetelanAI{Nama: "R bot", Gaya: "santai", Status: "tidur"}
	pesan, err := b.promptAI(chat, s)
	if err != nil {
		t.Fatalf("promptAI: %v", err)
	}
	sistem := pesan[0]
	if sistem["role"] != "system" {
		t.Fatalf("pesan pertama bukan system: %v", sistem)
	}
	for _, wajib := range []string{"R bot", "Arya", "tidur", "Budi"} {
		if !strings.Contains(sistem["content"], wajib) {
			t.Fatalf("prompt sistem tidak memuat %q: %s", wajib, sistem["content"])
		}
	}
	// Riwayat: dua pesan lawan, urut kronologis, diberi nama.
	if len(pesan) != 3 {
		t.Fatalf("jumlah pesan prompt = %d, mau 3", len(pesan))
	}
	if pesan[1]["role"] != "user" || !strings.Contains(pesan[1]["content"], "halo") {
		t.Fatalf("pesan riwayat pertama salah: %v", pesan[1])
	}
	if pesan[2]["role"] != "user" || !strings.Contains(pesan[2]["content"], "ada?") {
		t.Fatalf("pesan riwayat kedua salah: %v", pesan[2])
	}
}

// Chat yang sudah punya balasan tidak boleh diperkenalkan "sedang sibuk"
// lagi — dulu model mengulang kalimat itu persis di setiap jawaban.
func TestPromptAITidakMengulangPerkenalan(t *testing.T) {
	st := storeUji(t)
	chat := "628111@s.whatsapp.net"
	for i, p := range []Pesan{
		{ChatJID: chat, ID: "a1", Pengirim: chat, DariSaya: false, Teks: "kamu siapa?", Jenis: "teks", Waktu: sekar() - 5000},
		{ChatJID: chat, ID: "a2", Pengirim: chat, DariSaya: true, Teks: "saya asistennya", Jenis: "teks", Waktu: sekar() - 4000},
		{ChatJID: chat, ID: "a3", Pengirim: chat, DariSaya: false, Teks: "oke", Jenis: "teks", Waktu: sekar() - 3000},
	} {
		if _, err := st.simpanPesan(p, false); err != nil {
			t.Fatalf("simpanPesan %d: %v", i, err)
		}
	}
	b := &Bridge{store: st}
	pesan, err := b.promptAI(chat, SetelanAI{Nama: "R", Status: "sibuk"})
	if err != nil {
		t.Fatalf("promptAI: %v", err)
	}
	sistem := pesan[0]["content"]
	if !strings.Contains(sistem, "sudah pernah membalas") {
		t.Fatalf("prompt tidak menandai balasan lanjutan: %s", sistem)
	}
	if strings.Contains(sistem, "Di balasan pertama") {
		t.Fatalf("prompt masih menyuruh perkenalan ulang: %s", sistem)
	}
}

// Revisi 2: setelah obrolan mengendap 30 menit, asisten wajib
// memperkenalkan diri sebagai asisten pada balasan pertamanya.
func TestPromptAIPerkenalanAsistenMenurutJendela30Menit(t *testing.T) {
	chat := "628111@s.whatsapp.net"
	uji := func(t *testing.T, umurBalasan time.Duration, wajibPerkenalan bool) {
		t.Helper()
		st := storeUji(t)
		for _, p := range []Pesan{
			{ChatJID: chat, ID: "m1", Pengirim: chat, DariSaya: false, Teks: "halo", Jenis: "teks", Waktu: sekar() - 5*60*1000},
			{ChatJID: chat, ID: "m2", Pengirim: chat, DariSaya: true, Teks: "iya", Jenis: "teks", Waktu: sekar() - umurBalasan.Milliseconds()},
			{ChatJID: chat, ID: "m3", Pengirim: chat, DariSaya: false, Teks: "oi", Jenis: "teks", Waktu: sekar()},
		} {
			if _, err := st.simpanPesan(p, false); err != nil {
				t.Fatalf("simpanPesan %s: %v", p.ID, err)
			}
		}
		b := &Bridge{store: st}
		pesan, err := b.promptAI(chat, SetelanAI{Nama: "R", Status: "sibuk"})
		if err != nil {
			t.Fatalf("promptAI: %v", err)
		}
		sistem := pesan[0]["content"]
		if wajibPerkenalan {
			if !strings.Contains(sistem, "asisten") || !strings.Contains(strings.ToLower(sistem), "bukan") {
				t.Fatalf("prompt tidak menyuruh perkenalan asisten: %s", sistem)
			}
			if strings.Contains(sistem, "sudah pernah membalas") {
				t.Fatalf("prompt menganggap percakapan sudah dibalas: %s", sistem)
			}
			return
		}
		if !strings.Contains(sistem, "sudah pernah membalas") {
			t.Fatalf("prompt tidak menandai balasan lanjutan: %s", sistem)
		}
	}
	t.Run("balasan 31 menit lalu dianggap percakapan baru", func(t *testing.T) {
		uji(t, 31*time.Minute, true)
	})
	t.Run("balasan 10 menit lalu tidak diperkenalkan lagi", func(t *testing.T) {
		uji(t, 10*time.Minute, false)
	})
}

func TestPromptAIMemakaiNamaPemilikDariSetelan(t *testing.T) {
	st := storeUji(t)
	chat := "628111@s.whatsapp.net"
	for k, v := range map[string]string{"nama_saya": "Petrus", "ai_pemilik": "Krisna"} {
		if err := st.tulisSetelan(k, v); err != nil {
			t.Fatalf("tulisSetelan %s: %v", k, err)
		}
	}
	b := &Bridge{store: st}
	pesan, err := b.promptAI(chat, SetelanAI{Nama: "R", Status: "sibuk"})
	if err != nil {
		t.Fatalf("promptAI: %v", err)
	}
	sistem := pesan[0]["content"]
	if !strings.Contains(sistem, "Krisna") || strings.Contains(sistem, "Petrus") {
		t.Fatalf("nama pemilik tidak memakai setelan AI: %s", sistem)
	}
}

func TestJedaAIMeniruManusia(t *testing.T) {
	for _, teks := range []string{"", "ok", strings.Repeat("a", 600)} {
		d := jedaMengetikAI(teks)
		if d < 3*time.Second || d > 15*time.Second {
			t.Fatalf("jeda mengetik untuk %d karakter = %v, di luar 3..15 dtk", len(teks), d)
		}
	}
	// Jeda antar-balasan satu chat menahan pesan susulan; angka besar
	// terasa seperti asisten diam.
	if jedaMinAI < 3*time.Second || jedaMaksAI > 30*time.Second {
		t.Fatalf("jeda antar-balasan %v..%v terlalu lama", jedaMinAI, jedaMaksAI)
	}
	for i := 0; i < 50; i++ {
		d := jedaAcakAI(jedaMinAI, jedaMaksAI)
		if d < jedaMinAI || d > jedaMaksAI {
			t.Fatalf("jeda antar balasan %v di luar %v..%v", d, jedaMinAI, jedaMaksAI)
		}
	}
}

func TestPanggilAIMemakaiEndpointChatCompletions(t *testing.T) {
	var diterima map[string]any
	var otorisasi string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("path salah: %s", r.URL.Path)
		}
		otorisasi = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&diterima)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"hai, Arya lagi tidur nih"}}]}`))
	}))
	defer srv.Close()

	st := storeUji(t)
	b := &Bridge{store: st}
	if err := st.tulisSetelan("ai_kunci", "kunci-uji"); err != nil {
		t.Fatal(err)
	}
	teks, err := b.panggilAI(SetelanAI{URL: srv.URL + "/v1", Model: "m"}, []map[string]string{
		{"role": "system", "content": "kamu R bot"},
		{"role": "user", "content": "Budi: halo"},
	})
	if err != nil {
		t.Fatalf("panggilAI: %v", err)
	}
	if teks != "hai, Arya lagi tidur nih" {
		t.Fatalf("teks balasan = %q", teks)
	}
	if otorisasi != "Bearer kunci-uji" {
		t.Fatalf("header Authorization = %q", otorisasi)
	}
	if diterima["model"] != "m" {
		t.Fatalf("model terkirim = %v", diterima["model"])
	}
}

func TestPanggilAIMemulihkanGalat429(t *testing.T) {
	var panggilan atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if panggilan.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"oke"}}]}`))
	}))
	defer srv.Close()

	st := storeUji(t)
	b := &Bridge{store: st}
	teks, err := b.panggilAI(SetelanAI{URL: srv.URL, Model: "m", KunciTerpasang: true}, []map[string]string{{"role": "user", "content": "hai"}})
	if err != nil {
		t.Fatalf("panggilAI setelah 429: %v", err)
	}
	if teks != "oke" || panggilan.Load() != 2 {
		t.Fatalf("teks=%q panggilan=%d", teks, panggilan.Load())
	}
}

func TestPanggilAIGalatTanpaPercobaanUlang(t *testing.T) {
	var panggilan atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panggilan.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"token salah"}`))
	}))
	defer srv.Close()

	st := storeUji(t)
	b := &Bridge{store: st}
	_, err := b.panggilAI(SetelanAI{URL: srv.URL, Model: "m"}, []map[string]string{{"role": "user", "content": "hai"}})
	if err == nil {
		t.Fatal("401 seharusnya galat")
	}
	if !strings.Contains(err.Error(), "401") {
		t.Fatalf("galat tidak memuat kode: %v", err)
	}
	if panggilan.Load() != 1 {
		t.Fatalf("401 dicoba ulang %d kali", panggilan.Load())
	}
}

func TestMungkinBalasAIHanyaUntukChatAktif(t *testing.T) {
	// Penghitungnya atomik: handler HTTP berjalan di goroutine
	// server sementara tes ini membacanya dari loop polling.
	var panggilan atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panggilan.Add(1)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"hai"}}]}`))
	}))
	defer srv.Close()

	st := storeUji(t)
	b := &Bridge{store: st}
	if err := b.SimpanSetelanAI(srv.URL, "m", "R bot", "santai", "kerja", "kunci-uji", "Krisna"); err != nil {
		t.Fatalf("SimpanSetelanAI: %v", err)
	}
	p := Pesan{ChatJID: "c@s.whatsapp.net", Pengirim: "c@s.whatsapp.net", Teks: "halo", Jenis: "teks"}

	// Chat belum dipilih: tidak boleh ada panggilan API.
	b.mungkinBalasAI("c@s.whatsapp.net", p)
	time.Sleep(200 * time.Millisecond)
	if panggilan.Load() != 0 {
		t.Fatalf("API dipanggil untuk chat yang tidak aktif (%d)", panggilan.Load())
	}

	// Setelah dinyalakan, panggilan jalan di latar belakang.
	if err := b.AturAutoBalas("c@s.whatsapp.net", true); err != nil {
		t.Fatal(err)
	}
	b.mungkinBalasAI("c@s.whatsapp.net", p)
	tenggat := time.Now().Add(5 * time.Second)
	for panggilan.Load() == 0 && time.Now().Before(tenggat) {
		time.Sleep(50 * time.Millisecond)
	}
	if panggilan.Load() != 1 {
		t.Fatalf("API dipanggil %d kali, mau 1", panggilan.Load())
	}

	// Pesan kedua langsung setelahnya harus ditahan jeda minimum.
	b.mungkinBalasAI("c@s.whatsapp.net", p)
	time.Sleep(200 * time.Millisecond)
	if panggilan.Load() != 1 {
		t.Fatalf("jeda minimum tidak berlaku (%d panggilan)", panggilan.Load())
	}
}

func TestMungkinBalasAITanpaStatusTidakJalan(t *testing.T) {
	var panggilan atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panggilan.Add(1)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	st := storeUji(t)
	b := &Bridge{store: st}
	if err := b.SimpanSetelanAI(srv.URL, "m", "R bot", "santai", "", "kunci-uji", ""); err != nil {
		t.Fatal(err)
	}
	if err := b.AturAutoBalas("c@s.whatsapp.net", true); err != nil {
		t.Fatal(err)
	}
	b.mungkinBalasAI("c@s.whatsapp.net", Pesan{Pengirim: "c@s.whatsapp.net", Teks: "halo", Jenis: "teks"})
	time.Sleep(300 * time.Millisecond)
	if panggilan.Load() != 0 {
		t.Fatalf("status kosong tapi API tetap dipanggil (%d)", panggilan.Load())
	}
}

// Konteks hanya 30 menit terakhir: obrolan semalam tidak boleh
// disambung ke pesan pagi ini.
func TestPromptAIHanyaMemakaiKonteksSegar(t *testing.T) {
	st := storeUji(t)
	chat := "628111@s.whatsapp.net"
	baru := sekar()
	for _, p := range []Pesan{
		{ChatJID: chat, ID: "lama1", Pengirim: chat, Teks: "kemarin", Jenis: "teks", Waktu: baru - 2*60*60*1000},
		{ChatJID: chat, ID: "baru1", Pengirim: chat, Teks: "baru", Jenis: "teks", Waktu: baru},
	} {
		if _, err := st.simpanPesan(p, false); err != nil {
			t.Fatalf("simpanPesan %s: %v", p.ID, err)
		}
	}
	b := &Bridge{store: st}
	pesan, err := b.promptAI(chat, SetelanAI{Nama: "R", Status: "sibuk"})
	if err != nil {
		t.Fatalf("promptAI: %v", err)
	}
	if len(pesan) != 2 {
		t.Fatalf("jumlah pesan prompt = %d, mau 2 (system + 1 segar)", len(pesan))
	}
	isi := pesan[1]["content"]
	if !strings.Contains(isi, "baru") || strings.Contains(isi, "kemarin") {
		t.Fatalf("riwayat tidak tersaring umurnya: %q", isi)
	}
}

// Cadangan: kalau semua pesan lebih tua dari 30 menit, satu pesan
// terbaru tetap dikirim supaya model tidak menerima prompt kosong.
func TestPromptAICadanganSatuPesanTerbaru(t *testing.T) {
	st := storeUji(t)
	chat := "628111@s.whatsapp.net"
	if _, err := st.simpanPesan(Pesan{
		ChatJID: chat, ID: "lama1", Pengirim: chat, Teks: "lama", Jenis: "teks",
		Waktu: sekar() - 3*60*60*1000,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}
	b := &Bridge{store: st}
	pesan, err := b.promptAI(chat, SetelanAI{Nama: "R", Status: "sibuk"})
	if err != nil {
		t.Fatalf("promptAI: %v", err)
	}
	if len(pesan) != 2 || !strings.Contains(pesan[1]["content"], "lama") {
		t.Fatalf("pesan terbaru tidak dipakai sebagai cadangan: %v", pesan)
	}
}

func TestAdaBalasanSayaSejak(t *testing.T) {
	st := storeUji(t)
	chat := "628111@s.whatsapp.net"
	now := sekar()
	simpan := func(chat, id string, dariSaya bool, waktu int64) {
		t.Helper()
		if _, err := st.simpanPesan(Pesan{
			ChatJID: chat, ID: id, Pengirim: chat, DariSaya: dariSaya,
			Teks: "isi", Jenis: "teks", Waktu: waktu,
		}, false); err != nil {
			t.Fatalf("simpanPesan %s: %v", id, err)
		}
	}
	simpan(chat, "l1", false, now-2*24*60*60*1000)
	simpan(chat, "l2", true, now-2*24*60*60*1000+1000)

	ada, err := st.adaBalasanSayaSejak(chat, now-24*60*60*1000)
	if err != nil {
		t.Fatalf("adaBalasanSayaSejak: %v", err)
	}
	if ada {
		t.Fatal("balasan dua hari lalu tidak boleh dihitung")
	}

	simpan(chat, "b1", true, now-60*60*1000)
	ada, err = st.adaBalasanSayaSejak(chat, now-24*60*60*1000)
	if err != nil || !ada {
		t.Fatalf("balasan satu jam lalu harus dihitung: %v", err)
	}
	if lain, _ := st.adaBalasanSayaSejak("628999@s.whatsapp.net", now-24*60*60*1000); lain {
		t.Fatal("chat lain ikut terhitung")
	}
}

func TestPromptAISelaluBahasaIndonesia(t *testing.T) {
	st := storeUji(t)
	b := &Bridge{store: st}
	pesan, err := b.promptAI("628111@s.whatsapp.net", SetelanAI{Nama: "R", Status: "sibuk"})
	if err != nil {
		t.Fatalf("promptAI: %v", err)
	}
	sistem := pesan[0]["content"]
	if !strings.Contains(sistem, "bahasa Indonesia") {
		t.Fatalf("prompt tidak menyuruh bahasa Indonesia: %s", sistem)
	}
	if strings.Contains(sistem, "bahasa yang dipakai lawan bicara") {
		t.Fatalf("prompt masih mengikuti bahasa lawan bicara: %s", sistem)
	}
}

// Pemilik sudah membalas duluan: balasan asisten untuk pesan itu tidak
// perlu dikirim lagi.
func TestSudahDibalasSendiri(t *testing.T) {
	st := storeUji(t)
	chat := "628111@s.whatsapp.net"
	now := sekar()
	pemicu := Pesan{ChatJID: chat, ID: "m1", Pengirim: chat, Teks: "halo", Jenis: "teks", Waktu: now}
	if _, err := st.simpanPesan(pemicu, false); err != nil {
		t.Fatalf("simpanPesan pemicu: %v", err)
	}
	b := &Bridge{store: st}
	if b.sudahDibalasSendiri(chat, pemicu) {
		t.Fatal("belum ada balasan pemilik, tapi dianggap sudah dibalas")
	}

	if _, err := st.simpanPesan(Pesan{
		ChatJID: chat, ID: "m2", Pengirim: chat, DariSaya: true,
		Teks: "iya", Jenis: "teks", Waktu: now + 1000,
	}, false); err != nil {
		t.Fatalf("simpanPesan balasan: %v", err)
	}
	if !b.sudahDibalasSendiri(chat, pemicu) {
		t.Fatal("balasan pemilik sesudah pemicu harus membatalkan")
	}

	// Pesan BARU dari lawan bicara sesudah balasan pemilik tetap dijawab.
	pemicu2 := Pesan{ChatJID: chat, ID: "m3", Pengirim: chat, Teks: "lagi", Jenis: "teks", Waktu: now + 2000}
	if _, err := st.simpanPesan(pemicu2, false); err != nil {
		t.Fatalf("simpanPesan pemicu2: %v", err)
	}
	if b.sudahDibalasSendiri(chat, pemicu2) {
		t.Fatal("pesan baru sesudah balasan pemilik harus tetap dijawab")
	}
}

// Balasan pemilik di satu chat tidak boleh membatalkan chat lain.
func TestSudahDibalasSendiriTerpisahPerChat(t *testing.T) {
	st := storeUji(t)
	grup := "123@g.us"
	pribadi := "628111@s.whatsapp.net"
	now := sekar()
	pemicu := Pesan{ChatJID: pribadi, ID: "p1", Pengirim: pribadi, Teks: "halo", Jenis: "teks", Waktu: now}
	for _, p := range []Pesan{
		pemicu,
		{ChatJID: grup, ID: "g1", Pengirim: grup, DariSaya: true, Teks: "sudah saya balas", Jenis: "teks", Waktu: now + 1000},
	} {
		if _, err := st.simpanPesan(p, false); err != nil {
			t.Fatalf("simpanPesan %s: %v", p.ID, err)
		}
	}
	b := &Bridge{store: st}
	if b.sudahDibalasSendiri(pribadi, pemicu) {
		t.Fatal("balasan di grup membatalkan chat pribadi")
	}
}

func TestKirimBalasanAIDibatalkan(t *testing.T) {
	st := storeUji(t)
	chat := "628111@s.whatsapp.net"
	now := sekar()
	pemicu := Pesan{ChatJID: chat, ID: "m1", Pengirim: chat, Teks: "halo", Jenis: "teks", Waktu: now}
	for _, p := range []Pesan{
		pemicu,
		{ChatJID: chat, ID: "m2", Pengirim: chat, DariSaya: true, Teks: "iya", Jenis: "teks", Waktu: now + 1000},
	} {
		if _, err := st.simpanPesan(p, false); err != nil {
			t.Fatalf("simpanPesan %s: %v", p.ID, err)
		}
	}
	sebelum, err := st.ambilPesanGabungan(chat, 50)
	if err != nil {
		t.Fatalf("ambilPesanGabungan: %v", err)
	}
	b := &Bridge{store: st}
	err = b.kirimBalasanAI(chat, pemicu, "halo, ini R bot")
	if !errors.Is(err, errAIBatal) {
		t.Fatalf("galat = %v, mau errAIBatal", err)
	}
	sesudah, err := st.ambilPesanGabungan(chat, 50)
	if err != nil {
		t.Fatalf("ambilPesanGabungan: %v", err)
	}
	if len(sesudah) != len(sebelum) {
		t.Fatalf("ada %d baris pesan baru padahal dibatalkan", len(sesudah)-len(sebelum))
	}
}

// Pesan yang datang saat asisten masih menjawab atau masih jeda TIDAK
// dibuang: disimpan tertunda lalu dijawab setelahnya. Inilah sebab
// asisten dulu diam saat lawan bicara membalas cepat.
func TestMungkinBalasAIMenundaPesanKedua(t *testing.T) {
	var panggilan atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panggilan.Add(1)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"hai"}}]}`))
	}))
	defer srv.Close()

	st := storeUji(t)
	b := &Bridge{store: st}
	if err := b.SimpanSetelanAI(srv.URL, "m", "R bot", "santai", "kerja", "kunci-uji", "Krisna"); err != nil {
		t.Fatalf("SimpanSetelanAI: %v", err)
	}
	chat := "c@s.whatsapp.net"
	if err := b.AturAutoBalas(chat, true); err != nil {
		t.Fatal(err)
	}
	b.mungkinBalasAI(chat, Pesan{ChatJID: chat, Pengirim: chat, Teks: "halo", Jenis: "teks"})
	tenggat := time.Now().Add(5 * time.Second)
	for panggilan.Load() == 0 && time.Now().Before(tenggat) {
		time.Sleep(50 * time.Millisecond)
	}
	if panggilan.Load() != 1 {
		t.Fatalf("balasan pertama tidak jalan (%d panggilan)", panggilan.Load())
	}

	// Pesan kedua saat asisten masih menjawab: tidak boleh langsung
	// dijawab, tetapi harus tersimpan.
	b.mungkinBalasAI(chat, Pesan{ChatJID: chat, Pengirim: chat, Teks: "halo lagi", Jenis: "teks"})
	time.Sleep(100 * time.Millisecond)
	if panggilan.Load() != 1 {
		t.Fatalf("pesan kedua langsung dijawab (%d panggilan)", panggilan.Load())
	}
	kunci := st.orangDariJID(chat)
	b.aiMu.Lock()
	tertunda, ada := b.aiTertunda[kunci]
	// Seolah balasan pertama sudah selesai dan jedanya habis.
	delete(b.aiJalan, kunci)
	b.aiBoleh[kunci] = time.Time{}
	b.aiMu.Unlock()
	if !ada || tertunda.Teks != "halo lagi" {
		t.Fatalf("pesan kedua tidak disimpan tertunda: %+v (ada=%v)", tertunda, ada)
	}

	b.jawabTertunda(chat, kunci)
	tenggat = time.Now().Add(5 * time.Second)
	for panggilan.Load() < 2 && time.Now().Before(tenggat) {
		time.Sleep(50 * time.Millisecond)
	}
	if panggilan.Load() != 2 {
		t.Fatalf("pesan tertunda tidak dijawab (%d panggilan)", panggilan.Load())
	}
	b.aiMu.Lock()
	_, masih := b.aiTertunda[kunci]
	b.aiMu.Unlock()
	if masih {
		t.Fatal("pesan tertunda tidak dikosongkan setelah dipakai")
	}
}

func TestJawabTertundaTanpaPesanTidakJalan(t *testing.T) {
	var panggilan atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panggilan.Add(1)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"hai"}}]}`))
	}))
	defer srv.Close()

	st := storeUji(t)
	b := &Bridge{store: st}
	if err := b.SimpanSetelanAI(srv.URL, "m", "R bot", "santai", "kerja", "kunci-uji", ""); err != nil {
		t.Fatalf("SimpanSetelanAI: %v", err)
	}
	b.jawabTertunda("c@s.whatsapp.net", st.orangDariJID("c@s.whatsapp.net"))
	time.Sleep(100 * time.Millisecond)
	if panggilan.Load() != 0 {
		t.Fatalf("tidak ada pesan tertunda tapi API dipanggil (%d)", panggilan.Load())
	}
}
