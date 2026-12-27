package mobile

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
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
	if err := b.SimpanSetelanAI("http://api.contoh.com/v1", "m", "R", "santai", "", "", "", "", "", "", ""); err == nil {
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

// Sakelar di UI harus benar untuk baris nomor maupun LID: daftar aktif
// dikembalikan dalam semua bentuk JID orang yang sama.
func TestDaftarAutoBalasJSONMemuatSemuaBentukJID(t *testing.T) {
	st := storeUji(t)
	lid := "100000000000002@lid"
	pn := "6281000000002@s.whatsapp.net"
	if err := st.simpanPasanganLID(lid, pn, "pesan"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	if err := st.aturAutoBalas(pn, true); err != nil {
		t.Fatal(err)
	}
	b := &Bridge{store: st}
	baca := func() []string {
		var daftar []string
		if err := json.Unmarshal([]byte(b.DaftarAutoBalasJSON()), &daftar); err != nil {
			t.Fatalf("DaftarAutoBalasJSON: %v", err)
		}
		return daftar
	}
	ada := func(daftar []string, j string) bool {
		for _, x := range daftar {
			if x == j {
				return true
			}
		}
		return false
	}
	daftar := baca()
	if !ada(daftar, pn) || !ada(daftar, lid) {
		t.Fatalf("daftar aktif tidak memuat kedua bentuk JID: %v", daftar)
	}
	if err := st.aturAutoBalas(lid, false); err != nil {
		t.Fatal(err)
	}
	if daftar := baca(); len(daftar) != 0 {
		t.Fatalf("setelah dimatikan daftar harus kosong: %v", daftar)
	}
}

func TestAturAutoBalasBanyak(t *testing.T) {
	st := storeUji(t)
	lid := "100000000000002@lid"
	pn := "6281000000002@s.whatsapp.net"
	lain := "6281000000003@s.whatsapp.net"
	if err := st.simpanPasanganLID(lid, pn, "pesan"); err != nil {
		t.Fatalf("simpanPasanganLID: %v", err)
	}
	b := &Bridge{store: st}
	daftar := func(jids ...string) string {
		data, err := json.Marshal(jids)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if err := b.AturAutoBalasBanyak(daftar(pn, lain), true); err != nil {
		t.Fatalf("AturAutoBalasBanyak(on): %v", err)
	}
	if !st.autoBalasAktif(pn) || !st.autoBalasAktif(lain) || !st.autoBalasAktif(lid) {
		t.Fatal("menyalakan banyak chat tidak berlaku untuk semua")
	}
	// Mematikan dari bentuk LID mematikan orang yang sama; chat lain tetap.
	if err := b.AturAutoBalasBanyak(daftar(lid), false); err != nil {
		t.Fatalf("AturAutoBalasBanyak(off): %v", err)
	}
	if st.autoBalasAktif(pn) || st.autoBalasAktif(lid) || !st.autoBalasAktif(lain) {
		t.Fatal("mematikan satu orang ikut mengubah chat lain")
	}
	if err := b.AturAutoBalasBanyak(daftar(pn, lain), false); err != nil {
		t.Fatalf("AturAutoBalasBanyak(off all): %v", err)
	}
	if st.autoBalasAktif(lain) {
		t.Fatal("chat terakhir seharusnya mati")
	}
	if err := b.AturAutoBalasBanyak("bukan json", true); err == nil {
		t.Fatal("daftar tidak sah seharusnya ditolak")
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
	for _, wajib := range []string{"R bot", "orangnya", "tidur", "Budi"} {
		if !strings.Contains(sistem["content"], wajib) {
			t.Fatalf("prompt sistem tidak memuat %q: %s", wajib, sistem["content"])
		}
	}
	if strings.Contains(sistem["content"], "Arya") {
		t.Fatalf("nama pribadi pemilik tidak boleh disebut AI: %s", sistem["content"])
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

// Pemilik mengisi "orangnya" sebagai sebutan: kalimat prompt harus
// tetap wajar (tanpa "milik orangnya" / "pribadi orangnya") dan tidak
// ada nama pribadi yang bocor dari profil WhatsApp.
func TestPromptAISebutanOrangnyaWajar(t *testing.T) {
	st := storeUji(t)
	chat := "628111@s.whatsapp.net"
	for k, v := range map[string]string{"nama_saya": "Arya", "ai_pemilik": "orangnya"} {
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
	for _, aneh := range []string{"milik orangnya", "pribadi orangnya", "Arya"} {
		if strings.Contains(sistem, aneh) {
			t.Fatalf("prompt memuat frasa janggal %q: %s", aneh, sistem)
		}
	}
	if !strings.Contains(sistem, "Kamu menjawab pesan masuk karena orangnya sedang sibuk.") {
		t.Fatalf("kalimat status tidak wajar: %s", sistem)
	}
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
	if err := b.SimpanSetelanAI(srv.URL, "m", "R bot", "santai", "kerja", "kunci-uji", "Krisna", "openai", "", "", ""); err != nil {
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
	if err := b.SimpanSetelanAI(srv.URL, "m", "R bot", "santai", "", "kunci-uji", "", "openai", "", "", ""); err != nil {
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

// Balasan yang dikirim asisten sendiri tidak boleh disangka balasan
// pemilik: kalau disangka, setiap pesan yang masuk saat asisten masih
// menjawab akan dibuang.
func TestSudahDibalasSendiriMengabaikanBalasanAsisten(t *testing.T) {
	st := storeUji(t)
	chat := "628111@s.whatsapp.net"
	now := sekar()
	pemicu := Pesan{ChatJID: chat, ID: "m1", Pengirim: chat, Teks: "halo", Jenis: "teks", Waktu: now}
	for _, p := range []Pesan{
		pemicu,
		{ChatJID: chat, ID: "ai1", Pengirim: chat, DariSaya: true, Teks: "hai", Jenis: "teks", Waktu: now + 1000},
	} {
		if _, err := st.simpanPesan(p, false); err != nil {
			t.Fatalf("simpanPesan %s: %v", p.ID, err)
		}
	}
	b := &Bridge{store: st}
	if !b.sudahDibalasSendiri(chat, pemicu) {
		t.Fatal("balasan pemilik (belum tercatat sebagai AI) harus membatalkan")
	}
	b.catatBalasanAI(chat, "ai1")
	if b.sudahDibalasSendiri(chat, pemicu) {
		t.Fatal("balasan asisten sendiri tidak boleh membatalkan")
	}
}

// Alamat API kosong untuk Harbor ditolak: asisten tidak akan pernah bisa
// memanggil API dengan alamat kosong.
func TestSimpanSetelanAIHarborTanpaAlamatDitolak(t *testing.T) {
	b := &Bridge{store: storeUji(t)}
	if err := b.SimpanSetelanAI("", "m", "R", "s", "kerja", "", "", penyediaAI, "", "", ""); err == nil ||
		!strings.Contains(err.Error(), "alamat API belum diisi") {
		t.Fatalf("galat alamat kosong = %v", err)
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
	if err := b.SimpanSetelanAI(srv.URL, "m", "R bot", "santai", "kerja", "kunci-uji", "Krisna", "openai", "", "", ""); err != nil {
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
	tertunda := append([]Pesan(nil), b.aiTertunda[kunci]...)
	// Seolah balasan pertama sudah selesai dan jedanya habis.
	delete(b.aiJalan, kunci)
	b.aiBoleh[kunci] = time.Time{}
	b.aiMu.Unlock()
	if len(tertunda) != 1 || tertunda[0].Teks != "halo lagi" {
		t.Fatalf("pesan kedua tidak disimpan tertunda: %+v", tertunda)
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

// Antrean per orang dibatasi: yang tersimpan hanya yang terbaru supaya
// pesan basi tidak menghabiskan kuota harian.
func TestTambahTertundaDibatasi(t *testing.T) {
	b := &Bridge{aiTertunda: map[string][]Pesan{}}
	b.aiMu.Lock()
	for i := 1; i <= 5; i++ {
		b.tambahTertunda("orang", Pesan{ID: string(rune('0' + i))})
	}
	antre := append([]Pesan(nil), b.aiTertunda["orang"]...)
	b.aiMu.Unlock()
	if len(antre) != batasTertundaAI || antre[0].ID != "3" || antre[2].ID != "5" {
		t.Fatalf("antrean = %+v, mau [3 4 5]", antre)
	}
}

// Beberapa pesan yang datang saat asisten masih menjawab harus diantre,
// bukan hanya yang terakhir.
func TestMungkinBalasAIMengantrekanBeberapaPesan(t *testing.T) {
	var panggilan atomic.Int32
	lepas := make(chan struct{})
	var sekali sync.Once
	buka := func() { sekali.Do(func() { close(lepas) }) }
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panggilan.Add(1)
		<-lepas
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"hai"}}]}`))
	}))
	defer srv.Close()
	defer buka()

	st := storeUji(t)
	b := &Bridge{store: st}
	if err := b.SimpanSetelanAI(srv.URL, "m", "R bot", "santai", "kerja", "kunci-uji", "Krisna", "openai", "", "", ""); err != nil {
		t.Fatalf("SimpanSetelanAI: %v", err)
	}
	chat := "c@s.whatsapp.net"
	if err := b.AturAutoBalas(chat, true); err != nil {
		t.Fatal(err)
	}
	b.mungkinBalasAI(chat, Pesan{ChatJID: chat, ID: "p1", Pengirim: chat, Teks: "satu", Jenis: "teks"})
	tenggat := time.Now().Add(5 * time.Second)
	for panggilan.Load() == 0 && time.Now().Before(tenggat) {
		time.Sleep(20 * time.Millisecond)
	}
	if panggilan.Load() != 1 {
		t.Fatalf("balasan pertama tidak jalan (%d panggilan)", panggilan.Load())
	}
	b.mungkinBalasAI(chat, Pesan{ChatJID: chat, ID: "p2", Pengirim: chat, Teks: "dua", Jenis: "teks"})
	b.mungkinBalasAI(chat, Pesan{ChatJID: chat, ID: "p3", Pengirim: chat, Teks: "tiga", Jenis: "teks"})
	kunci := st.orangDariJID(chat)
	b.aiMu.Lock()
	antre := append([]Pesan(nil), b.aiTertunda[kunci]...)
	b.aiMu.Unlock()
	if len(antre) != 2 || antre[0].Teks != "dua" || antre[1].Teks != "tiga" {
		t.Fatalf("antrean tertunda = %+v, mau [dua tiga]", antre)
	}

	// Antrean diambil dari yang paling lama lebih dulu.
	delete(b.aiJalan, kunci)
	b.aiBoleh[kunci] = time.Time{}
	b.jawabTertunda(chat, kunci)
	tenggat = time.Now().Add(5 * time.Second)
	for panggilan.Load() < 2 && time.Now().Before(tenggat) {
		time.Sleep(20 * time.Millisecond)
	}
	if panggilan.Load() != 2 {
		t.Fatalf("pesan tertunda kedua tidak dijawab (%d panggilan)", panggilan.Load())
	}
	b.aiMu.Lock()
	sisa := append([]Pesan(nil), b.aiTertunda[kunci]...)
	b.aiMu.Unlock()
	if len(sisa) != 1 || sisa[0].Teks != "tiga" {
		t.Fatalf("sisa antrean = %+v, mau [tiga]", sisa)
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
	if err := b.SimpanSetelanAI(srv.URL, "m", "R bot", "santai", "kerja", "kunci-uji", "", "openai", "", "", ""); err != nil {
		t.Fatalf("SimpanSetelanAI: %v", err)
	}
	b.jawabTertunda("c@s.whatsapp.net", st.orangDariJID("c@s.whatsapp.net"))
	time.Sleep(100 * time.Millisecond)
	if panggilan.Load() != 0 {
		t.Fatalf("tidak ada pesan tertunda tapi API dipanggil (%d)", panggilan.Load())
	}
}

// Gemini memakai API asli generateContent dengan kunci di header
// x-goog-api-key, bukan Authorization.
func TestPanggilAIGeminiMemakaiGenerateContent(t *testing.T) {
	var badan struct {
		Contents []struct {
			Role  string `json:"role"`
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"contents"`
		SystemInstruction struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"systemInstruction"`
		GenerationConfig struct {
			Temperature     float64 `json:"temperature"`
			MaxOutputTokens int     `json:"maxOutputTokens"`
			ThinkingConfig  struct {
				ThinkingLevel string `json:"thinkingLevel"`
			} `json:"thinkingConfig"`
		} `json:"generationConfig"`
	}
	var kunci, otorisasi, path, mentah string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		kunci = r.Header.Get("x-goog-api-key")
		otorisasi = r.Header.Get("Authorization")
		b, _ := io.ReadAll(r.Body)
		mentah = string(b)
		_ = json.Unmarshal(b, &badan)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"pikir","thought":true},{"text":"hai "},{"text":"Arya"}]}}]}`))
	}))
	defer srv.Close()
	lama := geminiAlamatAI
	geminiAlamatAI = srv.URL + "/v1beta"
	defer func() { geminiAlamatAI = lama }()

	st := storeUji(t)
	b := &Bridge{store: st}
	b.SetKunciGemini("kunci-gemini")
	teks, err := b.panggilAI(
		SetelanAI{Penyedia: penyediaGemini, ModelGemini: "gemini-flash-latest"},
		[]map[string]string{
			{"role": "system", "content": "kamu R bot"},
			{"role": "user", "content": "Budi: halo"},
			{"role": "user", "content": "Budi: apa kabar"},
			{"role": "assistant", "content": "hai"},
			{"role": "user", "content": "Budi: tidur ya"},
		})
	if err != nil {
		t.Fatalf("panggilAI Gemini: %v", err)
	}
	if teks != "hai Arya" {
		t.Fatalf("teks balasan = %q", teks)
	}
	if path != "/v1beta/models/gemini-flash-latest:generateContent" {
		t.Fatalf("path salah: %s", path)
	}
	if kunci != "kunci-gemini" {
		t.Fatalf("header x-goog-api-key = %q", kunci)
	}
	if otorisasi != "" {
		t.Fatalf("Authorization tidak boleh dipakai Gemini: %q", otorisasi)
	}
	if len(badan.SystemInstruction.Parts) != 1 || badan.SystemInstruction.Parts[0].Text != "kamu R bot" {
		t.Fatalf("systemInstruction = %+v", badan.SystemInstruction)
	}
	if len(badan.Contents) != 3 {
		t.Fatalf("contents = %+v", badan.Contents)
	}
	// Dua pesan user berurutan digabung jadi satu Content dua parts.
	awal := badan.Contents[0]
	if awal.Role != "user" || len(awal.Parts) != 2 || awal.Parts[0].Text != "Budi: halo" || awal.Parts[1].Text != "Budi: apa kabar" {
		t.Fatalf("giliran user pertama = %+v", awal)
	}
	if badan.Contents[1].Role != "model" || badan.Contents[2].Role != "user" {
		t.Fatalf("peran contents = %+v", badan.Contents)
	}
	// Gemini 3.8 Flash: `temperature` sudah diabaikan/ditolak, dan
	// thinking bawaan `medium` bisa melewati batas waktu balasan chat.
	if strings.Contains(mentah, `"temperature"`) {
		t.Fatalf("temperature tidak boleh dikirim lagi: %s", mentah)
	}
	if badan.GenerationConfig.MaxOutputTokens != 2048 ||
		badan.GenerationConfig.ThinkingConfig.ThinkingLevel != "low" {
		t.Fatalf("generationConfig = %+v", badan.GenerationConfig)
	}
}

func TestAlamatGeminiMembuangAwalanModels(t *testing.T) {
	if got := alamatGemini(""); !strings.HasSuffix(got, "/models/gemini-flash-latest:generateContent") {
		t.Fatalf("model kosong → %s", got)
	}
	if got := alamatGemini("models/gemini-2.5-flash"); !strings.HasSuffix(got, "/models/gemini-2.5-flash:generateContent") || strings.Contains(got, "/models/models/") {
		t.Fatalf("awalan models/ tidak dibuang: %s", got)
	}
}

func TestPanggilGeminiGalat400TanpaUlang(t *testing.T) {
	var panggilan atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panggilan.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"API key not valid"}}`))
	}))
	defer srv.Close()
	lama := geminiAlamatAI
	geminiAlamatAI = srv.URL
	defer func() { geminiAlamatAI = lama }()

	st := storeUji(t)
	b := &Bridge{store: st}
	b.SetKunciGemini("kunci-salah")
	_, err := b.panggilAI(SetelanAI{Penyedia: penyediaGemini}, []map[string]string{{"role": "user", "content": "hai"}})
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Fatalf("galat 400 tidak sesuai: %v", err)
	}
	if panggilan.Load() != 1 {
		t.Fatalf("400 dicoba ulang %d kali", panggilan.Load())
	}
}

func TestPanggilGeminiPromptDiblokir(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"promptFeedback":{"blockReason":"SAFETY"}}`))
	}))
	defer srv.Close()
	lama := geminiAlamatAI
	geminiAlamatAI = srv.URL
	defer func() { geminiAlamatAI = lama }()

	st := storeUji(t)
	b := &Bridge{store: st}
	b.SetKunciGemini("kunci-uji")
	_, err := b.panggilAI(SetelanAI{Penyedia: penyediaGemini}, []map[string]string{{"role": "user", "content": "hai"}})
	if err == nil || !strings.Contains(err.Error(), "SAFETY") {
		t.Fatalf("galat blokir tidak sesuai: %v", err)
	}
}

