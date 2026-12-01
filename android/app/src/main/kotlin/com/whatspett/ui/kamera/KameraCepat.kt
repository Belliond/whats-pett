package com.whatspett.ui.kamera

import android.Manifest
import android.content.ContentUris
import android.content.Context
import android.content.pm.PackageManager
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.net.Uri
import android.os.Build
import android.os.SystemClock
import android.provider.MediaStore
import android.util.Size
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.camera.core.Camera
import androidx.camera.core.CameraSelector
import androidx.camera.core.ImageCapture
import androidx.camera.core.ImageCaptureException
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
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.PlayArrow
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.graphics.vector.PathParser
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.core.content.ContextCompat
import androidx.lifecycle.compose.LocalLifecycleOwner
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.coroutines.withContext
import java.io.File
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException

/*
 * Kamera dalam aplikasi (bukan aplikasi kamera lain) supaya foto/video
 * masuk langsung ke jalur kirim WhatsPett tanpa FileProvider dan tanpa
 * kehilangan draf/balasan. Semua berkas ditulis ke cacheDir.
 */

/** Kamera penuh: foto (ketuk) & video (tahan). */
@Composable
fun KameraCepat(
    onTutup: () -> Unit,
    onKirim: (jenis: String, berkas: String, durasi: Int) -> Unit,
) {
    val context = LocalContext.current
    val lifecycleOwner = LocalLifecycleOwner.current
    val skop = rememberCoroutineScope()
    val kirim = rememberUpdatedState(onKirim)
    val tutup = rememberUpdatedState(onTutup)

    // "Catatan video" memakai layar bulat yang terpisah. Ditaruh paling
    // atas supaya subtree kamera layar ini (AndroidView + efek) lepas
    // dulu; PerekamBulat lalu memanggil unbindAll sendiri sebelum
    // memasang kamera depan.
    val bulat = remember { mutableStateOf(false) }
    // Mode diangkat ke atas supaya pilihan "Catatan video" tidak kembali
    // ke "Foto" setelah layar bulat ditutup.
    val mode = remember { mutableStateOf("foto") }
    if (bulat.value) {
        PerekamBulat(
            onTutup = { bulat.value = false },
            onKirim = { berkas, durasi ->
                bulat.value = false
                kirim.value("video", berkas, durasi)
            },
        )
        return
    }

    val previewView = remember { PreviewView(context) }
    val imageCapture = remember { ImageCapture.Builder().build() }
    val recorder = remember {
        Recorder.Builder()
            .setQualitySelector(
                QualitySelector.from(
                    Quality.HD,
                    // HP murah tidak selalu punya 720p per kamera.
                    FallbackStrategy.lowerQualityOrHigherThan(Quality.HD),
                ),
            )
            .build()
    }
    val videoCapture = remember { VideoCapture.withOutput(recorder) }
    val kamera = remember { mutableStateOf<Camera?>(null) }

    var lensDepan by remember { mutableStateOf(false) }
    var flash by remember { mutableIntStateOf(ImageCapture.FLASH_MODE_OFF) }
    var izinKamera by remember {
        mutableStateOf(punyaIzin(context, Manifest.permission.CAMERA))
    }
    var izinMedia by remember { mutableStateOf(punyaIzinMedia(context)) }
    var sudahMinta by remember { mutableStateOf(false) }
    val galeri = remember { mutableStateOf<List<MediaGaleri>>(emptyList()) }

    val rekaman = remember { mutableStateOf<Recording?>(null) }
    val dibatalkan = remember { mutableStateOf(false) }
    var durasi by remember { mutableIntStateOf(0) }
    // Satu sumber kebenaran: UI & gestur membaca objek state yang sama,
    // jadi tidak ada nilai basi di dalam pointerInput.
    val sedangRekam = rekaman.value != null

    fun ambilFoto() {
        val f = File(context.cacheDir, "kamera_${System.currentTimeMillis()}.jpg")
        val opsi = ImageCapture.OutputFileOptions.Builder(f).build()
        imageCapture.takePicture(
            opsi,
            ContextCompat.getMainExecutor(context),
            object : ImageCapture.OnImageSavedCallback {
                override fun onImageSaved(output: ImageCapture.OutputFileResults) {
                    // Layar bisa sudah ditutup saat berkas selesai ditulis.
                    if (!dibatalkan.value && f.length() > 0) {
                        kirim.value("gambar", f.absolutePath, 0)
                    } else {
                        f.delete()
                    }
                }

                override fun onError(e: ImageCaptureException) {
                    // Jangan tinggalkan berkas 0 byte di cache.
                    f.delete()
                }
            },
        )
    }

    fun mulaiRekam() {
        if (rekaman.value != null) return
        val f = File(context.cacheDir, "video_${System.currentTimeMillis()}.mp4")
        runCatching {
            var tunggu = recorder.prepareRecording(context, FileOutputOptions.Builder(f).build())
            // Tanpa izin mikrofon, rekaman tetap jalan (hanya tanpa suara).
            if (punyaIzin(context, Manifest.permission.RECORD_AUDIO)) {
                tunggu = tunggu.withAudioEnabled()
            }
            rekaman.value = tunggu.start(ContextCompat.getMainExecutor(context)) { kejadian ->
                if (kejadian is VideoRecordEvent.Finalize) {
                    rekaman.value = null
                    val detik = (kejadian.recordingStats.recordedDurationNanos / 1_000_000_000L).toInt()
                    val jadi = !dibatalkan.value && !kejadian.hasError() && detik >= 1 && f.length() > 0
                    if (jadi) kirim.value("video", f.absolutePath, detik) else f.delete()
                }
            }
        }.onFailure { f.delete() }
    }

    fun hentikanRekam() {
        runCatching { rekaman.value?.stop() }
    }

    fun kirimUri(uri: Uri, jenis: String, detik: Int) {
        skop.launch {
            val f = salinKeCache(context, uri, jenis) ?: return@launch
            kirim.value(jenis, f.absolutePath, detik)
        }
    }

    val mintaIzin = rememberLauncherForActivityResult(
        ActivityResultContracts.RequestMultiplePermissions(),
    ) { hasil ->
        // Baru di sini izin dianggap "sudah dijawab": kalau diisi sebelum
        // dialog muncul, layar tolak-menolak berkedip di balik dialog.
        sudahMinta = true
        izinKamera = hasil[Manifest.permission.CAMERA] == true
        izinMedia = hasil[Manifest.permission.READ_MEDIA_IMAGES] == true ||
            hasil[Manifest.permission.READ_EXTERNAL_STORAGE] == true
    }

    LaunchedEffect(Unit) {
        if (!izinKamera || !izinMedia) {
            mintaIzin.launch(arrayOf(Manifest.permission.CAMERA, *izinBacaMedia()))
        }
    }

    if (!izinKamera && sudahMinta) {
        LayarIzin(
            pesan = "Izin kamera diperlukan untuk mengambil foto dan video.",
            onCobaLagi = { mintaIzin.launch(arrayOf(Manifest.permission.CAMERA, *izinBacaMedia())) },
            onTutup = { tutup.value() },
        )
        return
    }

    LaunchedEffect(lensDepan, izinKamera) {
        if (!izinKamera) return@LaunchedEffect
        val penyedia = ambilProvider(context)
        try {
            val pratinjau = Preview.Builder().build().also {
                it.surfaceProvider = previewView.surfaceProvider
            }
            val lensa =
                if (lensDepan) CameraSelector.DEFAULT_FRONT_CAMERA else CameraSelector.DEFAULT_BACK_CAMERA
            penyedia.unbindAll()
            // HP tanpa kamera (atau tanpa lensa yang diminta) tidak boleh
            // membuat aplikasi crash; cukup pratinjau hitam.
            runCatching {
                kamera.value = penyedia.bindToLifecycle(
                    lifecycleOwner, lensa, pratinjau, imageCapture, videoCapture,
                )
            }
            // Efek harus tetap hidup: kalau tidak, finally langsung
            // melepas kamera yang baru saja dipasang.
            kotlinx.coroutines.awaitCancellation()
        } finally {
            // Kalau layar ini ditinggalkan menuju PerekamBulat, jangan
            // lepas kamera: layar bulat langsung memakainya.
            if (!bulat.value) runCatching { penyedia.unbindAll() }
        }
    }

    DisposableEffect(Unit) {
        onDispose {
            dibatalkan.value = true
            runCatching { rekaman.value?.close() }
        }
    }

    LaunchedEffect(flash) { imageCapture.flashMode = flash }

    LaunchedEffect(flash, sedangRekam, lensDepan) {
        val k = kamera.value ?: return@LaunchedEffect
        // Lampu kilat untuk video = torch; kamera depan tidak punya.
        val nyala = flash == ImageCapture.FLASH_MODE_ON && sedangRekam && !lensDepan
        runCatching { k.cameraControl.enableTorch(nyala) }
    }

    // Timer berbasis state rekaman yang sebenarnya, bukan tebakan gestur;
    // durasi akhir tetap diambil dari recordingStats saat Finalize.
    LaunchedEffect(rekaman.value) {
        if (rekaman.value == null) return@LaunchedEffect
        durasi = 0
        while (true) {
            delay(1000)
            durasi += 1
        }
    }

    LaunchedEffect(izinMedia) {
        if (izinMedia) galeri.value = muatGaleri(context)
    }

    val pilihMedia = rememberLauncherForActivityResult(
        ActivityResultContracts.PickVisualMedia(),
    ) { uri ->
        if (uri != null) {
            val jenis =
                if (context.contentResolver.getType(uri)?.startsWith("video") == true) "video" else "gambar"
            kirimUri(uri, jenis, 0)
        }
    }

    Box(Modifier.fillMaxSize().background(Color.Black)) {
        AndroidView(factory = { previewView }, modifier = Modifier.fillMaxSize())

        Row(
            modifier = Modifier
                .align(Alignment.TopStart)
                .fillMaxWidth()
                .windowInsetsPadding(WindowInsets.safeDrawing)
                .padding(horizontal = 4.dp, vertical = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = { dibatalkan.value = true; tutup.value() }) {
                Icon(Icons.Filled.Close, "Tutup", tint = Color.White)
            }
            Spacer(Modifier.weight(1f))
            IconButton(onClick = {
                flash = when (flash) {
                    ImageCapture.FLASH_MODE_OFF -> ImageCapture.FLASH_MODE_ON
                    ImageCapture.FLASH_MODE_ON -> ImageCapture.FLASH_MODE_AUTO
                    else -> ImageCapture.FLASH_MODE_OFF
                }
            }) {
                Icon(
                    if (flash == ImageCapture.FLASH_MODE_OFF) IkonKilatMati else IkonKilat,
                    "Lampu kilat",
                    tint = Color.White,
                )
            }
            IconButton(onClick = {
                lensDepan = !lensDepan
                // Kamera depan tidak punya lampu; kilat "on" akan macet.
                if (lensDepan) flash = ImageCapture.FLASH_MODE_OFF
            }) {
                Icon(IkonGantiKamera, "Ganti kamera", tint = Color.White)
            }
        }

        if (sedangRekam) {
            Row(
                modifier = Modifier
                    .align(Alignment.TopCenter)
                    .windowInsetsPadding(WindowInsets.safeDrawing)
                    .padding(top = 16.dp)
                    .clip(RoundedCornerShape(50))
                    .background(Color.Black.copy(alpha = 0.45f))
                    .padding(horizontal = 12.dp, vertical = 5.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Box(Modifier.size(9.dp).clip(CircleShape).background(Color(0xFFFF3B30)))
                Spacer(Modifier.size(6.dp))
                Text(mmss(durasi), color = Color.White, fontSize = 13.sp)
            }
        }

        Column(
            modifier = Modifier
                .align(Alignment.BottomCenter)
                .fillMaxWidth()
                .windowInsetsPadding(WindowInsets.safeDrawing)
                .padding(bottom = 10.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            StripGaleri(
                media = galeri.value,
                onPilih = { m -> kirimUri(m.uri, m.jenis, m.durasi) },
                onBukaGaleri = {
                    pilihMedia.launch(
                        PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageAndVideo),
                    )
                },
            )
            Spacer(Modifier.height(14.dp))

            Box(
                modifier = Modifier
                    .size(84.dp)
                    .pointerInput(Unit) {
                        detectTapGestures(
                            onPress = {
                                when {
                                    // Sedang merekam (tahan/latch) → lepas atau
                                    // ketuk berikutnya menghentikan.
                                    rekaman.value != null -> {
                                        tryAwaitRelease()
                                        hentikanRekam()
                                    }
                                    mode.value == "catatan" -> {
                                        tryAwaitRelease()
                                        bulat.value = true
                                    }
                                    // Mode Video: tekan = merekam menempel
                                    // (latch), seperti WhatsApp.
                                    mode.value == "video" -> mulaiRekam()
                                    else -> {
                                        val mulai = SystemClock.elapsedRealtime()
                                        tryAwaitRelease()
                                        if (rekaman.value != null) {
                                            hentikanRekam()
                                        } else if (SystemClock.elapsedRealtime() - mulai < 500) {
                                            ambilFoto()
                                        }
                                    }
                                }
                            },
                            // Tahan di mode Foto = rekam video.
                            onLongPress = { if (mode.value == "foto") mulaiRekam() },
                        )
                    },
                contentAlignment = Alignment.Center,
            ) {
                Canvas(Modifier.fillMaxSize()) {
                    val r = size.minDimension / 2f
                    drawCircle(
                        color = Color.White.copy(alpha = 0.35f),
                        radius = r,
                        style = Stroke(width = 5f),
                    )
                    if (sedangRekam) {
                        drawArc(
                            color = Color.White,
                            startAngle = -90f,
                            sweepAngle = 360f * (durasi / 60f).coerceIn(0f, 1f),
                            useCenter = false,
                            style = Stroke(width = 5f),
                        )
                    }
                    drawCircle(
                        color = if (sedangRekam) Color(0xFFFF3B30) else Color.White,
                        radius = r * if (sedangRekam) 0.42f else 0.78f,
                    )
                }
            }

            Spacer(Modifier.height(12.dp))

            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                PilMode("Video", mode.value == "video") { mode.value = "video" }
                PilMode("Foto", mode.value == "foto") { mode.value = "foto" }
                PilMode("Catatan video", mode.value == "catatan") { mode.value = "catatan" }
            }
        }
    }
}

