package com.whatspett.ui.kamera

import android.content.ContentValues
import android.content.Context
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.Canvas as Kanvas
import android.graphics.Matrix
import android.graphics.Paint as Cat
import android.graphics.Path as Jalur
import android.graphics.RectF
import android.graphics.Typeface
import android.os.Build
import android.os.Environment
import android.provider.MediaStore
import android.widget.MediaController
import android.widget.VideoView
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectDragGestures
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.gestures.rememberTransformableState
import androidx.compose.foundation.gestures.transformable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items as itemGrid
import androidx.compose.foundation.lazy.items as itemBar
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.PlayArrow
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.toArgb
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.IntSize
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.viewinterop.AndroidView
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.File
import kotlin.math.roundToInt

/*
 * Layar pratinjau + edit sebelum kirim: crop/putar, coret, teks, stiker,
 * HD, keterangan, dan pesan sekali lihat. Semua hasil ditulis ke cacheDir
 * (berkas asli tidak pernah ditimpa).
 */

private val HIJAU_KIRIM = Color(0xFF25D366)

/** Satu coretan jari. Titik disimpan ternormalisasi (0..1) terhadap gambar. */
private class Goresan(val warna: Color, val lebar: Float) {
    val titik = mutableStateListOf<Offset>()
}

private class TeksLapisan(isi: String) {
    var teks by mutableStateOf(isi)
    var x by mutableStateOf(0.5f)
    var y by mutableStateOf(0.5f)
    var warna by mutableStateOf(Color.White)
    // Tinggi huruf sebagai pecahan tinggi gambar.
    var ukuran by mutableStateOf(0.06f)
}

private class StikerLapisan(val bitmap: Bitmap) {
    var x by mutableStateOf(0.5f)
    var y by mutableStateOf(0.5f)
    var skala by mutableStateOf(0.3f)
}

