// =========================================================
//  WhatsPett — QR live untuk laptop
//
//  Aplikasi ini jalan di HP, jadi QR-nya normalnya hanya
//  terlihat di layar HP. Kalau WhatsApp utama ada di HP yang
//  SAMA, HP tidak bisa memindai layarnya sendiri.
//
//  Karena itu bridge menyalakan server HTTP kecil di
//  127.0.0.1:8770. Laptop menyambungnya lewat:
//
//      adb forward tcp:8770 tcp:8770
//      buka http://localhost:8770
//
//  Halaman itu menampilkan QR TERKINI (WhatsApp memutar kode
//  tiap ±20 detik) dan status tautan, tanpa perlu aplikasi lain.
// =========================================================

package mobile

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"
)

const alamatQR = "127.0.0.1:8770"

func (b *Bridge) mulaiServerQR() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", b.handleHalaman)
	mux.HandleFunc("/qr.png", b.handleQR)
	mux.HandleFunc("/status", b.handleStatus)
	mux.HandleFunc("/tautkan", b.handleTautkan)
	mux.HandleFunc("/transplant", b.handleTransplant)
	mux.HandleFunc("/riwayat", b.handleMintaRiwayat)
	mux.HandleFunc("/diagnosa", b.handleDiagnosa)

	// Endpoint fitur baru (lihat api.go).
	b.daftarkanAPI(mux)

	// Semua rute wajib membawa token (lihat token.go): loopback
	// bisa dihubungi aplikasi lain di perangkat yang sama.
	if b.tokenServer() == "" {
		b.catatGalat("server lokal tidak dinyalakan: token gagal dibuat")
		return
	}

	// Batas waktu wajib: tanpa ini satu klien loopback (aplikasi lain
	// di perangkat yang sama) yang membuka soket lalu diam menahan
	// koneksi dan goroutine-nya tanpa batas. Token baru diperiksa di
	// dalam handler, jadi header pun harus dibatasi.
	srv := &http.Server{
		Addr:              alamatQR,
		Handler:           b.jagaToken(mux),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	b.server = srv
	go func() {
		// Port bisa dipakai proses lain; dulu galat ini hilang tanpa
		// jejak sehingga halaman lokal tampak "mati" tanpa sebab.
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			b.catatGalat("server lokal gagal: " + err.Error())
		}
	}()
}

func (b *Bridge) handleHalaman(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(halamanQR))
}

func (b *Bridge) handleQR(w http.ResponseWriter, _ *http.Request) {
	b.qrMu.Lock()
	kode := b.qrTerbaru
	png := b.qrPNG
	codeCache := b.qrPNGCode
	b.qrMu.Unlock()

	if kode == "" {
		http.Error(w, "belum ada QR", http.StatusNotFound)
		return
	}

	if png == nil || codeCache != kode {
		data, err := qrcode.Encode(kode, qrcode.Medium, 512)
		if err != nil {
			http.Error(w, "gagal menggambar QR", http.StatusInternalServerError)
			return
		}
		png = data
		b.qrMu.Lock()
		b.qrPNG = data
		b.qrPNGCode = kode
		b.qrMu.Unlock()
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(png)
}

func (b *Bridge) handleStatus(w http.ResponseWriter, _ *http.Request) {
	b.qrMu.Lock()
	galat := b.qrGalat
	passkey := b.passkey
	adaQR := b.qrTerbaru != ""
	// Field terakhir QR = companion_platform_id (harus "1").
	// Petunjuk paling cepat kalau identitas salah lagi.
	qrPlatform := ""
	if i := strings.LastIndexByte(b.qrTerbaru, ','); i >= 0 {
		qrPlatform = b.qrTerbaru[i+1:]
	}
	b.qrMu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{
		// "tertaut" HARUS berarti "punya sesi DAN sedang terhubung".
		// LoggedIn() saja tidak cukup: setelah 516, Store.ID sudah
		// terisi dari pair-success padahal server menolak sesinya
		// (401). Halaman lalu berbohong "Tertaut" dan pengguna
		// mengira berhasil, lalu memindai lagi — tiap percobaan
		// menambah hitungan di akun yang sedang ditolak.
		"tertaut":      b.LoggedIn() && b.Connected(),
		"tersambung":   b.Connected(),
		"saya":         b.MyJID(),
		"galat":        galat,
		"butuhPasskey": passkey != "",
		"adaQR":        adaQR,
		"qrPlatform":   qrPlatform,
		"platform":     b.platform(),
		"catatan":      b.ambilCatatan(),
	})
}

