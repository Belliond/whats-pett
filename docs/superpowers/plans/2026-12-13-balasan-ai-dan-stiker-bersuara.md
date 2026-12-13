# Balasan AI & Stiker Bersuara — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Asisten "R bot" selalu berbahasa Indonesia, hanya memakai konteks 30 menit terakhir, membatalkan balasan yang sudah tidak perlu, tidak lagi diam saat lawan bicara membalas cepat, saklarnya memuat seluruh kontak dan bisa dicari, dan stiker bersuara yang disimpan tetap bersuara saat dikirim ulang.

**Architecture:** Empat perubahan terkonsentrasi di `go/mobile/balasan_ai.go` (saringan waktu, pembatalan, pesan tertunda) plus satu kueri kecil di `gabung.go`, satu helper pencari berkas audio damping di `kirim.go`, dan dua perubahan Compose (`LembarAI.kt`, `MainScreen.kt`). Tidak ada tabel baru, tidak ada migrasi basis data, tidak ada dependensi baru.

**Tech Stack:** Go 1.26 (gomobile, whatsmeow, SQLite via `Store`), Kotlin + Jetpack Compose (Android), Gradle.

**Spec:** `docs/superpowers/specs/2026-12-13-balasan-ai-dan-stiker-bersuara-design.md`

## Global Constraints

- Semua teks yang dibaca pengguna dan semua komentar kode berbahasa Indonesia, mengikuti gaya berkas sekitarnya.
- Perintah Go dijalankan dari `go/` (`go vet ./...`, `go test ./...`).
- Perintah Gradle dijalankan dengan workdir `android`: `.\gradlew.bat :app:testDebugUnitTest`.
- Nilai tetap dari spec: `konteksJedaAI = 30 * time.Minute`, `konteksPesanAI = 15`, `batasHarianAI = 40`, `jedaMinAI = 8s`, `jedaMaksAI = 25s`. Jendela "sudah pernah dibalas" memakai `konteksJedaAI` yang sama; konstanta `jedaPernahBalasAI` (24 jam) dihapus di Task 8 (Revisi 2 spec). Jeda mengetik: 3–6 dtk + 60 ms/karakter, dipotong 15 dtk (Revisi 3, Task 10).
- Ekstensi audio damping, urut pencarian: `.ogg .opus .m4a .mp3 .aac .wav .amr`.
- Kolom `pesan.waktu` bersatuan **milidetik** epoch (`sekar()` di `store.go`); jangan mencampur dengan detik.
- Tidak menambah dependensi Go/Kotlin. Tidak menambah tabel atau kolom basis data.
- Uji dan commit tidak boleh memuat nomor HP asli, LID asli, atau JID grup asli. Pakai placeholder: `628111@s.whatsapp.net`, `c@s.whatsapp.net`, `100000000000002@lid`, `123@g.us`.
- Repo publik: jangan pernah `git add` berkas yang dilarang `AGENTS.md` (`alat/uji-baileys/`, `*.keystore`, `local.properties`, `*.apk`, `.opencode/`, `.mlai/`, `design/`, `pratinjau/`, `*.log`, `*.pid`).
- Setiap task berakhir dengan commit + `git push origin main` (keluar kode 1 di PowerShell saat push adalah normal; yang menentukan adalah keluaran git).

## Review Focus

1. **Chat yang seluruh riwayatnya lebih tua dari 30 menit** — pengguna mengharapkan asisten tetap menjawab pesan baru, bukan mengirim prompt tanpa riwayat. Task 1 memaku cadangan "satu pesan terbaru" lewat `TestPromptAICadanganSatuPesanTerbaru`.
2. **Pemilik membalas selama asisten "mengetik"** (jeda 5–45 detik) — pengguna mengharapkan balasan itu tidak terkirim; dobel balas justru keluhan aslinya. Task 2 memaku pemeriksaan kedua lewat `TestKirimBalasanAIDibatalkan`.
3. **Lawan bicara mengirim beruntun saat asisten masih menjawab** — pengguna mengharapkan satu balasan susulan ke pesan terbaru, bukan N balasan. Task 3 memaku lewat `TestMungkinBalasAIMenundaPesanKedua`.
4. **Stiker video (`.mp4`/`.webm`)** di folder stiker tidak boleh dianggap bersuara; hanya berkas berekstensi audio yang dilampirkan. Task 4 memaku lewat `TestSuaraDampingHanyaEkstensiAudio`.
5. **Balasan di grup (`@g.us`) dan di chat lain** tidak boleh saling membatalkan. Task 2 memaku lewat `TestSudahDibalasSendiriTerpisahPerChat`.
6. **Kontak yang juga muncul sebagai baris chat** tidak boleh tampil dua kali dengan saklar berbeda. Tidak ada uji Compose di repo; dibuktikan tangan di Task 7 (langkah 5).
7. **Percakapan yang mengendap 30 menit** harus dibalas dengan perkenalan asisten lebih dulu, apa pun isi pesan masuknya — pengguna mengharapkan lawan bicara tahu ia sedang bicara dengan asisten, bukan dengan pemiliknya. Task 8 memaku lewat `TestPromptAIPerkenalanAsistenMenurutJendela30Menit` (dua sub-uji: 31 menit lalu, 10 menit lalu).

---

### Task 1: Konteks 30 menit + bahasa Indonesia + "sudah pernah membalas" 24 jam

