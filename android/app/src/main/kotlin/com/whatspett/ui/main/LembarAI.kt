package com.whatspett.ui.main

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.ui.text.TextStyle
import com.whatspett.bridge.Chat
import com.whatspett.bridge.Kontak
import com.whatspett.bridge.SetelanAsistenAI
import com.whatspett.ui.theme.W_Bahaya
import com.whatspett.ui.theme.W_KacaNaik
import com.whatspett.ui.theme.W_KacaTepi
import com.whatspett.ui.theme.W_Langit
import com.whatspett.ui.theme.W_Teks
import com.whatspett.ui.theme.W_TeksKedua
import com.whatspett.ui.theme.W_TeksRedup

/**
 * Dialog setelan asisten AI "R bot".
 *
 * Semua isian disimpan LOKAL di perangkat lewat jembatan Go. Kunci API
 * hanya bisa ditulis, tidak pernah ditampilkan kembali.
 */
@Composable
internal fun DialogAsistenAI(
    ai: SetelanAsistenAI,
    onTutup: () -> Unit,
    onSimpan: (
        url: String, model: String, nama: String, gaya: String, status: String, kunci: String, pemilik: String,
        penyedia: String, modelGemini: String, modelOpenRouter: String, modelGroq: String,
        kunciGemini: String, kunciOpenRouter: String, kunciGroq: String,
    ) -> Unit,
    kontak: List<Kontak> = emptyList(),
    chats: List<Chat> = emptyList(),
    balasOtomatis: Set<String> = emptySet(),
    onBalasOtomatis: (jid: String, on: Boolean) -> Unit = { _, _ -> },
    onBalasOtomatisBanyak: (jids: List<String>, on: Boolean) -> Unit = { _, _ -> },
    bolehSimpan: Boolean = true,
) {
    var url by remember(ai) { mutableStateOf(ai.url) }
    var model by remember(ai) { mutableStateOf(ai.model) }
    var nama by remember(ai) { mutableStateOf(ai.nama) }
    var gaya by remember(ai) { mutableStateOf(ai.gaya) }
    var status by remember(ai) { mutableStateOf(ai.status) }
    var pemilik by remember(ai) { mutableStateOf(ai.pemilik) }
    var kunci by remember(ai) { mutableStateOf("") }
    var penyedia by remember(ai) { mutableStateOf(ai.penyedia.ifBlank { "openai" }) }
    var modelGemini by remember(ai) { mutableStateOf(ai.modelGemini) }
    var kunciGemini by remember(ai) { mutableStateOf("") }
    var modelOpenRouter by remember(ai) { mutableStateOf(ai.modelOpenRouter) }
    var modelGroq by remember(ai) { mutableStateOf(ai.modelGroq) }
    var kunciOpenRouter by remember(ai) { mutableStateOf("") }
    var kunciGroq by remember(ai) { mutableStateOf("") }
    val gemini = penyedia == "gemini"
    val openRouter = penyedia == "openrouter"
    val groq = penyedia == "groq"
    var cari by remember { mutableStateOf("") }
    var konfirmasiNyalakan by remember { mutableStateOf(false) }

    // Hanya kontak yang disimpan pengguna (plus grup dari daftar chat).
    // Chat perorangan sengaja TIDAK diambil dari `chats`: nomor asing
    // tidak boleh muncul, dan orang yang sama bisa punya dua bentuk JID
    // (nomor vs LID) sehingga namanya tampil dua kali. `daftarKontak`
    // sudah menggabungkan satu orang jadi satu baris.
    val baris = remember(kontak, chats) {
        val dariKontak = kontak
            .filter { it.tersimpan && !it.jid.endsWith("@broadcast") }
            .map { it.jid to judulChat(it.jid, it.nama) }
        val dariGrup = chats
            .filter { it.jid.endsWith("@g.us") }
            .map { it.jid to judulChat(it.jid, it.nama, it.nomor) }
        (dariKontak + dariGrup)
            .distinctBy { it.first }
            .sortedBy { it.second.lowercase() }
    }
    val tampil = baris.filter {
        val q = cari.trim()
        q.isEmpty() || it.second.contains(q, ignoreCase = true) || nomorRapi(it.first).contains(q)
    }

    AlertDialog(
        onDismissRequest = onTutup,
        title = { Text("Asisten AI") },
        text = {
            Column(Modifier.heightIn(max = 460.dp).verticalScroll(rememberScrollState())) {
                Text(
                    "Asisten bernama ${ai.nama.ifBlank { "R bot" }} menjawab chat yang kamu pilih, " +
                        "dan memberi tahu lawan bicara bahwa kamu sedang apa.",
                    style = MaterialTheme.typography.bodySmall,
                    color = W_TeksRedup,
                )
                Spacer(Modifier.height(12.dp))

                IsianAI("Status kamu sekarang", status, "mis. sedang rapat, sedang tidur, lagi nyetir") { status = it }
                Spacer(Modifier.height(10.dp))
                Text("Penyedia", style = MaterialTheme.typography.labelMedium, color = W_TeksKedua)
                Spacer(Modifier.height(5.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    PilihanPil("Harbor / OpenAI", !gemini && !openRouter && !groq) { penyedia = "openai" }
                    PilihanPil("Gemini", gemini) { penyedia = "gemini" }
                }
                Spacer(Modifier.height(6.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    PilihanPil("OpenRouter", openRouter) { penyedia = "openrouter" }
                    PilihanPil("Groq", groq) { penyedia = "groq" }
                }
                Spacer(Modifier.height(10.dp))
                when {
                    gemini -> {
                        IsianAI("Nama model", modelGemini, "gemini-flash-latest") { modelGemini = it }
                    }
                    openRouter -> {
                        IsianAI("Nama model", modelOpenRouter, "openrouter/auto") { modelOpenRouter = it }
                    }
                    groq -> {
                        IsianAI("Nama model", modelGroq, "llama-3.3-70b-versatile") { modelGroq = it }
                    }
                    else -> {
                        IsianAI("Alamat API", url, "https://.../v1") { url = it }
                        Spacer(Modifier.height(10.dp))
                        IsianAI("Nama model", model, "llama3.1") { model = it }
                    }
                }
                Spacer(Modifier.height(10.dp))
                IsianAI("Nama asisten", nama, "R bot") { nama = it }
                Spacer(Modifier.height(10.dp))
                IsianAI(
                    label = "Asisten memanggil kamu",
                    nilai = pemilik,
                    petunjuk = "kosongkan = pakai nama profil WhatsApp",
                ) { pemilik = it }
                Spacer(Modifier.height(10.dp))
                IsianAI("Gaya bicara", gaya, "santai, jawaban pendek") { gaya = it }
                Spacer(Modifier.height(10.dp))
                when {
                    gemini -> IsianKunciAI("Gemini", ai.kunciGeminiTerpasang, kunciGemini, "kunci dari aistudio.google.com/apikey") { kunciGemini = it }
                    openRouter -> IsianKunciAI("OpenRouter", ai.kunciOpenRouterTerpasang, kunciOpenRouter, "kunci dari openrouter.ai/keys") { kunciOpenRouter = it }
                    groq -> IsianKunciAI("Groq", ai.kunciGroqTerpasang, kunciGroq, "kunci dari console.groq.com/keys") { kunciGroq = it }
                    else -> IsianKunciAI("", ai.kunciTerpasang, kunci, "token API") { kunci = it }
                }

                Spacer(Modifier.height(14.dp))
                Text(
                    "Chat yang dijawab asisten",
                    style = MaterialTheme.typography.labelMedium,
                    color = W_TeksKedua,
                )
                Spacer(Modifier.height(4.dp))
                Text(
                    "Nyala = asisten menjawab otomatis di chat itu. Bisa juga diatur dari Info kontak tiap chat.",
                    style = MaterialTheme.typography.bodySmall,
                    color = W_TeksRedup,
                )
                Spacer(Modifier.height(4.dp))
                IsianAI("Cari kontak", cari, "nama atau nomor") { cari = it }
                Spacer(Modifier.height(4.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                    TextButton(
                        onClick = { konfirmasiNyalakan = true },
                        enabled = baris.isNotEmpty(),
                    ) { Text("Nyalakan semua") }
                    TextButton(
                        // Mematikan juga chat yang dinyalakan dari Info kontak
                        // (mis. nomor tak tersimpan) walau tidak tampil di sini.
                        onClick = {
                            onBalasOtomatisBanyak((balasOtomatis + baris.map { it.first }).toList(), false)
                        },
                        enabled = baris.isNotEmpty() || balasOtomatis.isNotEmpty(),
                    ) { Text("Matikan semua") }
                }
                Spacer(Modifier.height(8.dp))
                if (baris.isEmpty()) {
                    Text(
                        "Belum ada kontak maupun chat yang bisa dijawab.",
                        style = MaterialTheme.typography.bodySmall,
                        color = W_TeksRedup,
                    )
                } else {
                    tampil.forEach { (jid, judul) ->
                        Row(
                            Modifier.fillMaxWidth().padding(vertical = 2.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Text(
                                judul,
                                modifier = Modifier.weight(1f),
                                style = MaterialTheme.typography.bodySmall,
                                color = W_Teks,
                            )
                            Switch(
                                checked = jid in balasOtomatis,
                                onCheckedChange = { onBalasOtomatis(jid, it) },
                            )
                        }
                    }
                }

                Spacer(Modifier.height(14.dp))
                Text(
                    when (penyedia) {
                        "gemini" -> "Isi obrolan pada chat yang aktif akan dikirim ke Google Gemini. " +
                            "Kunci disimpan hanya di HP ini."
                        "openrouter" -> "Isi obrolan pada chat yang aktif akan dikirim ke OpenRouter. " +
                            "Kunci disimpan hanya di HP ini."
                        "groq" -> "Isi obrolan pada chat yang aktif akan dikirim ke Groq. " +
                            "Kunci disimpan hanya di HP ini."
                        else -> "Isi obrolan pada chat yang aktif akan dikirim ke penyedia AI di alamat di atas. " +
                            "Kunci disimpan hanya di HP ini."
                    },
                    style = MaterialTheme.typography.bodySmall,
                    color = W_TeksRedup,
                )
            }
        },
        confirmButton = {
            TextButton(
                enabled = bolehSimpan,
                onClick = {
                    onSimpan(
                        url.trim(), model.trim(), nama.trim(), gaya.trim(), status.trim(), kunci.trim(), pemilik.trim(),
                        penyedia, modelGemini.trim(), modelOpenRouter.trim(), modelGroq.trim(),
                        kunciGemini.trim(), kunciOpenRouter.trim(), kunciGroq.trim(),
                    )
                    onTutup()
                },
            ) { Text("Simpan") }
        },
        dismissButton = {
            TextButton(onClick = onTutup) { Text("Batal") }
        },
    )
    if (konfirmasiNyalakan) {
        AlertDialog(
            onDismissRequest = { konfirmasiNyalakan = false },
            title = { Text("Nyalakan semua?") },
            text = {
                Text(
                    "Asisten akan menjawab otomatis di ${baris.size} kontak dan grup tersimpan, " +
                        "termasuk grup yang ramai. Bisa dimatikan lagi lewat \"Matikan semua\".",
                )
            },
            confirmButton = {
                TextButton(onClick = {
                    konfirmasiNyalakan = false
                    onBalasOtomatisBanyak(baris.map { it.first }, true)
                }) { Text("Nyalakan") }
            },
            dismissButton = {
                TextButton(onClick = { konfirmasiNyalakan = false }) { Text("Batal") }
            },
        )
    }
}

/** Satu baris isian kunci API, dengan penanda bila sudah tersimpan. */
@Composable
private fun IsianKunciAI(
    nama: String,
    tersimpan: Boolean,
    nilai: String,
    petunjukBaru: String,
    onUbah: (String) -> Unit,
) {
    val judul = if (nama.isBlank()) "Kunci API" else "Kunci API $nama"
    IsianAI(
        label = if (tersimpan) "$judul (sudah tersimpan)" else judul,
        nilai = nilai,
        petunjuk = if (tersimpan) "kosongkan bila tidak diganti" else petunjukBaru,
        rahasia = true,
        onUbah = onUbah,
    )
}

/** Satu baris isian dengan label dan petunjuk di dalam kotak. */
@Composable
private fun IsianAI(
    label: String,
    nilai: String,
    petunjuk: String,
    rahasia: Boolean = false,
    onUbah: (String) -> Unit,
) {
    Column(Modifier.fillMaxWidth()) {
        Text(label, style = MaterialTheme.typography.labelMedium, color = W_TeksKedua)
        Spacer(Modifier.height(5.dp))
        androidx.compose.material3.Surface(
            color = W_KacaNaik,
            shape = RoundedCornerShape(12.dp),
            border = BorderStroke(1.dp, W_KacaTepi),
        ) {
            androidx.compose.foundation.layout.Box(Modifier.padding(horizontal = 12.dp, vertical = 10.dp)) {
                if (nilai.isEmpty()) {
                    Text(petunjuk, style = MaterialTheme.typography.bodySmall, color = W_TeksRedup)
                }
                BasicTextField(
                    value = nilai,
                    onValueChange = onUbah,
                    singleLine = true,
                    textStyle = TextStyle(color = W_Teks),
                    cursorBrush = SolidColor(W_Langit),
                    visualTransformation = if (rahasia) PasswordVisualTransformation() else VisualTransformation.None,
                    keyboardOptions = KeyboardOptions(keyboardType = if (rahasia) KeyboardType.Password else KeyboardType.Text),
                    modifier = Modifier.fillMaxWidth(),
                )
            }
        }
    }
}

/**
 * Sakelar balasan otomatis untuk SATU chat, dipasang di lembar info
 * kontak. Saat menyala, asisten AI menjawab pesan masuk di chat itu.
 */
@Composable
internal fun BarisBalasOtomatis(
    aktif: Boolean,
    siap: Boolean,
    onUbah: (Boolean) -> Unit,
) {
    Row(
        Modifier.fillMaxWidth().padding(vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(Modifier.weight(1f)) {
            Text(
                "Balasan otomatis AI",
                style = MaterialTheme.typography.bodyLarge,
                color = W_Teks,
            )
            Text(
                if (siap) {
                    "Asisten R bot menjawab pesan di chat ini selagi kamu sibuk."
                } else {
                    "Atur kunci API dan status kamu dulu di Setelan > Asisten AI."
                },
                style = MaterialTheme.typography.bodySmall,
                color = if (siap) W_TeksRedup else W_Bahaya,
            )
        }
        Spacer(Modifier.width(10.dp))
        Switch(checked = aktif, onCheckedChange = onUbah, enabled = siap || aktif)
    }
}

/** Pratinjau kecil status pengguna di layar setelan utama. */
@Composable
internal fun RingkasAsistenAI(ai: SetelanAsistenAI, onKetuk: () -> Unit) {
    Row(
        Modifier
            .fillMaxWidth()
            .clickable(onClick = onKetuk)
            .padding(horizontal = 16.dp, vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(Modifier.weight(1f)) {
            Text("Asisten AI", style = MaterialTheme.typography.bodyLarge, color = W_Teks)
            Text(
                when {
                    !ai.kunciAktifTerpasang -> "Belum ada kunci API"
                    ai.status.isBlank() -> "Status kamu belum diisi"
                    else -> "Kamu ${ai.status}"
                },
                style = MaterialTheme.typography.bodySmall,
                color = W_TeksRedup,
            )
        }
        Text("Atur", style = MaterialTheme.typography.labelLarge, color = W_Langit)
    }
}
