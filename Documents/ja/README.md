<div align="right"><a href="../../README.md">English</a> · <a href="../zh/README.md">简体中文</a> · <a href="../zh-TW/README.md">繁體中文</a> · <strong>日本語</strong> · <a href="../ko/README.md">한국어</a> · <a href="../ru/README.md">Русский</a> · <a href="../es/README.md">Español</a> · <a href="../pt-BR/README.md">Português (Brasil)</a> · <a href="../de/README.md">Deutsch</a> · <a href="../fr/README.md">Français</a> · <a href="../tr/README.md">Türkçe</a></div>

# vphone-apps

`vphone-apps` は、既存のオープンソースプロジェクトを活用し、App Store の検索、アプリのダウンロード、FairPlay 暗号化の除去、そして起動中の [vphone](https://github.com/Lakr233/vphone-cli) 仮想 iPhone へのインストールまでを、コマンド 1 つで実行します。

## 適法な利用

vphone-apps は、お住まいの地域で許可されている合法的な目的にのみ使用してください。何が許され、何が許されないかについて疑問がある場合は、弁護士にご相談ください。vphone-apps は、利用者による不正使用や誤用について一切の責任を負いません。

## 基盤とするプロジェクト
[Darkwirelabs](https://www.darkwirelabs.com) の記事 ["From an encrypted App Store app to a running app on vphone”](https://www.darkwirelabs.com/articles/from-app-store-to-virtual-iphone-with-vphone/) に着想を得ています。
vphone-apps は複数のオープンソースツールを組み合わせ、App Store の iOS アプリを [vphone-cli](https://github.com/Lakr233/vphone-cli) 上で動作する仮想 iPhone へ簡単にインストールできるようにします。大変な部分はすべて、依存しているプロジェクトが成し遂げたものです。vphone-apps は、その工程をシームレスにつなぐインターフェースにすぎません。

- **[ipatool](https://github.com/majd/ipatool)** Majd Alfhaily 作、MIT。App Store へのログイン、検索、ライセンス取得、IPA のダウンロードを提供します。Go ライブラリとして使用しています。
- **[unfairplay](https://github.com/DrWhax/unfairplay)** DrWhax と貢献者による、MIT（DarkPhoenix は Apache-2.0、macOSFairFree は MIT のコンポーネント）。初回のみのエンロールメントと、IPA の FairPlay 復号を提供します。
- [**organicmaps**](https://github.com/organicmaps/organicmaps) biodranik 作、Apache-2.0。unfairplay がアプリを復号できるようにするためのサンプルアプリケーションとして利用します。セットアップ処理の中で追加され、後始末も行われます。
- **[vphone-cli](https://github.com/Lakr233/vphone-cli) とそのゲストデーモン vphoned** Lakr233 作、MIT。仮想 iPhone と、そのインストールおよび起動サービスを提供します。文書化されている `vphone.sock` 制御プロトコル経由で使用します。


ライセンス全文は `vphone-apps --licenses` で確認できます（`NOTICE` ファイルにも記載）。

## 使い方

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

サインインと sudo のプロンプトは stderr に出力されます。

```
Apple Account email: 
Apple Account password: 
Apple 2FA code: 
Mac login password (for sudo): 
```

macOS からキーチェーン項目へのアクセス許可を一度求められることがあります。その場合は「常に許可」を選択してください。

実行例:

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

## インストール

vphone-cli は Apple Silicon の Mac でしか動作しないため、対応するのは Apple Silicon (arm64) 上の macOS のみです。

```
brew install securityvoid/tap/vphone-apps
```

または、[releases](https://github.com/securityvoid/vphone-apps/releases) ページから `darwin_arm64` アーカイブをダウンロードし、`vphone-apps` を `PATH` の通った場所に置いてください。

## ビルド

対応プラットフォームは Apple Silicon (arm64) 上の macOS のみです。cgo 対応の Go 1.26.5（Xcode コマンドラインツール）が必要です。

```
go build ./cmd/vphone-apps
```

## ライセンス

`vphone-apps` は MIT ライセンスのもとで公開されています。[LICENSE](../../LICENSE) を参照してください。サードパーティのライセンスは `vphone-apps --licenses` で確認できます。