/** Perékam video bulat (PTV): mulai merekam otomatis, ketuk untuk stop+kirim. */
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
    val niatKirim = remember { mutableStateOf(true) }
    val siap = remember { mutableStateOf(false) }
    val durasi = remember { mutableIntStateOf(0) }
    var izin by remember { mutableStateOf(punyaIzin(context, Manifest.permission.CAMERA)) }
    var izinAudio by remember { mutableStateOf(punyaIzin(context, Manifest.permission.RECORD_AUDIO)) }
    var sudahMinta by remember { mutableStateOf(false) }

    val minta = rememberLauncherForActivityResult(
        ActivityResultContracts.RequestMultiplePermissions(),
    ) { hasil ->
        sudahMinta = true
        izin = hasil[Manifest.permission.CAMERA] == true
        izinAudio = hasil[Manifest.permission.RECORD_AUDIO] == true
    }

    LaunchedEffect(Unit) {
        if (!izin || !izinAudio) {
            minta.launch(
                arrayOf(Manifest.permission.CAMERA, Manifest.permission.RECORD_AUDIO),
            )
        }
    }

    fun mulai() {
        if (rekaman.value != null || !siap.value) return
        val f = File(context.cacheDir, "bulat_${System.currentTimeMillis()}.mp4")
        runCatching {
            var tunggu = recorder.prepareRecording(context, FileOutputOptions.Builder(f).build())
            if (izinAudio) tunggu = tunggu.withAudioEnabled()
            niatKirim.value = true
            rekaman.value = tunggu.start(ContextCompat.getMainExecutor(context)) { kejadian ->
                if (kejadian is VideoRecordEvent.Finalize) {
                    rekaman.value = null
                    val detik = (kejadian.recordingStats.recordedDurationNanos / 1_000_000_000L).toInt()
                    val jadi = niatKirim.value && !kejadian.hasError() && detik >= 1 && f.length() > 0
                    if (jadi) {
                        kirim.value(f.absolutePath, detik)
                    } else {
                        f.delete()
                        tutup.value()
                    }
                }
            }
        }.onFailure {
            f.delete()
            tutup.value()
        }
    }

    fun hentikan(kirimIni: Boolean) {
        niatKirim.value = kirimIni
        if (rekaman.value == null) tutup.value() else runCatching { rekaman.value?.stop() }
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

    LaunchedEffect(izin) {
        if (!izin) return@LaunchedEffect
        val p = ambilProvider(context)
        penyedia.value = p
        val pratinjau = Preview.Builder().build().also {
            it.surfaceProvider = previewView.surfaceProvider
        }
        p.unbindAll()
        runCatching {
            p.bindToLifecycle(
                lifecycleOwner, CameraSelector.DEFAULT_FRONT_CAMERA, pratinjau, videoCapture,
            )
            siap.value = true
        }
    }

    // Sesi siap = langsung merekam; pengguna tidak perlu menekan apa pun.
    LaunchedEffect(siap.value) { if (siap.value) mulai() }

    DisposableEffect(Unit) {
        onDispose {
            niatKirim.value = false
            runCatching { rekaman.value?.close() }
            rekaman.value = null
            runCatching { penyedia.value?.unbindAll() }
        }
    }

    LaunchedEffect(rekaman.value) {
        if (rekaman.value == null) return@LaunchedEffect
        durasi.value = 0
        while (true) {
            delay(1000)
            durasi.value += 1
            if (durasi.value >= 60) {
                hentikan(true)
                break
            }
        }
    }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(Color.Black)
            .windowInsetsPadding(WindowInsets.safeDrawing)
            // Ketuk di mana saja = stop + kirim. Tombol X di bawah
            // mengonsumsi ketukannya sendiri, jadi tidak ikut terkirim.
            .pointerInput(Unit) { detectTapGestures { hentikan(true) } },
        contentAlignment = Alignment.Center,
    ) {
        Box(
            modifier = Modifier
                .size(280.dp)
                .clip(CircleShape)
                .background(Color(0xFF141414)),
        ) {
            AndroidView(factory = { previewView }, modifier = Modifier.fillMaxSize())
        }

        Column(
            modifier = Modifier.align(Alignment.TopCenter).padding(top = 28.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            Row(
                modifier = Modifier
                    .clip(RoundedCornerShape(50))
                    .background(Color.Black.copy(alpha = 0.5f))
                    .padding(horizontal = 12.dp, vertical = 5.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Box(Modifier.size(9.dp).clip(CircleShape).background(Color(0xFFFF3B30)))
                Spacer(Modifier.size(6.dp))
                Text("${mmss(durasi.value)} / 1:00", color = Color.White, fontSize = 13.sp)
            }
        }

        IconButton(
            onClick = { hentikan(false) },
            modifier = Modifier.align(Alignment.TopStart),
        ) {
            Icon(Icons.Filled.Close, "Batal", tint = Color.White)
        }

        Text(
            text = "Ketuk untuk mengirim",
            color = Color.White.copy(alpha = 0.75f),
            fontSize = 13.sp,
            modifier = Modifier.align(Alignment.BottomCenter).padding(bottom = 40.dp),
        )
    }
}

// ---------------------------------------------------------------- bagian

/** Media terakhir dari galeri untuk strip di atas shutter. */
private data class MediaGaleri(
    val uri: Uri,
    val jenis: String,
    val durasi: Int,
    val thumb: Bitmap?,
)

@Composable
private fun StripGaleri(
    media: List<MediaGaleri>,
    onPilih: (MediaGaleri) -> Unit,
    onBukaGaleri: () -> Unit,
) {
    LazyRow(
        modifier = Modifier.fillMaxWidth(),
        contentPadding = PaddingValues(horizontal = 12.dp),
        horizontalArrangement = Arrangement.spacedBy(6.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        items(media, key = { it.uri.toString() }) { m ->
            Box(
                modifier = Modifier
                    .size(64.dp)
                    .clip(RoundedCornerShape(8.dp))
                    .background(Color.White.copy(alpha = 0.12f))
                    .clickable { onPilih(m) },
                contentAlignment = Alignment.Center,
            ) {
                m.thumb?.let {
                    Image(
                        bitmap = it.asImageBitmap(),
                        contentDescription = null,
                        modifier = Modifier.fillMaxSize(),
                        contentScale = ContentScale.Crop,
                    )
                }
                if (m.jenis == "video") {
                    Icon(
                        Icons.Filled.PlayArrow,
                        contentDescription = null,
                        tint = Color.White,
                        modifier = Modifier.size(22.dp),
                    )
                    if (m.durasi > 0) {
                        Text(
                            mmss(m.durasi),
                            color = Color.White,
                            fontSize = 10.sp,
                            modifier = Modifier
                                .align(Alignment.BottomEnd)
                                .padding(3.dp),
                        )
                    }
                }
            }
        }
        item {
            Box(
                modifier = Modifier
                    .size(64.dp)
                    .clip(RoundedCornerShape(8.dp))
                    .background(Color.White.copy(alpha = 0.12f))
                    .clickable(onClick = onBukaGaleri),
                contentAlignment = Alignment.Center,
            ) {
                Icon(IkonGaleri, "Buka galeri", tint = Color.White)
            }
        }
    }
}

@Composable
private fun PilMode(label: String, aktif: Boolean, onClick: () -> Unit) {
    Text(
        text = label,
        color = if (aktif) Color.Black else Color.White,
        fontSize = 13.sp,
        fontWeight = if (aktif) FontWeight.SemiBold else FontWeight.Normal,
        modifier = Modifier
            .clip(RoundedCornerShape(50))
            .background(if (aktif) Color.White else Color.White.copy(alpha = 0.15f))
            .clickable(onClick = onClick)
            .padding(horizontal = 14.dp, vertical = 7.dp),
    )
}

@Composable
private fun LayarIzin(pesan: String, onCobaLagi: () -> Unit, onTutup: () -> Unit) {
    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(Color.Black)
            .windowInsetsPadding(WindowInsets.safeDrawing)
            .padding(24.dp),
        contentAlignment = Alignment.Center,
    ) {
        Column(horizontalAlignment = Alignment.CenterHorizontally) {
            Text(pesan, color = Color.White, textAlign = TextAlign.Center)
            Spacer(Modifier.height(18.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                TombolKecil("Coba lagi", onCobaLagi)
                TombolKecil("Tutup", onTutup)
            }
        }
    }
}

@Composable
private fun TombolKecil(teks: String, onClick: () -> Unit) {
    Text(
        text = teks,
        color = Color.White,
        modifier = Modifier
            .clip(RoundedCornerShape(50))
            .background(Color.White.copy(alpha = 0.15f))
            .clickable(onClick = onClick)
            .padding(horizontal = 18.dp, vertical = 10.dp),
    )
}

// ------------------------------------------------------------- pembantu

// `MediaStore.MediaColumns.DURATION` baru ada sejak API 29, sedangkan
// kolom "duration" sendiri sudah lama ada di tabel files.
private const val KOLOM_DURASI = "duration"

/*
 * Tiga ikon kamera ini tidak ada di `material-icons-core` (hanya
 * Close & PlayArrow yang ada). Digambar dari path Material resmi,
 * pola yang sama dengan Ikon.kt, supaya tidak perlu ikut
 * material-icons-extended yang berat.
 */
private fun ikon(d: String): ImageVector = ImageVector.Builder(
    defaultWidth = 24.dp,
    defaultHeight = 24.dp,
    viewportWidth = 24f,
    viewportHeight = 24f,
).addPath(
    pathData = PathParser().parsePathString(d).toNodes(),
    fill = SolidColor(Color.White),
).build()

private val IkonKilat: ImageVector by lazy { ikon("M7 2v11h3v9l7-12h-4l4-8z") }

private val IkonKilatMati: ImageVector by lazy {
    ikon(
        "M3.27 3 2 4.27l5 5V13h3v9l3.58-6.14L17.73 20 19 18.73 3.27 3z" +
            "M17 10h-4l4-8H7v2.18l8.46 8.46L17 10z",
    )
}

private val IkonGantiKamera: ImageVector by lazy {
    ikon(
        "M20 4h-3.17L15 2H9L7.17 4H4c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h16" +
            "c1.1 0 2-.9 2-2V6c0-1.1-.9-2-2-2zm-8 13c-2.76 0-5-2.24-5-5H5" +
            "l2.5-2.5L10 12H8c0 2.21 1.79 4 4 4 .58 0 1.13-.13 1.62-.35l1.46 1.46" +
            "c-.95.56-2.05.89-3.08.89zm1.62-7.65L15 12h-2c0-2.21-1.79-4-4-4" +
            "-.58 0-1.13.13-1.62.35L5.92 6.89C6.87 6.33 7.97 6 9 6" +
            "c2.76 0 5 2.24 5 5h2l-2.38-2.35z",
    )
}

private val IkonGaleri: ImageVector by lazy {
    ikon(
        "M21 19V5c0-1.1-.9-2-2-2H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14" +
            "c1.1 0 2-.9 2-2zM8.5 13.5l2.5 3.01L14.5 12l4.5 6H5l3.5-4.5z",
    )
}

private fun mmss(detik: Int): String = "%d:%02d".format(detik / 60, detik % 60)

private fun punyaIzin(ctx: Context, izin: String): Boolean =
    ContextCompat.checkSelfPermission(ctx, izin) == PackageManager.PERMISSION_GRANTED

private fun izinBacaMedia(): Array<String> =
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
        arrayOf(
            Manifest.permission.READ_MEDIA_IMAGES,
            Manifest.permission.READ_MEDIA_VIDEO,
        )
    } else {
        arrayOf(Manifest.permission.READ_EXTERNAL_STORAGE)
    }

private fun punyaIzinMedia(ctx: Context): Boolean =
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
        punyaIzin(ctx, Manifest.permission.READ_MEDIA_IMAGES) ||
            punyaIzin(ctx, Manifest.permission.READ_MEDIA_VIDEO)
    } else {
        punyaIzin(ctx, Manifest.permission.READ_EXTERNAL_STORAGE)
    }

