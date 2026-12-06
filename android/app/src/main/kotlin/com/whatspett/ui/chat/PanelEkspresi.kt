package com.whatspett.ui.chat

import android.content.Context
import android.graphics.BitmapFactory
import android.media.MediaMetadataRetriever
import android.os.Build
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.PathEffect
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.graphics.vector.PathParser
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.whatspett.ui.theme.W_Kaca
import com.whatspett.ui.theme.W_KacaNaik
import com.whatspett.ui.theme.W_KacaTepi
import com.whatspett.ui.theme.W_Langit
import com.whatspett.ui.theme.W_Malam
import com.whatspett.ui.theme.W_Padat
import com.whatspett.ui.theme.W_PadatNaik
import com.whatspett.ui.theme.W_Teks
import com.whatspett.ui.theme.W_TeksKedua
import com.whatspett.ui.theme.W_TeksRedup
import java.io.File
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/**
 * Panel emoji/stiker/GIF yang di-embed di atas kolom ketik.
 *
 * Sengaja BUKAN ModalBottomSheet: tinggi tetap supaya keyboard dan
 * panel bergantian tanpa menggeser percakapan.
 */
@Composable
fun PanelEkspresi(
    stiker: List<File>,
    onPilihStiker: (File) -> Unit,
    onImporStiker: () -> Unit,
    onBuatStiker: () -> Unit,
    onEmoji: (String) -> Unit,
    onGif: (String) -> Unit,
    modifier: Modifier = Modifier,
    onHapus: () -> Unit = {},
    onPilihGif: () -> Unit = {},
    // Nama berkas stiker yang ditandai favorit (pil "Favorit").
    favorit: Set<String> = emptySet(),
    // Hanya tab emoji (dipakai bilah balas status): stiker & GIF tidak
    // relevan di sana, jadi tab dan pencarian disembunyikan.
    hanyaEmoji: Boolean = false,
) {
    val ctx = LocalContext.current
    val prefs = remember(ctx) { ctx.getSharedPreferences("emoji_terakhir", Context.MODE_PRIVATE) }
    var tab by remember { mutableStateOf(TabEkspresi.EMOJI) }
    var cari by remember { mutableStateOf("") }
    var cariBuka by remember { mutableStateOf(false) }
    // Buka di kelompok pertama, bukan riwayat: riwayat kosong saat
    // pemakaian pertama dan WhatsApp pun tidak membuka panel kosong.
    var kategori by remember { mutableIntStateOf(0) }
    var terakhir by remember { mutableStateOf(bacaEmojiTerakhir(ctx)) }
    val fokus = remember { FocusRequester() }
    // Fokus otomatis supaya papan ketik langsung terbuka saat ikon cari diketuk.
    LaunchedEffect(cariBuka) { if (cariBuka) runCatching { fokus.requestFocus() } }

    val kueri = cari.trim()
    val daftarStiker = remember(stiker, kueri) {
        stiker.filter { kueri.isEmpty() || it.name.contains(kueri, true) }
    }
    val berkasGif by produceState(emptyList<File>(), ctx, tab) {
        value = withContext(Dispatchers.IO) {
            // Folder dibuat di sini: pengguna belum tentu pernah mengimpornya.
            File(ctx.filesDir, "gif").apply { mkdirs() }.listFiles()
                ?.filter { it.isFile && (it.extension.equals("gif", true) || it.extension.equals("mp4", true)) }
                ?.sortedByDescending { it.lastModified() }
                .orEmpty()
        }
    }
    val daftarGif = remember(berkasGif, kueri) {
        berkasGif.filter { kueri.isEmpty() || it.name.contains(kueri, true) }
    }
    val daftarEmoji = when {
        kueri.isNotEmpty() -> DaftarKelompokEmoji.filter { it.nama.contains(kueri, true) }.flatMap { it.emoji }
        kategori in DaftarKelompokEmoji.indices -> DaftarKelompokEmoji[kategori].emoji
        else -> terakhir
    }

    Column(
        modifier
            .fillMaxWidth()
            .height(300.dp)
            .clip(RoundedCornerShape(topStart = 16.dp, topEnd = 16.dp))
            // Latar dibuat tembus pandang (kaca): warna & tingkat
            // transparansi disetel oleh pembungkus Surface di layar chat,
            // jadi jangan dipekatkan lagi di sini.
            .background(Color.Transparent),
    ) {
        Box(Modifier.fillMaxWidth().height(1.dp).background(W_KacaTepi))

        // Emoji-saja: baris pencarian & pil tab disembunyikan supaya
        // tidak menawarkan stiker/GIF di bilah balas status.
        if (!hanyaEmoji) Row(
            Modifier.fillMaxWidth().padding(horizontal = 6.dp, vertical = 6.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            if (cariBuka) {
                KotakCari(cari, { cari = it }, Modifier.weight(1f).focusRequester(fokus))
                IkonKecil(IkonTutup, "Tutup pencarian", W_TeksKedua) { cariBuka = false; cari = "" }
            } else {
                IkonKecil(IkonCari, "Cari", W_TeksKedua) { cariBuka = true }
                Row(
                    Modifier.weight(1f).horizontalScroll(rememberScrollState()).padding(start = 4.dp),
                    horizontalArrangement = Arrangement.spacedBy(6.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Pil("Emoji", tab == TabEkspresi.EMOJI) { tab = TabEkspresi.EMOJI }
                    Pil("GIF", tab == TabEkspresi.GIF) { tab = TabEkspresi.GIF }
                    Pil("Stiker", tab == TabEkspresi.STIKER) { tab = TabEkspresi.STIKER }
                    // Pil favorit hanya muncul kalau ada isinya, seperti
                    // WhatsApp yang menyembunyikannya saat belum ada.
                    if (favorit.isNotEmpty()) {
                        Pil("Favorit", tab == TabEkspresi.FAVORIT) { tab = TabEkspresi.FAVORIT }
                    }
                    // ponytail: API hanya memberi satu daftar stiker, jadi tab "+"
                    // memakai daftar yang sama. Pisahkan saat sumbernya dibedakan.
                    if (stiker.isNotEmpty()) Pil("+", tab == TabEkspresi.BUATAN) { tab = TabEkspresi.BUATAN }
                }
                if (tab == TabEkspresi.STIKER) {
                    Text(
                        "Kelola",
                        style = MaterialTheme.typography.labelMedium,
                        color = W_Langit,
                        modifier = Modifier.clickable { onImporStiker() }.padding(horizontal = 8.dp, vertical = 6.dp),
                    )
                }
            }
        }

        Box(Modifier.weight(1f).fillMaxWidth()) {
            when (tab) {
                TabEkspresi.EMOJI -> BilahEmoji(
                    daftar = daftarEmoji,
                    kategori = kategori,
                    kosong = if (kueri.isNotEmpty()) {
                        "Tidak ada kelompok emoji yang cocok."
                    } else {
                        "Emoji yang terakhir dipakai akan muncul di sini."
                    },
                    onPilih = { e ->
                        onEmoji(e)
                        terakhir = (listOf(e) + terakhir.filter { it != e }).take(24)
                        prefs.edit().putString(KUNCI_TERAKHIR, terakhir.joinToString("\n")).apply()
                    },
                    onKategori = { kategori = it },
                    onHapus = onHapus,
                )
                TabEkspresi.GIF -> GridGif(daftarGif, onPilihGif, onGif)
                TabEkspresi.STIKER -> GridStiker(daftarStiker, onBuatStiker, null, onPilihStiker)
                TabEkspresi.FAVORIT -> GridStiker(
                    daftarStiker.filter { it.name in favorit },
                    onBuatStiker,
                    null,
                    onPilihStiker,
                )
                TabEkspresi.BUATAN -> GridStiker(daftarStiker, onBuatStiker, onImporStiker, onPilihStiker)
            }
        }
    }
}

private enum class TabEkspresi { EMOJI, GIF, STIKER, FAVORIT, BUATAN }

private const val KUNCI_TERAKHIR = "daftar"

/** Riwayat emoji disimpan sebagai satu string; emoji tidak mengandung "\n". */
private fun bacaEmojiTerakhir(ctx: Context): List<String> =
    ctx.getSharedPreferences("emoji_terakhir", Context.MODE_PRIVATE)
        .getString(KUNCI_TERAKHIR, null)
        ?.split('\n')
        ?.filter { it.isNotBlank() }
        ?.take(24)
        .orEmpty()

/** Grid emoji + bilah bawah (jam, kategori, backspace). */
@Composable
private fun BilahEmoji(
    daftar: List<String>,
    kategori: Int,
    kosong: String,
    onPilih: (String) -> Unit,
    onKategori: (Int) -> Unit,
    onHapus: () -> Unit,
) {
    Column(Modifier.fillMaxSize()) {
        if (daftar.isEmpty()) {
            Box(Modifier.weight(1f).fillMaxWidth(), contentAlignment = Alignment.Center) {
                Text(
                    kosong,
                    style = MaterialTheme.typography.bodySmall,
                    color = W_TeksRedup,
                    textAlign = TextAlign.Center,
                    modifier = Modifier.padding(horizontal = 24.dp),
                )
            }
        } else {
            LazyVerticalGrid(
                columns = GridCells.Fixed(8),
                modifier = Modifier.weight(1f).fillMaxWidth(),
                contentPadding = PaddingValues(horizontal = 6.dp, vertical = 4.dp),
            ) {
                items(daftar) { e ->
                    Surface(
                        onClick = { onPilih(e) },
                        color = Color.Transparent,
                        modifier = Modifier.padding(1.dp).aspectRatio(1f),
                    ) {
                        Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                            Text(e, fontSize = 21.sp)
                        }
                    }
                }
            }
        }
        Row(
            Modifier.fillMaxWidth().height(44.dp).background(W_PadatNaik.copy(alpha = 0.45f)),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            ItemBilah(IkonJam, "Emoji terakhir", kategori < 0) { onKategori(-1) }
            DaftarKelompokEmoji.forEachIndexed { i, k ->
                ItemBilah(k.ikon, k.nama, kategori == i) { onKategori(i) }
            }
            ItemBilah(IkonHapus, "Hapus", false, onHapus)
        }
    }
}

/** Grid stiker: kotak "Buat stiker" selalu di depan, lalu berkas pengguna. */
@Composable
private fun GridStiker(
    daftar: List<File>,
    onBuat: () -> Unit,
    onImpor: (() -> Unit)?,
    onPilih: (File) -> Unit,
) {
    LazyVerticalGrid(
        columns = GridCells.Fixed(4),
        modifier = Modifier.fillMaxSize(),
        contentPadding = PaddingValues(8.dp),
        horizontalArrangement = Arrangement.spacedBy(4.dp),
        verticalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        item(key = "buat") { KotakPutus("Buat stiker", onBuat, Modifier.aspectRatio(1f)) }
        if (onImpor != null) {
            item(key = "impor") { KotakPutus("Impor paket", onImpor, Modifier.aspectRatio(1f)) }
        }
        items(daftar, key = { it.absolutePath }) { f ->
            StikerItem(f) { onPilih(f) }
        }
    }
}

@Composable
private fun StikerItem(berkas: File, onClick: () -> Unit) {
    val bmp by produceState<ImageBitmap?>(null, berkas.absolutePath) {
        value = withContext(Dispatchers.IO) { muatPeta(berkas, 200) }
    }
    Surface(
        onClick = onClick,
        color = Color.Transparent,
        modifier = Modifier.aspectRatio(1f),
    ) {
        bmp?.let {
            Image(
                it,
                contentDescription = berkas.name,
                modifier = Modifier.fillMaxSize().padding(4.dp),
                contentScale = ContentScale.Fit,
            )
        }
    }
}

/** Grid GIF lokal (folder filesDir/gif) dengan kotak galeri di depan. */
@Composable
private fun GridGif(daftar: List<File>, onPilihGif: () -> Unit, onGif: (String) -> Unit) {
    LazyVerticalGrid(
        columns = GridCells.Fixed(3),
        modifier = Modifier.fillMaxSize(),
        contentPadding = PaddingValues(8.dp),
        horizontalArrangement = Arrangement.spacedBy(4.dp),
        verticalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        item(key = "galeri") {
            KotakPutus("Pilih dari galeri", onPilihGif, Modifier.aspectRatio(1f))
        }
        items(daftar, key = { it.absolutePath }) { f ->
            GifItem(f) { onGif(f.absolutePath) }
        }
    }
}

@Composable
private fun GifItem(berkas: File, onClick: () -> Unit) {
    val bmp by produceState<ImageBitmap?>(null, berkas.absolutePath) {
        value = withContext(Dispatchers.IO) { potret(berkas, 240) }
    }
    Box(
        Modifier.aspectRatio(1f).clip(RoundedCornerShape(10.dp)).background(W_Kaca)
            .clickable(onClick = onClick),
    ) {
        bmp?.let {
            Image(
                it,
                contentDescription = berkas.name,
                modifier = Modifier.fillMaxSize(),
                contentScale = ContentScale.Crop,
            )
        }
        Text(
            "GIF",
            fontSize = 9.sp,
            color = W_Teks,
            modifier = Modifier
                .align(Alignment.BottomStart)
                .padding(4.dp)
                .background(W_Malam.copy(alpha = 0.75f), RoundedCornerShape(4.dp))
                .padding(horizontal = 4.dp, vertical = 1.dp),
        )
    }
}

/** Kotak bergaris putus-putus untuk aksi (buat/impor/pilih dari galeri). */
@Composable
private fun KotakPutus(teks: String, onClick: () -> Unit, modifier: Modifier = Modifier) {
    Box(
        modifier
            .clip(RoundedCornerShape(12.dp))
            .clickable(onClick = onClick)
            .drawBehind {
                drawRoundRect(
                    color = W_KacaTepi,
                    cornerRadius = CornerRadius(12.dp.toPx()),
                    style = Stroke(1.dp.toPx(), pathEffect = PathEffect.dashPathEffect(floatArrayOf(8f, 6f))),
                )
            },
        contentAlignment = Alignment.Center,
    ) {
        Column(horizontalAlignment = Alignment.CenterHorizontally) {
            Icon(IkonPlus, null, Modifier.size(22.dp), tint = W_TeksKedua)
            Spacer(Modifier.height(6.dp))
            Text(
                teks,
                style = MaterialTheme.typography.labelSmall,
                color = W_TeksRedup,
                textAlign = TextAlign.Center,
            )
        }
    }
}

/** Pil kapsul tab; terpilih memakai kaca naik + garis langit. */
@Composable
private fun Pil(teks: String, aktif: Boolean, onClick: () -> Unit) {
    Surface(
        onClick = onClick,
        shape = CircleShape,
        color = if (aktif) W_KacaNaik else Color.Transparent,
        contentColor = if (aktif) W_Teks else W_TeksRedup,
        border = BorderStroke(1.dp, if (aktif) W_Langit.copy(alpha = 0.45f) else W_KacaTepi),
    ) {
        Text(
            teks,
            style = MaterialTheme.typography.labelMedium,
            modifier = Modifier.padding(horizontal = 12.dp, vertical = 6.dp),
        )
    }
}

@Composable
private fun IkonKecil(ikon: ImageVector, label: String, warna: Color, onClick: () -> Unit) {
    Box(
        Modifier.size(34.dp).clip(CircleShape).clickable(onClick = onClick),
        contentAlignment = Alignment.Center,
    ) {
        Icon(ikon, label, Modifier.size(19.dp), tint = warna)
    }
}

/** Satu sel bilah bawah; `weight` butuh scope Row. */
@Composable
private fun RowScope.ItemBilah(ikon: ImageVector, label: String, aktif: Boolean, onClick: () -> Unit) {
    Box(
        Modifier.weight(1f).fillMaxHeight().clickable(onClick = onClick),
        contentAlignment = Alignment.Center,
    ) {
        Icon(ikon, label, Modifier.size(19.dp), tint = if (aktif) W_Langit else W_TeksRedup)
    }
}

@Composable
private fun KotakCari(nilai: String, onUbah: (String) -> Unit, modifier: Modifier = Modifier) {
    BasicTextField(
        value = nilai,
        onValueChange = onUbah,
        modifier = modifier,
        singleLine = true,
        textStyle = TextStyle(color = W_Teks, fontSize = 13.sp),
        cursorBrush = SolidColor(W_Langit),
        decorationBox = { dalam ->
            Box(
                Modifier.fillMaxWidth().background(W_KacaNaik, RoundedCornerShape(50))
                    .padding(horizontal = 12.dp, vertical = 8.dp),
            ) {
                if (nilai.isEmpty()) Text("Cari…", fontSize = 13.sp, color = W_TeksRedup)
                dalam()
            }
        },
    )
}

// ponytail: dekode + skala di sini, tanpa cache lintas komposisi.
// Tambah LruCache/Coil kalau menggulir ribuan stiker mulai tersendat.
private fun muatPeta(berkas: File, maksSisi: Int): ImageBitmap? = runCatching {
    val tepi = BitmapFactory.Options().apply { inJustDecodeBounds = true }
    BitmapFactory.decodeFile(berkas.absolutePath, tepi)
    var skala = 1
    while (tepi.outWidth / skala > maksSisi || tepi.outHeight / skala > maksSisi) skala *= 2
    BitmapFactory.decodeFile(
        berkas.absolutePath,
        BitmapFactory.Options().apply { inSampleSize = skala },
    )?.asImageBitmap()
}.getOrNull()

/**
 * Thumbnail GIF/MP4 lokal.
 *
 * `ContentResolver.loadThumbnail` hanya menerima URI konten (API 29),
 * sedangkan berkas di sini ada di filesDir. MediaMetadataRetriever
 * berlaku sejak minSdk 24 untuk keduanya, jadi satu jalur saja.
 */
private fun potret(berkas: File, sisi: Int): ImageBitmap? {
    if (berkas.extension.equals("gif", true)) return muatPeta(berkas, sisi) // bingkai pertama
    val mmr = MediaMetadataRetriever()
    return runCatching {
        mmr.setDataSource(berkas.absolutePath)
        val bmp = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O_MR1) {
            mmr.getScaledFrameAtTime(0, MediaMetadataRetriever.OPTION_CLOSEST_SYNC, sisi, sisi)
        } else {
            mmr.getFrameAtTime(0)
        }
        bmp?.asImageBitmap()
    }.getOrNull().also { runCatching { mmr.release() } }
}