**Files:**
- Modify: `go/mobile/balasan_ai.go:28-47` (konstanta), `go/mobile/balasan_ai.go:395-470` (`promptAI`)
- Modify: `go/mobile/gabung.go` (fungsi baru setelah `ambilPesanGabungan`, sekitar baris 362)
- Test: `go/mobile/balasan_ai_test.go` (ubah dua uji lama, tambah tiga uji)

**Interfaces:**
- Produces: `func (s *Store) adaBalasanSayaSejak(jid string, sejak int64) (bool, error)`; konstanta `konteksJedaAI` dan `jedaPernahBalasAI`.
- Consumes: `jidGabungan` (`gabung.go:301`), `tandaTanya` (sudah dipakai di `balasan_ai.go:66`).

- [ ] **Step 1: Ubah dua uji lama supaya waktunya "sekarang"**

`TestPromptAIMemuatStatusDanNama` (baris 105) memakai `Waktu: int64(i+1)` dan `TestPromptAITidakMengulangPerkenalan` (baris 152) memakai `Waktu: 1/2/3`. Dengan saringan 30 menit keduanya akan tersaring. Ganti nilainya:

```go
// TestPromptAIMemuatStatusDanNama
Waktu: sekar() - int64(100-i),
// TestPromptAITidakMengulangPerkenalan, ketiga pesan
Waktu: sekar() - 5000, sekar() - 4000, sekar() - 3000,
```

- [ ] **Step 2: Tulis tiga uji baru yang gagal**

```go
func TestPromptAIHanyaMemakaiKonteksSegar(t *testing.T) {
	// pesan lama (2 jam) + satu pesan baru: hanya yang baru masuk prompt.
}
```
Assertion: `len(pesan) == 2` (system + 1 riwayat), dan isi riwayat memuat `"baru"`, tidak memuat `"kemarin"`.

```go
func TestPromptAICadanganSatuPesanTerbaru(t *testing.T) {
	// satu pesan berumur 3 jam; hasil saring kosong -> pesan itu tetap dikirim.
}
```
Assertion: `len(pesan) == 2` dan isi memuat `"lama"`.

```go
func TestAdaBalasanSayaSejak(t *testing.T) {
	// dari_saya 2 hari lalu -> false; dari_saya 1 jam lalu -> true; chat lain -> false.
}
```

```go
func TestPromptAISelaluBahasaIndonesia(t *testing.T) {
	// sistem memuat "bahasa Indonesia" dan TIDAK memuat
	// "bahasa yang dipakai lawan bicara".
}
```

- [ ] **Step 3: Jalankan uji, pastikan gagal**

Run (di `go/`): `go test ./mobile -run 'TestPromptAI|TestAdaBalasanSayaSejak' -v`
Expected: FAIL — `TestPromptAIHanyaMemakaiKonteksSegar` melihat 3 pesan riwayat, `TestAdaBalasanSayaSejak` tidak dikenali (compile error), `TestPromptAISelaluBahasaIndonesia` gagal pada aturan no. 5.

- [ ] **Step 4: Tambah konstanta dan kueri**

Di blok `const` `balasan_ai.go`:

```go
	// konteksJedaAI memotong riwayat yang dikirim ke model: obrolan
	// semalam tidak boleh nyambung ke pesan pagi ini.
	konteksJedaAI = 30 * time.Minute

	// jedaPernahBalasAI menentukan "sudah pernah dibalas" tanpa ikut
	// jendela 30 menit, supaya asisten tidak memperkenalkan ulang
	// "saya sedang <status>" setiap setengah jam.
	jedaPernahBalasAI = 24 * time.Hour
```

Di `gabung.go`, setelah `ambilPesanGabungan`:

```go
// adaBalasanSayaSejak melaporkan apakah ada pesan dari pemilik akun
// (dari_saya = 1) di chat ini sejak `sejak` (milidetik epoch).
func (s *Store) adaBalasanSayaSejak(jid string, sejak int64) (bool, error)
```

Satu kueri `select count(*) from pesan where chat_jid in (...tandaTanya...) and dari_saya = 1 and waktu >= ?`, argumen dari `s.jidGabungan(jid)`. Bila `len(jids) == 0` → `false, nil`.

- [ ] **Step 5: Ganti isi `promptAI`**

Tiga perubahan di `promptAI`:

1. Sesudah `riwayat, err := b.store.ambilPesanGabungan(chat, konteksPesanAI)`, saring:

```go
	// Hanya pesan 30 menit terakhir yang jadi konteks. Cadangan: bila
	// semua tersaring (mis. pesan pemicu belum tersimpan), kirim satu
	// pesan terbaru supaya model tidak menerima prompt kosong.
	batas := time.Now().Add(-konteksJedaAI).UnixMilli()
	semua := riwayat
	segar := make([]Pesan, 0, len(semua))
	for _, p := range semua {
		if p.Waktu >= batas {
			segar = append(segar, p)
		}
	}
	if len(segar) == 0 && len(semua) > 0 {
		segar = semua[len(semua)-1:]
	}
	riwayat = segar
```

2. Ganti loop penentu `sudah` dengan:

```go
	sudah, err := b.store.adaBalasanSayaSejak(chat, time.Now().Add(-jedaPernahBalasAI).UnixMilli())
	if err != nil {
		return nil, err
	}
```

