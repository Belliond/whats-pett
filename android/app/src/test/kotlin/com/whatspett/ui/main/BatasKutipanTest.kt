package com.whatspett.ui.main

import androidx.compose.ui.unit.dp
import org.junit.Assert.assertEquals
import org.junit.Test

/**
 * Kotak kutipan di dalam gelembung dibatasi lebarnya supaya kutipan
 * panjang tidak mendorong lebar gelembung sampai mentok, dan supaya
 * jam + centang tetap muat di pojok kanan bawah.
 */
class BatasKutipanTest {

    @Test
    fun batasKutipan240dp() {
        assertEquals(240.dp, batasKutipanDp())
    }
}