// Ikon vektor buatan sendiri: material-icons-core tidak punya jam,
// backspace, paw, dan bendera; menambah paket extended terlalu berat.
private fun ikon(d: String): ImageVector =
    ImageVector.Builder(
        defaultWidth = 24.dp,
        defaultHeight = 24.dp,
        viewportWidth = 24f,
        viewportHeight = 24f,
    ).addPath(
        pathData = PathParser().parsePathString(d).toNodes(),
        fill = SolidColor(Color.Black),
    ).build()

private val IkonCari: ImageVector by lazy {
    ikon("M15.5 14h-.79l-.28-.27C15.41 12.59 16 11.11 16 9.5 16 5.91 13.09 3 9.5 3S3 5.91 3 9.5 5.91 16 9.5 16c1.61 0 3.09-.59 4.23-1.57l.27.28v.79l5 4.99L20.49 19l-4.99-5zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z")
}

private val IkonTutup: ImageVector by lazy {
    ikon("M19 6.41 17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z")
}

private val IkonJam: ImageVector by lazy {
    ikon("M11.99 2C6.47 2 2 6.48 2 12s4.47 10 9.99 10C17.52 22 22 17.52 22 12S17.52 2 11.99 2zM12 20c-4.42 0-8-3.58-8-8s3.58-8 8-8 8 3.58 8 8-3.58 8-8 8zm.5-13H11v6l5.25 3.15.75-1.23-4.5-2.67z")
}