3. Aturan no. 5 menjadi:

```go
		"5. Selalu balas dalam bahasa Indonesia yang wajar, walau lawan bicara memakai bahasa lain; pesan masuk dalam bahasa apa pun tetap dipahami. Singkat, manusiawi, tanpa format markdown.",
```

- [ ] **Step 6: Jalankan uji, pastikan lulus**

Run (di `go/`): `go vet ./...` lalu `go test ./...`
Expected: PASS seluruh paket, termasuk dua uji lama yang baru diubah.

- [ ] **Step 7: Commit**

```bash
git add go/mobile/balasan_ai.go go/mobile/gabung.go go/mobile/balasan_ai_test.go
git commit -m "perbaiki: konteks AI hanya 30 menit terakhir dan balasannya selalu bahasa Indonesia"
git push origin main
```

---

### Task 2: Batalkan balasan bila pemilik sudah membalas duluan

**Files:**
- Modify: `go/mobile/balasan_ai.go` (`balasanDenganAI` :349, pemanggil di goroutine :335)
- Test: `go/mobile/balasan_ai_test.go`

**Interfaces:**
- Produces: `func (b *Bridge) sudahDibalasSendiri(chat string, pemicu Pesan) bool`; `func (b *Bridge) kirimBalasanAI(chat string, pemicu Pesan, teks string) error`; `var errAIBatal = errors.New(...)`; `balasanDenganAI(chat string, pemicu Pesan) error`.
- Consumes: `ambilPesanGabungan` (Task 1 tidak mengubahnya), `KirimTeks` (`kirim.go:319`).

- [ ] **Step 1: Tulis uji yang gagal**

```go
func TestSudahDibalasSendiri(t *testing.T) {
	// pemicu: m1 (lawan, waktu lama). belum dibalas -> false.
	// tambah m2 dari_saya lebih baru -> true.
	// chat lain tetap false.
}

func TestSudahDibalasSendiriTerpisahPerChat(t *testing.T) {
	// balasan pemilik di 123@g.us tidak membatalkan chat pribadi.
}

func TestKirimBalasanAIDibatalkan(t *testing.T) {
	// pemicu m1, lalu pemilik kirim m2. kirimBalasanAI(...) harus
	// mengembalikan errAIBatal dan TIDAK menambah baris pesan.
}
```

`TestKirimBalasanAIDibatalkan` memanggil `b.kirimBalasanAI` pada `&Bridge{store: st}` tanpa klien; jalur batal tidak boleh menyentuh klien sama sekali. Periksa jumlah baris pesan sebelum/sesudah memakai `st.ambilPesanGabungan(chat, 50)`.

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run (di `go/`): `go test ./mobile -run 'TestSudahDibalas|TestKirimBalasanAIDibatalkan' -v`
Expected: FAIL — `b.sudahDibalasSendiri` dan `b.kirimBalasanAI` belum ada (compile error).

- [ ] **Step 3: Implementasi**

```go
// errAIBatal menandai balasan yang sengaja tidak dikirim karena pemilik
// sudah membalas duluan. Bukan kegagalan, jadi tidak dicatat sebagai galat.
var errAIBatal = errors.New("balasan AI dibatalkan: pemilik sudah membalas")

// sudahDibalasSendiri benar bila pesan terbaru di chat itu berasal dari
// pemilik akun dan bukan pesan pemicu — artinya balasan asisten tidak
// diperlukan lagi.
func (b *Bridge) sudahDibalasSendiri(chat string, pemicu Pesan) bool

// kirimBalasanAI memeriksa ulang tepat sebelum kirim: selama jeda
// mengetik, pemilik bisa keburu membalas sendiri.
func (b *Bridge) kirimBalasanAI(chat string, pemicu Pesan, teks string) error
```

`sudahDibalasSendiri` memakai `b.store.ambilPesanGabungan(chat, 1)`; galat baca diperlakukan `false` (lebih baik mencoba menjawab daripada diam karena basis data sesaat sibuk).

- [ ] **Step 4: Pasang dua pemeriksaan di `balasanDenganAI`**

Ubah tanda tangan menjadi `func (b *Bridge) balasanDenganAI(chat string, pemicu Pesan) error` dengan urutan:

1. `s := b.setelanAI()`; cek kunci.
2. `if b.sudahDibalasSendiri(chat, pemicu) { return errAIBatal }` — sebelum panggilan API, supaya tidak membuang kuota/token.
3. `promptAI` → `panggilAI` → pemotongan 1200 rune (yang sudah ada).
4. `time.Sleep(jedaMengetikAI(teks))`.
5. `return b.kirimBalasanAI(chat, pemicu, teks)`.

Di goroutine `mungkinBalasAI`, teruskan `p` dan jangan catat `errAIBatal` sebagai galat:

```go
		if err := b.balasanDenganAI(chat, p); err != nil {
			if !errors.Is(err, errAIBatal) {
				b.catatGalat("balasan AI gagal untuk " + chat + ": " + err.Error())
			}
			return
		}
```

- [ ] **Step 5: Jalankan seluruh uji Go**