// handleTautkan melayani permintaan kode taut (link code).
//
//	POST /tautkan  nomor=628xxxxxxxxxx
//
// Balasannya JSON: {"kode":"ABCD-EFGH"} atau {"galat":"..."}.
func (b *Bridge) handleTautkan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "pakai POST", http.StatusMethodNotAllowed)
		return
	}

	nomor := strings.TrimSpace(r.FormValue("nomor"))
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	if nomor == "" {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"galat": "nomor kosong — isi nomor WhatsApp (contoh: 628123456789)",
		})
		return
	}

	kode, err := b.PairPhone(nomor)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"galat": pesanGalat(err)})
		return
	}

	_ = json.NewEncoder(w).Encode(map[string]string{"kode": kode})
}

// handleMintaRiwayat meminta HP primer mengirim riwayat percakapan.
//
//	POST /riwayat   chat=<jid>&jumlah=50
//
// `chat` boleh kosong: yang dipakai percakapan terbaru. Ini untuk
// sesi hasil transplant, di mana server sering tidak mengirim
// riwayat sendiri karena perangkat dianggap sudah pernah menerima.
func (b *Bridge) handleMintaRiwayat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "pakai POST", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	chat := strings.TrimSpace(r.FormValue("chat"))
	jumlah, _ := strconv.ParseInt(strings.TrimSpace(r.FormValue("jumlah")), 10, 64)

	if err := b.MintaRiwayat(chat, jumlah); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"galat": pesanGalat(err)})
		return
	}

	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":      true,
		"catatan": "permintaan terkirim — HP primer akan mengunggah potongan riwayat; pantau /diagnosa",
	})
}

