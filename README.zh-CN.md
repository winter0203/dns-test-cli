# DNS Test for Android

**简体中文** · [English](README.md)

一个面向 Android 手机的公共 DNS 性能测试应用。它使用设备当前网络，实测不同公共 DNS 在多种传输协议下的响应表现，帮助你比较哪家 DNS 在当前网络中更快、更稳定。

应用采用 Kotlin、Jetpack Compose 和 Go DNS 测试引擎，通过 JNI 在 Android 上运行。

## 功能

- **五种 DNS 协议**：UDP、TCP、DNS over TLS（DoT）、DNS over HTTPS（DoH）和 DNS over QUIC（DoQ）。
- **测试全部 DNS**：默认覆盖全球、中国及其他地区的 DNS，无需手动选择地区。
- **IPv4 / IPv6**：选择使用 IPv4 或 IPv6 网络进行测试。
- **测试轮数可调**：2–20 轮，默认 10 轮。
- **对比当前网络 DNS**：自动读取 Android 当前网络的 DNS 地址，并将其加入测试结果。
- **合并与排序结果**：相同 DNS（名称和地址相同）的不同协议合并显示；按各协议中最短的成功响应延迟排序，最快的排在前面，没有成功响应的项目排在最后。
- **系统主题跟随**：自动跟随 Android 系统浅色 / 深色模式切换。
- **分享结果**：测试完成后可通过 Android 系统分享面板分享完整 JSON 结果；不会自动上传测试结果。

## 下载

前往 [GitHub Releases](https://github.com/winter0203/dns-test-cli/releases) 下载 APK。

当前构建面向 **arm64-v8a** 设备，最低支持 **Android 7.0（API 24）**。目前不提供 armeabi-v7a、x86 或 x86_64 APK。

## 构建

### 环境要求

- JDK 17
- Go 1.27.3（以仓库 go.mod 为准）
- Android SDK Platform 35
- Android NDK 27.2.12479018
- CMake 3.22.1
- Gradle 8.10.2

### 本地构建 Debug APK

在仓库根目录执行：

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

构建产物位于：

~~~
android/app/build/outputs/apk/debug/app-debug.apk
~~~

GitHub Actions 会在推送到 main 分支以及推送匹配的版本标签时自动构建 Android APK。构建产物也会作为 Actions Artifact 保存；发布任务会将 APK 附加到对应的 GitHub Release。

## 测试说明

测试流量直接从手机当前网络发出。每个 DNS 的各协议分别测量，结果卡片会展示协议、响应延迟和无应答率。排序使用该 DNS 所有成功协议中最低的响应延迟，而不是协议平均值。

实际结果会受到 Wi-Fi、移动网络、VPN、运营商路由、DNS 服务节点和网络拥塞影响。建议在相同网络环境下多测几次，再决定使用哪家 DNS。

## 隐私说明

- 应用需要网络访问权限和读取当前网络状态的权限，用于发起 DNS 测试及读取 Android 当前网络的 DNS 地址。
- 应用不申请设备定位权限。
- 每次测试会尝试从 dns.1ms.dog 获取最新 DNS 列表；如果在线列表不可用，会回退到应用内置列表。
- DNS 测试请求会发送给正在测试的 DNS 服务商，这是完成测速所必需的。
- 底层测试引擎还会请求 Cloudflare 的网络元数据接口，以获取测试网络的大致城市、国家和网络运营商信息；必要时会使用 ident.me 作为备用来源。这些第三方服务会看到你的网络出口 IP。
- 测试结果不会自动上传。只有你主动点击“分享 JSON”并选择接收应用时，结果才会通过 Android 系统分享功能交给你选择的目标。

## 致谢

DNS 测试引擎及 DNS 列表数据参考了 [dnstest](https://github.com/yt1988/dns-test-cli) 项目和 [dns.1ms.dog](https://dns.1ms.dog/) 服务。感谢原作者的开源工作。

## 许可证

本项目使用 MIT License。详见仓库中的 LICENSE 文件。
