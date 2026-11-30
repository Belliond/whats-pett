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
import com.whatspett.ui.theme.WhatsPettTheme

class MainActivity : ComponentActivity() {
  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)

    // Layanan latar: QR tetap berputar saat WhatsApp dibuka untuk
    // memindai, dan pesan tetap diterima saat aplikasi ditinggalkan.
    val layanan = Intent(this, LayananTetap::class.java)
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) startForegroundService(layanan)
    else startService(layanan)

    // Latarnya selalu gelap, jadi ikon bilah sistem selalu terang.
    enableEdgeToEdge(
      statusBarStyle = SystemBarStyle.dark(Color.TRANSPARENT),
      navigationBarStyle = SystemBarStyle.dark(Color.TRANSPARENT),
    )
    // ROM Vivo/OriginOS memaksa adjust=pan (header ikut tergeser keluar
    // layar). Matikan pan; inset IME diurus Compose.
    window.setSoftInputMode(android.view.WindowManager.LayoutParams.SOFT_INPUT_ADJUST_NOTHING)
    // Blokir tangkapan layar bila pengguna mengaktifkannya.
    if (getSharedPreferences("keamanan", MODE_PRIVATE)
            .getBoolean("blokir_tangkapan", false)
    ) {
      window.addFlags(android.view.WindowManager.LayoutParams.FLAG_SECURE)
    }
    setContent {
      WhatsPettTheme { Surface(modifier = Modifier.fillMaxSize(), color = MaterialTheme.colorScheme.background) { MainNavigation() } }
    }
  }
}