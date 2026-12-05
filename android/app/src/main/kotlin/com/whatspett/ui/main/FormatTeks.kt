package com.whatspett.ui.main

import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.LinkInteractionListener
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextLinkStyles
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDecoration
import com.whatspett.bridge.Sebutan
import com.whatspett.ui.theme.W_Langit

/**
 * Warna tag. Dua nuansa karena gelembung masuk gelap dan gelembung
 * keluar terang: satu warna tidak cukup kontras di keduanya.
 */
val WARNA_SEBUTAN_MASUK: Color get() = W_Langit
val WARNA_SEBUTAN_KELUAR = Color(0xFF1B7FC4)

/**
 * Menyulap markup WhatsApp di dalam teks jadi gaya, seperti aplikasi asli:
 * `*tebal*`, `_miring_`, `~coret~`, `` `kode` ``, dan ```blok kode```.
 *
 * Aturan yang dipakai WhatsApp dan ditiru di sini:
 * - penanda harus berpasangan; penanda tunggal dibiarkan apa adanya;
 * - isi tidak boleh diawali/diakhiri spasi, jadi `2 * 3 * 4` tidak menebalkan apa pun.
 *
 * Yang TIDAK dilakukan: gaya bertingkat yang rumit tidak dijamin, dan penanda
 * yang lolos tetap tampil mentah. Ini sengaja: lebih baik beberapa teks tampil
 * datar daripada markup pengguna hilang.
 */
fun formatWhatsApp(teks: String): AnnotatedString =
    formatWhatsApp(teks, emptyList(), null, WARNA_SEBUTAN_MASUK)

/**
 * Versi ber-cache dari [formatWhatsApp] untuk dipakai di dalam komposisi.
 *
 * Tanpa cache, setiap kali gelembung digambar ulang seluruh isinya
 * dipindai lagi: penanda gaya, "@sebutan", lalu regex tautan atas
 * teks hasil render. Saat menggulir cepat, gelembung digambar ulang
 * terus-menerus, dan untuk pesan panjang pekerjaan itu yang membuat
 * gulir tersendat. Hasilnya hanya bergantung pada isi, sebutan, dan
 * warna, jadi aman disimpan selama itu tidak berubah.
 */
@Composable
fun teksWhatsApp(
    kunci: Any?,
    teks: String,
    sebutan: List<Sebutan> = emptyList(),
    onKetukSebutan: ((Sebutan) -> Unit)? = null,
    warnaSebutan: Color = WARNA_SEBUTAN_MASUK,
): AnnotatedString {
    // Listener disimpan di State supaya lambda baru dari pemanggil
    // tidak membatalkan cache pada setiap gambar ulang.
    val ketukKini = rememberUpdatedState(onKetukSebutan)
    return remember(kunci, teks, sebutan, warnaSebutan, onKetukSebutan != null) {
        val listener: ((Sebutan) -> Unit)? =
            if (onKetukSebutan == null) null else { s -> ketukKini.value?.invoke(s) }
        formatWhatsApp(teks, sebutan, listener, warnaSebutan)
    }
}

/**
 * Seperti [formatWhatsApp], tetapi "@nama" milik orang yang di-tag
 * disorot biru dan bisa diketuk untuk membuka kontaknya.
 *
 * Pencocokan memakai teks HASIL render (penanda gaya sudah dibuang),
 * karena di situlah posisi karakter yang digambar.
 */
fun formatWhatsApp(
    teks: String,
    sebutan: List<Sebutan>,
    onKetukSebutan: ((Sebutan) -> Unit)?,
    warnaSebutan: Color,
): AnnotatedString {
    val b = AnnotatedString.Builder()
    if (teks.isEmpty() || !punyaPenanda(teks)) {
        b.append(teks)
    } else {
        tulisGaya(b, teks)
    }
    tautkan(b, b.toAnnotatedString().text)
    if (sebutan.isNotEmpty()) {        val jadi = b.toAnnotatedString().text
        for (s in sebutan) {
            val nama = s.nama.ifEmpty { s.jid.substringBefore('@') }
            if (nama.isEmpty()) continue
            val token = "@$nama"
            var i = jadi.indexOf(token)
            while (i >= 0) {
                b.addStyle(SpanStyle(color = warnaSebutan), i, i + token.length)
                if (onKetukSebutan != null) {
                    b.addLink(
                        LinkAnnotation.Clickable(
                            tag = s.jid,
                            styles = TextLinkStyles(style = SpanStyle(color = warnaSebutan)),
                            linkInteractionListener = LinkInteractionListener { onKetukSebutan(s) },
                        ),
                        i,
                        i + token.length,
                    )
                }
                i = jadi.indexOf(token, i + token.length)
            }
        }
    }
    return b.toAnnotatedString()
}

