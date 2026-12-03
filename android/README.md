# Android application

The Android client for **DNS Test for Android**.

For user-facing feature details, privacy notes and download links, see the repository's [main README](../README.md) or [简体中文 README](../README.zh-CN.md).

## Current app capabilities

- UDP, TCP, DNS over TLS, DNS over HTTPS and DNS over QUIC tests.
- Tests all available resolver groups by default; there is no region selector.
- IPv4 / IPv6 selection and configurable test rounds.
- Includes DNS servers discovered from Android's active network.
- Groups protocol results by resolver and sorts resolver cards by the lowest successful latency.
- Automatically follows the Android system light / dark theme.
- Shares results as JSON only when the user chooses to share.

## Build

The current APK target is arm64-v8a and the minimum Android version is Android 7.0 (API 24).

Build requirements: JDK 17, Go 1.27.3, Android SDK Platform 35, Android NDK 27.2.12479018, CMake 3.22.1 and Gradle 8.10.2.

From the repository root:

~~~sh
export ANDROID_NDK_HOME="$ANDROID_HOME/ndk/27.2.12479018"
export CC="$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android24-clang"

mkdir -p android/app/src/main/jniLibs/arm64-v8a
CGO_ENABLED=1 GOOS=android GOARCH=arm64 CC="$CC" \
  go build -trimpath -buildmode=c-shared \
  -o android/app/src/main/jniLibs/arm64-v8a/libdnstest.so .

cd android
gradle assembleDebug
~~~

The debug APK is generated at android/app/build/outputs/apk/debug/app-debug.apk.
