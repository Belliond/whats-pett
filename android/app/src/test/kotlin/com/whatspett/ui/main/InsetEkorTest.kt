package com.whatspett.ui.main

import androidx.compose.ui.unit.dp
import org.junit.Assert.assertEquals
import org.junit.Test

/**
 * Inset badan gelembung di sisi ekor harus sama untuk gelembung
 * berekor (pesan pertama rentetan) dan tanpa ekor (pesan lanjutan).
 * Tanpa ini, tepi isi rentetan bergeser ±9 dp satu sama lain.
 */
class InsetEkorTest {

    @Test
    fun insetEkor9dp() {
        assertEquals(9.dp, insetEkorDp())
    }
}