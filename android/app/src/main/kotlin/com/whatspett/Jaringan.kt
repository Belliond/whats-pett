package com.whatspett

import android.content.Context
import android.net.ConnectivityManager
import android.net.Network
import android.net.NetworkCapabilities
import com.whatspett.bridge.Whatspett
import java.util.concurrent.atomic.AtomicBoolean

/**
 * Memberi tahu mesin Go apakah HP sedang memakai Wi-Fi.
 *
 * Setelan "Unduh otomatis: Hanya Wi-Fi" membacanya dari Go. Dulu
 * pemantau ini hanya dipasang di MainActivity, jadi saat aplikasi
 * hidup dari layanan latar saja (Activity belum dibuka sejak proses
 * dijalankan ulang) nilainya tetap "bukan Wi-Fi" dan media tidak
 * pernah diunduh otomatis. Sekarang Activity dan LayananTetap
 * memanggil [pasang], dan callback-nya hanya dipasang sekali.
 */
object Jaringan {

    private val terpasang = AtomicBoolean(false)

    fun pasang(ctx: Context) {
        if (!terpasang.compareAndSet(false, true)) return
        val cm = ctx.getSystemService(ConnectivityManager::class.java) ?: run {
            terpasang.set(false)
            return
        }
        val kabar = object : ConnectivityManager.NetworkCallback() {
            override fun onCapabilitiesChanged(
                jaringan: Network,
                kemampuan: NetworkCapabilities,
            ) {
                Whatspett.aturJaringanWifi(
                    kemampuan.hasTransport(NetworkCapabilities.TRANSPORT_WIFI),
                )
            }

            override fun onLost(jaringan: Network) {
                Whatspett.aturJaringanWifi(false)
            }
        }
        runCatching { cm.registerDefaultNetworkCallback(kabar) }
            .onFailure { terpasang.set(false) }
    }
}