// Kunci Gemini dan kunci OpenAI-compatible tersimpan di slot terpisah.
func TestPenyediaGeminiMemakaiKunciSendiri(t *testing.T) {
	t.Setenv("HARBOR_API_TOKEN", "")
	t.Setenv("GEMINI_API_KEY", "")
	st := storeUji(t)
	b := &Bridge{store: st}
	awal := b.setelanAI()
	if awal.Penyedia != penyediaAI || awal.ModelGemini != aiModelGeminiBawaan || awal.KunciTerpasang || awal.KunciGeminiTerpasang {
		t.Fatalf("setelan awal = %+v", awal)
	}
	if err := b.SimpanSetelanAI("http://127.0.0.1:34131/v1", "m-openai", "R bot", "santai", "kerja", "kunci-openai", "Krisna", "openai", "gemini-flash-latest", "", ""); err != nil {
		t.Fatal(err)
	}
	if err := b.SimpanSetelanAI("http://127.0.0.1:34131/v1", "m-openai", "R bot", "santai", "kerja", "", "Krisna", penyediaGemini, "gemini-2.5-flash", "", ""); err != nil {
		t.Fatal(err)
	}
	s := b.setelanAI()
	if b.kunciAI() != "kunci-openai" {
		t.Fatalf("kunci OpenAI tertimpa: %q", b.kunciAI())
	}
	if s.ModelGemini != "gemini-2.5-flash" || !s.KunciTerpasang || s.KunciGeminiTerpasang {
		t.Fatalf("setelan Gemini = %+v", s)
	}
	if k := b.kunciUntuk(s); k != "" {
		t.Fatalf("Gemini memakai kunci OpenAI: %q", k)
	}
	b.SetKunciGemini("kunci-gemini")
	s = b.setelanAI()
	if !s.KunciGeminiTerpasang || b.kunciUntuk(s) != "kunci-gemini" {
		t.Fatalf("kunci Gemini tidak dipakai: %+v", s)
	}
	if err := b.SimpanSetelanAI("http://127.0.0.1:34131/v1", "m-openai", "R bot", "santai", "kerja", "", "Krisna", "openai", "gemini-2.5-flash", "", ""); err != nil {
		t.Fatal(err)
	}
	if k := b.kunciUntuk(b.setelanAI()); k != "kunci-openai" {
		t.Fatalf("kembali ke Harbor memakai kunci %q", k)
	}
	// Penyedia tak dikenal ditolak sebelum menulis apa pun.
	if err := b.SimpanSetelanAI("http://127.0.0.1:34131/v1", "m", "R", "s", "baru", "", "", "aneh", "", "", ""); err == nil {
		t.Fatal("penyedia tak dikenal seharusnya ditolak")
	}
	if st := b.store.bacaSetelan("ai_status", ""); st != "kerja" {
		t.Fatalf("status tertulis walau penyedia ditolak: %q", st)
	}
}

