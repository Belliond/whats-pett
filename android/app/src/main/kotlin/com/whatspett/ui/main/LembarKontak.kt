@file:OptIn(androidx.compose.material3.ExperimentalMaterial3Api::class)

package com.whatspett.ui.main

import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.displayCutout
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.systemBars
import androidx.compose.foundation.layout.union
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.GridItemSpan
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.Person
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.whatspett.bridge.Pesan
import com.whatspett.ui.theme.W_Kaca
import com.whatspett.ui.theme.W_KacaNaik
import com.whatspett.ui.theme.W_Langit
import com.whatspett.ui.theme.W_Padat
import com.whatspett.ui.theme.W_Teks
import com.whatspett.ui.theme.W_TeksKedua
import com.whatspett.ui.theme.W_TeksRedup
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/**
 * Info kontak untuk percakapan pribadi: tentang, media, tautan, dokumen,
 * dan aksi yang sama dengan WhatsApp (bisukan, arsipkan, blokir, hapus).
 */
@Composable
internal fun LembarInfoKontak(
    nama: String,
    jid: String,
    tentang: String,
    foto: String,
    bisu: Boolean,
    arsip: Boolean,
    diblokir: Boolean,
    media: List<Pesan>,
    memuatMedia: Boolean,
    balasOtomatis: Boolean,
    aiSiap: Boolean,
    onTutup: () -> Unit,
    onBisu: (Boolean) -> Unit,
    onArsip: (Boolean) -> Unit,
    onBlokir: (Boolean) -> Unit,
    onHapus: () -> Unit,
    onKeMedia: (Pesan) -> Unit,
    onBalasOtomatis: (Boolean) -> Unit,
) {
    var tab by remember { mutableIntStateOf(0) }

    // Layar penuh: grid media dan daftar berkas butuh seluruh layar,
    // dan rancangan (layar 08) memakai halaman penuh, bukan lembar bawah.
    androidx.compose.ui.window.Dialog(
        onDismissRequest = onTutup,
        properties = androidx.compose.ui.window.DialogProperties(usePlatformDefaultWidth = false),
    ) {
        androidx.compose.material3.Surface(
            color = W_Padat.copy(alpha = 0.97f),
            modifier = Modifier.fillMaxSize(),
        ) {
        Column(
            Modifier
                .fillMaxSize()
                .windowInsetsPadding(WindowInsets.systemBars.union(WindowInsets.displayCutout))
                .verticalScroll(rememberScrollState())
                .padding(start = 20.dp, end = 20.dp, bottom = 28.dp),
        ) {
            Row(
                Modifier.fillMaxWidth().padding(vertical = 4.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                androidx.compose.material3.IconButton(onClick = onTutup) {
                    Icon(
                        Icons.AutoMirrored.Filled.ArrowBack,
                        contentDescription = "Kembali",
                        tint = W_Teks,
                    )
                }
                Text("Info kontak", style = MaterialTheme.typography.titleLarge, color = W_Teks)
            }
            Row(verticalAlignment = Alignment.CenterVertically) {
                Avatar(nama = judulChat(jid, nama), jid = jid, ukuran = 54.dp, foto = foto)
                Spacer(Modifier.width(14.dp))
                Column(Modifier.weight(1f)) {
                    Text(
                        judulChat(jid, nama),
                        style = MaterialTheme.typography.titleMedium,
                        color = W_Teks,
                    )
                    Text(
                        nomorRapi(jid),
                        style = MaterialTheme.typography.bodySmall,
                        color = W_TeksKedua,
                    )
                    if (tentang.isNotBlank()) {
                        Spacer(Modifier.height(2.dp))
                        Text(
                            tentang,
                            style = MaterialTheme.typography.bodySmall,
                            color = W_TeksRedup,
                            maxLines = 2,
                            overflow = TextOverflow.Ellipsis,
                        )
                    }
                }
            }

            Spacer(Modifier.height(18.dp))

            // Tab Media / Tautan / Dokumen.
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                listOf("Media", "Dokumen", "Tautan").forEachIndexed { i, label ->
                    val aktif = tab == i
                    Box(
                        Modifier
                            .clip(RoundedCornerShape(50))
                            .background(if (aktif) W_Langit else W_Kaca)
                            .clickable { tab = i }
                            .padding(horizontal = 14.dp, vertical = 7.dp),
                    ) {
                        Text(
                            label,
                            style = MaterialTheme.typography.labelLarge,
                            color = if (aktif) Color(0xFF152238) else W_TeksKedua,
                        )
                    }
                }
            }

            Spacer(Modifier.height(12.dp))

            val isi = remember(media, tab) {
                when (tab) {
                    0 -> media.filter { it.jenis in setOf("gambar", "video", "gif", "ptv") }
                    1 -> media.filter { it.jenis == "dokumen" }
                    else -> media.filter { it.jenis != "dokumen" && adaTautan(it.teks) }
                }
            }

            when {
                memuatMedia && media.isEmpty() -> Text(
                    "Memuat…",
                    style = MaterialTheme.typography.bodySmall,
                    color = W_TeksRedup,
                )
                isi.isEmpty() -> Text(
                    when (tab) {
                        0 -> "Belum ada media di percakapan ini."
                        1 -> "Belum ada tautan."
                        else -> "Belum ada dokumen."
                    },
                    style = MaterialTheme.typography.bodySmall,
                    color = W_TeksRedup,
                )
                tab == 0 -> {
                    // Media dikelompokkan per bulan, seperti rancangan.
                    val bulan = remember(isi) { kelompokBulan(isi) }
                    LazyVerticalGrid(
                        columns = GridCells.Fixed(3),
                        modifier = Modifier
                            .fillMaxWidth()
                            .height(((((isi.size + 2) / 3) + bulan.size) * 96).coerceAtMost(420).dp),
                        horizontalArrangement = Arrangement.spacedBy(4.dp),
                        verticalArrangement = Arrangement.spacedBy(4.dp),
                        // Tinggi dikunci supaya tidak bentrok dengan gulir
                        // lembar induk, jadi grid-nya sendiri yang digulir.
                        // Dulu `false`: media ke-10 dan seterusnya tidak
                        // bisa dijangkau sama sekali.
                        userScrollEnabled = true,
                    ) {
                        bulan.forEach { (label, daftar) ->
                            item(
                                key = "judul-$label",
                                span = { GridItemSpan(maxLineSpan) },
                            ) {
                                Text(
                                    label,
                                    style = MaterialTheme.typography.labelLarge,
                                    color = W_TeksKedua,
                                    modifier = Modifier.padding(top = 8.dp, bottom = 2.dp),
                                )
                            }
                            items(daftar.distinctBy { it.id }, key = { it.id }) { p ->
                                PetakMedia(p, onKetuk = { onKeMedia(p) })
                            }
                        }
                    }
                }
                else -> Column {
                    isi.take(60).forEach { p ->
                        BarisBerkas(p, onKetuk = { onKeMedia(p) })
                        HorizontalDivider(color = W_Kaca)
                    }
                }
            }

            Spacer(Modifier.height(18.dp))
            HorizontalDivider(color = W_Kaca)

            var konfirmasiHapus by remember { androidx.compose.runtime.mutableStateOf(false) }
            BarisBalasOtomatis(
                aktif = balasOtomatis,
                siap = aiSiap,
                onUbah = onBalasOtomatis,
            )
            HorizontalDivider(color = W_Kaca)
            AksiInfo(
                teks = if (bisu) "Bunyikan notifikasi" else "Bisukan notifikasi (1 minggu)",
                onKetuk = { onBisu(!bisu) },
            )
            AksiInfo(
                teks = if (arsip) "Keluarkan dari arsip" else "Arsipkan chat",
                onKetuk = { onArsip(!arsip) },
            )
            if (diblokir) {
                AksiInfo(teks = "Buka blokir kontak", bahaya = true, onKetuk = { onBlokir(false) })
            } else {
                AksiInfo(teks = "Blokir kontak", bahaya = true, onKetuk = { onBlokir(true) })
            }
            if (konfirmasiHapus) {
                AksiInfo(
                    teks = "Ketuk sekali lagi untuk menghapus chat",
                    bahaya = true,
                    onKetuk = { konfirmasiHapus = false; onHapus() },
                )
            } else {
                AksiInfo(
                    teks = "Hapus chat",
                    bahaya = true,
                    onKetuk = { konfirmasiHapus = true },
                )
            }
        }
        }
    }
}

