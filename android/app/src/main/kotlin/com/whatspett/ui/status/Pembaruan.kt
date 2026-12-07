package com.whatspett.ui.status

import android.content.Context
import android.graphics.BitmapFactory
import android.net.Uri
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowRight
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.whatspett.R
import com.whatspett.bridge.Pesan
import com.whatspett.bridge.Saluran
import com.whatspett.bridge.Whatspett
import com.whatspett.ui.main.AVATAR_ABU_GELAP
import com.whatspett.ui.main.AVATAR_ABU_TERANG
import com.whatspett.ui.main.IkonJelajah
import com.whatspett.ui.theme.W_Kaca
import com.whatspett.ui.theme.W_KacaNaik
import com.whatspett.ui.theme.W_KacaTepi
import com.whatspett.ui.theme.W_Langit
import com.whatspett.ui.theme.W_LangitTua
import com.whatspett.ui.theme.W_OnLatar
import com.whatspett.ui.theme.W_OnLatarRedup
import com.whatspett.ui.theme.W_StatusBaru
import com.whatspett.ui.theme.W_Teks
import com.whatspett.ui.theme.W_TeksKedua
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/** Lebar & tinggi kartu status, seperti tumpukan cerita di rancangan. */
private val LEBAR_KARTU = 112.dp
private val TINGGI_KARTU = 196.dp

/**
 * Layar "Pembaruan" seperti rancangan: judul, KORSEL kartu cerita
 * mendatar (kartu "Status saya" paling depan), lalu daftar Saluran.
 */