private val IkonHapus: ImageVector by lazy {
    ikon("M22 3H7c-.69 0-1.23.35-1.59.88L0 12l5.41 8.11c.36.53.9.89 1.59.89h15c1.1 0 2-.9 2-2V5c0-1.1-.9-2-2-2zm0 16H7.07L2.4 12l4.66-7H22v14zm-11.59-2L14 13.41 17.59 17 19 15.59 15.41 12 19 8.41 17.59 7 14 10.59 10.41 7 9 8.41 12.59 12 9 15.59z")
}

private val IkonPlus: ImageVector by lazy {
    ikon("M19 13h-6v6h-2v-6H5v-2h6V5h2v6h6v2z")
}

private val IkonSenyum: ImageVector by lazy {
    ikon("M11.99 2C6.47 2 2 6.48 2 12s4.47 10 9.99 10C17.52 22 22 17.52 22 12S17.52 2 11.99 2zM12 20c-4.42 0-8-3.58-8-8s3.58-8 8-8 8 3.58 8 8-3.58 8-8 8zm3.5-9c.83 0 1.5-.67 1.5-1.5S16.33 8 15.5 8 14 8.67 14 9.5s.67 1.5 1.5 1.5zm-7 0c.83 0 1.5-.67 1.5-1.5S9.33 8 8.5 8 7 8.67 7 9.5 7.67 11 8.5 11zm3.5 6.5c2.33 0 4.31-1.46 5.11-3.5H6.89c.8 2.04 2.78 3.5 5.11 3.5z")
}