// OpenRouter dan Groq memakai jalur /chat/completions dengan alamat, kunci,
// dan model milik masing-masing.
func TestPanggilAIOpenRouterDanGroqMemakaiAlamatDanModelSendiri(t *testing.T) {
	type lihat struct {
		path, auth, model string
	}
	buat := func(catatan *lihat) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var badan struct {
				Model string `json:"model"`
			}
			_ = json.NewDecoder(r.Body).Decode(&badan)
			catatan.path = r.URL.Path
			catatan.auth = r.Header.Get("Authorization")
			catatan.model = badan.Model
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"hai"}}]}`))
		}))
	}
	var or, groq lihat
	srvOR, srvGroq := buat(&or), buat(&groq)
	defer srvOR.Close()
	defer srvGroq.Close()
	lamaOR, lamaGroq := openrouterAlamatAI, groqAlamatAI
	openrouterAlamatAI, groqAlamatAI = srvOR.URL, srvGroq.URL
	defer func() { openrouterAlamatAI, groqAlamatAI = lamaOR, lamaGroq }()

	t.Setenv("HARBOR_API_TOKEN", "")
	t.Setenv("OPENROUTER_API_KEY", "")
	t.Setenv("GROQ_API_KEY", "")
	b := &Bridge{store: storeUji(t)}
	b.SetKunciOpenRouter("kunci-or")
	b.SetKunciGroq("kunci-groq")
	pesan := []map[string]string{{"role": "user", "content": "hai"}}

	teks, err := b.panggilAI(SetelanAI{Penyedia: penyediaOpenRouter}, pesan)
	if err != nil || teks != "hai" {
		t.Fatalf("OpenRouter: teks=%q err=%v", teks, err)
	}
	if or.path != "/chat/completions" || or.auth != "Bearer kunci-or" || or.model != aiModelOpenRouterBawaan {
		t.Fatalf("permintaan OpenRouter = %+v", or)
	}

	teks, err = b.panggilAI(SetelanAI{Penyedia: penyediaGroq, ModelGroq: "m-groq"}, pesan)
	if err != nil || teks != "hai" {
		t.Fatalf("Groq: teks=%q err=%v", teks, err)
	}
	if groq.path != "/chat/completions" || groq.auth != "Bearer kunci-groq" || groq.model != "m-groq" {
		t.Fatalf("permintaan Groq = %+v", groq)
	}
}

// openrouter/auto bisa memilih model reasoning. Dengan max_tokens 400 seluruh
// jatah habis untuk berpikir sehingga content kosong ("balasan model kosong");
// permintaan OpenRouter wajib membatasi reasoning dan menyisakan ruang jawaban.
func TestPanggilAIOpenRouterMembatasiReasoningDanCukupToken(t *testing.T) {
	var badan map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&badan)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"hai"},"finish_reason":"stop"}]}`))
	}))
	defer srv.Close()
	lama := openrouterAlamatAI
	openrouterAlamatAI = srv.URL
	defer func() { openrouterAlamatAI = lama }()

	t.Setenv("OPENROUTER_API_KEY", "")
	b := &Bridge{store: storeUji(t)}
	b.SetKunciOpenRouter("kunci-or")
	if _, err := b.panggilAI(SetelanAI{Penyedia: penyediaOpenRouter}, []map[string]string{{"role": "user", "content": "hai"}}); err != nil {
		t.Fatalf("panggilAI: %v", err)
	}
	reasoning, _ := badan["reasoning"].(map[string]any)
	if reasoning["effort"] != "low" {
		t.Fatalf("reasoning.effort = %v, badan = %v", reasoning, badan)
	}
	if mt, _ := badan["max_tokens"].(float64); mt < 1500 {
		t.Fatalf("max_tokens terlalu kecil untuk model reasoning: %v", badan["max_tokens"])
	}
}