Run (di `go/`): `go vet ./...` lalu `go test ./...`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add go/mobile/balasan_ai.go go/mobile/balasan_ai_test.go
git commit -m "perbaiki: balasan AI batal terkirim bila pemilik sudah membalas duluan"
git push origin main
```

---

### Task 3: Pesan saat jeda tidak dibuang, hanya ditunda

**Files:**
- Modify: `go/mobile/bridge.go:153-160` (field baru), `go/mobile/balasan_ai.go:278-345` (`mungkinBalasAI`), tambah `jawabTertunda`
- Test: `go/mobile/balasan_ai_test.go:294` (perluas) + satu uji baru

**Interfaces:**
- Produces: `aiTertunda map[string]Pesan` dan `aiBoleh map[string]time.Time` pada `Bridge` (menggantikan `aiTerakhir`); `func (b *Bridge) jawabTertunda(chat, kunci string)`.
- Consumes: `orangDariJID` (`gabung.go:66`), `jedaAcakAI` (`balasan_ai.go:378`).

- [ ] **Step 1: Tulis/perluas uji**

Pada `TestMungkinBalasAIHanyaUntukChatAktif` blok terakhir (panggilan kedua yang tertahan jeda) biarkan apa adanya — ia tetap benar. Tambahkan dua uji berikut:

```go
func TestMungkinBalasAIMenundaPesanKedua(t *testing.T) {
	// panggil mungkinBalasAI dua kali berturut-turut (server httptest).
	// 1) setelah panggilan pertama: panggilan.Load() == 1.
	// 2) panggilan kedua TIDAK menambah panggilan API, TETAPI
	//    b.aiTertunda[kunci] berisi pesan kedua (baca di bawah aiMu).
	// 3) kosongkan b.aiBoleh[kunci], panggil b.jawabTertunda(chat, kunci),
	//    tunggu sampai 5 detik: panggilan.Load() == 2 dan aiTertunda kosong.
}

func TestJawabTertundaTanpaPesanTidakJalan(t *testing.T) {
	// jawabTertunda pada chat tanpa pesan tertunda tidak memanggil API.
}
```

Kunci = `b.store.orangDariJID(chat)`. Semua akses ke `b.aiTertunda`/`b.aiBoleh` di uji dibungkus `b.aiMu.Lock()/Unlock()`.

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run (di `go/`): `go test ./mobile -run 'TestMungkinBalasAIMenunda|TestJawabTertunda' -v`
Expected: FAIL — `aiTertunda`/`jawabTertunda` belum ada.

- [ ] **Step 3: Ganti field `Bridge`**

```go
	aiJalan    map[string]bool
	aiBoleh    map[string]time.Time // balasan berikutnya boleh mulai sejak kapan
	aiTertunda map[string]Pesan      // pesan yang menunggu giliran
	aiJumlah   map[string]int
	aiHari     string
```

`aiBoleh` disimpan sebagai **batas waktu**, bukan waktu balasan terakhir: dengan begitu jeda diacak sekali per balasan, tidak diacak ulang di setiap pemeriksaan (dulu pesan bisa tertahan lebih lama dari rentang yang dimaksud).

- [ ] **Step 4: Ubah `mungkinBalasAI`**

Inisialisasi ikut mengisi `aiBoleh` dan `aiTertunda`. Ganti dua `return` pembuang pesan:

```go
	// Pesan yang datang saat asisten masih menjawab atau masih jeda
	// TIDAK dibuang: disimpan tertunda dan dijawab setelahnya. Dulu
	// pesannya hilang, sehingga asisten diam saat lawan bicara cepat.
	if b.aiJalan[kunci] {
		b.aiTertunda[kunci] = p
		b.aiMu.Unlock()
		return
	}
	if tunggu := time.Until(b.aiBoleh[kunci]); tunggu > 0 {
		b.aiTertunda[kunci] = p
		b.aiMu.Unlock()
		time.AfterFunc(tunggu, func() { b.jawabTertunda(chat, kunci) })
		return
	}
```

Saat memulai balasan: `b.aiBoleh[kunci] = time.Now().Add(jedaAcakAI(jedaMinAI, jedaMaksAI))`.

Di `defer` goroutine, sesudah `delete(b.aiJalan, kunci)`:

```go
			b.aiMu.Lock()
			_, ada := b.aiTertunda[kunci]
			b.aiMu.Unlock()
			if ada {
				b.jawabTertunda(chat, kunci)
			}
```

(Jalur ini masuk ke cabang "masih jeda", yang menyimpan ulang pesan dan memasang `time.AfterFunc` sesuai sisa jeda — tidak ada rekursi tanpa henti karena `aiBoleh` tidak diubah lagi.)

`jawabTertunda` mengambil-dan-mengosongkan:

```go
// jawabTertunda mengambil pesan yang tertunda lalu mencoba menjawabnya
// lagi. Pesan tidak pernah dibuang, hanya ditunda.
func (b *Bridge) jawabTertunda(chat, kunci string)
```

- [ ] **Step 5: Jalankan seluruh uji Go**

Run (di `go/`): `go vet ./...` lalu `go test -race ./...` (pakai `-race` karena uji ini menyentuh peta dari dua goroutine)
Expected: PASS, tanpa laporan data race.

- [ ] **Step 6: Commit**

```bash
git add go/mobile/bridge.go go/mobile/balasan_ai.go go/mobile/balasan_ai_test.go
git commit -m "perbaiki: pesan saat jeda AI ditunda, bukan dibuang, jadi asisten tidak diam lagi"
git push origin main
```

---

### Task 4: Stiker bersuara — berkas audio damping ikut dikirim

**Files:**
- Modify: `go/mobile/kirim.go:483-500` (deteksi sebelum unggah) dan `:623-634` (cabang `stiker`)
- Test: `go/mobile/kirim_lokal_test.go` (atau berkas uji baru `stiker_suara_test.go`)

**Interfaces:**
- Produces: `var ekstensiSuaraStiker []string`; `func suaraDamping(berkas string) string`.
- Consumes: `mimeDari` (`kirim.go:1103` — sudah mengenal `.ogg/.opus/.m4a/.mp3/.aac/.wav`), `whatsmeow.MediaAudio`, `waE2E.StickerMessage_AudioMessage{AudioMessage: *waE2E.AudioMessage}`.

- [ ] **Step 1: Tulis uji yang gagal**

```go
func TestSuaraDampingMenemukanBerkasAudio(t *testing.T) {
	// dir dengan "abc.webp" + "abc.ogg" -> suaraDamping(abc.webp) == abc.ogg
}