/**
 * `ProcessCameraProvider.getInstance` mengembalikan ListenableFuture.
 * Membungkusnya di coroutine lebih rapi daripada callback bertingkat,
 * dan tetap jalan tanpa `concurrent-futures-ktx`.
 */
private suspend fun ambilProvider(context: Context): ProcessCameraProvider =
    suspendCancellableCoroutine { lanjut ->
        val masaDepan = ProcessCameraProvider.getInstance(context)
        masaDepan.addListener(
            {
                try {
                    lanjut.resume(masaDepan.get())
                } catch (e: Throwable) {
                    lanjut.resumeWithException(e)
                }
            },
            ContextCompat.getMainExecutor(context),
        )
    }

/** Salin media galeri ke cacheDir: pemanggil butuh path absolut, bukan URI. */
private suspend fun salinKeCache(ctx: Context, uri: Uri, jenis: String): File? =
    withContext(Dispatchers.IO) {
        val ext = if (jenis == "video") "mp4" else "jpg"
        val f = File(ctx.cacheDir, "galeri_${System.currentTimeMillis()}.$ext")
        val berhasil = runCatching {
            ctx.contentResolver.openInputStream(uri)?.use { masuk ->
                f.outputStream().use { keluar -> masuk.copyTo(keluar) }
            } != null
        }.getOrDefault(false)
        if (berhasil && f.length() > 0) {
            f
        } else {
            f.delete()
            null
        }
    }

