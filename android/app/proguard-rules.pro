# =========================================================
#  R8 / ProGuard — APK rilis WhatsPett
#
#  Aturan sengaja konservatif: kode sendiri dan jembatan
#  gomobile tidak diobfuskasi/disusutkan, sehingga jejak galat
#  tetap terbaca dan panggilan JNI tidak pernah kehilangan
#  kelas. Yang menyusut hanya pustaka pendukung (AndroidX,
#  Compose, Kotlin) yang sudah membawa aturan konsumennya.
# =========================================================

# Kode jembatan Go (gomobile): dipanggil lewat JNI dan refleksi.
-keep class go.** { *; }
-keepclassmembers class go.** { *; }

# Kode aplikasi: perilaku & nama kelas dipertahankan apa adanya.
-keep class com.whatspett.** { *; }

# Baris sumber di stack trace tetap berguna saat ada galat di HP.
-keepattributes SourceFile,LineNumberTable
-renamesourcefileattribute SourceFile