private val IkonHewan: ImageVector by lazy {
    ikon("M4.5 9.5c1.38 0 2.5-1.12 2.5-2.5S5.88 4.5 4.5 4.5 2 5.62 2 7s1.12 2.5 2.5 2.5zm15 0c1.38 0 2.5-1.12 2.5-2.5S20.88 4.5 19.5 4.5 17 5.62 17 7s1.12 2.5 2.5 2.5zm-6-1c1.38 0 2.5-1.12 2.5-2.5S14.88 3.5 13.5 3.5 11 4.62 11 6s1.12 2.5 2.5 2.5zm-3 0C11.88 8.5 13 7.38 13 6s-1.12-2.5-2.5-2.5S8 4.62 8 6s1.12 2.5 2.5 2.5zm3 6.5c-2.33 0-4.31 1.46-5.11 3.5h10.22c-.8-2.04-2.78-3.5-5.11-3.5z")
}

private val IkonMakanan: ImageVector by lazy {
    ikon("M11 9H9V2H7v7H5V2H3v7c0 2.12 1.66 3.84 3.75 3.97V22h2.5v-9.03C11.34 12.84 13 11.12 13 9V2h-2v7zm5-3v8h2.5v8H21V2c-2.76 0-5 2.24-5 4z")
}

private val IkonAktivitas: ImageVector by lazy {
    ikon("M7 2v11h3v9l7-12h-4l4-8z")
}

