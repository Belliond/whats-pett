package com.whatspett.ui.kamera

import android.Manifest
import android.annotation.SuppressLint
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.camera.core.CameraSelector
import androidx.camera.core.Preview
import androidx.camera.lifecycle.ProcessCameraProvider
import androidx.camera.video.FallbackStrategy
import androidx.camera.video.FileOutputOptions
import androidx.camera.video.Quality
import androidx.camera.video.QualitySelector
import androidx.camera.video.Recorder
import androidx.camera.video.Recording
import androidx.camera.video.VideoCapture
import androidx.camera.video.VideoRecordEvent
import androidx.camera.view.PreviewView
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.core.content.ContextCompat
import androidx.lifecycle.compose.LocalLifecycleOwner
import kotlinx.coroutines.delay
import java.io.File

/*
 * Catatan video (video note) ala WhatsApp: pratinjau lingkaran besar,
 * busur progres hijau, pil timer merah, dan bilah aksi bawah
 * (buang / stop / kirim). Rekaman mulai otomatis.
 */

// Maksud sebuah rekaman saat dihentikan. Menentukan apa yang terjadi
// pada berkasnya di dalam callback Finalize.
private const val SIMPAN = 0
private const val KIRIM = 1
private const val ULANG = 2
private const val BUANG = 3

private val HIJAU_WA = Color(0xFF25D366)
private val MERAH_REKAM = Color(0xFFFF3B30)