/** Mode "Pilih" di layar pratinjau (satu berkas). */
@Composable
internal fun LayarPratinjau(
    media: MediaGaleri,
    onBatal: () -> Unit,
    onKirim: (berkas: String, keterangan: String, hd: Boolean, sekaliLihat: Boolean) -> Unit,
) {
    val ctx = LocalContext.current
    val dens = LocalDensity.current
    val skop = rememberCoroutineScope()
    val video = media.jenis == "video"

    var berkas by remember { mutableStateOf(media.jalur) }
    var bitmap by remember { mutableStateOf<Bitmap?>(null) }
    var memuat by remember { mutableStateOf(true) }

    var hd by remember { mutableStateOf(false) }
    var sekali by remember { mutableStateOf(false) }
    var keterangan by remember { mutableStateOf("") }
    var mengirim by remember { mutableStateOf(false) }
    var info by remember { mutableStateOf<String?>(null) }

    val goresan = remember { mutableStateListOf<Goresan>() }
    val lapisTeks = remember { mutableStateListOf<TeksLapisan>() }
    val lapisStiker = remember { mutableStateListOf<StikerLapisan>() }
    var modeCoret by remember { mutableStateOf(false) }
    var warnaCoret by remember { mutableStateOf(Color.White) }
    var menuPotong by remember { mutableStateOf(false) }
    var modeTeks by remember { mutableStateOf(false) }
    var isiTeks by remember { mutableStateOf("") }
    var modeStiker by remember { mutableStateOf(false) }
    var zum by remember { mutableStateOf(1f) }
    var geser by remember { mutableStateOf(Offset.Zero) }
    // Ukuran kotak pratinjau dalam px, dipakai untuk memotong "area terlihat".
    var wpx by remember { mutableStateOf(0f) }
    var hpx by remember { mutableStateOf(0f) }

    LaunchedEffect(media) {
        memuat = true
        val jalur = media.jalur ?: media.uri?.let { salinKeCache(ctx, it, media.jenis)?.absolutePath }
        berkas = jalur
        if (jalur != null && !video) {
            bitmap = withContext(Dispatchers.IO) { muatBitmap(jalur) }
        }
        memuat = false
    }

    val transformasi = rememberTransformableState { zumUbah, geserUbah, _ ->
        zum = (zum * zumUbah).coerceIn(1f, 5f)
        geser = if (zum <= 1f) Offset.Zero else geser + geserUbah
    }

    fun ulangPandangan() {
        zum = 1f
        geser = Offset.Zero
    }

    fun putar() {
        val b = bitmap ?: return
        // Memutar bitmap bisa memakan ratusan MB (8000 px ~ 190 MB
        // ARGB_8888); dulu dijalankan di main thread sampai ANR/OOM.
        skop.launch {
        val diputar = withContext(Dispatchers.Default) {
            Bitmap.createBitmap(
                b, 0, 0, b.width, b.height,
                Matrix().apply { postRotate(90f) },
                true,
            )
        }
        bitmap = diputar
        // Koordinat ternormalisasi ikut diputar 90° searah jarum jam supaya
        // coretan/teks/stiker tetap menempel pada objek yang sama.
        goresan.forEach { g ->
            val baru = g.titik.map { Offset(1f - it.y, it.x) }
            g.titik.clear()
            g.titik.addAll(baru)
        }
        lapisTeks.forEach { t -> val x = t.x; val y = t.y; t.x = 1f - y; t.y = x }
        lapisStiker.forEach { s -> val x = s.x; val y = s.y; s.x = 1f - y; s.y = x }
        ulangPandangan()
        }
    }

    fun potong(x0: Float, y0: Float, x1: Float, y1: Float) {
        val b = bitmap ?: return
        val kiri = (x0 * b.width).toInt().coerceIn(0, b.width - 1)
        val atas = (y0 * b.height).toInt().coerceIn(0, b.height - 1)
        val kanan = (x1 * b.width).toInt().coerceIn(kiri + 1, b.width)
        val bawah = (y1 * b.height).toInt().coerceIn(atas + 1, b.height)
        val lebar = kanan - kiri
        val tinggi = bawah - atas
        if (lebar < 32 || tinggi < 32) {
            info = "Area potong terlalu kecil"
            return
        }
        // Pemotongan bitmap juga berat; dibuat di luar main thread.
        skop.launch {
        bitmap = withContext(Dispatchers.Default) {
            Bitmap.createBitmap(b, kiri, atas, lebar, tinggi)
        }
        fun nx(x: Float) = ((x * b.width - kiri) / lebar).coerceIn(0f, 1f)
        fun ny(y: Float) = ((y * b.height - atas) / tinggi).coerceIn(0f, 1f)
        goresan.forEach { g ->
            val baru = g.titik.map { Offset(nx(it.x), ny(it.y)) }
            g.titik.clear()
            g.titik.addAll(baru)
        }
        lapisTeks.forEach { it.x = nx(it.x); it.y = ny(it.y) }
        lapisStiker.forEach { it.x = nx(it.x); it.y = ny(it.y) }
        ulangPandangan()
        }
    }

    // Potong persis bagian yang sedang terlihat (setelah zoom/geser).
    fun potongTampilan() {
        if (wpx <= 0f || hpx <= 0f) return
        fun isi(p: Float, tengah: Float, geserPx: Float) = (p - tengah - geserPx) / zum + tengah
        potong(
            (isi(0f, wpx / 2f, geser.x) / wpx).coerceIn(0f, 1f),
            (isi(0f, hpx / 2f, geser.y) / hpx).coerceIn(0f, 1f),
            (isi(wpx, wpx / 2f, geser.x) / wpx).coerceIn(0f, 1f),
            (isi(hpx, hpx / 2f, geser.y) / hpx).coerceIn(0f, 1f),
        )
    }

    fun potongKotak() {
        val b = bitmap ?: return
        val rasio = b.width.toFloat() / maxOf(1, b.height)
        if (rasio > 1f) {
            val f = 1f / rasio
            potong((1f - f) / 2f, 0f, (1f + f) / 2f, 1f)
        } else {
            potong(0f, (1f - rasio) / 2f, 1f, (1f + rasio) / 2f)
        }
    }

    fun kirim() {
        val jalur = berkas
        if (mengirim || jalur == null) return
        mengirim = true
        skop.launch {
            val hasil = withContext(Dispatchers.IO) {
                if (video) {
                    // Video tidak ditranskode (tanpa dependensi encoder):
                    // HD hanya penanda, berkas sudah pada kualitas rekaman.
                    jalur
                } else {
                    // Selalu ditulis ulang ke cacheDir (berkas asli tidak
                    // pernah ditimpa): HD = JPEG 95, non-HD = JPEG 80.
                    val dasar = bitmap ?: return@withContext null
                    val gabung = rasterkan(
                        dasar,
                        goresan.toList(),
                        lapisTeks.toList(),
                        lapisStiker.toList(),
                    )
                    tulisJpeg(ctx, gabung, hd)
                }
            }
            mengirim = false
            if (hasil != null) {
                onKirim(hasil, keterangan.trim(), hd, sekali)
            } else {
                info = "Gagal menyiapkan berkas"
            }
        }
    }

    fun simpan() {
        val jalur = berkas ?: return
        skop.launch {
            val ok = withContext(Dispatchers.IO) {
                if (video) {
                    salinVideoKeGaleri(ctx, File(jalur))
                } else {
                    val dasar = bitmap ?: return@withContext false
                    simpanGambar(
                        ctx,
                        rasterkan(dasar, goresan.toList(), lapisTeks.toList(), lapisStiker.toList()),
                    )
                }
            }
            info = if (ok) "Tersimpan di galeri" else "Gagal menyimpan"
        }
    }

    Column(Modifier.fillMaxSize().background(Color.Black)) {
        // ------------------------------------------------------ bar atas
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .windowInsetsPadding(WindowInsets.safeDrawing)
                .horizontalScroll(rememberScrollState())
                .padding(horizontal = 2.dp, vertical = 2.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = onBatal) {
                Icon(Icons.Filled.Close, "Tutup", tint = Color.White)
            }
            IconButton(onClick = { simpan() }) {
                Icon(IkonSimpan, "Simpan", tint = Color.White)
            }
            Text(
                text = "HD",
                color = if (hd) Color.Black else Color.White,
                fontSize = 13.sp,
                fontWeight = FontWeight.Bold,
                modifier = Modifier
                    .padding(horizontal = 2.dp)
                    .clip(CircleShape)
                    .background(if (hd) Color.White else Color.White.copy(alpha = 0.16f))
                    .clickable { hd = !hd }
                    .padding(horizontal = 10.dp, vertical = 5.dp),
            )
            if (!video) {
                IconButton(onClick = { menuPotong = !menuPotong; modeCoret = false }) {
                    Icon(
                        IkonPotong,
                        "Potong & putar",
                        tint = if (menuPotong) HIJAU_KIRIM else Color.White,
                    )
                }
                IconButton(onClick = { modeStiker = !modeStiker; modeTeks = false }) {
                    Icon(
                        IkonStiker,
                        "Stiker",
                        tint = if (modeStiker) HIJAU_KIRIM else Color.White,
                    )
                }
                Text(
                    text = "Aa",
                    color = if (modeTeks) HIJAU_KIRIM else Color.White,
                    fontSize = 16.sp,
                    fontWeight = FontWeight.Bold,
                    modifier = Modifier
                        .clip(CircleShape)
                        .clickable { modeTeks = !modeTeks; modeStiker = false }
                        .padding(horizontal = 10.dp, vertical = 6.dp),
                )
                IconButton(onClick = {
                    modeCoret = !modeCoret
                    if (modeCoret) ulangPandangan()
                }) {
                    Icon(
                        IkonCoret,
                        "Coret",
                        tint = if (modeCoret) HIJAU_KIRIM else Color.White,
                    )
                }
            }
            IconButton(onClick = { sekali = !sekali }) {
                Icon(
                    IkonSekali,
                    "Pesan sekali lihat",
                    tint = if (sekali) HIJAU_KIRIM else Color.White,
                )
            }
        }
        if (sekali) {
            Text(
                text = "Pesan sekali lihat",
                color = HIJAU_KIRIM,
                fontSize = 11.sp,
                modifier = Modifier.padding(start = 18.dp, bottom = 2.dp),
            )
        }

        // --------------------------------------------------- chip potong
        if (menuPotong && !video) {
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .horizontalScroll(rememberScrollState())
                    .padding(horizontal = 12.dp, vertical = 2.dp),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                TombolKecil("Putar 90°") { putar() }
                TombolKecil("Potong tampilan") { potongTampilan() }
                TombolKecil("Kotak 1:1") { potongKotak() }
            }
        }

        // ------------------------------------------------- coret: warna
        if (modeCoret) {
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 12.dp, vertical = 2.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                for (w in listOf(Color.White, Color(0xFFFF3B30), HIJAU_KIRIM, Color(0xFF1E88E5))) {
                    Box(
                        Modifier
                            .size(if (w == warnaCoret) 30.dp else 24.dp)
                            .clip(CircleShape)
                            .background(w)
                            .clickable { warnaCoret = w },
                    )
                }
                Spacer(Modifier.weight(1f))
                IconButton(onClick = { goresan.removeLastOrNull() }) {
                    Icon(IkonUndo, "Undo", tint = Color.White)
                }
                TombolKecil("Selesai") { modeCoret = false }
            }
        }

        // --------------------------------------------- teks: kotak isian
        if (modeTeks) {
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 12.dp, vertical = 4.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                BasicTextField(
                    value = isiTeks,
                    onValueChange = { isiTeks = it },
                    modifier = Modifier
                        .weight(1f)
                        .clip(RoundedCornerShape(8.dp))
                        .background(Color.White.copy(alpha = 0.12f))
                        .padding(horizontal = 10.dp, vertical = 8.dp),
                    textStyle = TextStyle(color = Color.White, fontSize = 14.sp),
                    cursorBrush = SolidColor(HIJAU_KIRIM),
                    maxLines = 2,
                    decorationBox = { isi ->
                        if (isiTeks.isEmpty()) {
                            Text("Tulis teks…", color = Color.White.copy(alpha = 0.5f), fontSize = 14.sp)
                        }
                        isi()
                    },
                )
                Spacer(Modifier.size(8.dp))
                TombolKecil("Tempel") {
                    val t = isiTeks.trim()
                    if (t.isNotEmpty()) {
                        lapisTeks.add(TeksLapisan(t))
                        isiTeks = ""
                        modeTeks = false
                        ulangPandangan()
                    }
                }
            }
        }

        // ------------------------------------------------------- stiker
        if (modeStiker) {
            val folder = remember { File(ctx.filesDir, "stiker") }
            val daftar = remember {
                folder.listFiles { f -> f.isFile && f.extension.equals("webp", true) }
                    ?.sortedBy { it.name }
                    ?.take(24)
                    ?: emptyList()
            }
            val gambar = remember { mutableStateMapOf<String, Bitmap>() }
            if (daftar.isEmpty()) {
                Text(
                    "Belum ada stiker. Impor paket stiker dulu.",
                    color = Color.White.copy(alpha = 0.7f),
                    fontSize = 12.sp,
                    modifier = Modifier.padding(horizontal = 14.dp, vertical = 4.dp),
                )
            } else {
                LazyRow(
                    modifier = Modifier.fillMaxWidth(),
                    contentPadding = PaddingValues(horizontal = 10.dp, vertical = 4.dp),
                    horizontalArrangement = Arrangement.spacedBy(6.dp),
                ) {
                    itemBar(daftar, key = { it.absolutePath }) { f ->
                        val bmp = gambar[f.absolutePath]
                        Box(
                            modifier = Modifier
                                .size(56.dp)
                                .clip(RoundedCornerShape(8.dp))
                                .background(Color.White.copy(alpha = 0.08f))
                                .clickable {
                                    val dipilih = bmp ?: runCatching {
                                        val o = BitmapFactory.Options().apply { inSampleSize = 2 }
                                        BitmapFactory.decodeFile(f.absolutePath, o)
                                    }.getOrNull()?.also { gambar[f.absolutePath] = it }
                                    if (dipilih != null) {
                                        lapisStiker.add(StikerLapisan(dipilih))
                                        modeStiker = false
                                        ulangPandangan()
                                    } else {
                                        info = "Stiker tidak terbaca"
                                    }
                                },
                            contentAlignment = Alignment.Center,
                        ) {
                            if (bmp != null) {
                                Image(
                                    bitmap = bmp.asImageBitmap(),
                                    contentDescription = null,
                                    modifier = Modifier.fillMaxSize(),
                                )
                            } else {
                                Text("WEBP", color = Color.White.copy(alpha = 0.5f), fontSize = 10.sp)
                            }
                        }
                    }
                }
            }
        }

        // ---------------------------------------------------- pratinjau
        BoxWithConstraints(
            modifier = Modifier
                .weight(1f)
                .fillMaxWidth()
                .padding(vertical = 2.dp),
            contentAlignment = Alignment.Center,
        ) {
            val b = bitmap
            when {
                memuat -> Text("Memuat…", color = Color.White.copy(alpha = 0.7f))
                video -> {
                    val jalur = berkas
                    if (jalur != null) {
                        AndroidView(
                            modifier = Modifier.fillMaxSize(),
                            factory = { c ->
                                VideoView(c).apply {
                                    setVideoPath(jalur)
                                    val kendali = MediaController(c)
                                    kendali.setAnchorView(this)
                                    setMediaController(kendali)
                                    setOnPreparedListener { pemutar ->
                                        pemutar.isLooping = true
                                        start()
                                    }
                                }
                            },
                        )
                    } else {
                        Text("Video tidak terbaca", color = Color.White.copy(alpha = 0.7f))
                    }
                }
                b == null -> Text("Gambar tidak terbaca", color = Color.White.copy(alpha = 0.7f))
                else -> {
                    val rasio = b.width.toFloat() / maxOf(1, b.height)
                    val wDp: Dp
                    val hDp: Dp
                    if (maxWidth / rasio <= maxHeight) {
                        wDp = maxWidth
                        hDp = maxWidth / rasio
                    } else {
                        hDp = maxHeight
                        wDp = maxHeight * rasio
                    }
                    val wIsi = with(dens) { wDp.toPx() }
                    val hIsi = with(dens) { hDp.toPx() }

                    Box(
                        modifier = Modifier
                            .size(wDp, hDp)
                            .onSizeChanged {
                                wpx = it.width.toFloat()
                                hpx = it.height.toFloat()
                            }
                            .clipToBounds()
                            .graphicsLayer {
                                scaleX = zum
                                scaleY = zum
                                translationX = geser.x
                                translationY = geser.y
                            }
                            .then(
                                if (modeCoret) Modifier else Modifier.transformable(transformasi),
                            ),
                    ) {
                        Canvas(Modifier.matchParentSize()) {
                            drawImage(
                                image = b.asImageBitmap(),
                                dstSize = IntSize(
                                    size.width.roundToInt(),
                                    size.height.roundToInt(),
                                ),
                            )
                            for (g in goresan) {
                                if (g.titik.isEmpty()) continue
                                val jalur = Path()
                                g.titik.forEachIndexed { i, t ->
                                    val x = t.x * size.width
                                    val y = t.y * size.height
                                    if (i == 0) jalur.moveTo(x, y) else jalur.lineTo(x, y)
                                }
                                drawPath(
                                    path = jalur,
                                    color = g.warna,
                                    style = Stroke(
                                        width = g.lebar * size.width,
                                        cap = StrokeCap.Round,
                                        join = StrokeJoin.Round,
                                    ),
                                )
                            }
                        }

                        if (modeCoret) {
                            // Lembar coret: drag menggambar, ketuk = titik.
                            Box(
                                modifier = Modifier
                                    .matchParentSize()
                                    .pointerInput(modeCoret, warnaCoret, wIsi) {
                                        val w = wIsi.coerceAtLeast(1f)
                                        val h = hIsi.coerceAtLeast(1f)
                                        fun n(p: Offset) = Offset(
                                            (p.x / w).coerceIn(0f, 1f),
                                            (p.y / h).coerceIn(0f, 1f),
                                        )
                                        detectDragGestures(
                                            onDragStart = { pos ->
                                                val g = Goresan(warnaCoret, 4.dp.toPx() / w)
                                                g.titik.add(n(pos))
                                                goresan.add(g)
                                            },
                                            onDrag = { ubah, _ ->
                                                ubah.consume()
                                                goresan.lastOrNull()?.titik?.add(n(ubah.position))
                                            },
                                        )
                                    }
                                    .pointerInput(modeCoret, warnaCoret, wIsi) {
                                        val w = wIsi.coerceAtLeast(1f)
                                        val h = hIsi.coerceAtLeast(1f)
                                        detectTapGestures { pos ->
                                            val g = Goresan(warnaCoret, 4.dp.toPx() / w)
                                            g.titik.add(
                                                Offset(
                                                    (pos.x / w).coerceIn(0f, 1f),
                                                    (pos.y / h).coerceIn(0f, 1f),
                                                ),
                                            )
                                            goresan.add(g)
                                        }
                                    },
                            )
                        }

                        // Teks: dipasang di tengah, lalu digeser jari.
                        for (t in lapisTeks) {
                            Box(
                                modifier = Modifier
                                    .fillMaxSize()
                                    .graphicsLayer {
                                        translationX = (t.x - 0.5f) * wIsi
                                        translationY = (t.y - 0.5f) * hIsi
                                    },
                                contentAlignment = Alignment.Center,
                            ) {
                                Text(
                                    text = t.teks,
                                    color = t.warna,
                                    fontWeight = FontWeight.Bold,
                                    textAlign = TextAlign.Center,
                                    fontSize = with(dens) { (t.ukuran * hIsi).toSp() },
                                    modifier = Modifier
                                        .pointerInput(t, wIsi, hIsi) {
                                            detectDragGestures { ubah, d ->
                                                ubah.consume()
                                                t.x = (t.x + d.x / wIsi).coerceIn(0.02f, 0.98f)
                                                t.y = (t.y + d.y / hIsi).coerceIn(0.02f, 0.98f)
                                            }
                                        },
                                )
                            }
                        }

                        // Stiker: sama, boleh digeser.
                        for (s in lapisStiker) {
                            Box(
                                modifier = Modifier
                                    .fillMaxSize()
                                    .graphicsLayer {
                                        translationX = (s.x - 0.5f) * wIsi
                                        translationY = (s.y - 0.5f) * hIsi
                                    },
                                contentAlignment = Alignment.Center,
                            ) {
                                Image(
                                    bitmap = s.bitmap.asImageBitmap(),
                                    contentDescription = null,
                                    contentScale = ContentScale.Fit,
                                    modifier = Modifier
                                        .size(with(dens) { (s.skala * wIsi).toDp() })
                                        .pointerInput(s, wIsi, hIsi) {
                                            detectDragGestures { ubah, d ->
                                                ubah.consume()
                                                s.x = (s.x + d.x / wIsi).coerceIn(0.02f, 0.98f)
                                                s.y = (s.y + d.y / hIsi).coerceIn(0.02f, 0.98f)
                                            }
                                        },
                                )
                            }
                        }
                    }
                }
            }
        }

        info?.let {
            Text(
                text = it,
                color = Color.White.copy(alpha = 0.8f),
                fontSize = 12.sp,
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 16.dp, vertical = 2.dp),
                textAlign = TextAlign.Center,
            )
        }

        // ------------------------------------------------------- bar bawah
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .windowInsetsPadding(WindowInsets.safeDrawing)
                .padding(horizontal = 8.dp, vertical = 6.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = { keterangan += "🙂" }) {
                Icon(IkonEmoji, "Emoji", tint = Color.White)
            }
            BasicTextField(
                value = keterangan,
                onValueChange = { keterangan = it },
                modifier = Modifier
                    .weight(1f)
                    .clip(RoundedCornerShape(50))
                    .background(Color.White.copy(alpha = 0.12f))
                    .padding(horizontal = 14.dp, vertical = 9.dp),
                textStyle = TextStyle(color = Color.White, fontSize = 14.sp),
                cursorBrush = SolidColor(HIJAU_KIRIM),
                maxLines = 4,
                decorationBox = { isi ->
                    if (keterangan.isEmpty()) {
                        Text(
                            "Tambah keterangan...",
                            color = Color.White.copy(alpha = 0.5f),
                            fontSize = 14.sp,
                        )
                    }
                    isi()
                },
            )
            Spacer(Modifier.size(8.dp))
            Box(
                modifier = Modifier
                    .size(46.dp)
                    .clip(CircleShape)
                    .background(if (mengirim) HIJAU_KIRIM.copy(alpha = 0.5f) else HIJAU_KIRIM)
                    .clickable(enabled = !mengirim) { kirim() },
                contentAlignment = Alignment.Center,
            ) {
                Icon(IkonKirimEditor, "Kirim", tint = Color.White)
            }
        }
    }
}

