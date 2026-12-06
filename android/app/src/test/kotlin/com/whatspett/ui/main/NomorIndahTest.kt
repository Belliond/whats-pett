package com.whatspett.ui.main

import org.junit.Assert.assertEquals
import org.junit.Test

/**
 * `nomorIndah` dipakai di profil: JID mentah pernah tampil sebagai
 * nama & nomor saat profil belum termuat.
 */
class NomorIndahTest {

    @Test
    fun nomorIndonesiaDariJid() {
        assertEquals("+62 812-3456-7890", nomorIndah("6281234567890:79@s.whatsapp.net"))
        assertEquals("+62 812-3456-7890", nomorIndah("081234567890@s.whatsapp.net"))
    }

    @Test
    fun nomorAsingAtauKosongDibiarkan() {
        assertEquals("447911123456", nomorIndah("447911123456@s.whatsapp.net"))
        assertEquals("", nomorIndah(""))
        assertEquals("abc", nomorIndah("abc@s.whatsapp.net"))
    }
}