private fun adaTautan(teks: String): Boolean {
    val t = teks.lowercase()
    return t.contains("http://") || t.contains("https://") || t.contains("www.")
}

/**
 * Kelompokkan media per bulan (terbaru dulu) dengan label "Bulan ini",
 * "Bulan lalu", atau nama bulan + tahun.
 */
internal fun kelompokBulan(isi: List<Pesan>): List<Pair<String, List<Pesan>>> {
    if (isi.isEmpty()) return emptyList()
    val kunci = java.text.SimpleDateFormat("yyyy-MM", java.util.Locale.US)
    val nama = java.text.SimpleDateFormat("MMMM yyyy", java.util.Locale("in", "ID"))
    val sekarang = kunci.format(java.util.Date())
    val lalu = kunci.format(
        java.util.Calendar.getInstance().apply { add(java.util.Calendar.MONTH, -1) }.time,
    )
    return isi.groupBy { kunci.format(java.util.Date(it.waktu)) }
        .entries
        .sortedByDescending { it.key }
        .map { (k, daftar) ->
            val label = when (k) {
                sekarang -> "Bulan ini"
                lalu -> "Bulan lalu"
                else -> nama.format(java.util.Date(daftar.first().waktu))
            }
            label to daftar
        }
}

@Composable
private fun AksiInfo(
    teks: String,
    bahaya: Boolean = false,
    onKetuk: () -> Unit,
) {
    Row(
        Modifier
            .fillMaxWidth()
            .clickable(onClick = onKetuk)
            .padding(vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(
            teks,
            style = MaterialTheme.typography.bodyLarge,
            color = if (bahaya) Color(0xFFE57373) else W_Teks,
        )
    }
}

/** Satu ubin media; memakai gambar asli bila sudah terunduh. */
@Composable
private fun PetakMedia(p: Pesan, onKetuk: () -> Unit) {
    val bmp by produceState<ImageBitmap?>(initialValue = null, p.mediaBerkas) {
        value = if (p.mediaBerkas.isEmpty()) null
        else withContext(Dispatchers.IO) { muatGambar(p.mediaBerkas, 300) }
    }
    Box(
        Modifier
            .aspectRatio(1f)
            .clip(RoundedCornerShape(8.dp))
            .background(W_KacaNaik)
            .clickable(onClick = onKetuk),
        contentAlignment = Alignment.Center,
    ) {
        val gambar = bmp
        if (gambar != null) {
            Image(
                bitmap = gambar,
                contentDescription = p.mediaNama.ifEmpty { "Media" },
                contentScale = ContentScale.Crop,
                modifier = Modifier.fillMaxWidth().aspectRatio(1f),
            )
        } else {
            Text(
                labelJenis(p.jenis),
                style = MaterialTheme.typography.labelSmall,
                color = W_TeksKedua,
            )
        }
    }
}

/** Satu baris tautan atau dokumen. */
@Composable
private fun BarisBerkas(p: Pesan, onKetuk: () -> Unit) {
    Row(
        Modifier
            .fillMaxWidth()
            .clickable(onClick = onKetuk)
            .padding(vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(Modifier.weight(1f)) {
            Text(
                when {
                    p.jenis == "dokumen" -> p.mediaNama.ifEmpty { "Dokumen" }
                    else -> potongTautan(p.teks)
                },
                style = MaterialTheme.typography.bodyMedium,
                color = W_Teks,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
            Text(
                listOf(waktuRapi(p.waktu), ukuranRapi(p.mediaUkuran))
                    .filter { it.isNotBlank() }
                    .joinToString(" · "),
                style = MaterialTheme.typography.labelSmall,
                color = W_TeksRedup,
            )
        }
        Spacer(Modifier.width(8.dp))
        Text(
            formatJam(p.waktu),
            style = MaterialTheme.typography.labelSmall,
            color = W_TeksRedup,
        )
    }
}

/** Ambil potongan teks mulai dari tautan pertama, supaya daftar rapi. */
private fun potongTautan(teks: String): String {
    val t = teks.trim()
    val i = listOf("http://", "https://", "www.")
        .map { t.lowercase().indexOf(it) }
        .filter { it >= 0 }
        .minOrNull() ?: return t.lineSequence().firstOrNull() ?: t
    return t.substring(i).lineSequence().firstOrNull()?.take(120) ?: t.substring(i)
}