// handleDiagnosa melaporkan apakah sesi hasil transplant benar-benar
// HIDUP: bukan cuma "tersambung", tapi sudah menerima data dari server.
//
//	GET /diagnosa
//
// Berguna setelah transplant: sambungan bisa terlihat sehat padahal
// server belum mengirim apa pun.
func (b *Bridge) handleDiagnosa(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	chat, errChat := b.store.daftarChat()

	hasil := map[string]any{
		"tertaut":    b.LoggedIn() && b.Connected(),
		"tersambung": b.Connected(),
		"saya":       b.MyJID(),
		"platform":   b.platform(),
		"jumlahChat": len(chat),
	}
	if errChat != nil {
		hasil["galatChat"] = pesanGalat(errChat)
	}
	if n, err := b.store.jumlahPesan(); err == nil {
		hasil["jumlahPesan"] = n
	}

	// Keadaan berkas basis data APA ADANYA. Tanpa ini, "tabel kosong"
	// dan "berkas tidak ditemukan" sama-sama terlihat sebagai angka 0,
	// dan kejadian 29 Nov 2026 (data dihapus lewat Setelan Android)
	// tidak bisa dibedakan dari bug aplikasi.
	hasil["basisData"] = b.infoBasisData()

	// Hitungan fitur baru: memastikan migrasi kolom/tabel benar-
	// benar jalan di perangkat, bukan hanya di laptop.
	hasil["jumlahKontak"] = b.store.hitungBaris("kontak")
	hasil["jumlahPoll"] = b.store.hitungBaris("poll")
	hasil["jumlahPollSuara"] = b.store.hitungBaris("poll_vote")
	hasil["jumlahAnggotaGrup"] = b.store.hitungBaris("anggota_grup")
	hasil["jumlahReaksi"] = b.store.hitungBaris("reaksi")
	// Pasangan LID↔nomor yang sudah diketahui. Kalau angkanya naik
	// sementara jumlahChat turun, penggabungan chat satu orang
	// bekerja: dua baris menjadi satu.
	hasil["jumlahPasangan"] = b.store.hitungBaris("pasangan_jid")
	if n, err := b.store.jumlahBelumDibaca(); err == nil {
		hasil["belumDibaca"] = n
	}

	// Beberapa pesan terbaru + tertua: bukti isinya benar, bukan
	// sekadar jumlah baris.
	if len(chat) > 0 {
		if ps, err := b.store.ambilPesan(chat[0].JID, 5); err == nil && len(ps) > 0 {
			cuplikan := make([]map[string]any, 0, len(ps))
			for _, p := range ps {
				cuplikan = append(cuplikan, map[string]any{
					"id":          p.ID,
					"waktu":       p.Waktu,
					"jenis":       p.Jenis,
					"teks":        potong(p.Teks, 60),
					"dariSaya":    p.DariSaya,
					"sekaliLihat": p.SekaliLihat,
				})
			}
			hasil["pesanTerakhir"] = cuplikan
		}
		if p, ada := b.store.pesanTertua(chat[0].JID); ada {
			hasil["pesanTertua"] = map[string]any{
				"id":    p.ID,
				"waktu": p.Waktu,
				"jenis": p.Jenis,
				"teks":  potong(p.Teks, 60),
			}
		}
	}

	// Contoh chat teratas + jumlah pesannya: bukti sinkronisasi
	// benar-benar mengirim isi, bukan hanya status.
	if len(chat) > 0 {
		contoh := chat[0]
		hasil["chatTeratas"] = map[string]any{
			"jid":      contoh.JID,
			"nama":     contoh.Nama,
			"terakhir": contoh.Terakhir,
			"waktu":    contoh.Waktu,
		}
		if pesan, err := b.store.ambilPesan(contoh.JID, 1); err == nil {
			hasil["pesanTeratas"] = len(pesan)
		}
	}

	_ = json.NewEncoder(w).Encode(hasil)
}

//	POST /transplant   (body: JSON hasil ekstraksi dari browser)
//
// Balasannya JSON: {"ok":true,"saya":"..."} atau {"galat":"..."}.
//
// Ini jalur untuk akun yang ditolak saat menautkan (516): sesi
// diambil dari WhatsApp Web resmi yang sudah berhasil, bukan
// diminta ulang ke server.
func (b *Bridge) handleTransplant(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(map[string]string{"galat": "pakai POST"})
		return
	}

	// Terima dua bentuk: JSON mentah di body, atau field `sesi`
	// (supaya bisa dikirim dari form).
	var mentah string
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		badan := make([]byte, 0, 8192)
		buf := make([]byte, 4096)
		for {
			n, err := r.Body.Read(buf)
			if n > 0 {
				badan = append(badan, buf[:n]...)
			}
			if err != nil {
				break
			}
			if len(badan) > 1<<20 {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]string{"galat": "berkas sesi terlalu besar"})
				return
			}
		}
		mentah = string(badan)
	} else {
		mentah = r.FormValue("sesi")
	}

	mentah = strings.TrimSpace(mentah)
	if mentah == "" {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"galat": "sesi kosong — tempel isi wa-session.json",
		})
		return
	}

	if err := b.TransplantSesi(mentah, -1); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"galat": pesanGalat(err)})
		return
	}

	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":   true,
		"saya": b.MyJID(),
	})
}

