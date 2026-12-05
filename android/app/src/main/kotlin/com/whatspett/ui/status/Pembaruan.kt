package com.whatspett.ui.status

import android.content.Context
import android.graphics.BitmapFactory
import android.net.Uri
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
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
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.whatspett.bridge.Pesan
import com.whatspett.bridge.Saluran
import com.whatspett.bridge.Whatspett
import com.whatspett.ui.main.AVATAR_ABU_GELAP
import com.whatspett.ui.main.AVATAR_ABU_TERANG
import com.whatspett.ui.main.AvatarSiluet
import com.whatspett.ui.main.IkonKamera
import com.whatspett.ui.theme.W_KacaNaik
import com.whatspett.ui.theme.W_Langit
import com.whatspett.ui.theme.W_Garis
import com.whatspett.ui.theme.W_Teks
import com.whatspett.ui.theme.W_OnLatar
import com.whatspett.ui.theme.W_OnLatarRedup
import com.whatspett.ui.theme.W_TeksKedua
import com.whatspett.ui.theme.W_TeksRedup
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/**
 * Layar "Pembaruan": kartu "Status saya" + daftar "Pembaruan terkini"
 * tegak seperti rancangan, lalu daftar Saluran.
 */
@Composable
fun Pembaruan(
    status: List<Pesan>,
    saluran: List<Saluran>,
    galatSaluran: String,
    namaSaya: String,
    fotoSaya: String,
    onBuatStatus: () -> Unit,
    onBukaStatus: (List<Pesan>, Int) -> Unit,
    onIkutiSaluran: (String) -> Unit,
    onSegarkanSaluran: () -> Unit,
    modifier: Modifier = Modifier,
    onCari: () -> Unit = {},
    onMenu: () -> Unit = {},
    belumDibacaSaluran: Map<String, Int> = emptyMap(),
    statusSaya: List<Pesan> = emptyList(),
    fotoOrang: Map<String, String> = emptyMap(),
) {
    // kelompok per pengirim; yang belum dilihat tampil lebih dulu.
    val kelompok = remember(status) { kelompokkan(status) }
    // Status sendiri tidak pernah masuk daftar "orang lain".
    val milikSendiri = remember(statusSaya) { statusSaya.sortedBy { it.waktu } }
    var ikut by remember { mutableStateOf(false) }

    Box(modifier.fillMaxSize()) {
        LazyColumn(
            Modifier.fillMaxSize(),
            contentPadding = PaddingValues(bottom = 110.dp),
        ) {
            item(key = "status-saya") {
                BarisStatusSaya(
                    nama = namaSaya,
                    foto = fotoSaya,
                    ada = milikSendiri.isNotEmpty(),
                    onKlik = onBuatStatus,
                )
            }

            item(key = "kepala-terkini") {
                Text(
                    "Pembaruan",
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.Bold,
                    color = W_OnLatar,
                    modifier = Modifier.padding(start = 20.dp, top = 20.dp, bottom = 6.dp),
                )
            }

            if (kelompok.isEmpty()) {
                item(key = "kosong-terkini") {
                    Text(
                        "Belum ada pembaruan dari kontak.",
                        style = MaterialTheme.typography.bodySmall,
                        color = W_OnLatarRedup,
                        modifier = Modifier.padding(horizontal = 20.dp, vertical = 8.dp),
                    )
                }
            } else {
                items(kelompok, key = { it.jid }) { g ->
                    BarisStatus(g, fotoOrang[g.jid] ?: fotoOrang[g.nama].orEmpty()) {
                        // Mulai dari status pertama yang belum dilihat.
                        onBukaStatus(g.daftar, g.daftar.indexOfFirst { !it.dibaca }.coerceAtLeast(0))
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
                    Text(
                        "Ikuti",
                        style = MaterialTheme.typography.labelLarge,
                        color = W_OnLatar,
                        modifier = Modifier.clickable { ikut = true }.padding(horizontal = 10.dp, vertical = 6.dp),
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
                .clickable(onClick = onBuatStatus),
            contentAlignment = Alignment.Center,
        ) {
            Icon(IkonKamera, contentDescription = "Buat status", tint = W_Teks, modifier = Modifier.size(26.dp))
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

// ---------------- Baris status ----------------

@Composable
private fun BarisStatusSaya(nama: String, foto: String, ada: Boolean, onKlik: () -> Unit) {
    Row(
        Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp, vertical = 8.dp)
            .clip(RoundedCornerShape(18.dp))
            .background(W_KacaNaik)
            .clickable(onClick = onKlik)
            .padding(12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box {
            Avatar(nama.ifBlank { "Saya" }, nama, foto, 54.dp)
            Box(
                Modifier.align(Alignment.BottomEnd).size(20.dp)
                    .clip(CircleShape).background(W_Langit),
                contentAlignment = Alignment.Center,
            ) {
                Icon(Icons.Filled.Add, contentDescription = null, tint = Color.White, modifier = Modifier.size(14.dp))
            }
        }
        Spacer(Modifier.width(14.dp))
        Column(Modifier.weight(1f)) {
            Text(
                "Status saya",
                style = MaterialTheme.typography.titleSmall,
                color = W_Teks,
                fontWeight = FontWeight.Bold,
            )
            Text(
                if (ada) "Ketuk untuk melihat status" else "Ketuk untuk menambahkan status",
                style = MaterialTheme.typography.bodySmall,
                color = W_TeksKedua,
            )
        }
    }
}

@Composable
private fun BarisStatus(g: Kelompok, foto: String, onKlik: () -> Unit) {
    // Foto profil dulu selalu kosong karena kolomnya diisi "". Kalau
    // kontaknya belum punya foto tersimpan, minta unduhkan sekali —
    // hasilnya mengalir balik lewat k.fotoOrang.
    LaunchedEffect(g.jid, foto) {
        if (foto.isEmpty() && g.jid.isNotBlank() && !g.jid.endsWith("@broadcast")) {
            Whatspett.muatFotoOrang(g.jid)
        }
    }
    Row(
        Modifier.fillMaxWidth().clickable(onClick = onKlik).padding(horizontal = 18.dp, vertical = 7.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        // Cincin status: biru aksen kalau masih ada yang belum dilihat,
        // pucat setelah semuanya dilihat — seperti rancangan.
        Box(
            Modifier.size(58.dp).clip(CircleShape)
                .background(if (g.baru) W_Langit else W_Garis)
                .padding(3.dp),
        ) {
            Avatar(g.nama, g.jid, foto, 52.dp)
        }
        Spacer(Modifier.width(14.dp))
        Column(Modifier.weight(1f)) {
            Text(
                g.nama,
                style = MaterialTheme.typography.bodyLarge,
                color = W_Teks,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Text(
                sejak(g.daftar.last().waktu),
                style = MaterialTheme.typography.bodySmall,
                color = W_TeksKedua,
            )
        }
    }
}

// ---------------- Saluran ----------------

@Composable
private fun BarisSaluran(s: Saluran, belum: Int) {
    Row(
        Modifier.fillMaxWidth().padding(horizontal = 18.dp, vertical = 9.dp),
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
private fun Lencana(n: Int) {
    Box(
        Modifier.background(W_Langit, CircleShape).padding(horizontal = 7.dp, vertical = 2.dp),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            if (n > 99) "99+" else "$n",
            style = MaterialTheme.typography.labelSmall,
            color = com.whatspett.ui.theme.W_LangitTua,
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
private fun Avatar(nama: String, kunci: String, foto: String, ukuran: Dp) {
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
            AvatarSiluet(grup = false)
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
