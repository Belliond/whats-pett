package com.whatspett

import android.content.Intent
import android.graphics.Color
import android.os.Build
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Button
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.mutableStateOf
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.whatspett.bridge.Whatspett
import com.whatspett.ui.theme.TersimpanTampilan
import com.whatspett.ui.theme.WhatsPettTheme

class MainActivity : ComponentActivity() {
  private val prefKeamanan by lazy { getSharedPreferences("keamanan", MODE_PRIVATE) }

  /**
   * Sudah lolos kunci aplikasi pada proses ini? Nilai ini menggerbang
   * UI: selama false, isi percakapan tidak pernah digambar.
   */
  private val terbuka = mutableStateOf(false)

  /** Sedang menampilkan layar konfirmasi PIN/pola perangkat. */
  private var meminta = false

  /**
   * Konfirmasi perlu dimunculkan sendiri begitu layar aktif? Diisi
   * sekali saat proses mulai dan setiap kali aplikasi ditinggalkan,
   * lalu dikosongkan setelah dimunculkan — supaya "Batal" tidak
   * memicu prompt berulang tanpa henti.
   */
  private var perluKonfirmasi = false

  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)

    // Kalau kunci aplikasi aktif, layar harus dikonfirmasi dulu
    // sebelum isi percakapan terlihat.
    terbuka.value = !prefKeamanan.getBoolean("kunci_aplikasi", false)
    perluKonfirmasi = !terbuka.value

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
        SideEffect { terapkanBilah() }
        Surface(modifier = Modifier.fillMaxSize(), color = MaterialTheme.colorScheme.background) {
          if (terbuka.value) MainNavigation() else LayarTerkunci(buka = ::mintaKonfirmasi)
        }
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
    if (terbuka.value || meminta) return
    if (!prefKeamanan.getBoolean("kunci_aplikasi", false)) {
      terbuka.value = true
      return
    }
    // Dimunculkan sendiri cuma sekali per "kunci". Setelah pengguna
    // membatalkan, layar terkunci tinggal menampilkan tombol "Buka";
    // dulu onResume memunculkannya lagi tanpa henti.
    if (perluKonfirmasi) {
      perluKonfirmasi = false
      mintaKonfirmasi()
    }
  }

  /**
   * Memunculkan konfirmasi PIN/pola perangkat bawaan Android. Tidak
   * dijaga oleh [meminta] supaya tombol "Buka" tetap bekerja kalau
   * hasil konfirmasi sebelumnya tidak pernah sampai.
   */
  private fun mintaKonfirmasi() {
    val km = getSystemService(KEYGUARD_SERVICE) as? android.app.KeyguardManager
    val niat = if (km?.isDeviceSecure == true) {
      km.createConfirmDeviceCredentialIntent("WhatsPett terkunci", "Konfirmasi untuk membuka")
    } else {
      null
    }
    if (niat == null) {
      // Tidak ada kunci layar: jangan biarkan pengguna terkunci.
      terbuka.value = true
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
      perluKonfirmasi = false
      if (resultCode == RESULT_OK) terbuka.value = true
    }
  }

  /**
   * Saat aplikasi ditinggalkan, kunci lagi kalau fiturnya aktif —
   * supaya "kunci aplikasi" berlaku ketika pengguna kembali, bukan
   * hanya setelah proses dimulai ulang.
   */
  override fun onStop() {
    super.onStop()
    if (prefKeamanan.getBoolean("kunci_aplikasi", false)) {
      terbuka.value = false
      perluKonfirmasi = true
    }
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

/**
 * Layar ganti selama kunci aplikasi belum dilewati: tidak ada bagian
 * percakapan yang digambar, hanya tombol untuk memunculkan konfirmasi
 * PIN/pola perangkat.
 */
@Composable
private fun LayarTerkunci(buka: () -> Unit) {
  Column(
    modifier = Modifier.fillMaxSize().padding(32.dp),
    verticalArrangement = Arrangement.Center,
    horizontalAlignment = Alignment.CenterHorizontally,
  ) {
    Text(text = "WhatsPett terkunci", style = MaterialTheme.typography.titleMedium)
    Spacer(Modifier.height(16.dp))
    Button(onClick = buka) { Text("Buka") }
  }
}