func TestSuaraDampingHanyaEkstensiAudio(t *testing.T) {
	// dir dengan "abc.webp" + "abc.mp4" saja -> ""
	// dir dengan "abc.webm" + "abc.m4a" -> abc.m4a
}

func TestSuaraDampingTanpaBerkasDamping(t *testing.T) {
	// hanya "abc.webp" -> ""
}
```

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run (di `go/`): `go test ./mobile -run TestSuaraDamping -v`
Expected: FAIL — `suaraDamping` belum ada.

- [ ] **Step 3: Implementasi helper**

```go
// ekstensiSuaraStiker adalah ekstensi berkas audio yang boleh menemani
// stiker bersuara di folder stiker. `.mp4`/`.webm` sengaja tidak ikut:
// keduanya stiker bergerak, bukan suara.
var ekstensiSuaraStiker = []string{".ogg", ".opus", ".m4a", ".mp3", ".aac", ".wav", ".amr"}

// suaraDamping mencari berkas audio dengan nama dasar sama di folder
// yang sama. Kosong berarti stiker ini tidak bersuara.
func suaraDamping(berkas string) string
```

Implementasi: `dasar := strings.TrimSuffix(berkas, filepath.Ext(berkas))`, lalu `os.Stat` untuk tiap ekstensi.

- [ ] **Step 4: Lampirkan audio di cabang `stiker`**

Sesudah `up, err := c.Upload(...)` dan sebelum `switch`, siapkan audio:

```go
	// Stiker bersuara: berkas damping audio di folder stiker ikut
	// diunggah sebagai media audio, lalu ditempel ke StickerMessage.
	// Gagal mengunggah audio TIDAK menggagalkan stiker — lebih baik
	// stiker diam terkirim daripada tidak terkirim sama sekali.
	var suaraStiker *waE2E.AudioMessage
	if jenis == "stiker" {
		if jalur := suaraDamping(berkas); jalur != "" {
			// isi suaraStiker dari c.Upload(ctx, data, whatsmeow.MediaAudio)
			// dengan PTT: proto.Bool(false) dan Mimetype: mimeDari("audio", jalur)
		}
	}
```

Lalu cabang `stiker` menjadi dua langkah (bukan satu literal) supaya oneof hanya terpasang bila ada audio:

```go
	case "stiker":
		st := &waE2E.StickerMessage{ /* field yang sudah ada, tanpa diubah */ }
		if suaraStiker != nil {
			st.Audio = &waE2E.StickerMessage_AudioMessage{AudioMessage: suaraStiker}
		}
		msg = &waE2E.Message{StickerMessage: st}
```

- [ ] **Step 5: Jalankan seluruh uji Go**

Run (di `go/`): `go vet ./...` lalu `go test ./...`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add go/mobile/kirim.go go/mobile/stiker_suara_test.go
git commit -m "fitur: stiker bersuara mengirim audionya lewat StickerMessage.Audio"
git push origin main
```

---

### Task 5: Saklar AI memuat seluruh kontak + kotak cari

**Files:**
- Modify: `android/app/src/main/kotlin/com/whatspett/ui/main/LembarAI.kt:54-165`
- Modify: `android/app/src/main/kotlin/com/whatspett/ui/main/MainScreen.kt:3011-3020` (pemanggil)

**Interfaces:**
- Consumes: `com.whatspett.bridge.Kontak` (`jid`, `nama`), `judulChat(jid, nama, nomor)` dan `nomorRapi(jid)` dari `Pembantu.kt` (`internal`, satu paket), `IsianAI` (privat, satu berkas).
- Produces: `DialogAsistenAI(..., kontak: List<Kontak> = emptyList(), chats: List<Chat> = emptyList(), ...)` — nama parameter lama tidak berubah supaya pemanggil lain tidak perlu disentuh.

- [ ] **Step 1: Tambah parameter `kontak`**

Sisipkan `kontak: List<Kontak> = emptyList(),` sebelum `chats` pada `DialogAsistenAI`, dan `import com.whatspett.bridge.Kontak`.

- [ ] **Step 2: Gabungkan daftar dan saring dengan kotak cari**

Di dalam komposabel, sebelum `AlertDialog`:

```kotlin
    var cari by remember { mutableStateOf("") }
    // Saklar disimpan per JID bentuk apa pun (nomor/LID/grup). Daftar
    // digabung dari seluruh kontak + chat yang bukan kontak, dibuang
    // duplikatnya, lalu diurutkan menurut nama.
    val baris = remember(kontak, chats) {
        val dariKontak = kontak
            .filter { !it.jid.endsWith("@broadcast") }
            .map { it.jid to judulChat(it.jid, it.nama, nomorRapi(it.jid)) }
        val dariChat = chats
            .filter { it.jid != "status@broadcast" && !it.jid.endsWith("@broadcast") }
            .map { it.jid to judulChat(it.jid, it.nama, it.nomor) }
        (dariKontak + dariChat).distinctBy { it.first }.sortedBy { it.second.lowercase() }
    }
    val tampil = baris.filter {
        val q = cari.trim()
        q.isEmpty() || it.second.contains(q, ignoreCase = true) || nomorRapi(it.first).contains(q)
    }
```

- [ ] **Step 3: Ganti isi daftar**

Ganti `if (chats.isEmpty())` → `if (baris.isEmpty())`, dan `chats.forEach { c -> ... judulChat(c.jid, c.nama, c.nomor) ... c.jid in balasOtomatis ... }` → `tampil.forEach { (jid, judul) -> ... jid ... }`. Kotak cari diletakkan di atas daftar:

```kotlin
                IsianAI("Cari kontak", cari, "nama atau nomor") { cari = it }
                Spacer(Modifier.height(8.dp))
```

Teks bantuan "Belum ada chat. Buka daftar chat dulu..." diganti "Belum ada kontak maupun chat yang bisa dijawab." karena sumbernya sekarang bukan hanya chat.

- [ ] **Step 4: Kirim kontak dari pemanggil**

`MainScreen.kt`:

```kotlin
            kontak = k.kontak,
            chats = k.chats.filter { it.jid != "status@broadcast" && !it.jid.endsWith("@broadcast") },
```

- [ ] **Step 5: Kompilasi + uji unit Android**

Run (di `android/`): `.\gradlew.bat :app:testDebugUnitTest`
Expected: BUILD SUCCESSFUL.

- [ ] **Step 6: Commit**

```bash
git add android/app/src/main/kotlin/com/whatspett/ui/main/LembarAI.kt android/app/src/main/kotlin/com/whatspett/ui/main/MainScreen.kt
git commit -m "fitur: saklar asisten AI memuat seluruh kontak dan bisa dicari"
git push origin main
```

---

### Task 6: Menyimpan stiker bersuara ikut menyimpan audionya

**Files:**
- Modify: `android/app/src/main/kotlin/com/whatspett/ui/main/MainScreen.kt:4916-4920` (`segarkanStiker`), `:5162-5179` (`simpanStiker`), `:5950-5977` (dua pemanggil)

**Interfaces:**
- Consumes: `Whatspett.unduhSuaraStiker(jid, id): String` (jalur penuh, atau `""`), field `Pesan.audioMime` dan `Pesan.audioStiker` (sudah berupa jalur penuh setelah dipetakan), `skop` (`MainScreen.kt:4935`).
- Produces: `suspend fun simpanStiker(p: Pesan): String?` — perilaku dan nilai balik tidak berubah, hanya menjadi `suspend` dan ikut menyalin audio.

- [ ] **Step 1: `simpanStiker` menyalin audio damping**

```kotlin
    /**
     * Menyalin berkas stiker ke folder stiker lokal supaya bisa
     * dipakai lagi. Kalau stikernya bersuara, audionya disalin sebagai
     * berkas damping bernama dasar sama — tanpa ini stiker yang
     * disimpan kembali menjadi stiker diam.
     */
    suspend fun simpanStiker(p: Pesan): String? {
        val src = File(p.mediaBerkas)
        if (!src.exists()) return null
        return runCatching {
            val dir = File(ctx.filesDir, "stiker").apply { mkdirs() }
            val nama = p.id + "." + src.extension.ifEmpty { "webp" }
            src.copyTo(File(dir, nama), overwrite = true)
            if (p.audioMime.isNotEmpty()) {
                val jalur = p.audioStiker.ifEmpty { Whatspett.unduhSuaraStiker(p.chatJid, p.id) }
                val audio = File(jalur)
                if (jalur.isNotEmpty() && audio.exists() && audio.length() > 0) {
                    audio.copyTo(File(dir, p.id + "." + audio.extension.ifEmpty { "ogg" }), overwrite = true)
                }
            }
            nama
        }.getOrNull()
    }
```

- [ ] **Step 2: `segarkanStiker` hanya mendaftar berkas gambar**

```kotlin
        stikerTersimpan = runCatching {
            File(ctx.filesDir, "stiker").listFiles()
                ?.filter { it.length() > 0 && it.extension.lowercase() in setOf("webp", "webm", "mp4") }
                ?: emptyList()
        }.getOrDefault(emptyList())
```

- [ ] **Step 3: Bungkus dua pemanggil dengan `skop.launch`**

```kotlin
            onTambahPaket = {
                stikerMenu = null
                skop.launch {
                    if (simpanStiker(p) != null) {
                        segarkanStiker()
                        android.widget.Toast.makeText(
                            ctx, "Stiker ditambahkan.", android.widget.Toast.LENGTH_SHORT,
                        ).show()
                    }
                }
            },
            onFavorit = { mau ->
                stikerMenu = null
                skop.launch {
                    val nama = simpanStiker(p)
                    if (nama != null) {
                        simpanFavorit(if (mau) stikerFavorit + nama else stikerFavorit - nama)
                        segarkanStiker()
                    }
                }
            },
```

