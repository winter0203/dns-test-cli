# DNS Test for Android

[简体中文](README.zh-CN.md) · **English**

A native Android app for benchmarking public DNS resolvers from your phone's current network. It measures resolver response performance across multiple DNS transports so you can compare speed and reliability on the network you are actually using.

The app is built with Kotlin, Jetpack Compose and a Go-based DNS testing engine connected through JNI.

## Features

- **Five DNS transports:** UDP, TCP, DNS over TLS (DoT), DNS over HTTPS (DoH) and DNS over QUIC (DoQ).
- **All resolvers by default:** Tests resolvers across global, China and other regions without a region filter.
- **IPv4 and IPv6:** Choose the IP family used for the test.
- **Configurable test rounds:** 2–20 rounds, defaulting to 10.
- **Compare your current DNS:** Reads DNS server addresses from Android's active network and includes them in the results.
- **Grouped and latency-sorted results:** Protocols for the same resolver name and address are shown in one card. Cards are sorted by the lowest successful latency among that resolver's protocols; resolvers with no successful responses appear last.
- **System theme:** Automatically follows Android's light or dark appearance.
- **Shareable JSON:** After a test, you can share the full JSON report through Android's system Sharesheet. Results are not uploaded automatically.

## Download

Get the APK from [GitHub Releases](https://github.com/winter0203/dns-test-cli/releases).

Current builds target **arm64-v8a** devices and require **Android 7.0 (API 24)** or later. APKs for armeabi-v7a, x86 and x86_64 are not currently provided.

## Build from source

### Requirements

- JDK 17
- Go 1.27.3 (see go.mod)
- Android SDK Platform 35
- Android NDK 27.2.12479018
- CMake 3.22.1
- Gradle 8.10.2

### Build a debug APK

Run from the repository root:

~~~bash
export ANDROID_NDK_HOME="$ANDROID_HOME/ndk/27.2.12479018"
export CC="$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android24-clang"

mkdir -p android/app/src/main/jniLibs/arm64-v8a

CGO_ENABLED=1 GOOS=android GOARCH=arm64 CC="$CC" \
  go build -trimpath -buildmode=c-shared \
  -o android/app/src/main/jniLibs/arm64-v8a/libdnstest.so .

cd android
gradle assembleDebug
~~~

The APK is generated at:

~~~
android/app/build/outputs/apk/debug/app-debug.apk
~~~

GitHub Actions builds the Android APK on pushes to the main branch and matching version tags. The APK is also uploaded as an Actions Artifact; release-triggered builds attach it to the corresponding GitHub Release.

## Test behavior

All test traffic originates from the phone's current network. Each resolver is measured separately for each selected protocol. Result cards show each protocol's latency and no-answer rate. Resolver cards are ranked by the lowest successful latency across their protocols, not by an average.

Measurements can vary with Wi-Fi or mobile connectivity, VPNs, ISP routing, resolver locations and network congestion. For a useful comparison, run multiple tests under the same network conditions.

## Privacy

- The app uses network access and network-state permissions to run DNS tests and read DNS servers from Android's active network.
- The app does not request device location permission.
- At the start of a test, the engine attempts to fetch the current resolver list from dns.1ms.dog. If the online list is unavailable, it falls back to the list bundled with the app.
- DNS queries are sent to the resolver endpoints being tested, as required to measure them.
- The underlying engine also queries Cloudflare's network metadata endpoint to obtain approximate city, country and network-provider information for the test connection. It may use ident.me as a fallback. Those third-party services can see your public network egress IP.
- Test results are not uploaded automatically. They are passed to another app only when you tap “Share JSON” and select a destination in Android's system Sharesheet.

## Acknowledgements

The DNS testing engine and resolver-list data are based on work from [dnstest](https://github.com/yt1988/dns-test-cli) and [dns.1ms.dog](https://dns.1ms.dog/). Thanks to the original authors for their open-source work.

## License

This project is licensed under the MIT License. See the LICENSE file.