func TestPanggilAIOpenRouterTanpaKunciDitolak(t *testing.T) {
	var panggilan atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panggilan.Add(1)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"hai"}}]}`))
	}))
	defer srv.Close()
	lama := openrouterAlamatAI
	openrouterAlamatAI = srv.URL
	defer func() { openrouterAlamatAI = lama }()
	t.Setenv("OPENROUTER_API_KEY", "")
	t.Setenv("GROQ_API_KEY", "")
	b := &Bridge{store: storeUji(t)}
	if _, err := b.panggilAI(SetelanAI{Penyedia: penyediaOpenRouter}, []map[string]string{{"role": "user", "content": "hai"}}); err == nil || !strings.Contains(err.Error(), "kunci API belum diisi") {
		t.Fatalf("galat kunci kosong OpenRouter = %v", err)
	}
	if _, err := b.panggilAI(SetelanAI{Penyedia: penyediaGroq}, []map[string]string{{"role": "user", "content": "hai"}}); err == nil || !strings.Contains(err.Error(), "kunci API belum diisi") {
		t.Fatalf("galat kunci kosong Groq = %v", err)
	}
	if panggilan.Load() != 0 {
		t.Fatalf("server dipanggil %d kali tanpa kunci", panggilan.Load())
	}
}

func TestPenyediaOpenRouterGroqMemakaiKunciSendiri(t *testing.T) {
	t.Setenv("HARBOR_API_TOKEN", "")
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("OPENROUTER_API_KEY", "")
	t.Setenv("GROQ_API_KEY", "")
	b := &Bridge{store: storeUji(t)}
	awal := b.setelanAI()
	if awal.ModelOpenRouter != aiModelOpenRouterBawaan || awal.ModelGroq != aiModelGroqBawaan ||
		awal.KunciOpenRouterTerpasang || awal.KunciGroqTerpasang {
		t.Fatalf("setelan awal = %+v", awal)
	}
	if err := b.SimpanSetelanAI("http://127.0.0.1:34131/v1", "m-openai", "R bot", "santai", "kerja", "kunci-openai", "Krisna", "openai", "gemini-flash-latest", "", ""); err != nil {
		t.Fatal(err)
	}
	if err := b.SimpanSetelanAI("http://127.0.0.1:34131/v1", "m-openai", "R bot", "santai", "kerja", "", "Krisna", penyediaOpenRouter, "gemini-flash-latest", "or/custom", ""); err != nil {
		t.Fatal(err)
	}
	if err := b.SimpanSetelanAI("http://127.0.0.1:34131/v1", "m-openai", "R bot", "santai", "kerja", "", "Krisna", penyediaGroq, "gemini-flash-latest", "or/custom", ""); err != nil {
		t.Fatal(err)
	}
	s := b.setelanAI()
	if b.kunciAI() != "kunci-openai" {
		t.Fatalf("kunci OpenAI tertimpa: %q", b.kunciAI())
	}
	if s.ModelOpenRouter != "or/custom" || s.ModelGroq != aiModelGroqBawaan || s.KunciOpenRouterTerpasang || s.KunciGroqTerpasang {
		t.Fatalf("setelan OpenRouter/Groq = %+v", s)
	}
	if k := b.kunciUntuk(SetelanAI{Penyedia: penyediaOpenRouter}); k != "" {
		t.Fatalf("OpenRouter memakai kunci penyedia lain: %q", k)
	}
	if k := b.kunciUntuk(SetelanAI{Penyedia: penyediaGroq}); k != "" {
		t.Fatalf("Groq memakai kunci penyedia lain: %q", k)
	}
	b.SetKunciOpenRouter("kunci-or")
	b.SetKunciGroq("kunci-groq")
	s = b.setelanAI()
	if !s.KunciOpenRouterTerpasang || !s.KunciGroqTerpasang {
		t.Fatalf("penanda kunci salah: %+v", s)
	}
	if b.kunciUntuk(s) != "kunci-groq" || b.kunciUntuk(SetelanAI{Penyedia: penyediaOpenRouter}) != "kunci-or" ||
		b.kunciUntuk(SetelanAI{Penyedia: penyediaAI}) != "kunci-openai" || b.kunciUntuk(SetelanAI{Penyedia: penyediaGemini}) != "" {
		t.Fatal("kunciUntuk memilih slot yang salah")
	}
}

// Menyimpan setelan penyedia non-Harbor tidak boleh gagal hanya karena
// alamat Harbor lama yang terlanjur tersimpan bukan https.
func TestSimpanSetelanAIPenyediaLainTidakTerhalangURLAHLama(t *testing.T) {
	b := &Bridge{store: storeUji(t)}
	if err := b.SimpanSetelanAI("http://api.contoh.com/v1", "m", "R", "santai", "kerja", "", "", penyediaGemini, "", "", ""); err != nil {
		t.Fatalf("simpan setelan Gemini ditolak: %v", err)
	}
	if err := b.SimpanSetelanAI("http://api.contoh.com/v1", "m", "R", "santai", "kerja", "", "", penyediaOpenRouter, "", "", ""); err != nil {
		t.Fatalf("simpan setelan OpenRouter ditolak: %v", err)
	}
	lama := b.store.bacaSetelan("ai_url", "")
	if err := b.SimpanSetelanAI("http://api.contoh.com/v1", "m", "R", "santai", "gagal", "", "", penyediaAI, "", "", ""); err == nil {
		t.Fatal("penyedia openai seharusnya tetap menolak http non-loopback")
	}
	if got := b.store.bacaSetelan("ai_url", ""); got != lama {
		t.Fatalf("penolakan openai masih menulis ai_url: %q → %q", lama, got)
	}
	if got := b.store.bacaSetelan("ai_status", ""); got != "kerja" {
		t.Fatalf("penolakan openai masih menulis status: %q", got)
	}
}

// Aturan pesan yang belum bisa ditangani pemilik: asisten tidak
// menawarkan meneruskan pesan (tidak ada tempat meneruskan), cukup
// meyakinkan bahwa nanti pasti dibalas.
func TestPromptAITidakMenawarkanMeneruskanPesan(t *testing.T) {
	chat := "628111@s.whatsapp.net"
	st := storeUji(t)
	if _, err := st.simpanPesan(Pesan{
		ChatJID: chat, ID: "a1", Pengirim: chat, DariSaya: false,
		Teks: "tolong sampaikan ke dia", Jenis: "teks", Waktu: sekar(),
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}
	b := &Bridge{store: st}
	pesan, err := b.promptAI(chat, SetelanAI{Nama: "R", Status: "sibuk"})
	if err != nil {
		t.Fatalf("promptAI: %v", err)
	}
	sistem := pesan[0]["content"]
	if strings.Contains(sistem, "tawarkan meneruskan") {
		t.Fatalf("prompt masih menyuruh menawarkan meneruskan pesan: %s", sistem)
	}
	if !strings.Contains(sistem, "nanti kalo orangnya udah bisa bales pasti dibales kok") {
		t.Fatalf("prompt tidak memuat kalimat pengganti: %s", sistem)
	}
}