/** Grid pilih-banyak (tiga kolom, centang bernomor) lalu kirim sekaligus. */
@Composable
internal fun LayarPilihMedia(
    media: List<MediaGaleri>,
    onBatal: () -> Unit,
    onKirim: (
        jenis: String,
        berkas: String,
        durasi: Int,
        keterangan: String,
        hd: Boolean,
        sekaliLihat: Boolean,
    ) -> Unit,
    onSelesai: () -> Unit,
) {
    val ctx = LocalContext.current
    val skop = rememberCoroutineScope()
    val dipilih = remember { mutableStateListOf<MediaGaleri>() }
    var keterangan by remember { mutableStateOf("") }
    var hd by remember { mutableStateOf(false) }
    var sekali by remember { mutableStateOf(false) }
    var sibuk by remember { mutableStateOf(false) }
    var info by remember { mutableStateOf<String?>(null) }

    fun kirim() {
        if (dipilih.isEmpty() || sibuk) return
        sibuk = true
        val daftar = dipilih.toList()
        skop.launch {
            var jumlah = 0
            for ((i, m) in daftar.withIndex()) {
                val asal = m.uri
                val jalur = m.jalur
                    ?: (if (asal != null) salinKeCache(ctx, asal, m.jenis)?.absolutePath else null)
                    ?: continue
                // ponytail: banyak gambar dikirim apa adanya (tanpa editor
                // per-berkas); keterangan hanya menempel di berkas pertama.
                onKirim(m.jenis, jalur, m.durasi, if (i == 0) keterangan.trim() else "", hd, sekali)
                jumlah += 1
            }
            sibuk = false
            if (jumlah > 0) onSelesai() else info = "Media tidak terbaca"
        }
    }

    Column(Modifier.fillMaxSize().background(Color.Black)) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .windowInsetsPadding(WindowInsets.safeDrawing)
                .padding(horizontal = 4.dp, vertical = 2.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = onBatal) {
                Icon(Icons.Filled.Close, "Tutup", tint = Color.White)
            }
            Text("Pilih media", color = Color.White, fontSize = 16.sp, fontWeight = FontWeight.SemiBold)
            Spacer(Modifier.weight(1f))
            Text(
                "${dipilih.size} dipilih",
                color = Color.White.copy(alpha = 0.7f),
                fontSize = 12.sp,
                modifier = Modifier.padding(end = 12.dp),
            )
        }

        if (media.isEmpty()) {
            Box(Modifier.weight(1f).fillMaxWidth(), contentAlignment = Alignment.Center) {
                Text("Belum ada media", color = Color.White.copy(alpha = 0.7f))
            }
        } else {
            LazyVerticalGrid(
                columns = GridCells.Fixed(3),
                modifier = Modifier.weight(1f).fillMaxWidth(),
                contentPadding = PaddingValues(2.dp),
            ) {
                itemGrid(media, key = { it.kunci }) { m ->
                    val urut = dipilih.indexOf(m)
                    Box(
                        modifier = Modifier
                            .padding(2.dp)
                            .aspectRatio(1f)
                            .clip(RoundedCornerShape(6.dp))
                            .background(Color.White.copy(alpha = 0.08f))
                            .clickable {
                                if (urut >= 0) dipilih.remove(m) else dipilih.add(m)
                            },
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
                                modifier = Modifier.size(20.dp),
                            )
                        }
                        if (urut >= 0) {
                            Box(
                                modifier = Modifier
                                    .align(Alignment.TopEnd)
                                    .padding(4.dp)
                                    .size(22.dp)
                                    .clip(CircleShape)
                                    .background(HIJAU_KIRIM),
                                contentAlignment = Alignment.Center,
                            ) {
                                Text(
                                    "${urut + 1}",
                                    color = Color.White,
                                    fontSize = 11.sp,
                                    fontWeight = FontWeight.Bold,
                                )
                            }
                        }
                    }
                }
            }
        }

        info?.let {
            Text(
                text = it,
                color = Color.White.copy(alpha = 0.8f),
                fontSize = 12.sp,
                modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp),
                textAlign = TextAlign.Center,
            )
        }

        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 12.dp, vertical = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Text(
                text = "HD",
                color = if (hd) Color.Black else Color.White,
                fontSize = 13.sp,
                fontWeight = FontWeight.Bold,
                modifier = Modifier
                    .clip(CircleShape)
                    .background(if (hd) Color.White else Color.White.copy(alpha = 0.16f))
                    .clickable { hd = !hd }
                    .padding(horizontal = 10.dp, vertical = 5.dp),
            )
            Icon(
                IkonSekali,
                "Pesan sekali lihat",
                tint = if (sekali) HIJAU_KIRIM else Color.White,
                modifier = Modifier
                    .clip(CircleShape)
                    .clickable { sekali = !sekali }
                    .padding(6.dp),
            )
            if (sekali) {
                Text("Sekali lihat", color = HIJAU_KIRIM, fontSize = 11.sp)
            }
        }

        Row(
            modifier = Modifier
                .fillMaxWidth()
                .windowInsetsPadding(WindowInsets.safeDrawing)
                .padding(horizontal = 10.dp, vertical = 6.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            BasicTextField(
                value = keterangan,
                onValueChange = { keterangan = it },
                modifier = Modifier
                    .weight(1f)
                    .clip(RoundedCornerShape(50))
                    .background(Color.White.copy(alpha = 0.12f))
                    .padding(horizontal = 14.dp, vertical = 9.dp),
                textStyle = TextStyle(color = Color.White, fontSize = 14.sp),
                cursorBrush = SolidColor(HIJAU_KIRIM),
                maxLines = 2,
                decorationBox = { isi ->
                    if (keterangan.isEmpty()) {
                        Text(
                            "Tambah keterangan...",
                            color = Color.White.copy(alpha = 0.5f),
                            fontSize = 14.sp,
                        )
                    }
                    isi()
                },
            )
            Spacer(Modifier.size(8.dp))
            Text(
                text = if (sibuk) "Mengirim…" else "Kirim (${dipilih.size})",
                color = Color.White,
                fontSize = 14.sp,
                fontWeight = FontWeight.SemiBold,
                modifier = Modifier
                    .clip(RoundedCornerShape(50))
                    .background(if (dipilih.isEmpty()) HIJAU_KIRIM.copy(alpha = 0.4f) else HIJAU_KIRIM)
                    .clickable(enabled = dipilih.isNotEmpty() && !sibuk) { kirim() }
                    .padding(horizontal = 16.dp, vertical = 10.dp),
            )
        }
    }
}