const halamanQR = `<!doctype html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>WhatsPett — QR</title>
<style>
  :root { color-scheme: dark; }
  body {
    margin: 0; min-height: 100vh; display: flex; flex-direction: column;
    align-items: center; justify-content: center; gap: 14px;
    background: #0b141a; color: #e9edef;
    font-family: system-ui, -apple-system, "Segoe UI", sans-serif;
  }
  h1 { margin: 0; font-size: 22px; color: #00a884; letter-spacing: .3px; }
  #status { font-size: 14px; color: #8696a0; min-height: 20px; }
  #qr {
    width: 320px; height: 320px; background: #fff; padding: 12px;
    border-radius: 14px; box-shadow: 0 8px 30px rgba(0,0,0,.5);
  }
  #qr.sembunyi { display: none; }
  #petunjuk {
    max-width: 360px; text-align: center; font-size: 13px;
    line-height: 1.5; color: #8696a0;
  }
  #tertaut { display: none; text-align: center; }
  #tertaut b { color: #00a884; font-size: 18px; }
  #galat {
    display: none; max-width: 380px; text-align: center; font-size: 13px;
    line-height: 1.5; color: #f0b6b6; background: #3b1d1d;
    border: 1px solid #6b3030; border-radius: 10px; padding: 10px 14px;
  }
  #galat b { color: #ff8f8f; }
  #kodeTaut {
    display: none; max-width: 380px; width: 100%; box-sizing: border-box;
    text-align: center; background: #111b21; border: 1px solid #223237;
    border-radius: 10px; padding: 12px 14px;
  }
  #kodeTaut label { display: block; font-size: 12px; color: #8696a0; margin-bottom: 8px; }
  #kodeTaut input {
    width: 100%; box-sizing: border-box; padding: 9px 11px; font-size: 15px;
    border-radius: 8px; border: 1px solid #2a3942; background: #202c33;
    color: #e9edef; margin-bottom: 8px;
  }
  #kodeTaut button {
    width: 100%; padding: 9px 11px; font-size: 14px; font-weight: 600;
    border-radius: 8px; border: 0; background: #00a884; color: #0b141a;
    cursor: pointer;
  }
  #kodeTaut button:disabled { opacity: .55; cursor: default; }
  #hasilKode {
    display: none; margin-top: 10px; font-size: 22px; font-weight: 700;
    letter-spacing: 2px; color: #00a884; word-break: break-all;
  }
  #galatKode {
    display: none; margin-top: 8px; font-size: 12px; line-height: 1.5;
    color: #f0b6b6;
  }
  #transplant {
    display: none; max-width: 380px; width: 100%; box-sizing: border-box;
    text-align: left; background: #111b21; border: 1px solid #2a3942;
    border-radius: 10px; padding: 12px 14px;
  }
  #transplant label { display: block; font-size: 12px; color: #8696a0; margin-bottom: 6px; }
  #transplant .ket { font-size: 12px; line-height: 1.55; color: #8696a0; }
  #transplant input[type=file] {
    width: 100%; box-sizing: border-box; font-size: 12px; color: #e9edef;
    margin: 8px 0; padding: 7px; border-radius: 8px;
    border: 1px dashed #2a3942; background: #202c33;
  }
  #transplant button {
    width: 100%; padding: 9px 11px; font-size: 14px; font-weight: 600;
    border-radius: 8px; border: 0; background: #00a884; color: #0b141a;
    cursor: pointer;
  }
  #transplant button:disabled { opacity: .55; cursor: default; }
  #hasilTransplant {
    display: none; margin-top: 10px; font-size: 13px; color: #00a884;
    line-height: 1.5; word-break: break-all;
  }
  #galatTransplant {
    display: none; margin-top: 8px; font-size: 12px; line-height: 1.5;
    color: #f0b6b6;
  }
  #riwayat {
    display: none; max-width: 380px; width: 100%; box-sizing: border-box;
    text-align: left; background: #111b21; border: 1px solid #2a3942;
    border-radius: 10px; padding: 12px 14px; margin-top: 14px;
  }
  #riwayat label { display: block; font-size: 12px; color: #8696a0; margin-bottom: 6px; }
  #riwayat .ket { font-size: 12px; line-height: 1.55; color: #8696a0; }
  #riwayat button {
    width: 100%; padding: 9px 11px; font-size: 14px; font-weight: 600;
    border-radius: 8px; border: 0; background: #00a884; color: #0b141a;
    cursor: pointer; margin-top: 8px;
  }
  #riwayat button:disabled { opacity: .55; cursor: default; }
  #hasilRiwayat {
    display: none; margin-top: 10px; font-size: 13px; color: #00a884;
    line-height: 1.5;
  }
  #galatRiwayat {
    display: none; margin-top: 8px; font-size: 12px; line-height: 1.5;
    color: #f0b6b6;
  }
</style>
</head>
<body>
  <h1>WhatsPett</h1>
  <div id="status">memuat…</div>

  <img id="qr" src="/qr.png" alt="QR WhatsApp">

  <div id="tertaut">
    <b>✔ Tertaut</b>
    <div id="nomor" style="font-size:13px;color:#8696a0;margin-top:6px"></div>
  </div>

  <div id="petunjuk">
    WhatsApp → <b>Perangkat tertaut</b> → <b>Tautkan perangkat</b> → pindai QR ini.
    <br>QR berputar otomatis; halaman ini selalu menampilkan yang terbaru.
  </div>

  <div id="galat"></div>

  <div id="kodeTaut">
    <label>Atau tautkan dengan kode — ketik nomor WhatsApp-mu:</label>
    <input id="nomorTaut" type="tel" inputmode="numeric"
           placeholder="628123456789" autocomplete="tel">
    <button id="btnKode">Minta kode taut</button>
    <div id="hasilKode"></div>
    <div id="galatKode"></div>
  </div>

  <div id="transplant">
    <label>Kalau tautan terus ditolak (516): tanam sesi WhatsApp Web</label>
    <div class="ket">
      Jalur ini <b>tidak meminta tautan baru</b> — ia memindahkan sesi yang
      sudah berhasil dibuat WhatsApp Web resmi. Pakai hanya kalau QR dan kode
      taut sudah ditolak server.
    </div>
    <ol class="ket" style="padding-left:18px;margin:8px 0">
      <li>Buka <b>web.whatsapp.com</b> di Chrome, pastikan sudah tertaut.</li>
      <li>F12 &rarr; Console &rarr; tempel isi <b>alat/ambil-sesi-web.js</b>.</li>
      <li>Berkas <b>wa-session.json</b> terunduh. Pilih berkas itu di sini.</li>
    </ol>
    <input id="berkasSesi" type="file" accept="application/json,.json">
    <button id="btnTransplant">Tanam sesi</button>
    <div id="hasilTransplant"></div>
    <div id="galatTransplant"></div>
  </div>

  <div id="riwayat">
    <label>Riwayat lama tidak muncul? Minta ke HP primer</label>
    <div class="ket">
      Setelah sesi ditanam, server sering <b>tidak</b> mengirim riwayat
      sendiri karena perangkat dianggap sudah pernah menerimanya. Tombol ini
      meminta HP primer mengunggah percakapan lama. Pantau
      <b>/diagnosa</b> untuk melihat hasilnya.
    </div>
    <button id="btnRiwayat">Minta riwayat percakapan terbaru</button>
    <div id="hasilRiwayat"></div>
    <div id="galatRiwayat"></div>
  </div>

<script>
const qr = document.getElementById('qr');
const statusEl = document.getElementById('status');
const tertautEl = document.getElementById('tertaut');
const nomorEl = document.getElementById('nomor');
const petunjukEl = document.getElementById('petunjuk');
const galatEl = document.getElementById('galat');
const kodeTautEl = document.getElementById('kodeTaut');
const nomorEl2 = document.getElementById('nomorTaut');
const btnKode = document.getElementById('btnKode');
const hasilKodeEl = document.getElementById('hasilKode');
const galatKodeEl = document.getElementById('galatKode');
const transplantEl = document.getElementById('transplant');
const berkasSesiEl = document.getElementById('berkasSesi');
const btnTransplant = document.getElementById('btnTransplant');
const hasilTransplantEl = document.getElementById('hasilTransplant');
const galatTransplantEl = document.getElementById('galatTransplant');
const riwayatEl = document.getElementById('riwayat');
const btnRiwayat = document.getElementById('btnRiwayat');
const hasilRiwayatEl = document.getElementById('hasilRiwayat');
const galatRiwayatEl = document.getElementById('galatRiwayat');

// Minta HP primer mengunggah riwayat percakapan.
async function mintaRiwayat() {
  hasilRiwayatEl.style.display = 'none';
  galatRiwayatEl.style.display = 'none';
  btnRiwayat.disabled = true;
  btnRiwayat.textContent = 'meminta…';
  try {
    const r = await fetch('/riwayat', {
      method: 'POST',
      headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
      body: 'jumlah=50',
    });
    const j = await r.json();
    if (r.ok && j.ok) {
      hasilRiwayatEl.textContent = j.catatan || 'permintaan terkirim';
      hasilRiwayatEl.style.display = 'block';
      btnRiwayat.textContent = 'Minta lagi';
    } else {
      galatRiwayatEl.textContent = j.galat || 'gagal meminta riwayat';
      galatRiwayatEl.style.display = 'block';
      btnRiwayat.textContent = 'Coba lagi';
    }
  } catch {
    galatRiwayatEl.textContent = 'tidak bisa menghubungi aplikasi';
    galatRiwayatEl.style.display = 'block';
    btnRiwayat.textContent = 'Coba lagi';
  }
  btnRiwayat.disabled = false;
}
btnRiwayat.addEventListener('click', mintaRiwayat);

// Minta kode taut 8 huruf. Kode ini diketik di HP:
// WhatsApp -> Perangkat tertaut -> Tautkan dengan nomor telepon saja.
async function mintaKode() {
  const nomor = (nomorEl2.value || '').replace(/[^0-9]/g, '');
  hasilKodeEl.style.display = 'none';
  galatKodeEl.style.display = 'none';

  if (nomor.length <= 6) {
    galatKodeEl.textContent = 'Nomor terlalu pendek. Pakai format internasional, contoh 628123456789.';
    galatKodeEl.style.display = 'block';
    return;
  }

  btnKode.disabled = true;
  btnKode.textContent = 'meminta…';
  try {
    const r = await fetch('/tautkan', {
      method: 'POST',
      headers: { 'content-type': 'application/x-www-form-urlencoded' },
      body: 'nomor=' + encodeURIComponent(nomor)
    });
    const j = await r.json();
    if (j.kode) {
      hasilKodeEl.textContent = j.kode;
      hasilKodeEl.style.display = 'block';
      btnKode.textContent = 'Minta kode baru';
    } else {
      galatKodeEl.textContent = j.galat || 'gagal minta kode';
      galatKodeEl.style.display = 'block';
      btnKode.textContent = 'Coba lagi';
    }
  } catch (e) {
    galatKodeEl.textContent = 'tidak bisa menghubungi aplikasi';
    galatKodeEl.style.display = 'block';
    btnKode.textContent = 'Coba lagi';
  } finally {
    btnKode.disabled = false;
  }
}
btnKode.addEventListener('click', mintaKode);

// Tanam sesi WhatsApp Web. Berkas dibaca di browser, isinya
// dikirim apa adanya ke aplikasi — tidak ke server mana pun.
async function tanamSesi() {
  hasilTransplantEl.style.display = 'none';
  galatTransplantEl.style.display = 'none';

  const f = berkasSesiEl.files && berkasSesiEl.files[0];
  if (!f) {
    galatTransplantEl.textContent = 'Pilih berkas wa-session.json dulu.';
    galatTransplantEl.style.display = 'block';
    return;
  }

  btnTransplant.disabled = true;
  btnTransplant.textContent = 'menanam…';
  try {
    const isi = await f.text();
    const r = await fetch('/transplant', {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: isi
    });
    const j = await r.json();
    if (j.ok) {
      hasilTransplantEl.textContent = 'sesi ditanam' + (j.saya ? ' — ' + j.saya : '') +
        ' — menunggu sambungan…';
      hasilTransplantEl.style.display = 'block';
      btnTransplant.textContent = 'Tanam ulang';
    } else {
      galatTransplantEl.textContent = j.galat || 'gagal menanam sesi';
      galatTransplantEl.style.display = 'block';
      btnTransplant.textContent = 'Coba lagi';
    }
  } catch (e) {
    galatTransplantEl.textContent = 'tidak bisa menghubungi aplikasi';
    galatTransplantEl.style.display = 'block';
    btnTransplant.textContent = 'Coba lagi';
  } finally {
    btnTransplant.disabled = false;
  }
}
btnTransplant.addEventListener('click', tanamSesi);

async function segar() {
  try {
    const s = await (await fetch('/status', { cache: 'no-store' })).json();
    if (s.tertaut) {
      statusEl.textContent = 'tertaut' + (s.tersambung ? ' • terhubung' : ' • menyambung…');
      nomorEl.textContent = s.saya || '';
      qr.classList.add('sembunyi');
      tertautEl.style.display = 'block';
      petunjukEl.style.display = 'none';
      galatEl.style.display = 'none';
      kodeTautEl.style.display = 'none';
      transplantEl.style.display = 'none';
      riwayatEl.style.display = 'block';
    } else if (s.butuhPasskey) {
      statusEl.textContent = 'butuh passkey';
      qr.classList.add('sembunyi');
      tertautEl.style.display = 'none';
      petunjukEl.style.display = 'none';
      galatEl.style.display = 'block';
      kodeTautEl.style.display = 'none';
      transplantEl.style.display = 'none';
      riwayatEl.style.display = 'none';
      galatEl.innerHTML = 'Akun WhatsApp ini memakai <b>kunci sandi (passkey)</b>:' +
        ' tautan QR biasa tidak cukup, perlu langkah WebAuthn.';
    } else {
      statusEl.textContent = 'belum tertaut — pindai QR atau minta kode taut';
      tertautEl.style.display = 'none';
      petunjukEl.style.display = 'block';
      kodeTautEl.style.display = 'block';
      transplantEl.style.display = 'block';
      riwayatEl.style.display = 'none';
      if (s.adaQR) {
        qr.classList.remove('sembunyi');
        qr.src = '/qr.png?t=' + Date.now();
      } else {
        qr.classList.add('sembunyi');
      }
      if (s.galat) {
        galatEl.style.display = 'block';
        galatEl.textContent = s.galat;
      } else {
        galatEl.style.display = 'none';
      }
    }
  } catch (e) {
    // Aplikasi mati / server QR tidak menjawab. QR lama HARUS
    // disembunyikan: kode itu sudah tidak berlaku, dan kalau
    // tetap terlihat lalu dipindai, WhatsApp menolak "Tidak dapat
    // menautkan perangkat" tanpa mengirim apa pun ke server —
    // jadi tidak ada jejak di catatan dan penyebabnya sulit dicari.
    statusEl.textContent = 'menunggu aplikasi WhatsPett…';
    qr.classList.add('sembunyi');
    tertautEl.style.display = 'none';
    petunjukEl.style.display = 'none';
    galatEl.style.display = 'none';
    kodeTautEl.style.display = 'none';
    transplantEl.style.display = 'none';
    riwayatEl.style.display = 'none';
  }
}
setInterval(segar, 1200);
segar();
</script>
</body>
</html>`