@Composable
fun Pembaruan(
    status: List<Pesan>,
    saluran: List<Saluran>,
    galatSaluran: String,
    onBuatStatus: () -> Unit,
    // Tombol kamera di sudut: membuka layar kamera status (bukan dialog
    // "Buat status" — itu dipakai kartu "Status saya").
    onKamera: () -> Unit,
    onBukaStatus: (List<Pesan>, Int) -> Unit,
    onIkutiSaluran: (String) -> Unit,
    onSegarkanSaluran: () -> Unit,
    modifier: Modifier = Modifier,
    onCari: () -> Unit = {},
    onMenu: () -> Unit = {},
    belumDibacaSaluran: Map<String, Int> = emptyMap(),
    statusSaya: List<Pesan> = emptyList(),
    // Foto profil per pengirim (kunci = jid) untuk cincin avatar status.
    fotoOrang: Map<String, String> = emptyMap(),
) {
    // Kelompok per pengirim; yang belum dilihat tampil lebih dulu.
    val kelompok = remember(status) { kelompokkan(status) }
    // Status sendiri tidak pernah masuk daftar "orang lain".
    val milikSendiri = remember(statusSaya) { statusSaya.sortedBy { it.waktu } }
    var ikut by remember { mutableStateOf(false) }

    Box(modifier.fillMaxSize()) {
        LazyColumn(
            Modifier.fillMaxSize(),
            contentPadding = PaddingValues(bottom = 110.dp),
        ) {
            item(key = "judul") {
                Text(
                    "Pembaruan",
                    style = MaterialTheme.typography.headlineSmall,
                    fontWeight = FontWeight.Bold,
                    color = W_OnLatar,
                    modifier = Modifier.padding(start = 20.dp, top = 14.dp, bottom = 12.dp),
                )
            }

            item(key = "kartu") {
                LazyRow(
                    Modifier.fillMaxWidth().height(TINGGI_KARTU),
                    contentPadding = PaddingValues(horizontal = 16.dp),
                    horizontalArrangement = Arrangement.spacedBy(10.dp),
                ) {
                    item(key = "saya") {
                        KartuSaya(milikSendiri.lastOrNull(), onBuatStatus)
                    }
                    items(kelompok, key = { it.jid }) { g ->
                        KartuStatus(g, fotoOrang[g.jid].orEmpty()) {
                            // Mulai dari status pertama yang belum dilihat.
                            onBukaStatus(g.daftar, g.daftar.indexOfFirst { !it.dibaca }.coerceAtLeast(0))
                        }
                    }
                }
            }

            item(key = "kepala-saluran") {
                Row(
                    Modifier.fillMaxWidth().padding(start = 20.dp, end = 6.dp, top = 24.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Text(
                        "Saluran",
                        style = MaterialTheme.typography.titleMedium,
                        fontWeight = FontWeight.Bold,
                        color = W_OnLatar,
                        modifier = Modifier.weight(1f),
                    )
                    IconButton(onClick = onSegarkanSaluran) {
                        Icon(Icons.Filled.Refresh, contentDescription = "Muat ulang saluran", tint = W_OnLatar)
                    }
                }
            }

            if (galatSaluran.isNotEmpty()) {
                item(key = "galat") {
                    Text(
                        galatSaluran,
                        style = MaterialTheme.typography.bodySmall,
                        color = W_OnLatarRedup,
                        modifier = Modifier.padding(horizontal = 20.dp, vertical = 8.dp),
                    )
                }
            }

            if (saluran.isEmpty()) {
                item(key = "kosong") {
                    Text(
                        "Belum mengikuti saluran",
                        style = MaterialTheme.typography.bodySmall,
                        color = W_OnLatarRedup,
                        modifier = Modifier.padding(horizontal = 20.dp, vertical = 10.dp),
                    )
                }
            } else {
                items(saluran, key = { it.jid }) { s ->
                    BarisSaluran(s, belumDibacaSaluran[s.jid] ?: 0)
                }
            }

            // "Temukan saluran": jalan masuk mengikuti saluran lewat tautan
            // undangan (rancangan menaruhnya di ujung daftar Saluran).
            item(key = "temukan-saluran") {
                BarisTemukanSaluran { ikut = true }
            }
        }

        // Tombol kamera: jalan pintas membuat status, seperti rancangan
        // (kotak putih membulat, bukan lingkaran).
        Box(
            Modifier
                .align(Alignment.BottomEnd)
                .padding(20.dp)
                .size(56.dp)
                .clip(RoundedCornerShape(18.dp))
                .background(W_KacaNaik)
                .clickable(onClick = onKamera),
            contentAlignment = Alignment.Center,
        ) {
            Icon(
                com.whatspett.ui.main.IkonKamera,
                contentDescription = "Buat status",
                tint = W_Teks,
                modifier = Modifier.size(26.dp),
            )
        }
    }

    if (ikut) {
        DialogIkuti(
            onTutup = { ikut = false },
            onSimpan = { ikut = false; onIkutiSaluran(it) },
        )
    }
}

/** Satu orang + seluruh statusnya, urut lama→baru seperti pemutar asli. */
private class Kelompok(
    val jid: String,
    val nama: String,
    val daftar: List<Pesan>,
) {
    val baru: Boolean get() = daftar.any { !it.dibaca }
}

private fun kelompokkan(status: List<Pesan>): List<Kelompok> =
    status.groupBy { it.pengirim.ifBlank { it.chatJid } }
        .map { (jid, isi) ->
            val urut = isi.sortedBy { it.waktu }
            Kelompok(jid, urut.last().nama.ifBlank { namaJid(jid) }, urut)
        }
        .sortedWith(compareByDescending<Kelompok> { it.baru }.thenByDescending { it.daftar.last().waktu })

// ponytail: LID tanpa nama tampil apa adanya, bukan angka mentah.
private fun namaJid(jid: String): String =
    if (jid.endsWith("@lid")) "Kontak tak dikenal" else jid.substringBefore('@')

/** "10 menit yang lalu" dari stempel waktu milidetik. */
private fun sejak(waktu: Long): String {
    if (waktu <= 0) return ""
    val detik = ((System.currentTimeMillis() - waktu) / 1000).coerceAtLeast(0)
    return when {
        detik < 60 -> "Baru saja"
        detik < 3_600 -> "${detik / 60} menit yang lalu"
        detik < 86_400 -> "${detik / 3_600} jam yang lalu"
        detik < 172_800 -> "Kemarin"
        else -> "${detik / 86_400} hari yang lalu"
    }
}

// ---------------- Kartu cerita ----------------

/**
 * Benar bila status ini punya berkas gambar yang bisa dipakai sampul.
 *
 * ponytail: video/gif juga dihitung, tapi bingkainya diambil lewat
 * MediaMetadataRetriever (lihat [dekodeSampul]).
 */
private fun adaSampul(jenis: String, berkas: String): Boolean =
    berkas.isNotEmpty() &&
        (jenis == "gambar" || jenis == "video" || jenis == "ptv" || jenis == "gif")

/** Sampul kartu: gambar langsung, video lewat satu bingkai pertama. */
private fun dekodeSampul(ctx: Context, jenis: String, berkas: String): ImageBitmap? =
    if (jenis == "gambar") dekodeGambar(ctx, berkas, 480) else dekodeVideo(berkas)

private fun dekodeVideo(berkas: String): ImageBitmap? {
    val r = android.media.MediaMetadataRetriever()
    return runCatching {
        r.setDataSource(berkas)
        r.getFrameAtTime(0, android.media.MediaMetadataRetriever.OPTION_CLOSEST_SYNC)
    }.getOrNull()?.let { bmp ->
        val sisi = maxOf(bmp.width, bmp.height)
        val pas = if (sisi > 480) {
            android.graphics.Bitmap.createScaledBitmap(bmp, bmp.width * 480 / sisi, bmp.height * 480 / sisi, true)
                .also { if (it !== bmp) bmp.recycle() }
        } else {
            bmp
        }
        pas.asImageBitmap()
    }.also { r.release() }
}

/** Bingkai kartu: gambar sampul + selubung gelap supaya teks terbaca. */
@Composable
private fun BingkaiKartu(
    berkas: String,
    jenis: String,
    onKlik: () -> Unit,
    isi: @Composable BoxScope.() -> Unit,
) {
    val ctx = LocalContext.current
    val bmp by produceState<ImageBitmap?>(null, berkas) {
        value = if (adaSampul(jenis, berkas)) {
            withContext(Dispatchers.IO) { dekodeSampul(ctx, jenis, berkas) }
        } else {
            null
        }
    }
    Box(
        Modifier.width(LEBAR_KARTU).height(TINGGI_KARTU)
            .clip(RoundedCornerShape(18.dp))
            .background(Brush.linearGradient(listOf(AVATAR_ABU_TERANG, AVATAR_ABU_GELAP)))
            .clickable(onClick = onKlik),
    ) {
        bmp?.let { Image(it, contentDescription = null, contentScale = ContentScale.Crop, modifier = Modifier.fillMaxSize()) }
        Box(
            Modifier.fillMaxSize()
                .background(Brush.verticalGradient(listOf(Color.Transparent, Color(0x80000000)))),
        )
        isi()
    }
}

/** Kartu paling depan: status sendiri, seperti rancangan. */
@Composable
private fun KartuSaya(terakhir: Pesan?, onKlik: () -> Unit) {
    val gambar = terakhir?.mediaBerkas.orEmpty()
    val jenis = terakhir?.jenis.orEmpty()
    BingkaiKartu(gambar, jenis, onKlik = onKlik) {
        // Belum ada status bergambar: pakai lanskap bawaan.
        if (!adaSampul(jenis, gambar)) {
            Image(
                painterResource(R.drawable.latar),
                contentDescription = null,
                contentScale = ContentScale.Crop,
                modifier = Modifier.fillMaxSize(),
            )
        }
        Column(
            Modifier.align(Alignment.Center).padding(horizontal = 8.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            Box(
                Modifier.size(38.dp).clip(CircleShape).background(W_KacaNaik),
                contentAlignment = Alignment.Center,
            ) {
                Icon(Icons.Filled.Add, contentDescription = null, tint = W_Teks, modifier = Modifier.size(22.dp))
            }
            Spacer(Modifier.height(8.dp))
            Text(
                "Status saya",
                style = MaterialTheme.typography.labelLarge,
                fontWeight = FontWeight.Bold,
                color = Color.White,
                textAlign = TextAlign.Center,
            )
            Text(
                if (terakhir != null) "Ketuk untuk melihat status" else "Ketuk untuk menambah status",
                style = MaterialTheme.typography.labelSmall,
                color = Color(0xE0FFFFFF),
                textAlign = TextAlign.Center,
            )
        }
    }
}

/** Kartu satu kontak: sampul + nama + waktu di bawah, seperti rancangan. */
@Composable
private fun KartuStatus(g: Kelompok, foto: String, onKlik: () -> Unit) {
    // Foto profil pengirim status diunduh menyusul. Tanpa ini kartu
    // selalu bersiluet walaupun WhatsApp menampilkan fotonya.
    LaunchedEffect(g.jid, foto) {
        if (foto.isEmpty() && g.jid.isNotBlank()) Whatspett.muatFotoOrang(g.jid)
    }
    val p = g.daftar.last()
    BingkaiKartu(p.mediaBerkas, p.jenis, onKlik = onKlik) {
        // Cincin foto profil seperti WhatsApp: hijau bila belum dilihat,
        // putih bila sudah. Kotak luar 49 dp = 40 dp foto + 2×2 dp celah
        // + 2×2,5 dp cincin.
        Box(
            Modifier.align(Alignment.TopCenter).padding(top = 12.dp)
                .size(49.dp)
                .border(2.5.dp, if (g.baru) W_StatusBaru else W_KacaTepi, CircleShape)
                .padding(4.5.dp),
        ) {
            Avatar(g.nama, g.jid, foto, 40.dp)
        }
        // Status teks tanpa gambar: tulis isinya di tengah — di
        // antara cincin avatar dan nama, supaya tidak bertumpuk.
        if (!adaSampul(p.jenis, p.mediaBerkas) && p.teks.isNotBlank()) {
            Box(
                Modifier.fillMaxSize().padding(start = 10.dp, end = 10.dp, top = 58.dp, bottom = 42.dp),
                contentAlignment = Alignment.Center,
            ) {
                Text(
                    p.teks,
                    style = MaterialTheme.typography.bodySmall,
                    color = Color.White,
                    textAlign = TextAlign.Center,
                    maxLines = 4,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        }
        Column(Modifier.align(Alignment.BottomStart).padding(10.dp)) {
            Text(
                g.nama,
                style = MaterialTheme.typography.labelLarge,
                fontWeight = FontWeight.Bold,
                color = Color.White,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
            Text(
                sejak(p.waktu),
                style = MaterialTheme.typography.labelSmall,
                color = Color(0xE0FFFFFF),
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
    }
}

// ---------------- Saluran ----------------

@Composable
private fun BarisSaluran(s: Saluran, belum: Int) {
    // Rancangan 03 menaruh tiap saluran di kartu kaca sendiri; teksnya
    // navy, jadi tanpa kartu ia tenggelam di lanskap.
    Row(
        Modifier.fillMaxWidth().padding(horizontal = 14.dp, vertical = 4.dp)
            .clip(RoundedCornerShape(18.dp))
            .background(W_Kaca)
            .border(1.dp, W_KacaTepi, RoundedCornerShape(18.dp))
            .padding(horizontal = 12.dp, vertical = 9.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Avatar(s.nama.ifBlank { "Saluran" }, s.jid, "", 46.dp)
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(
                s.nama.ifBlank { "Saluran" },
                style = MaterialTheme.typography.titleSmall,
                color = W_Teks,
                fontWeight = FontWeight.Bold,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Text(
                s.deskripsi.ifBlank { if (s.pengikut > 0) "${s.pengikut} pengikut" else "" },
                style = MaterialTheme.typography.bodySmall,
                color = W_TeksKedua,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
        }
        if (belum > 0) {
            Spacer(Modifier.width(8.dp))
            Lencana(belum)
        }
    }
}

@Composable
private fun BarisTemukanSaluran(onKlik: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().padding(horizontal = 14.dp, vertical = 4.dp)
            .clip(RoundedCornerShape(16.dp))
            .background(W_Kaca)
            .clickable(onClick = onKlik)
            .padding(horizontal = 14.dp, vertical = 13.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(IkonJelajah, contentDescription = null, tint = W_Teks, modifier = Modifier.size(22.dp))
        Spacer(Modifier.width(14.dp))
        Text(
            "Temukan saluran",
            style = MaterialTheme.typography.bodyLarge,
            color = W_Teks,
            modifier = Modifier.weight(1f),
        )
        Icon(Icons.AutoMirrored.Filled.KeyboardArrowRight, contentDescription = null, tint = W_TeksKedua)
    }
}

@Composable
private fun Lencana(n: Int) {
    Box(
        Modifier.background(W_Langit, CircleShape).padding(horizontal = 7.dp, vertical = 2.dp),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            if (n > 99) "99+" else "$n",
            style = MaterialTheme.typography.labelSmall,
            color = W_LangitTua,
            fontWeight = FontWeight.Bold,
        )
    }
}

@Composable
private fun DialogIkuti(onTutup: () -> Unit, onSimpan: (String) -> Unit) {
    var tautan by remember { mutableStateOf("") }
    AlertDialog(
        onDismissRequest = onTutup,
        title = { Text("Ikuti saluran") },
        text = {
            OutlinedTextField(
                value = tautan,
                onValueChange = { tautan = it },
                label = { Text("Tautan undangan saluran") },
                singleLine = true,
            )
        },
        confirmButton = {
            TextButton(onClick = { if (tautan.isNotBlank()) onSimpan(tautan.trim()) }) { Text("Ikuti") }
        },
        dismissButton = { TextButton(onClick = onTutup) { Text("Batal") } },
    )
}

// ---------------- Avatar & gambar ----------------

// Avatar privat MainScreen tidak bisa dipakai dari paket lain, jadi
// versi kecil ini berdiri sendiri: siluet bawaan + foto bila terbaca.
@Composable
private fun Avatar(nama: String, kunci: String, foto: String, ukuran: androidx.compose.ui.unit.Dp) {
    val ctx = LocalContext.current
    val bmp by produceState<ImageBitmap?>(null, foto) {
        value = if (foto.isEmpty()) null else withContext(Dispatchers.IO) { dekodeGambar(ctx, foto, 200) }
    }
    Box(
        Modifier.size(ukuran).clip(CircleShape)
            .background(Brush.linearGradient(listOf(AVATAR_ABU_TERANG, AVATAR_ABU_GELAP))),
        contentAlignment = Alignment.Center,
    ) {
        val g = bmp
        if (g != null) {
            Image(g, contentDescription = null, contentScale = ContentScale.Crop, modifier = Modifier.fillMaxSize())
        } else {
            com.whatspett.ui.main.AvatarSiluet(grup = false)
        }
    }
}

/** Dekode berkas lokal, `file://` atau `content://` lalu kecilkan. */
private fun dekodeGambar(ctx: Context, berkas: String, maksSisi: Int): ImageBitmap? {
    val bmp = runCatching {
        if (berkas.startsWith("content://") || berkas.startsWith("file://")) {
            ctx.contentResolver.openInputStream(Uri.parse(berkas))?.use { BitmapFactory.decodeStream(it) }
        } else {
            BitmapFactory.decodeFile(berkas)
        }
    }.getOrNull() ?: return null
    // ponytail: skala setelah dekode; pindah ke inSampleSize kalau
    // foto besar mulai membuat lambat.
    val sisi = maxOf(bmp.width, bmp.height)
    val pas = if (sisi > maksSisi) {
        android.graphics.Bitmap.createScaledBitmap(
            bmp,
            bmp.width * maksSisi / sisi,
            bmp.height * maksSisi / sisi,
            true,
        ).also { if (it !== bmp) bmp.recycle() }
    } else {
        bmp
    }
    return pas.asImageBitmap()
}
