package com.whatspett

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.Service
import android.content.Intent
import android.os.Build
import android.os.IBinder
import com.whatspett.bridge.Whatspett

/**
 * Menjaga proses tetap hidup saat aplikasi ditinggalkan.
 *
 * Dua hal bergantung padanya:
 *  - QR berputar terus selama menautkan. Untuk memindai, WhatsApp di
 *    HP yang SAMA harus dibuka, jadi aplikasi ini selalu di latar.
 *    Tanpa layanan ini Android membekukannya dan QR di laptop mati.
 *  - Pesan (termasuk penghapusan dan sekali lihat) tetap diterima
 *    walau aplikasi tidak sedang dibuka.
 */
class LayananTetap : Service() {

    companion object {
        /** Menyalakan layanan dari mana pun (Activity, penerima boot). */
        fun mulai(ctx: android.content.Context) {
            val niat = Intent(ctx, LayananTetap::class.java)
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                ctx.startForegroundService(niat)
            } else {
                ctx.startService(niat)
            }
        }
    }

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        // Mesin Go harus dinyalakan dari sini juga.
        //
        // Setelah proses aplikasi dibunuh (ditelan memori atau diusir
        // dari daftar recent), Android hanya menghidupkan layanan ini
        // karena START_STICKY — Activity tidak ikut dijalankan. Dulu
        // mesin Go hanya dimulai dari Activity, jadi layanan tampak
        // berjalan ("Pesan tetap diterima") padahal tidak ada yang
        // menerima pesan, penghapusan, maupun pesan sekali lihat.
        // mulai() aman dipanggil berulang.
        runCatching {
            Whatspett.mulai(Whatspett.dataDirAktif(applicationContext), applicationContext)
        }

        // Layanan inilah yang hidup saat aplikasi ditutup; pemantau
        // jaringan harus terpasang di sini juga supaya setelan
        // "Unduh otomatis: Hanya Wi-Fi" tetap bekerja.
        Jaringan.pasang(this)

        val kanal = "whatspett"
        val builder = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            getSystemService(NotificationManager::class.java).createNotificationChannel(
                NotificationChannel(kanal, "WhatsPett berjalan", NotificationManager.IMPORTANCE_LOW)
            )
            Notification.Builder(this, kanal)
        } else {
            @Suppress("DEPRECATION")
            Notification.Builder(this)
        }
        val notifikasi = builder
            .setContentTitle("WhatsPett")
            .setContentText("Pesan tetap diterima")
            .setSmallIcon(R.mipmap.ic_launcher)
            .setOngoing(true)
            .build()
        startForeground(1, notifikasi)
        return START_STICKY
    }
}