// ------------------------------------------------------------- pengolahan

private fun muatBitmap(jalur: String): Bitmap? {
    val ukuran = BitmapFactory.Options().apply { inJustDecodeBounds = true }
    BitmapFactory.decodeFile(jalur, ukuran)
    var sampel = 1
    // ponytail: batasi sisi panjang ~8000 px supaya tidak OOM saat mengedit.
    while (ukuran.outWidth / (sampel * 2) >= 8000 || ukuran.outHeight / (sampel * 2) >= 8000) {
        sampel *= 2
    }
    val opsi = BitmapFactory.Options().apply {
        inSampleSize = sampel
        inPreferredConfig = Bitmap.Config.ARGB_8888
    }
    val bmp = runCatching { BitmapFactory.decodeFile(jalur, opsi) }.getOrNull() ?: return null
    return putarSesuaiExif(bmp, jalur)
}

/** Foto kamera sering hanya menandai rotasi di EXIF, bukan memorotasi piksel. */
private fun putarSesuaiExif(bmp: Bitmap, jalur: String): Bitmap = runCatching {
    val o = android.media.ExifInterface(jalur)
        .getAttributeInt(
            android.media.ExifInterface.TAG_ORIENTATION,
            android.media.ExifInterface.ORIENTATION_NORMAL,
        )
    val derajat = when (o) {
        android.media.ExifInterface.ORIENTATION_ROTATE_90 -> 90f
        android.media.ExifInterface.ORIENTATION_ROTATE_180 -> 180f
        android.media.ExifInterface.ORIENTATION_ROTATE_270 -> 270f
        else -> 0f
    }
    if (derajat == 0f) {
        bmp
    } else {
        Bitmap.createBitmap(
            bmp, 0, 0, bmp.width, bmp.height,
            Matrix().apply { postRotate(derajat) },
            true,
        )
    }
}.getOrDefault(bmp)

