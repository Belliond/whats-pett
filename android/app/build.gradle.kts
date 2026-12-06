import java.util.Properties

plugins {
  alias(libs.plugins.android.application)
  alias(libs.plugins.compose.compiler)
  alias(libs.plugins.kotlin.serialization)
}

// Nomor versi diambil dari riwayat git: satu commit = satu versi.
// Sebelumnya versionCode tetap 1 selamanya, jadi dua APK berbeda tidak
// bisa dibedakan dan Android menolak "memperbarui" dengan nomor sama.
// Kalau git tidak ada (mis. menyalin folder), pakai nilai cadangan.
//
// Memakai providers.exec, bukan ProcessBuilder: Gradle menolak proses
// eksternal yang dijalankan langsung saat konfigurasi bila configuration
// cache aktif (build gagal di bagian cache, bukan di kompilasi).
val versiGit: Pair<Int, String> = run {
  val jumlah = runCatching {
    providers.exec {
      commandLine("git", "rev-list", "--count", "HEAD")
      workingDir = rootDir
      isIgnoreExitValue = true
    }.standardOutput.asText.get().trim().toIntOrNull()
  }.getOrNull()
  if (jumlah != null && jumlah > 0) jumlah to "1.$jumlah" else 1 to "1.0"
}

// Kata sandi keystore TIDAK ditulis di repo publik. Isi di
// android/local.properties (whatspett.storePassword=... dan
// whatspett.keyPassword=...) atau variabel lingkungan
// WHATSPETT_STOREPASSWORD / WHATSPETT_KEYPASSWORD.
//
// Dulu ada nilai bawaan "whatspett" yang ter-hardcode di sini: kata
// sandi keystore yang ikut publik. Sekarang tidak ada bawaan — kalau
// keystore ada tapi kata sandinya tidak diisi, build berhenti dengan
// pesan yang jelas alih-alih diam-diam memakai sandi yang bocor.
val propertiLokal = Properties().apply {
  val f = rootProject.file("local.properties")
  if (f.exists()) f.inputStream().use { load(it) }
}
fun rahasiaBuild(nama: String): String =
  System.getenv("WHATSPETT_${nama.uppercase()}")
    ?: propertiLokal.getProperty("whatspett.$nama")
    ?: error(
      "Kata sandi keystore belum diisi: tulis whatspett.$nama di " +
        "android/local.properties atau set WHATSPETT_${nama.uppercase()}."
    )

android {
  namespace = "com.whatspett"
  compileSdk = 36
  defaultConfig {
    applicationId = "com.whatspett.app"
    minSdk = 24
    targetSdk = 36
    versionCode = versiGit.first
    versionName = versiGit.second
  }

  // Kunci rilis WhatsPett. Ini aplikasi pribadi; tanpa kunci ini
  // APK rilis tidak bisa dipasang sama sekali.
  //
  // Blok ini hanya dibuat kalau berkas keystore-nya ada, supaya mesin
  // yang tidak punya keystore (mis. CI yang cuma menjalankan tes
  // debug) tidak perlu kata sandi sama sekali.
  if (file("whatspett.keystore").exists()) {
    signingConfigs {
      create("rilis") {
        storeFile = file("whatspett.keystore")
        storePassword = rahasiaBuild("storePassword")
        keyAlias = "whatspett"
        keyPassword = rahasiaBuild("keyPassword")
      }
    }
  }

  buildTypes {
    release {
      // Kode aplikasi dan jembatan gomobile tetap utuh (lihat
      // proguard-rules.pro); yang menyusut hanya pustaka pendukung.
      isMinifyEnabled = true
      isShrinkResources = true
      signingConfig = signingConfigs.findByName("rilis")
      // Hanya arm64: itu arsitektur hampir semua HP sekarang,
      // dan inilah yang membuat APK rilis jauh lebih kecil.
      ndk { abiFilters.add("arm64-v8a") }
      proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
    }
  }
  compileOptions {
    sourceCompatibility = JavaVersion.VERSION_17
    targetCompatibility = JavaVersion.VERSION_17
  }
  buildFeatures {
    compose = true
    aidl = false
    buildConfig = false
    shaders = false
  }

  packaging {
    resources {
      excludes += "/META-INF/{AL2.0,LGPL2.1}"
    }
  }
}

kotlin {
  jvmToolchain(17)
}

dependencies {
  val composeBom = platform(libs.androidx.compose.bom)
  implementation(composeBom)
  androidTestImplementation(composeBom)

  // Core Android dependencies
  implementation(libs.androidx.core.ktx)
  implementation(libs.androidx.lifecycle.runtime.ktx)
  implementation(libs.androidx.activity.compose)

  // Arch Components
  implementation(libs.androidx.lifecycle.runtime.compose)
  implementation(libs.androidx.lifecycle.viewmodel.compose)

  // Compose
  implementation(libs.androidx.compose.ui)
  implementation(libs.androidx.compose.ui.tooling.preview)
  implementation(libs.androidx.compose.material3)
  // Ikon inti (ArrowBack, Send, Star, ...) — versi dari BOM
  implementation("androidx.compose.material:material-icons-core")
  // Tooling
  debugImplementation(libs.androidx.compose.ui.tooling)
  // Instrumented tests
  androidTestImplementation(libs.androidx.compose.ui.test.junit4)
  debugImplementation(libs.androidx.compose.ui.test.manifest)

  // Local tests: jUnit, coroutines, Android runner
  testImplementation(libs.junit)
  testImplementation(libs.kotlinx.coroutines.test)

  // Instrumented tests: jUnit rules and runners
  androidTestImplementation(libs.androidx.test.core)
  androidTestImplementation(libs.androidx.test.ext.junit)
  androidTestImplementation(libs.androidx.test.runner)
  androidTestImplementation(libs.androidx.test.espresso.core)

  // Navigation
  implementation(libs.androidx.navigation3.ui)
  implementation(libs.androidx.navigation3.runtime)
  implementation(libs.androidx.lifecycle.viewmodel.navigation3)

  // WhatsPett: jembatan Go (whatsmeow + SQLite) hasil gomobile bind
  implementation(files("libs/whatspett.aar"))

  // Gambar QR dari string
  implementation("com.google.zxing:core:3.5.3")

  // Baca JSON dari jembatan Go
  implementation("org.jetbrains.kotlinx:kotlinx-serialization-json:1.7.3")

  // CameraX: kamera dalam aplikasi (foto + video + video bulat).
  // Versi stabil terbaru per metadata Maven Google (1.7.0).
  implementation("androidx.camera:camera-camera2:1.7.0")
  implementation("androidx.camera:camera-lifecycle:1.7.0")
  implementation("androidx.camera:camera-video:1.7.0")
  implementation("androidx.camera:camera-view:1.7.0")
}
