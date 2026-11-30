/* =========================================================
 *  WhatsPett — pengambil sesi WhatsApp Web
 *
 *  CARA PAKAI
 *  1. Buka https://web.whatsapp.com di Chrome dan pastikan sudah
 *     tertaut (percakapan terlihat).
 *  2. Buka DevTools (F12) -> tab Console.
 *  3. Tempel SELURUH isi berkas ini, tekan Enter.
 *  4. Berkas wa-session.json terunduh otomatis.
 *  5. Kirim berkas itu ke WhatsPett lewat panel "Tanam sesi".
 *
 *  APA YANG DIAMBIL
 *  Hanya identitas perangkat: pasangan kunci Noise, identitas
 *  Signal, signed pre-key, nomor registrasi, adv_signed_identity,
 *  dan JID perangkat. TIDAK ada isi percakapan yang diambil, dan
 *  tidak ada data yang dikirim ke mana pun — semuanya terjadi di
 *  browser ini.
 *
 *  MENGAPA PERLU
 *  Untuk sebagian akun, server WhatsApp menolak penautan lewat
 *  library (stream:error 516) tetapi menerima WhatsApp Web
 *  resmi. Sesi yang sudah jadi ini dipindahkan ke WhatsPett
 *  supaya aplikasi bisa berjalan tanpa meminta tautan baru.
 *
 *  PERINGATAN
 *  Satu sesi = satu perangkat. Setelah dipindahkan, tab
 *  WhatsApp Web ini akan terlempar keluar. Simpan berkasnya
 *  seperti menyimpan kata sandi.
 *
 *  CATATAN TEKNIS
 *  Rincian dekripsi di bawah disamakan dengan implementasi yang
 *  sudah terbukti (whatsapp-session-extractor, MIT):
 *    - kunci Noise: HKDF(salt=WAWebEncKeySalt, info=[0])
 *      -> AES-CBC 128. Privat dan publik didekripsi dengan IV
 *      berbeda, jadi semua kombinasi IV dicoba.
 *    - identitas Signal: AES-CTR dengan counter NOL (bukan IV
 *      dari 16 byte pertama).
 * ========================================================= */