/** Menyatukan gambar + coretan + teks + stiker jadi satu bitmap baru. */
private fun rasterkan(
    dasar: Bitmap,
    goresan: List<Goresan>,
    teks: List<TeksLapisan>,
    stiker: List<StikerLapisan>,
): Bitmap {
    val keluar = Bitmap.createBitmap(dasar.width, dasar.height, Bitmap.Config.ARGB_8888)
    val kanvas = Kanvas(keluar)
    kanvas.drawBitmap(dasar, 0f, 0f, null)

    if (goresan.isNotEmpty()) {
        val cat = Cat(Cat.ANTI_ALIAS_FLAG).apply {
            style = Cat.Style.STROKE
            strokeCap = Cat.Cap.ROUND
            strokeJoin = Cat.Join.ROUND
        }
        for (g in goresan) {
            if (g.titik.isEmpty()) continue
            cat.color = g.warna.toArgb()
            cat.strokeWidth = (g.lebar * keluar.width).coerceAtLeast(1f)
            val jalur = Jalur()
            g.titik.forEachIndexed { i, t ->
                val x = t.x * keluar.width
                val y = t.y * keluar.height
                if (i == 0) jalur.moveTo(x, y) else jalur.lineTo(x, y)
            }
            kanvas.drawPath(jalur, cat)
        }
    }

    for (t in teks) {
        val cat = Cat(Cat.ANTI_ALIAS_FLAG).apply {
            color = t.warna.toArgb()
            textSize = (t.ukuran * keluar.height).coerceAtLeast(8f)
            typeface = Typeface.DEFAULT_BOLD
            textAlign = Cat.Align.CENTER
        }
        kanvas.drawText(t.teks, t.x * keluar.width, t.y * keluar.height, cat)
    }

    for (s in stiker) {
        val lebar = (s.skala * keluar.width).coerceAtLeast(8f)
        val tinggi = lebar * s.bitmap.height / maxOf(1, s.bitmap.width)
        val kiri = s.x * keluar.width - lebar / 2f
        val atas = s.y * keluar.height - tinggi / 2f
        kanvas.drawBitmap(s.bitmap, null, RectF(kiri, atas, kiri + lebar, atas + tinggi), null)
    }
    return keluar
}