private val IkonObjek: ImageVector by lazy {
    ikon("M9 21c0 .55.45 1 1 1h4c.55 0 1-.45 1-1v-1H9v1zm3-19C8.14 2 5 5.14 5 9c0 2.38 1.19 4.47 3 5.74V17c0 .55.45 1 1 1h6c.55 0 1-.45 1-1v-2.26c1.81-1.27 3-3.36 3-5.74 0-3.86-3.14-7-7-7z")
}

private val IkonSimbol: ImageVector by lazy {
    ikon("M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z")
}

private val IkonBendera: ImageVector by lazy {
    ikon("M14.4 6 14 4H5v17h2v-7h5.6l.4 2h7V6z")
}

/** Satu kelompok emoji; `ikon` dipakai di bilah bawah. */
private class KelompokEmoji(val nama: String, val ikon: ImageVector, val emoji: List<String>)

// Tabel disusun manual (tanpa pustaka): hanya urutan baku yang umum.
// Urutan deklarasi penting: `by lazy` di atas harus sudah dibuat.
private val DaftarKelompokEmoji = listOf(
    KelompokEmoji(
        "Senyum", IkonSenyum,
        listOf(
            "😀", "😃", "😄", "😁", "😆", "😅", "😂", "🤣", "😊", "😇",
            "🙂", "🙃", "😉", "😌", "😍", "🥰", "😘", "😗", "😙", "😚",
            "😋", "😛", "😝", "😜", "🤪", "🤨", "🧐", "🤓", "😎", "🥳",
            "😏", "😒", "😞", "😔", "😟", "😕", "🙁", "😣", "😖", "😫",
            "😩", "🥺", "😢", "😭", "😤", "😠", "😡", "🤬", "🤯", "😳",
            "🥵", "🥶", "😱", "😨", "😰", "😥", "😓", "🤗", "🤔", "🤭",
            "🤫", "🤥", "😶", "😐", "😑", "😬", "🙄", "😯", "😦", "😧",
            "😮", "😲", "🥱", "😴", "🤤", "😪", "😵", "🤐", "🥴", "🤢",
            "🤮", "🤧", "😷", "🤒", "🤕", "🤑", "🤠", "😈", "👿", "👻",
            "💀", "👽", "🤖", "💩",
        ),
    ),
    KelompokEmoji(
        "Hewan", IkonHewan,
        listOf(
            "🐶", "🐱", "🐭", "🐹", "🐰", "🦊", "🐻", "🐼", "🐨", "🐯",
            "🦁", "🐮", "🐷", "🐸", "🐵", "🐔", "🐧", "🐦", "🐤", "🦆",
            "🦅", "🦉", "🦇", "🐺", "🐗", "🐴", "🦄", "🐝", "🐛", "🦋",
            "🐌", "🐞", "🐢", "🐍", "🦎", "🐙", "🦑", "🐬", "🐳", "🐟",
            "🐠", "🐡", "🐊", "🐘", "🦏", "🐪", "🦒", "🐄", "🐖", "🐑",
            "🐓", "🌵", "🌲", "🌸", "🌻", "🌹", "🍀",
        ),
    ),
    KelompokEmoji(
        "Makanan", IkonMakanan,
        listOf(
            "🍏", "🍎", "🍐", "🍊", "🍋", "🍌", "🍉", "🍇", "🍓", "🍒",
            "🍑", "🍍", "🥥", "🥝", "🍅", "🥑", "🥦", "🥕", "🌽", "🌶️",
            "🥒", "🍄", "🥔", "🍞", "🥐", "🥖", "🧀", "🥚", "🍳", "🥞",
            "🍔", "🍟", "🍕", "🌭", "🥪", "🌮", "🍿", "🍩", "🍪", "🎂",
            "🍰", "🧁", "🍫", "🍬", "🍭", "🍦", "☕", "🍵", "🍺", "🍻",
            "🥂", "🍷", "🍸", "🍹", "🧊",
        ),
    ),
    KelompokEmoji(
        "Aktivitas", IkonAktivitas,
        listOf(
            "⚽", "🏀", "🏈", "⚾", "🎾", "🏐", "🏉", "🎱", "🏓", "🏸",
            "🥊", "🥋", "🏊", "🚴", "🏃", "🚶", "🧘", "🏋️", "🤸", "🚗",
            "🚕", "🚌", "🏎️", "🚓", "🚑", "🚒", "🚲", "🛵", "✈️", "🚀",
            "🛸", "🚁", "⛵", "🚢", "🏝️", "🎯", "🎮", "🎲", "🎼", "🎤",
            "🎧", "🎸", "🎹", "🎺", "🥁", "🎬", "📸", "🏆", "🥇", "🎉",
            "🎈",
        ),
    ),
    KelompokEmoji(
        "Objek", IkonObjek,
        listOf(
            "⌚", "📱", "💻", "⌨️", "🖥️", "🖨️", "🖱️", "💡", "🔦", "📷",
            "📹", "📺", "📻", "🔊", "🔔", "📢", "📣", "⏰", "⏳", "📡",
            "🔋", "🔌", "💾", "💿", "📀", "🧮", "📞", "☎️", "📟", "📠",
            "✉️", "📦", "📫", "📮", "📝", "✏️", "📌", "📎", "📏", "✂️",
            "🔒", "🔑", "🔨", "🛠️", "⚙️", "🧰", "🧲", "🧪", "🔬", "🔭",
            "💊", "💉", "🩹", "🚪", "🛏️", "🚽", "🧻", "🧴", "🧹", "🛒",
            "🎁", "🎀",
        ),
    ),
    KelompokEmoji(
        "Simbol", IkonSimbol,
        listOf(
            "❤️", "🧡", "💛", "💚", "💙", "💜", "🖤", "🤍", "🤎", "💔",
            "❣️", "💕", "💞", "💓", "💗", "💖", "💘", "💝", "☮️", "✝️",
            "☪️", "🕉️", "✡️", "🔯", "🕎", "☸️", "⚛️", "✨", "⭐", "🌟",
            "💫", "⚡", "🔥", "💥", "💦", "💨", "🔴", "🟠", "🟡", "🟢",
            "🔵", "🟣", "⚫", "⚪", "🟥", "🟧", "🟨", "🟩", "🟦", "🟪",
            "⬛", "⬜", "✅", "❌", "❗", "❓", "💯", "♻️", "⚠️", "▶️",
            "⏸️", "⏹️",
        ),
    ),
    KelompokEmoji(
        "Bendera", IkonBendera,
        listOf(
            "🇮🇩", "🇲🇾", "🇸🇬", "🇹🇭", "🇻🇳", "🇵🇭", "🇯🇵", "🇰🇷", "🇨🇳", "🇮🇳",
            "🇸🇦", "🇦🇪", "🇬🇧", "🇺🇸", "🇨🇦", "🇦🇺", "🇳🇱", "🇩🇪", "🇫🇷", "🇮🇹",
            "🇪🇸", "🇧🇷", "🇲🇽", "🇹🇷", "🇪🇬", "🇿🇦", "🇳🇿", "🇵🇹", "🇷🇺", "🇺🇳",
        ),
    ),
)