(async () => {
  'use strict';

  const log = (...a) => console.log('%c[whatspett]', 'color:#25D366;font-weight:bold', ...a);
  const gagal = (m) => { console.error('%c[whatspett] GAGAL:', 'color:#e53e3e;font-weight:bold', m); };

  // ---------- pembantu ----------
  const b64 = (buf) => {
    const arr = buf instanceof ArrayBuffer
      ? new Uint8Array(buf)
      : new Uint8Array(buf.buffer, buf.byteOffset, buf.byteLength);
    let s = '';
    for (let i = 0; i < arr.length; i++) s += String.fromCharCode(arr[i]);
    return btoa(s);
  };
  const dariB64 = (v) => Uint8Array.from(atob(v), (c) => c.charCodeAt(0));

  const bacaLS = (k) => {
    const v = localStorage.getItem(k);
    if (v == null) return null;
    try { return JSON.parse(v); } catch { return v; }
  };

  // Buka IndexedDB dan ambil satu record. Objek store yang tidak ada
  // melempar SINKRON — tanpa try/catch promise-nya menggantung
  // selamanya dan skrip terlihat "macet".
  const ambilRecord = (namaDB, namaStore, kunci) =>
    new Promise((resolve, reject) => {
      const req = indexedDB.open(namaDB);
      req.onerror = () => reject(req.error);
      req.onsuccess = () => {
        const db = req.result;
        try {
          const tx = db.transaction(namaStore, 'readonly');
          const g = tx.objectStore(namaStore).get(kunci);
          g.onsuccess = () => { db.close(); resolve(g.result); };
          g.onerror = () => { db.close(); reject(g.error); };
        } catch (e) {
          db.close();
          reject(e);
        }
      };
    });

  const ambilSemua = (namaDB, namaStore) =>
    new Promise((resolve, reject) => {
      const req = indexedDB.open(namaDB);
      req.onerror = () => reject(req.error);
      req.onsuccess = () => {
        const db = req.result;
        try {
          const tx = db.transaction(namaStore, 'readonly');
          const g = tx.objectStore(namaStore).getAll();
          g.onsuccess = () => { db.close(); resolve(g.result || []); };
          g.onerror = () => { db.close(); reject(g.error); };
        } catch (e) {
          db.close();
          reject(e);
        }
      };
    });

  // AES-CTR dengan counter NOL — cara WhatsApp Web menyimpan field
  // privat berdampingan dengan encKey-nya.
  const dekripsiCTR = (encKey, nilai) =>
    crypto.subtle.decrypt(
      { name: 'AES-CTR', counter: new Uint8Array(16), length: 64 },
      encKey,
      nilai
    );

  // Field bisa terenkripsi ({encKey, value}) atau mentah.
  const fieldMungkin = async (f) => {
    if (f && f.encKey && f.value) return b64(await dekripsiCTR(f.encKey, f.value));
    return b64(f);
  };

  try {
    // ---------- 1. Kunci Noise ----------
    const recKey = await ambilRecord('wawc_db_enc', 'keys', 1);
    if (!recKey || !recKey.key) {
      throw new Error('kunci enkripsi WhatsApp Web tidak ditemukan (wawc_db_enc/keys). Halaman ini sudah tertaut?');
    }

    const saltMentah = bacaLS('WAWebEncKeySalt');
    if (!saltMentah) throw new Error('WAWebEncKeySalt tidak ada — halaman ini belum tertaut?');
    const salt = dariB64(saltMentah);

    const info = bacaLS('WANoiseInfo');
    if (!info || !info.privKey || !info.pubKey) {
      throw new Error('WANoiseInfo tidak ada — halaman ini belum tertaut?');
    }
    const privTerenkripsi = dariB64(info.privKey);
    const pubTerenkripsi = dariB64(info.pubKey);

    const ivMentah = bacaLS('WANoiseInfoIv') || [];
    const ivs = ivMentah.map(dariB64);
    if (ivs.length === 0) throw new Error('WANoiseInfoIv kosong');

    // Kunci AES-CBC 128 diturunkan sekali; info HARUS [0], bukan kosong.
    const kunciAES = await crypto.subtle.deriveKey(
      { name: 'HKDF', hash: 'SHA-256', salt, info: new Uint8Array([0]) },
      recKey.key,
      { name: 'AES-CBC', length: 128 },
      false,
      ['decrypt']
    );

    // Privat dan publik memakai IV BERBEDA, jadi coba semua kombinasi.
    // Hanya kombinasi yang menghasilkan 32+32 byte yang masuk akal.
    const kandidat = [];
    const terlihat = new Set();
    for (const ivPriv of ivs) {
      for (const ivPub of ivs) {
        try {
          const priv = await crypto.subtle.decrypt({ name: 'AES-CBC', iv: ivPriv }, kunciAES, privTerenkripsi);
          const pub = await crypto.subtle.decrypt({ name: 'AES-CBC', iv: ivPub }, kunciAES, pubTerenkripsi);
          if (priv.byteLength !== 32 || pub.byteLength !== 32) continue;
          const kunci = b64(priv) + '|' + b64(pub);
          if (terlihat.has(kunci)) continue;
          terlihat.add(kunci);
          kandidat.push({ private: b64(priv), public: b64(pub) });
        } catch { /* kombinasi IV ini salah */ }
      }
    }
    if (kandidat.length === 0) throw new Error('tidak ada kandidat kunci Noise yang bisa didekripsi');

    // ---------- 2. Identitas Signal ----------
    const dekStatic = async (nama) => {
      const rec = await ambilRecord('signal-storage', 'signal-meta-store', nama);
      if (!rec || !rec.value || !rec.value.encKey) {
        throw new Error(`record "${nama}" tidak ada atau tidak terenkripsi`);
      }
      const pt = await dekripsiCTR(rec.value.encKey, rec.value.value);
      if (pt.byteLength !== 32) throw new Error(`${nama} panjangnya ${pt.byteLength}, harus 32`);
      return b64(pt);
    };
    const identityKey = {
      private: await dekStatic('signal_static_privkey'),
      public: await dekStatic('signal_static_pubkey')
    };

    // ---------- 3. ADV + nomor registrasi ----------
    const recAdv = await ambilRecord('signal-storage', 'signal-meta-store', 'adv_signed_identity');
    if (!recAdv || !recAdv.value) throw new Error('adv_signed_identity tidak ada');
    const adv = recAdv.value;

    const recReg = await ambilRecord('signal-storage', 'signal-meta-store', 'signal_reg_id');
    if (!recReg) throw new Error('signal_reg_id tidak ada');
    const registrationId = Number(recReg.value);

    // ---------- 4. Signed pre-key ----------
    // Ini yang sudah diunggah browser ke server. Ikut dibawa supaya
    // WhatsPett memakai prekey yang sama, bukan membuat yang baru.
    let signedPreKey;
    try {
      const recs = await ambilSemua('signal-storage', 'signed-prekey-store');
      if (recs.length) {
        const rec = recs.reduce((a, b) => (Number(b.keyId) > Number(a.keyId) ? b : a));
        if (rec && rec.keyPair) {
          signedPreKey = {
            keyId: Number(rec.keyId),
            private: await fieldMungkin(rec.keyPair.privKey),
            public: await fieldMungkin(rec.keyPair.pubKey),
            signature: await fieldMungkin(rec.signature)
          };
        }
      }
    } catch { /* store tidak ada — Go akan membuat yang baru */ }

    // ---------- 5. JID perangkat ----------
    const norm = (v) => (v == null ? null : String(v).replace('@c.us', '@s.whatsapp.net'));
    const id = norm(bacaLS('last-wid-md'));
    const lid = norm(bacaLS('WALid'));
    if (!id) throw new Error('last-wid-md tidak ada — perangkat ini belum tertaut');

    // ---------- 6. Nama tampilan (best-effort) ----------
    let pushName = '';
    try {
      const sendiri = await ambilRecord('model-storage', 'contact', id);
      pushName = (sendiri && (sendiri.pushname || sendiri.name)) || '';
    } catch { /* tidak wajib */ }

    // ---------- 7. Rakit hasil ----------
    // advSecretKey: WhatsApp Web menyimpannya sebagai recoveryToken dan
    // MENGHAPUSNYA setelah pairing selesai. Kosong itu wajar — whatsmeow
    // hanya memakainya untuk menautkan ulang, yang tidak kita lakukan.
    let advSecretKey = '';
    if (info.recoveryToken) {
      try {
        const t = dariB64(info.recoveryToken);
        if (t.length === 32) advSecretKey = b64(t);
      } catch { /* biarkan kosong */ }
    }

    const sesi = {
      noiseCandidates: kandidat,
      identityKey,
      registrationId,
      advSecretKey,
      account: {
        details: b64(adv.details),
        accountSignatureKey: b64(adv.accountSignatureKey),
        accountSignature: b64(adv.accountSignature),
        deviceSignature: adv.deviceSignature ? b64(adv.deviceSignature) : ''
      },
      id,
      lid: lid || '',
      platform: 'android',
      pushName
    };
    if (signedPreKey) sesi.signedPreKey = signedPreKey;

    // ---------- 8. Unduh ----------
    const blob = new Blob([JSON.stringify(sesi, null, 2)], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = 'wa-session.json';
    document.body.appendChild(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 10000);

    log('BERHASIL. Berkas wa-session.json terunduh.');
    log('JID perangkat:', id);
    log('kandidat Noise:', kandidat.length,
        '| signed pre-key:', signedPreKey ? ('ada, id ' + signedPreKey.keyId) : 'tidak ada (Go akan buat baru)',
        '| advSecretKey:', advSecretKey ? 'ada' : 'kosong (wajar)');
    log('Langkah berikutnya: buka http://localhost:8770 -> panel "Tanam sesi WhatsApp Web".');
  } catch (e) {
    gagal(e && e.message ? e.message : String(e));
    console.error(e);
    console.error('%c[whatspett] Kalau pesannya soal record/object store yang tidak ada,',
      'color:#8696a0', 'pastikan tab ini benar-benar web.whatsapp.com yang SUDAH tertaut.');
  }
})();