/** HD = resolusi penuh JPEG 95; non-HD = sisi panjang maks 1600 px JPEG 80. */
private fun tulisJpeg(ctx: Context, bmp: Bitmap, hd: Boolean): String? {
    val siap = if (hd) {
        bmp
    } else {
        val sisi = maxOf(bmp.width, bmp.height)
        if (sisi <= 1600) {
            bmp
        } else {
            val f = 1600f / sisi
            Bitmap.createScaledBitmap(
                bmp,
                (bmp.width * f).toInt().coerceAtLeast(1),
                (bmp.height * f).toInt().coerceAtLeast(1),
                true,
            )
        }
    }
    val f = File(ctx.cacheDir, "siap_${System.currentTimeMillis()}.jpg")
    val ok = runCatching {
        f.outputStream().use {
            siap.compress(Bitmap.CompressFormat.JPEG, if (hd) 95 else 80, it)
        }
    }.getOrDefault(false)
    if (!ok || f.length() == 0L) {
        f.delete()
        return null
    }
    return f.absolutePath
}

private suspend fun simpanGambar(ctx: Context, bmp: Bitmap): Boolean =
    withContext(Dispatchers.IO) {
        runCatching {
            val nama = "WhatsPett_${System.currentTimeMillis()}.jpg"
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                val nilai = ContentValues().apply {
                    put(MediaStore.MediaColumns.DISPLAY_NAME, nama)
                    put(MediaStore.MediaColumns.MIME_TYPE, "image/jpeg")
                    put(
                        MediaStore.MediaColumns.RELATIVE_PATH,
                        Environment.DIRECTORY_PICTURES + "/WhatsPett",
                    )
                    put(MediaStore.MediaColumns.IS_PENDING, 1)
                }
                val uri = ctx.contentResolver
                    .insert(MediaStore.Images.Media.EXTERNAL_CONTENT_URI, nilai)
                    ?: return@runCatching false
                ctx.contentResolver.openOutputStream(uri)?.use {
                    bmp.compress(Bitmap.CompressFormat.JPEG, 95, it)
                }
                nilai.clear()
                nilai.put(MediaStore.MediaColumns.IS_PENDING, 0)
                ctx.contentResolver.update(uri, nilai, null, null)
                true
            } else {
                // ponytail: API < 29 tanpa izin tulis publik → folder app.
                val dir = ctx.getExternalFilesDir(Environment.DIRECTORY_PICTURES) ?: ctx.filesDir
                val f = File(dir, nama)
                f.outputStream().use { bmp.compress(Bitmap.CompressFormat.JPEG, 95, it) }
                f.length() > 0
            }
        }.getOrDefault(false)
    }

