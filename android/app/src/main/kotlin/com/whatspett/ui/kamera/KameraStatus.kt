package com.whatspett.ui.kamera

import android.Manifest
import android.annotation.SuppressLint
import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.camera.core.Camera
import androidx.camera.core.CameraSelector
import androidx.camera.core.ImageCapture
import androidx.camera.core.ImageCaptureException
import androidx.camera.core.Preview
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
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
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
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Close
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
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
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
 * Kamera khusus tab Status, sesuai rancangan "Kamera Status".
 *
 * Berbeda dari [KameraCepat] (dipakai chat):
 *   - pilihan bawah Teks | Foto | Video, bukan Video | Foto | Catatan;
 *   - tidak ada layar sunting/pratinjau — jepretan LANGSUNG dikirim ke
 *     status, dan tidak ada tombol "sekali lihat" (status bukan pesan);
 *   - pilihan galeri memakai pemilih sistem (PickVisualMedia), jadi
 *     tidak perlu izin baca media — hanya izin kamera.
 * Semua berkas ditulis ke cacheDir.
 */

/** Layar kamera status: jepret foto/rekam video, atau pilih dari galeri. */
@Composable
fun KameraStatus(
    onTutup: () -> Unit,
    // Tab "Teks": alihkan ke penulis status teks.
    onTeks: () -> Unit,
    // Hasil jepretan/pilihan galeri, langsung dikirim ke status.
    onKirim: (berkas: String, jenis: String) -> Unit,
) {
    val context = LocalContext.current
    val lifecycleOwner = LocalLifecycleOwner.current
    val kirim = rememberUpdatedState(onKirim)
    val tutup = rememberUpdatedState(onTutup)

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
    // "foto" (jepret) atau "video" (rekam). "Teks" bukan mode di sini —
    // ia meninggalkan layar ini.
    var mode by remember { mutableStateOf("foto") }
    var izinKamera by remember {
        mutableStateOf(punyaIzin(context, Manifest.permission.CAMERA))
    }
    var sudahMinta by remember { mutableStateOf(false) }

    val rekaman = remember { mutableStateOf<Recording?>(null) }
    var durasi by remember { mutableIntStateOf(0) }
    val sedangRekam = rekaman.value != null

    fun ambilFoto() {
        val f = File(context.cacheDir, "status_${System.currentTimeMillis()}.jpg")
        val opsi = ImageCapture.OutputFileOptions.Builder(f).build()
        imageCapture.takePicture(
            opsi,
            ContextCompat.getMainExecutor(context),
            object : ImageCapture.OnImageSavedCallback {
                override fun onImageSaved(output: ImageCapture.OutputFileResults) {
                    if (f.length() > 0) {
                        kirim.value(f.absolutePath, "gambar")
                        tutup.value()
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

    // Izin mikrofon diperiksa tepat di atas pemanggilan; lint tidak
    // mengenali helper punyaIzin(), jadi peringatannya dibungkam.
    @SuppressLint("MissingPermission")
    fun mulaiRekam() {
        if (rekaman.value != null) return
        val f = File(context.cacheDir, "status_${System.currentTimeMillis()}.mp4")
        runCatching {
            var tunggu = recorder.prepareRecording(context, FileOutputOptions.Builder(f).build())
            // Tanpa izin mikrofon, rekaman tetap jalan (hanya tanpa suara).
            if (punyaIzin(context, Manifest.permission.RECORD_AUDIO)) {
                tunggu = tunggu.withAudioEnabled()
            }
            rekaman.value = tunggu.start(ContextCompat.getMainExecutor(context)) { kejadian ->
                if (kejadian is VideoRecordEvent.Finalize) {
                    rekaman.value = null
                    val nano = kejadian.recordingStats.recordedDurationNanos
                    val jadi = !kejadian.hasError() && nano >= 1_000_000_000L && f.length() > 0
                    if (jadi) {
                        kirim.value(f.absolutePath, "video")
                        tutup.value()
                    } else {
                        f.delete()
                    }
                }
            }
        }.onFailure { f.delete() }
    }

    fun hentikanRekam() {
        runCatching { rekaman.value?.stop() }
    }

    val mintaIzin = rememberLauncherForActivityResult(
        ActivityResultContracts.RequestPermission(),
    ) { diberi ->
        sudahMinta = true
        izinKamera = diberi
    }

    LaunchedEffect(Unit) {
        if (!izinKamera) mintaIzin.launch(Manifest.permission.CAMERA)
    }

    if (!izinKamera && sudahMinta) {
        LayarIzin(
            pesan = "Izin kamera diperlukan untuk membuat status foto dan video.",
            onCobaLagi = { mintaIzin.launch(Manifest.permission.CAMERA) },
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
            kotlinx.coroutines.awaitCancellation()
        } finally {
            runCatching { penyedia.unbindAll() }
        }
    }

    DisposableEffect(Unit) {
        onDispose { runCatching { rekaman.value?.close() } }
    }

    LaunchedEffect(flash) { imageCapture.flashMode = flash }

    // Senter mengikuti tombol kilat: nyala saat mode ON, tidak berlaku di
    // kamera depan (tidak punya lampu).
    LaunchedEffect(flash, lensDepan, kamera.value) {
        val k = kamera.value ?: return@LaunchedEffect
        val nyala = flash == ImageCapture.FLASH_MODE_ON && !lensDepan
        runCatching { k.cameraControl.enableTorch(nyala) }
    }

    // Timer dari state rekaman yang sebenarnya, bukan tebakan gestur.
    LaunchedEffect(rekaman.value) {
        if (rekaman.value == null) return@LaunchedEffect
        durasi = 0
        while (true) {
            delay(1000)
            durasi += 1
        }
    }

    val pilihMedia = rememberLauncherForActivityResult(
        ActivityResultContracts.PickVisualMedia(),
    ) { uri ->
        if (uri != null) {
            val jenis =
                if (context.contentResolver.getType(uri)?.startsWith("video") == true) "video" else "gambar"
            // Pemilih sistem memberi content://; jalur kirim status sudah
            // menyalinnya ke cache sendiri.
            kirim.value(uri.toString(), jenis)
            tutup.value()
        }
    }

    BackHandler(enabled = true) { tutup.value() }

    Box(Modifier.fillMaxSize().background(Color.Black)) {
        AndroidView(factory = { previewView }, modifier = Modifier.fillMaxSize())

        // ------------------------------------------------------ bar atas
        Row(
            modifier = Modifier
                .align(Alignment.TopStart)
                .fillMaxWidth()
                .windowInsetsPadding(WindowInsets.safeDrawing)
                .padding(horizontal = 4.dp, vertical = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = { tutup.value() }) {
                Icon(Icons.Filled.Close, "Tutup", tint = Color.White)
            }
            Spacer(Modifier.weight(1f))
            IconButton(onClick = {
                flash = when (flash) {
                    ImageCapture.FLASH_MODE_OFF -> ImageCapture.FLASH_MODE_ON
                    ImageCapture.FLASH_MODE_ON -> ImageCapture.FLASH_MODE_AUTO
                    else -> ImageCapture.FLASH_MODE_OFF
                }
                runCatching { imageCapture.flashMode = flash }
                runCatching {
                    kamera.value?.cameraControl?.enableTorch(
                        flash == ImageCapture.FLASH_MODE_ON && !lensDepan,
                    )
                }
            }) {
                Icon(
                    if (flash == ImageCapture.FLASH_MODE_OFF) IkonKilatStatusMati else IkonKilatStatus,
                    when (flash) {
                        ImageCapture.FLASH_MODE_ON -> "Lampu kilat: nyala"
                        ImageCapture.FLASH_MODE_AUTO -> "Lampu kilat: otomatis"
                        else -> "Lampu kilat: mati"
                    },
                    tint = if (flash == ImageCapture.FLASH_MODE_AUTO) Color(0xFF8FD3FF) else Color.White,
                )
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
                .padding(bottom = 14.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            // Galeri (kiri) — jepret (tengah) — balik kamera (kanan),
            // seperti rancangan.
            Row(
                modifier = Modifier.fillMaxWidth().padding(horizontal = 30.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                BulatKecil(onClick = {
                    pilihMedia.launch(
                        PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageAndVideo),
                    )
                }) {
                    Icon(IkonGaleri, "Buka galeri", tint = Color.White)
                }

                Spacer(Modifier.weight(1f))

                Box(
                    modifier = Modifier
                        .size(84.dp)
                        .pointerInput(mode) {
                            detectTapGestures(
                                onTap = {
                                    if (mode == "video") {
                                        if (rekaman.value != null) hentikanRekam() else mulaiRekam()
                                    } else {
                                        ambilFoto()
                                    }
                                },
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

                Spacer(Modifier.weight(1f))

                BulatKecil(onClick = {
                    lensDepan = !lensDepan
                    // Kamera depan tidak punya lampu; kilat "on" akan macet.
                    if (lensDepan) flash = ImageCapture.FLASH_MODE_OFF
                }) {
                    Icon(IkonGantiKamera, "Ganti kamera", tint = Color.White)
                }
            }

            Spacer(Modifier.height(18.dp))

            // Teks | Foto | Video.
            Row(
                modifier = Modifier
                    .clip(RoundedCornerShape(50))
                    .background(Color.White.copy(alpha = 0.18f))
                    .padding(4.dp),
            ) {
                Segmen("Teks", false) { tutup.value(); onTeks() }
                Segmen("Foto", mode == "foto") { mode = "foto" }
                Segmen("Video", mode == "video") { mode = "video" }
            }
        }
    }
}

@Composable
private fun BulatKecil(onClick: () -> Unit, isi: @Composable () -> Unit) {
    Box(
        modifier = Modifier
            .size(52.dp)
            .clip(CircleShape)
            .background(Color.White.copy(alpha = 0.18f))
            .clickable(onClick = onClick),
        contentAlignment = Alignment.Center,
        content = { isi() },
    )
}

@Composable
private fun Segmen(label: String, aktif: Boolean, onClick: () -> Unit) {
    Text(
        text = label,
        color = if (aktif) Color.Black else Color.White,
        fontSize = 14.sp,
        fontWeight = if (aktif) FontWeight.SemiBold else FontWeight.Normal,
        modifier = Modifier
            .clip(RoundedCornerShape(50))
            .background(if (aktif) Color.White else Color.Transparent)
            .clickable(onClick = onClick)
            .padding(horizontal = 22.dp, vertical = 8.dp),
    )
}

// Path Material resmi (sama dengan KameraCepat) — material-icons-core
// tidak punya ikon kilat.
private val IkonKilatStatus: ImageVector by lazy {
    ikon("M7 2v11h3v9l7-12h-4l4-8z")
}

private val IkonKilatStatusMati: ImageVector by lazy {
    ikon(
        "M3.27 3 2 4.27l5 5V13h3v9l3.58-6.14L17.73 20 19 18.73 3.27 3z" +
            "M17 10h-4l4-8H7v2.18l8.46 8.46L17 10z",
    )
}
