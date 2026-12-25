<div align="right"><a href="../../README.md">English</a> · <a href="../zh/README.md">简体中文</a> · <strong>繁體中文</strong> · <a href="../ja/README.md">日本語</a> · <a href="../ko/README.md">한국어</a> · <a href="../ru/README.md">Русский</a> · <a href="../es/README.md">Español</a> · <a href="../pt-BR/README.md">Português (Brasil)</a> · <a href="../de/README.md">Deutsch</a> · <a href="../fr/README.md">Français</a> · <a href="../tr/README.md">Türkçe</a></div>

# vphone-apps

`vphone-apps` 只需一道指令，即可搜尋 App Store、下載 App、移除其 FairPlay 加密，並安裝到執行中的 [vphone](https://github.com/Lakr233/vphone-cli) 虛擬 iPhone，過程全部借助既有的開放原始碼專案完成。

## 合法使用

請注意，僅可將 vphone-apps 用於您所在地區法律允許的合法用途。若對其範圍有任何疑問，請諮詢您的律師。對於您的不當使用，vphone-apps 概不負責。

## 建構基礎
本專案的靈感來自 [Darkwirelabs](https://www.darkwirelabs.com) 的文章 ["From an encrypted App Store app to a running app on vphone”](https://www.darkwirelabs.com/articles/from-app-store-to-virtual-iphone-with-vphone/)，
vphone-apps 整合了數個開放原始碼工具，讓使用者能更輕鬆地將 App Store 上的 iOS App 安裝到執行於 [vphone-cli](https://github.com/Lakr233/vphone-cli) 的虛擬化 iPhone 上。真正繁重的工作都是由其所依賴的專案完成的，vphone-apps 只是提供了一個讓整個流程順暢銜接的介面：

- **[ipatool](https://github.com/majd/ipatool)**，作者 Majd Alfhaily，MIT。提供 App Store 登入、搜尋、授權取得與 IPA 下載功能，以 Go 函式庫的形式使用。
- **[unfairplay](https://github.com/DrWhax/unfairplay)**，作者 DrWhax 與貢獻者，MIT，並包含 Apache-2.0（DarkPhoenix）與 MIT（macOSFairFree）元件。提供一次性註冊（enrollment）與 IPA 的 FairPlay 解密。
- [**organicmaps**](https://github.com/organicmaps/organicmaps)，作者 biodranik，Apache-2.0。用作範例應用程式，讓 unfairplay 能夠解密應用程式。它會在設定流程中加入，並於完成後清除。
- **[vphone-cli](https://github.com/Lakr233/vphone-cli) 及其客體端常駐程式 vphoned**，作者 Lakr233，MIT。提供虛擬 iPhone 及其安裝與啟動服務，透過有文件記載的 `vphone.sock` 控制協定使用。


完整授權條款：`vphone-apps --licenses`（亦見 `NOTICE` 檔案）。

## 使用方式

```
vphone-apps login                         sign in to the App Store (session shared with ipatool);
                                          runs setup automatically when no model exists
vphone-apps search <term...>              search the App Store
vphone-apps install <bundleId> (--vm <name> | --socket <path>)
                                          download, decrypt and install an app on a VM
        [--purchase] [--keep-account-data] [--keep] [--launch]
vphone-apps setup [--app <path.app> --ipa <path.ipa>] [--interface <name>] [--keep-work] [--verbose]
                                          one-time unfairplay enrollment (asks for sudo)
vphone-apps doctor [--vm <name> | --socket <path>]
                                          preflight: session, model, VM and apps.install
vphone-apps --licenses                    show third-party licenses
```

登入與 sudo 提示會輸出至 stderr：

```
Apple Account email: 
Apple Account password: 
Apple 2FA code: 
Mac login password (for sudo): 
```

macOS 可能會詢問一次是否允許存取該鑰匙圈項目，請選擇「一律允許」。

範例：

```
$ vphone-apps search organic maps
NAME          ID               VERSION  PRICE
Organic Maps  app.organicmaps  2026.10  Free
Install one with: vphone-apps install <ID> --vm <name>

$ vphone-apps install app.organicmaps --vm v1 --launch
Installing: Organic Maps (app.organicmaps) 2026.10
[1/5] Downloading
[=============               ] 45%
...
[5/5] Launching
[==============================] 100%
installed: app.organicmaps
launched: app.organicmaps pid 1234
```

## 安裝

僅支援搭載 Apple Silicon（arm64）的 macOS，因為 vphone-cli 只能在 Apple Silicon Mac 上執行。

```
brew install securityvoid/tap/vphone-apps
```

或從 [releases](https://github.com/securityvoid/vphone-apps/releases) 頁面下載 `darwin_arm64` 壓縮檔，並將 `vphone-apps` 放入 `PATH`。

## 建置

支援平台：僅限搭載 Apple Silicon（arm64）的 macOS。需要啟用 cgo 的 Go 1.26.5（Xcode 命令列工具）。

```
go build ./cmd/vphone-apps
```

## 授權

`vphone-apps` 以 MIT 授權條款發布，詳見 [LICENSE](../../LICENSE)。第三方授權：`vphone-apps --licenses`。
