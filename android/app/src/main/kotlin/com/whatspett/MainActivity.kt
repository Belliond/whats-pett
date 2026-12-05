package com.whatspett

import android.content.Intent
import android.graphics.Color
import android.os.Build
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.ui.Modifier
import com.whatspett.bridge.Whatspett
import com.whatspett.ui.theme.TersimpanTampilan
import com.whatspett.ui.theme.WhatsPettTheme

class MainActivity : ComponentActivity() {
  private val prefKeamanan by lazy { getSharedPreferences("keamanan", MODE_PRIVATE) }

  /** Sudah lolos kunci aplikasi pada proses ini? */
  private var terbuka = false

  /** Sedang menampilkan layar konfirmasi PIN/pola perangkat. */
  private var meminta = false

  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)

    // Kalau kunci aplikasi aktif, layar harus dikonfirmasi dulu
    // sebelum isi percakapan terlihat.
    terbuka = !prefKeamanan.getBoolean("kunci_aplikasi", false)

    // Izin notifikasi (Android 13+). Ditolak pun aplikasi tetap
    // jalan; hanya pemberitahuan pesan baru yang tidak muncul.
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU &&
      checkSelfPermission(android.Manifest.permission.POST_NOTIFICATIONS) !=
      android.content.pm.PackageManager.PERMISSION_GRANTED
    ) {
      requestPermissions(arrayOf(android.Manifest.permission.POST_NOTIFICATIONS), 993)
    }

    // Ketukan notifikasi membawa percakapan yang harus dibuka.
    tanganiBukaChat(intent)

    // Layanan latar: QR tetap berputar saat WhatsApp dibuka untuk
    // memindai, dan pesan tetap diterima saat aplikasi ditinggalkan.
    LayananTetap.mulai(this)

    // Setelan "Unduh otomatis: hanya Wi-Fi" butuh tahu jenis jaringan
    // yang sedang dipakai. Diperbarui setiap kali jaringan berubah,
    // dari sini dan dari LayananTetap (pasang hanya terpasang sekali).
    Jaringan.pasang(this)

    // Tampilan pilihan pengguna dipakai sebelum layar pertama digambar,
    // supaya tidak ada kedipan gelap lalu terang.
    TersimpanTampilan.muat(this)
    terapkanBilah()
    // ROM Vivo/OriginOS memaksa adjust=pan (header ikut tergeser keluar
    // layar). Matikan pan; inset IME diurus Compose.
    window.setSoftInputMode(android.view.WindowManager.LayoutParams.SOFT_INPUT_ADJUST_NOTHING)
    // Blokir tangkapan layar bila pengguna mengaktifkannya.
    if (prefKeamanan.getBoolean("blokir_tangkapan", false)) {
      window.addFlags(android.view.WindowManager.LayoutParams.FLAG_SECURE)
    }
    setContent {
      WhatsPettTheme {
        // Ikon bilah sistem harus gelap di tema terang dan terang di
        // tema gelap; dijalankan ulang setiap kali tema berubah.
        androidx.compose.runtime.SideEffect { terapkanBilah() }
        Surface(modifier = Modifier.fillMaxSize(), color = MaterialTheme.colorScheme.background) { MainNavigation() }
      }
    }
  }

  /**
   * Ikon bilah sistem: PUTIH selama kepala layar digambar di atas
   * lanskap (rancangan 01–10 semuanya begitu), gelap hanya saat
   * wallpaper dimatikan sehingga latarnya putih polos.
   */
  private fun terapkanBilah() {
    val gaya = if (!com.whatspett.ui.theme.Tampilan.gelap && com.whatspett.ui.theme.Tampilan.polos) {
      SystemBarStyle.light(Color.TRANSPARENT, Color.TRANSPARENT)
    } else {
      SystemBarStyle.dark(Color.TRANSPARENT)
    }
    enableEdgeToEdge(statusBarStyle = gaya, navigationBarStyle = gaya)
  }

  /** Terpasang di [onCreate]; lihat [Jaringan]. */
  /**
   * Kunci aplikasi memakai konfirmasi PIN/pola perangkat bawaan
   * Android — tanpa pustaka tambahan dan tanpa menyimpan rahasia
   * sendiri. Kalau perangkat belum punya kunci layar, fitur ini
   * tidak dipaksakan (lihat menu "Kunci aplikasi").
   */
  override fun onResume() {
    super.onResume()
    if (terbuka || meminta) return
    if (!prefKeamanan.getBoolean("kunci_aplikasi", false)) {
      terbuka = true
      return
    }
    val km = getSystemService(KEYGUARD_SERVICE) as? android.app.KeyguardManager
    val niat = if (km?.isDeviceSecure == true) {
      km.createConfirmDeviceCredentialIntent("WhatsPett terkunci", "Konfirmasi untuk membuka")
    } else {
      null
    }
    if (niat == null) {
      // Tidak ada kunci layar: jangan biarkan pengguna terkunci.
      terbuka = true
      return
    }
    meminta = true
    @Suppress("DEPRECATION")
    startActivityForResult(niat, 771)
  }

  @Deprecated("Dipakai untuk hasil konfirmasi kunci perangkat")
  override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
    super.onActivityResult(requestCode, resultCode, data)
    if (requestCode == 771) {
      meminta = false
      // Batal = tetap terkunci; onResume akan menawarkan lagi.
      if (resultCode == RESULT_OK) terbuka = true
    }
  }

  /**
   * Saat aplikasi ditinggalkan, kunci lagi kalau fiturnya aktif —
   * supaya "kunci aplikasi" berlaku ketika pengguna kembali, bukan
   * hanya setelah proses dimulai ulang.
   */
  override fun onStop() {
    super.onStop()
    if (prefKeamanan.getBoolean("kunci_aplikasi", false)) terbuka = false
  }

  override fun onNewIntent(intent: Intent) {
    super.onNewIntent(intent)
    setIntent(intent)
    tanganiBukaChat(intent)
  }

  /** Menitipkan permintaan "buka percakapan ini" ke UI. */
  private fun tanganiBukaChat(intent: Intent?) {
    val chat = intent?.getStringExtra(Notifikasi.EKSTRA_CHAT) ?: return
    val nama = intent.getStringExtra(Notifikasi.EKSTRA_NAMA).orEmpty()
    com.whatspett.bridge.Whatspett.mintaBukaChat(chat, nama)
  }
}