private suspend fun muatGaleri(ctx: Context): List<MediaGaleri> = withContext(Dispatchers.IO) {
    val kumpulan = MediaStore.Files.getContentUri("external")
    val kolom = arrayOf(
        MediaStore.Video.Media._ID,
        MediaStore.Files.FileColumns.MEDIA_TYPE,
        KOLOM_DURASI,
    )
    val pilih = "${MediaStore.Files.FileColumns.MEDIA_TYPE}=? OR " +
        "${MediaStore.Files.FileColumns.MEDIA_TYPE}=?"
    val args = arrayOf(
        MediaStore.Files.FileColumns.MEDIA_TYPE_IMAGE.toString(),
        MediaStore.Files.FileColumns.MEDIA_TYPE_VIDEO.toString(),
    )
    val hasil = ArrayList<MediaGaleri>(20)
    runCatching {
        ctx.contentResolver.query(
            kumpulan,
            kolom,
            pilih,
            args,
            "${MediaStore.Video.Media.DATE_ADDED} DESC",
        )?.use { kursor ->
            val iId = kursor.getColumnIndex(MediaStore.Video.Media._ID)
            val iJenis = kursor.getColumnIndex(MediaStore.Files.FileColumns.MEDIA_TYPE)
            val iDurasi = kursor.getColumnIndex(KOLOM_DURASI)
            while (hasil.size < 20 && kursor.moveToNext()) {
                val uri = ContentUris.withAppendedId(kumpulan, kursor.getLong(iId))
                val video = kursor.getInt(iJenis) == MediaStore.Files.FileColumns.MEDIA_TYPE_VIDEO
                hasil += MediaGaleri(
                    uri = uri,
                    jenis = if (video) "video" else "gambar",
                    durasi = if (video && iDurasi >= 0) {
                        (kursor.getLong(iDurasi) / 1000L).toInt()
                    } else {
                        0
                    },
                    thumb = thumbnail(ctx, uri),
                )
            }
        }
    }
    hasil
}

private fun thumbnail(ctx: Context, uri: Uri): Bitmap? = runCatching {
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
        ctx.contentResolver.loadThumbnail(uri, Size(160, 160), null)
    } else {
        // ponytail: API < 29 tidak punya loadThumbnail; cukup dekode
        // berukuran sangat kecil. Video jadi kotak kosong di sana.
        val opsi = BitmapFactory.Options().apply { inSampleSize = 8 }
        ctx.contentResolver.openInputStream(uri)?.use { BitmapFactory.decodeStream(it, null, opsi) }
    }
}.getOrNull()