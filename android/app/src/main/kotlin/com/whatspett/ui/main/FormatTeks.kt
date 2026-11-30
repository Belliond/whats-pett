package com.whatspett.ui.main

import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDecoration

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
fun formatWhatsApp(teks: String): AnnotatedString {
    if (teks.isEmpty() || !punyaPenanda(teks)) return AnnotatedString(teks)
    val b = AnnotatedString.Builder()
    tulisGaya(b, teks)
    return b.toAnnotatedString()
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
