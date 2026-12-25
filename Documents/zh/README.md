<div align="right"><a href="../../README.md">English</a> · <strong>简体中文</strong> · <a href="../zh-TW/README.md">繁體中文</a> · <a href="../ja/README.md">日本語</a> · <a href="../ko/README.md">한국어</a> · <a href="../ru/README.md">Русский</a> · <a href="../es/README.md">Español</a> · <a href="../pt-BR/README.md">Português (Brasil)</a> · <a href="../de/README.md">Deutsch</a> · <a href="../fr/README.md">Français</a> · <a href="../tr/README.md">Türkçe</a></div>

# vphone-apps

`vphone-apps` 只需一条命令,即可借助现有开源项目完成以下流程:搜索 App Store、下载应用、移除其 FairPlay 加密,并安装到正在运行的 [vphone](https://github.com/Lakr233/vphone-cli) 虚拟 iPhone 上。

## 合法使用

请仅将 vphone-apps 用于您所在地区法律允许的合法用途。如对其中哪些用途属于或不属于合法范围有任何疑问,请咨询您的律师。vphone-apps 不对您的滥用行为负责。

## 构建基础
本项目的灵感来自 [Darkwirelabs](https://www.darkwirelabs.com) 的文章 ["From an encrypted App Store app to a running app on vphone”](https://www.darkwirelabs.com/articles/from-app-store-to-virtual-iphone-with-vphone/),
vphone-apps 整合了多个开源工具,让您能更轻松地将 App Store 中的 iOS 应用安装到运行于 [vphone-cli](https://github.com/Lakr233/vphone-cli) 之上的虚拟 iPhone。真正繁重的工作都由所依赖的项目完成,vphone-apps 只是提供了一个让整个流程顺畅衔接的界面:

- **[ipatool](https://github.com/majd/ipatool)**,作者 Majd Alfhaily,MIT。提供 App Store 登录、搜索、许可证获取和 IPA 下载功能,以 Go 库的形式使用。
- **[unfairplay](https://github.com/DrWhax/unfairplay)**,作者 DrWhax 及贡献者,MIT,其中包含 Apache-2.0(DarkPhoenix)和 MIT(macOSFairFree)组件。提供一次性注册(enrollment)以及对 IPA 的 FairPlay 解密。
- [**organicmaps**](https://github.com/organicmaps/organicmaps),作者 biodranik,Apache-2.0。用作示例应用,使 unfairplay 能够解密应用。它会在 `setup` 过程中添加,并在完成后清理。
- **[vphone-cli](https://github.com/Lakr233/vphone-cli) 及其客户机守护进程 vphoned**,作者 Lakr233,MIT。提供虚拟 iPhone 及其安装和启动服务,通过已有文档的 `vphone.sock` 控制协议使用。


完整的许可证文本:`vphone-apps --licenses`(同见 `NOTICE` 文件)。

## 用法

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

登录和 sudo 的提示信息输出到 stderr:

```
Apple Account email: 
Apple Account password: 
Apple 2FA code: 
Mac login password (for sudo): 
```

macOS 可能会询问一次是否允许访问钥匙串项目,请选择“始终允许”。

示例:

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

## 安装

仅支持搭载 Apple 芯片(arm64)的 macOS,因为 vphone-cli 只能运行在 Apple 芯片的 Mac 上。

```
brew install securityvoid/tap/vphone-apps
```

或者从 [releases](https://github.com/securityvoid/vphone-apps/releases) 页面下载 `darwin_arm64` 压缩包,并将 `vphone-apps` 放入 `PATH`。

## 构建

支持的平台:仅限搭载 Apple 芯片(arm64)的 macOS。需要 Go 1.26.5 及 cgo(Xcode 命令行工具)。

```
go build ./cmd/vphone-apps
```

## 许可证

`vphone-apps` 以 MIT 许可证发布,参见 [LICENSE](../../LICENSE)。第三方许可证:`vphone-apps --licenses`。