@Composable
fun PerekamBulat(
    onTutup: () -> Unit,
    onKirim: (berkas: String, durasi: Int) -> Unit,
) {
    val context = LocalContext.current
    val lifecycleOwner = LocalLifecycleOwner.current
    val kirim = rememberUpdatedState(onKirim)
    val tutup = rememberUpdatedState(onTutup)

    val previewView = remember {
        PreviewView(context).apply {
            scaleType = PreviewView.ScaleType.FILL_CENTER
            // COMPATIBLE (TextureView): klip lingkaran Compose tidak bisa
            // memotong SurfaceView yang digambar di lapisan terpisah.
            implementationMode = PreviewView.ImplementationMode.COMPATIBLE
        }
    }
    val recorder = remember {
        Recorder.Builder()
            .setQualitySelector(
                QualitySelector.from(
                    Quality.HD,
                    FallbackStrategy.lowerQualityOrHigherThan(Quality.SD),
                ),
            )
            .build()
    }
    val videoCapture = remember { VideoCapture.withOutput(recorder) }
    val penyedia = remember { mutableStateOf<ProcessCameraProvider?>(null) }

    val rekaman = remember { mutableStateOf<Recording?>(null) }
    val hasil = remember { mutableStateOf<File?>(null) }
    val maksud = remember { mutableIntStateOf(SIMPAN) }
    var siap by remember { mutableStateOf(false) }
    // Pemicu rekaman ulang (ganti kamera) yang tidak lewat perubahan lensa.
    var ulang by remember { mutableIntStateOf(0) }
    var lensaDepan by remember { mutableStateOf(true) }
    var durasi by remember { mutableIntStateOf(0) }
    var durasiHasil by remember { mutableIntStateOf(0) }
    var pesan by remember { mutableStateOf<String?>(null) }

    var izin by remember { mutableStateOf(punyaIzin(context, Manifest.permission.CAMERA)) }
    var izinAudio by remember { mutableStateOf(punyaIzin(context, Manifest.permission.RECORD_AUDIO)) }
    var sudahMinta by remember { mutableStateOf(false) }

    val merekam = rekaman.value != null
    val adaHasil = hasil.value != null

    val minta = rememberLauncherForActivityResult(
        ActivityResultContracts.RequestMultiplePermissions(),
    ) { hasilIzin ->
        sudahMinta = true
        izin = hasilIzin[Manifest.permission.CAMERA] == true
        izinAudio = hasilIzin[Manifest.permission.RECORD_AUDIO] == true
    }

    LaunchedEffect(Unit) {
        if (!izin || !izinAudio) {
            minta.launch(
                arrayOf(Manifest.permission.CAMERA, Manifest.permission.RECORD_AUDIO),
            )
        }
    }

    // izinAudio diperiksa tepat di atas pemanggilan; lint tidak
    // mengenali variabel hasil permintaan izin.
    @SuppressLint("MissingPermission")
    fun mulai() {
        if (rekaman.value != null || !siap) return
        val f = File(context.cacheDir, "bulat_${System.currentTimeMillis()}.mp4")
        runCatching {
            var tunggu = recorder.prepareRecording(context, FileOutputOptions.Builder(f).build())
            // Tanpa izin mikrofon rekaman tetap jalan (tanpa suara).
            if (izinAudio) tunggu = tunggu.withAudioEnabled()
            maksud.value = SIMPAN
            rekaman.value = tunggu.start(ContextCompat.getMainExecutor(context)) { kejadian ->
                if (kejadian is VideoRecordEvent.Finalize) {
                    rekaman.value = null
                    val nano = kejadian.recordingStats.recordedDurationNanos
                    val detik = ((nano + 500_000_000L) / 1_000_000_000L).toInt()
                    // Kurang dari 1 detik (atau gagal) = buang, jangan kirim.
                    val layak = !kejadian.hasError() && nano >= 1_000_000_000L && f.length() > 0
                    if (!layak) {
                        f.delete()
                        if (maksud.value == ULANG) ulang += 1 else tutup.value()
                    } else {
                        when (maksud.value) {
                            KIRIM -> kirim.value(f.absolutePath, detik)
                            ULANG -> {
                                // Ganti kamera: hasil lama dilepas, rekaman
                                // baru dimulai otomatis oleh efek di bawah.
                                f.delete()
                                ulang += 1
                            }
                            // Tong sampah: buang berkasnya, jangan disimpan.
                            BUANG -> {
                                f.delete()
                                tutup.value()
                            }
                            else -> {
                                hasil.value = f
                                durasiHasil = detik
                            }
                        }
                    }
                }
            }
        }.onFailure {
            f.delete()
            pesan = "Kamera tidak siap"
            tutup.value()
        }
    }

    /** Menghentikan rekaman tanpa menghapus berkasnya. */
    fun hentikan(minat: Int) {
        maksud.value = minat
        val r = rekaman.value
        if (r == null) {
            if (minat == BUANG) tutup.value()
        } else {
            runCatching { r.stop() }
        }
    }

    if (!izin && sudahMinta) {
        LayarIzin(
            pesan = "Izin kamera diperlukan untuk merekam catatan video.",
            onCobaLagi = {
                minta.launch(
                    arrayOf(Manifest.permission.CAMERA, Manifest.permission.RECORD_AUDIO),
                )
            },
            onTutup = { tutup.value() },
        )
        return
    }

    LaunchedEffect(lensaDepan, izin) {
        if (!izin) return@LaunchedEffect
        siap = false
        val p = ambilProvider(context)
        penyedia.value = p
        val pratinjau = Preview.Builder().build().also {
            it.surfaceProvider = previewView.surfaceProvider
        }
        val lensa =
            if (lensaDepan) CameraSelector.DEFAULT_FRONT_CAMERA else CameraSelector.DEFAULT_BACK_CAMERA
        p.unbindAll()
        // HP tanpa kamera/lensa yang diminta tidak boleh membuat app crash.
        runCatching {
            p.bindToLifecycle(lifecycleOwner, lensa, pratinjau, videoCapture)
            siap = true
        }
    }

    // Mulai otomatis begitu sesi siap, dan lagi setiap kali rekaman
    // dibuang karena ganti kamera.
    LaunchedEffect(siap, lensaDepan, ulang) {
        if (siap && rekaman.value == null && hasil.value == null) mulai()
    }

    DisposableEffect(Unit) {
        onDispose {
            maksud.value = BUANG
            runCatching { rekaman.value?.close() }
            rekaman.value = null
            runCatching { penyedia.value?.unbindAll() }
        }
    }

    LaunchedEffect(rekaman.value) {
        if (rekaman.value == null) return@LaunchedEffect
        durasi = 0
        while (true) {
            delay(1000)
            durasi += 1
            // Batas 60 detik = berhenti, bukan kirim.
            if (durasi >= 60) {
                hentikan(SIMPAN)
                break
            }
        }
    }

    fun gantiKamera() {
        hasil.value?.delete()
        hasil.value = null
        durasiHasil = 0
        if (rekaman.value != null) hentikan(ULANG) else ulang += 1
        lensaDepan = !lensaDepan
    }

    fun batal() {
        hasil.value?.delete()
        hasil.value = null
        hentikan(BUANG)
    }

    val durasiTampil = if (merekam) durasi else durasiHasil

    Box(
        modifier = Modifier
            .fillMaxSize()
            // Latar gelap tembus pandang: layar chat di belakang tetap
            // samar terlihat, seperti video note WhatsApp.
            .background(Color.Black.copy(alpha = 0.72f))
            .windowInsetsPadding(WindowInsets.safeDrawing),
    ) {
        Column(
            modifier = Modifier.fillMaxSize(),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            Spacer(Modifier.height(14.dp))
            Row(
                modifier = Modifier
                    .clip(RoundedCornerShape(50))
                    .background(MERAH_REKAM)
                    .padding(horizontal = 12.dp, vertical = 4.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    mmss(durasiTampil),
                    color = Color.White,
                    fontSize = 13.sp,
                    fontWeight = FontWeight.Medium,
                )
            }
            Spacer(Modifier.height(6.dp))
            pesan?.let {
                Text(it, color = Color.White.copy(alpha = 0.8f), fontSize = 12.sp)
            }

            Box(Modifier.weight(1f), contentAlignment = Alignment.Center) {
                Column(horizontalAlignment = Alignment.CenterHorizontally) {
                    Box(
                        modifier = Modifier
                            .fillMaxWidth(0.78f)
                            .aspectRatio(1f)
                            // Ketuk pratinjau = stop (sama seperti tombol
                            // stop): lanjut ke pratinjau hasil.
                            .pointerInput(merekam, adaHasil) {
                                detectTapGestures { if (merekam) hentikan(SIMPAN) }
                            },
                    ) {
                        Box(
                            modifier = Modifier
                                .matchParentSize()
                                .clip(CircleShape)
                                .background(Color(0xFF141414)),
                        ) {
                            AndroidView(factory = { previewView }, modifier = Modifier.fillMaxSize())
                        }
                        // Busur progres di atas lingkaran, mulai dari atas.
                        Canvas(Modifier.matchParentSize()) {
                            val tebal = 4.dp.toPx()
                            val garis = Size(size.width - tebal, size.height - tebal)
                            drawCircle(
                                color = Color.White.copy(alpha = 0.18f),
                                radius = size.minDimension / 2f - tebal / 2f,
                                style = Stroke(width = tebal),
                            )
                            val porsi = if (merekam) {
                                (durasi / 60f).coerceIn(0f, 1f)
                            } else {
                                (durasiHasil / 60f).coerceIn(0f, 1f)
                            }
                            if (porsi > 0f) {
                                drawArc(
                                    color = HIJAU_WA,
                                    startAngle = -90f,
                                    sweepAngle = 360f * porsi,
                                    useCenter = false,
                                    topLeft = Offset(tebal / 2f, tebal / 2f),
                                    size = garis,
                                    style = Stroke(width = tebal, cap = StrokeCap.Round),
                                )
                            }
                        }
                    }

                    Spacer(Modifier.height(10.dp))

                    // Ganti kamera: kiri bawah pratinjau. Memulai rekaman
                    // baru dengan lensa seberang (hasil lama dilepas).
                    Row(
                        modifier = Modifier.fillMaxWidth(0.78f),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        LingkaranKecil(
                            aktif = true,
                            onClick = { gantiKamera() },
                        ) {
                            Icon(IkonGantiKamera, "Ganti kamera", tint = Color.White)
                        }
                        Spacer(Modifier.weight(1f))
                    }
                }
            }

            // Bilah bawah: buang (kiri), stop (tengah), kirim (kanan).
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 28.dp, vertical = 6.dp),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                LingkaranKecil(aktif = true, onClick = { batal() }) {
                    Icon(IkonSampah, "Buang", tint = Color.White)
                }

                // Kotak merah di dalam lingkaran putih: hentikan rekaman
                // tanpa mengirim. Nonaktif kalau tidak ada rekaman/hasil.
                Box(
                    modifier = Modifier
                        .size(76.dp)
                        .alpha(if (merekam) 1f else 0.35f)
                        .background(Color.White, CircleShape)
                        .pointerInput(merekam) {
                            detectTapGestures { if (merekam) hentikan(SIMPAN) }
                        },
                    contentAlignment = Alignment.Center,
                ) {
                    Box(
                        Modifier
                            .size(if (merekam) 26.dp else 22.dp)
                            .clip(RoundedCornerShape(6.dp))
                            .background(MERAH_REKAM),
                    )
                }

                LingkaranKecil(
                    aktif = adaHasil,
                    warna = HIJAU_WA,
                    onClick = { hasil.value?.let { kirim.value(it.absolutePath, durasiHasil) } },
                ) {
                    Icon(IkonKirim, "Kirim", tint = Color.White)
                }
            }
            Spacer(Modifier.height(10.dp))
        }
    }
}

/** Tombol bulat kecil abu-abu; redup kalau [aktif] = false. */
@Composable
private fun LingkaranKecil(
    aktif: Boolean,
    warna: Color = Color.White.copy(alpha = 0.18f),
    onClick: () -> Unit,
    isi: @Composable () -> Unit,
) {
    Box(
        modifier = Modifier
            .size(46.dp)
            .alpha(if (aktif) 1f else 0.35f)
            .clip(CircleShape)
            .background(warna)
            .pointerInput(aktif) {
                detectTapGestures { if (aktif) onClick() }
            },
        contentAlignment = Alignment.Center,
    ) {
        isi()
    }
}

private val IkonKirim: ImageVector by lazy { ikon("M2.01 21 23 12 2.01 3 2 10l15 2-15 2z") }

private val IkonSampah: ImageVector by lazy {
    ikon(
        "M6 19c0 1.1.9 2 2 2h8c1.1 0 2-.9 2-2V7H6v12z" +
            "M19 4h-3.5l-1-1h-5l-1 1H5v2h14V4z",
    )
}