private suspend fun salinVideoKeGaleri(ctx: Context, asal: File): Boolean =
    withContext(Dispatchers.IO) {
        runCatching {
            val nama = "WhatsPett_${System.currentTimeMillis()}.mp4"
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                val nilai = ContentValues().apply {
                    put(MediaStore.MediaColumns.DISPLAY_NAME, nama)
                    put(MediaStore.MediaColumns.MIME_TYPE, "video/mp4")
                    put(
                        MediaStore.MediaColumns.RELATIVE_PATH,
                        Environment.DIRECTORY_MOVIES + "/WhatsPett",
                    )
                    put(MediaStore.MediaColumns.IS_PENDING, 1)
                }
                val uri = ctx.contentResolver
                    .insert(MediaStore.Video.Media.EXTERNAL_CONTENT_URI, nilai)
                    ?: return@runCatching false
                ctx.contentResolver.openOutputStream(uri)?.use { keluar ->
                    asal.inputStream().use { masuk -> masuk.copyTo(keluar) }
                }
                nilai.clear()
                nilai.put(MediaStore.MediaColumns.IS_PENDING, 0)
                ctx.contentResolver.update(uri, nilai, null, null)
                true
            } else {
                val dir = ctx.getExternalFilesDir(Environment.DIRECTORY_MOVIES) ?: ctx.filesDir
                asal.copyTo(File(dir, nama), overwrite = true)
                true
            }
        }.getOrDefault(false)
    }

