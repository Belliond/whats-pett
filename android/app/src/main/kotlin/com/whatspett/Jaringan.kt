package com.whatspett

import android.content.Context
import android.net.ConnectivityManager
import android.net.Network
import android.net.NetworkCapabilities
import android.util.Log
import com.whatspett.bridge.Whatspett
import java.util.concurrent.atomic.AtomicBoolean

/**
 * Memberi tahu mesin Go tentang keadaan jaringan HP:
 *  - apakah sedang memakai Wi-Fi (setelan "Unduh otomatis: Hanya Wi-Fi"),
 *  - kapan internet hilang / tersedia lagi supaya WhatsApp segera
 *    disambungkan ulang tanpa menunggu jeda autoReconnect yang makin
 *    panjang.
 *
 * Activity dan LayananTetap memanggil [pasang], dan callback-nya hanya
 * dipasang sekali.
 */
object Jaringan {

    private val terpasang = AtomicBoolean(false)

    private var jaringanAktif: Network? = null
    private var siapSebelumnya = false

    /**
     * Apakah internet yang baru tersedia perlu memicu sambung ulang:
     * internet pulih pada jaringan yang sama, atau jaringan baru sudah
     * siap dipakai.
     */
    fun perluSambungUlang(
        jaringanSama: Boolean,
        siapSebelumnya: Boolean,
        siapSekarang: Boolean,
    ): Boolean = siapSekarang && (!siapSebelumnya || !jaringanSama)

    /** Internet benar-benar bisa dipakai (bukan sekadar terhubung ke Wi-Fi). */
    private fun siap(kemampuan: NetworkCapabilities?): Boolean =
        kemampuan?.hasCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET) == true &&
            kemampuan.hasCapability(NetworkCapabilities.NET_CAPABILITY_VALIDATED)

    @Synchronized
    private fun laporSiap(jaringan: Network, siapSekarang: Boolean) {
        val sama = jaringan == jaringanAktif
        val pulih = siapSekarang && perluSambungUlang(sama, siapSebelumnya, siapSekarang)
        val putus = !siapSekarang && siapSebelumnya && sama
        jaringanAktif = jaringan
        siapSebelumnya = siapSekarang
        if (pulih) {
            Log.i(TAG, "internet tersedia lagi -> sambung ulang")
            Whatspett.jaringanKembali()
        } else if (putus) {
            Log.i(TAG, "internet hilang")
            Whatspett.jaringanHilang()
        }
    }

    /** Mengembalikan true bila jaringan yang hilang adalah jaringan aktif. */
    @Synchronized
    private fun laporHilang(jaringan: Network): Boolean {
        if (jaringan != jaringanAktif) return false
        jaringanAktif = null
        siapSebelumnya = false
        return true
    }

    fun pasang(ctx: Context) {
        if (!terpasang.compareAndSet(false, true)) return
        val cm = ctx.getSystemService(ConnectivityManager::class.java) ?: run {
            terpasang.set(false)
            return
        }
        // Catat keadaan awal tanpa memicu sambung ulang: callback
        // pertama setelah register selalu melaporkan jaringan yang
        // sudah ada, dan sambungan awal sudah ditangani Go.
        val awal = cm.activeNetwork
        val kemampuanAwal = awal?.let { cm.getNetworkCapabilities(it) }
        synchronized(this) {
            jaringanAktif = awal
            siapSebelumnya = siap(kemampuanAwal)
        }

        val kabar = object : ConnectivityManager.NetworkCallback() {
            override fun onAvailable(jaringan: Network) {
                laporSiap(jaringan, siap(cm.getNetworkCapabilities(jaringan)))
            }

            override fun onCapabilitiesChanged(
                jaringan: Network,
                kemampuan: NetworkCapabilities,
            ) {
                Whatspett.aturJaringanWifi(
                    kemampuan.hasTransport(NetworkCapabilities.TRANSPORT_WIFI),
                )
                laporSiap(jaringan, siap(kemampuan))
            }

            override fun onLost(jaringan: Network) {
                if (laporHilang(jaringan)) {
                    Log.i(TAG, "jaringan hilang")
                    Whatspett.aturJaringanWifi(false)
                    Whatspett.jaringanHilang()
                }
            }
        }
        runCatching { cm.registerDefaultNetworkCallback(kabar) }
            .onFailure { terpasang.set(false) }
    }

    private const val TAG = "WhatsPettJaringan"
}