/**
 * Menautkan URL di dalam teks supaya bisa diketuk, seperti WhatsApp.
 *
 * WhatsApp asli menautkan alamat web apa pun yang diawali http/https/www.
 * Tanpa ini, tautan hanya bisa dibaca lalu disalin manual — fitur yang
 * paling sering dipakai orang di chat jadi setengah jalan.
 */
private val POLA_TAUTAN = Regex(
    """(https?://[^\s<>"']+|www\.[^\s<>"']+)""",
    RegexOption.IGNORE_CASE,
)

private fun tautkan(b: AnnotatedString.Builder, teksJadi: String) {
    for (m in POLA_TAUTAN.findAll(teksJadi)) {
        // Titik/koma di akhir kalimat bukan bagian alamat.
        val mentah = m.value.trimEnd('.', ',', ')', '!', '?', ';', ':')
        if (mentah.length < 4) continue
        val alamat = if (mentah.lowercase().startsWith("www.")) "https://$mentah" else mentah
        b.addLink(
            LinkAnnotation.Url(
                url = alamat,
                styles = TextLinkStyles(style = SpanStyle(color = W_Langit, textDecoration = TextDecoration.Underline)),
            ),
            m.range.first,
            m.range.first + mentah.length,
        )
    }
}

/** Cek cepat: tanpa salah satu penanda, tidak perlu menelusuri apa pun. */
private fun punyaPenanda(s: String): Boolean =
    s.any { it == '*' || it == '_' || it == '~' || it == '`' }

/** Gaya untuk satu penanda; `null` kalau karakter itu bukan penanda (mis. backtick ganda ditangani terpisah). */
private fun gayaMarker(c: Char): SpanStyle? = when (c) {
    '*' -> SpanStyle(fontWeight = FontWeight.Bold)
    '_' -> SpanStyle(fontStyle = FontStyle.Italic)
    '~' -> SpanStyle(textDecoration = TextDecoration.LineThrough)
    '`' -> SpanStyle(fontFamily = FontFamily.Monospace)
    else -> null
}

private fun tulisGaya(b: AnnotatedString.Builder, s: String) {
    var i = 0
    while (i < s.length) {
        val c = s[i]

        // Blok kode ```...``` diperiksa lebih dulu supaya tiga backtick
        // tidak salah dibaca sebagai rentetan kode sebaris.
        if (c == '`' && s.startsWith("```", i)) {
            val tutup = s.indexOf("```", i + 3)
            if (tutup > i + 3) {
                b.pushStyle(SpanStyle(fontFamily = FontFamily.Monospace))
                b.append(s.substring(i + 3, tutup))
                b.pop()
                i = tutup + 3
                continue
            }
        }

        val gaya = gayaMarker(c)
        // Isi penanda tidak boleh diawali spasi (itu yang membedakan
        // `*tebal*` dari perkalian `2 * 3 * 4`).
        if (gaya != null && i + 1 < s.length && !s[i + 1].isWhitespace()) {
            val tutup = cariPenutup(s, c, i + 1)
            if (tutup > i + 1) {
                b.pushStyle(gaya)
                tulisGaya(b, s.substring(i + 1, tutup))
                b.pop()
                i = tutup + 1
                continue
            }
        }

        b.append(c)
        i++
    }
}

/** Indeks penanda penutup pertama yang isinya tidak diakhiri spasi; -1 kalau tidak ada. */
private fun cariPenutup(s: String, c: Char, dari: Int): Int {
    for (j in dari until s.length) {
        if (s[j] == c && !s[j - 1].isWhitespace()) return j
    }
    return -1
}