// ------------------------------------------------------------------ ikon

private val IkonSimpan: ImageVector by lazy {
    ikon("M19 9h-4V3H9v6H5l7 7 7-7zM5 18v2h14v-2H5z")
}

private val IkonPotong: ImageVector by lazy {
    ikon(
        "M17 15h2V7c0-1.1-.9-2-2-2H9v2h8v8z" +
            "M7 17V1H5v4H1v2h4v10c0 1.1.9 2 2 2h10v4h2v-4h4v-2H7z",
    )
}

private val IkonCoret: ImageVector by lazy {
    ikon(
        "M7 14c-1.66 0-3 1.34-3 3 0 1.31-1.16 2-2 2 .92 1.22 2.49 2 4 2" +
            " 2.21 0 4-1.79 4-4 0-1.66-1.34-3-3-3zm13.71-9.37-1.34-1.34" +
            "c-.39-.39-1.02-.39-1.41 0L9 12.25 11.75 15l8.96-8.96c.39-.39.39-1.02 0-1.41z",
    )
}

private val IkonStiker: ImageVector by lazy {
    ikon(
        "M17.63 5.84C17.27 5.33 16.67 5 16 5L5 5.01C3.9 5.01 3 5.9 3 7v10" +
            "c0 1.1.9 1.99 2 1.99L16 19c.67 0 1.27-.33 1.63-.84L22 12l-4.37-6.16z",
    )
}

private val IkonSekali: ImageVector by lazy {
    ikon(
        "M18 8h-1V6c0-2.76-2.24-5-5-5S7 3.24 7 6v2H6c-1.1 0-2 .9-2 2v10" +
            "c0 1.1.9 2 2 2h12c1.1 0 2-.9 2-2V10c0-1.1-.9-2-2-2z" +
            "m-6 9c-1.1 0-2-.9-2-2s.9-2 2-2 2 .9 2 2-.9 2-2 2z" +
            "m3.1-9H8.9V6c0-1.71 1.39-3.1 3.1-3.1 1.71 0 3.1 1.39 3.1 3.1v2z",
    )
}

private val IkonUndo: ImageVector by lazy {
    ikon(
        "M12.5 8c-2.65 0-5.05.99-6.9 2.6L2 7v9h9l-3.62-3.62" +
            "c1.39-1.16 3.16-1.88 5.12-1.88 3.54 0 6.55 2.31 7.6 5.5l2.37-.78" +
            "C21.08 11.03 17.15 8 12.5 8z",
    )
}

private val IkonEmoji: ImageVector by lazy {
    ikon(
        "M11.99 2C6.47 2 2 6.48 2 12s4.47 10 9.99 10C17.52 22 22 17.52 22 12" +
            "S17.52 2 11.99 2zM12 20c-4.42 0-8-3.58-8-8s3.58-8 8-8 8 3.58 8 8" +
            "-3.58 8-8 8zm3.5-9c.83 0 1.5-.67 1.5-1.5S16.33 8 15.5 8 14 8.67 14 9.5" +
            "s.67 1.5 1.5 1.5zm-7 0c.83 0 1.5-.67 1.5-1.5S9.33 8 8.5 8 7 8.67 7 9.5" +
            " 7.67 11 8.5 11zm3.5 6.5c2.33 0 4.31-1.46 5.11-3.5H6.89" +
            "c.8 2.04 2.78 3.5 5.11 3.5z",
    )
}

private val IkonKirimEditor: ImageVector by lazy {
    ikon("M2.01 21 23 12 2.01 3 2 10l15 2-15 2z")
}