- [ ] **Step 4: Kompilasi + uji unit Android**

Run (di `android/`): `.\gradlew.bat :app:testDebugUnitTest`
Expected: BUILD SUCCESSFUL.

- [ ] **Step 5: Commit**

```bash
git add android/app/src/main/kotlin/com/whatspett/ui/main/MainScreen.kt
git commit -m "perbaiki: stiker bersuara yang disimpan tetap membawa audionya"
git push origin main
```

---

### Task 7: Bangun APK, pasang di HP, uji tangan

**Files:**
- Tidak ada berkas sumber baru; perbaikan hanya bila uji tangan menemukan cacat (kembali ke task pemiliknya).

**Interfaces:**
- Consumes: seluruh hasil Task 1–6.

- [ ] **Step 1: Bangun semua (Go → aar → APK)**

Run: `. 'alat\env.ps1'; .\alat\bangun-semua.ps1`
Expected: APK baru terbentuk tanpa galat.

- [ ] **Step 2: Pasang di HP**

Run: `. 'D:\Project\perkakas\env.ps1'; adb devices` lalu `.\alat\pasang-apk.ps1`
Expected: perangkat `10DD380CY60004X` (V2237) terpasang.

- [ ] **Step 3: Uji konteks 30 menit (D2)**

Kirim pesan dari lawan bicara, tunggu >30 menit, kirim lagi. Balasan asisten tidak boleh menyambung isi obrolan lama.

- [ ] **Step 4: Uji pembatalan (D3) dan pesan cepat (D4)**

a) Kirim pesan, lalu balas sendiri sebelum balasan asisten masuk → tidak ada balasan asisten sesudahnya.
b) Kirim 3 pesan beruntun → asisten menjawab sekali, ke pesan terbaru.

- [ ] **Step 5: Uji daftar saklar (D5)**

Setelan → Asisten AI: daftar memuat kontak yang **belum pernah** chat, kotak cari menyaring menurut nama dan nomor, satu kontak yang juga punya baris chat hanya muncul sekali.

- [ ] **Step 6: Uji stiker bersuara (D6)**

Simpan stiker bersuara milik orang lain, lalu kirim ulang dari panel stiker ke klien WhatsApp resmi. Penerima harus mendengar suaranya. Bila klien resmi tetap menampilkannya diam, catat hasilnya dan periksa isi `AudioMessage` (Mimetype, FileLength, MediaKey) sebelum menyimpulkan.

- [ ] **Step 7: Catat hasil uji**

Tambahkan bagian "Hasil uji tangan" berisi tanggal, perangkat, dan hasil enam poin di atas ke berkas spec, lalu:

```bash
git add docs/superpowers/specs/2026-12-13-balasan-ai-dan-stiker-bersuara-design.md
git commit -m "uji: hasil uji tangan balasan AI dan stiker bersuara di V2237"
git push origin main
```

---

### Task 8: Perkenalan asisten setelah 30 menit mengendap (Revisi 2)

**Files:**
- Modify: `go/mobile/balasan_ai.go` (konstanta sekitar baris 52-56; aturan no. 1 di `promptAI`, sekitar baris 514-517)
- Test: `go/mobile/balasan_ai_test.go` (satu uji baru, dua sub-uji)

**Interfaces:**
- Consumes: `adaBalasanSayaSejak(jid string, sejak int64)` (Task 1), `konteksJedaAI`, batas waktu `batas` yang sudah dihitung `promptAI` untuk konteks, `sekar()`.
- Produces: tidak ada tanda tangan fungsi baru. Konstanta `jedaPernahBalasAI` **dihapus**; jendela "sudah pernah dibalas" memakai `batas` (30 menit).

- [ ] **Step 1: Tulis uji baru yang gagal**

Di `go/mobile/balasan_ai_test.go`:

```go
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
```

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run (di `go/`): `go test ./mobile -run TestPromptAIPerkenalanAsistenMenurutJendela30Menit -v`
Expected: FAIL pada sub-uji "31 menit lalu" — `prompt menganggap percakapan sudah dibalas` (jendela lama 24 jam masih menghitung pesan 31 menit lalu).

- [ ] **Step 3: Hapus `jedaPernahBalasAI`, pakai batas 30 menit**

Di `go/mobile/balasan_ai.go`, hapus deklarasi konstanta `jedaPernahBalasAI` beserta komentarnya, lalu di `promptAI` ganti:

```go
sudah, err := b.store.adaBalasanSayaSejak(chat, time.Now().Add(-jedaPernahBalasAI).UnixMilli())
```

menjadi (memakai `batas` yang sudah dihitung di atasnya untuk saringan konteks):

```go
sudah, err := b.store.adaBalasanSayaSejak(chat, batas)
```

Tambahkan komentar satu baris: jendelanya sengaja sama dengan jendela konteks supaya asisten memperkenalkan diri lagi setelah obrolan mengendap.

- [ ] **Step 4: Pertegas aturan no. 1**

Di `go/mobile/balasan_ai.go`, ganti teks kasus `false` pada aturan no. 1 (susunan `map[bool]string`) menjadi:

```go
false: "Ini balasan pertama setelah percakapan mengendap. WAJIB buka balasanmu dengan memperkenalkan diri sebagai asisten: sebut terus terang bahwa kamu asisten AI milik " + namaSaya + ", bahwa kamu yang menjawab karena " + namaSaya + " sedang " + s.Status + ", dan bahwa kamu BUKAN " + namaSaya + ". Apa pun isi pesan yang masuk, perkenalan itu tetap harus ada; sesudah itu baru tanggapi pesannya.",
```

Kasus `true` tidak diubah.

- [ ] **Step 5: Jalankan uji, pastikan lulus**

Run (di `go/`): `go test ./mobile -run TestPromptAI -v`
Expected: PASS untuk seluruh uji `TestPromptAI*`, termasuk `TestPromptAITidakMengulangPerkenalan` (pesan pemilik 4 detik lalu masih di dalam 30 menit).

- [ ] **Step 6: Seluruh uji Go + vet**

Run (di `go/`): `go vet ./...` lalu `go test ./...`
Expected: tidak ada keluaran vet; `ok whatspett/mobile`.

- [ ] **Step 7: Commit**

```bash
git add go/mobile/balasan_ai.go go/mobile/balasan_ai_test.go
git commit -m "perbaiki: asisten memperkenalkan diri lagi setelah obrolan mengendap 30 menit"
git push origin main
```

---

### Task 9: Bangun ulang APK dan uji tangan Revisi 2

**Files:**
- Tidak ada berkas sumber; hasil uji tangan ditulis ke spec.

- [ ] **Step 1: Bangun semua Go → aar → APK**

Run: `. 'alat\env.ps1'; .\alat\bangun-semua.ps1`
Expected: `OK: ...\WhatsPett.apk (… MB)` (bila skrip berhenti tepat setelah Gradle karena peringatan stderr, jalankan `.\alat\build-apk.ps1` di proses PowerShell sendiri).

- [ ] **Step 2: Pasang di HP**

Run: `. 'D:\Project\perkakas\env.ps1'; adb devices` lalu `adb install -r 'android\app\build\outputs\apk\release\app-release.apk'`
Expected: `Success`, dan `dumpsys package com.whatspett.app` menunjukkan `lastUpdateTime` baru.

- [ ] **Step 3: Uji perkenalan di HP**

Dari akun WhatsApp lain: kirim pesan apa pun (bahkan cuma "oi") ke chat yang saklar AI-nya menyala, setelah tidak ada obrolan ≥30 menit. Expected: balasan pertama membuka dengan perkenalan sebagai asisten, bukan balasan seolah-olah pemilik. Kirim lagi di bawah 30 menit → tidak ada perkenalan ulang.

- [ ] **Step 4: Catat hasil**

Tulis bagian "Hasil uji tangan" (tanggal, perangkat, hasil tiap poin) ke spec, lalu commit + `git push origin main`.

---

### Task 10: Percepat jeda balasan (Revisi 3)

**Files:**
- Modify: `go/mobile/balasan_ai.go` (konstanta `jedaMinAI`/`jedaMaksAI` sekitar baris 38-39; `jedaMengetikAI` sekitar baris 455-463)
- Test: `go/mobile/balasan_ai_test.go` (`TestJedaAIMeniruManusia`)

**Interfaces:**
- Consumes: `jedaAcakAI(min, maks)`, `jedaMengetikAI(teks string) time.Duration`, pemakaian `jedaMinAI`/`jedaMaksAI` di `mungkinBalasAI`.
- Produces: tidak ada tanda tangan baru; hanya nilainya yang berubah.

- [ ] **Step 1: Ubah batas uji jadi merah**

Di `TestJedaAIMeniruManusia`: batas jeda mengetik 5..45 dtk → 3..15 dtk, dan tambah pemeriksaan `jedaMinAI < 3*time.Second || jedaMaksAI > 30*time.Second` → gagal.

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run (di `go/`): `go test ./mobile -run TestJedaAIMeniruManusia -v`
Expected: FAIL — `jeda mengetik untuk 600 karakter = 45s, di luar 3..15 dtk`.

- [ ] **Step 3: Percepat tetapannya**

`jedaMinAI = 8 * time.Second`, `jedaMaksAI = 25 * time.Second`. Di `jedaMengetikAI`: `jedaAcakAI(3*time.Second, 6*time.Second) + len*60*time.Millisecond`, potong `15 * time.Second`.

- [ ] **Step 4: Uji lulus, vet, seluruh suite**

Run (di `go/`): `go test ./mobile -run TestJedaAIMeniruManusia -v` lalu `go vet ./...` lalu `go test ./...`
Expected: PASS; vet tanpa keluaran; `ok whatspett/mobile`.

- [ ] **Step 5: Commit**

```bash
git add go/mobile/balasan_ai.go go/mobile/balasan_ai_test.go docs/superpowers/specs/2026-12-13-balasan-ai-dan-stiker-bersuara-design.md docs/superpowers/plans/2026-12-13-balasan-ai-dan-stiker-bersuara.md
git commit -m "perbaiki: percepat jeda balasan AI"
git push origin main
```

- [ ] **Step 6: Bangun ulang + pasang APK, lalu uji tangan**

Sama seperti Task 9 langkah 1-2; hasilnya dicatat bersama hasil uji tangan lain.

---