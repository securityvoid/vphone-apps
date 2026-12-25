<div align="right"><a href="../../README.md">English</a> · <a href="../zh/README.md">简体中文</a> · <a href="../zh-TW/README.md">繁體中文</a> · <a href="../ja/README.md">日本語</a> · <a href="../ko/README.md">한국어</a> · <a href="../ru/README.md">Русский</a> · <a href="../es/README.md">Español</a> · <a href="../pt-BR/README.md">Português (Brasil)</a> · <a href="../de/README.md">Deutsch</a> · <a href="../fr/README.md">Français</a> · <strong>Türkçe</strong></div>

# vphone-apps

`vphone-apps`, App Store'da arama yapar, bir uygulamayı indirir, FairPlay şifrelemesini kaldırır ve çalışan bir [vphone](https://github.com/Lakr233/vphone-cli) sanal iPhone'una yükler; bunların hepsini mevcut açık kaynaklı projelerden yararlanarak tek bir komutla yapar.

## Yasal kullanım

Lütfen vphone-apps'i yalnızca bulunduğunuz yerde izin verilen yasal ve meşru amaçlarla kullanmaya özen gösterin. Bunun nelerin kapsamına girip girmediği konusunda sorularınız varsa avukatınıza danışın. vphone-apps, kötüye kullanımınızdan sorumlu değildir.

## Dayandığı projeler

[Darkwirelabs](https://www.darkwirelabs.com) makalesinden ilham alınmıştır: ["From an encrypted App Store app to a running app on vphone"](https://www.darkwirelabs.com/articles/from-app-store-to-virtual-iphone-with-vphone/).
vphone-apps, App Store'daki iOS uygulamalarını [vphone-cli](https://github.com/Lakr233/vphone-cli) üzerinde çalışan sanallaştırılmış bir iPhone'a kurmayı kolaylaştırmak için birkaç açık kaynaklı aracı bir araya getirir. Asıl emek, dayandığı projelere aittir. vphone-apps yalnızca süreci kesintisiz hâle getiren bir arayüzdür:

- **[ipatool](https://github.com/majd/ipatool)**, Majd Alfhaily, MIT. App Store girişi, arama, lisans edinme ve IPA indirme işlevlerini sağlar. Bir Go kütüphanesi olarak kullanılır.
- **[unfairplay](https://github.com/DrWhax/unfairplay)**, DrWhax ve katkıda bulunanlar, MIT; Apache-2.0 (DarkPhoenix) ve MIT (macOSFairFree) bileşenleri içerir. Tek seferlik kaydı (enrollment) ve IPA'nın FairPlay şifre çözümünü sağlar.
- [**organicmaps**](https://github.com/organicmaps/organicmaps), biodranik, Apache-2.0. unfairplay'in uygulamaların şifresini çözebilmesi için örnek uygulama olarak kullanılır. Kurulum sürecinin bir parçası olarak eklenir ve ardından temizlenir.
- **[vphone-cli](https://github.com/Lakr233/vphone-cli) ve konuk daemon'u vphoned**, Lakr233, MIT. Sanal iPhone'u ve kurulum ve başlatma hizmetlerini sağlar. Belgelenmiş `vphone.sock` kontrol protokolü üzerinden kullanılır.


Tam lisans metinleri: `vphone-apps --licenses` (aynı zamanda `NOTICE` dosyası).

## Kullanım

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

Oturum açma ve sudo istemleri stderr'e yazılır:

```
Apple Account email: 
Apple Account password: 
Apple 2FA code: 
Mac login password (for sudo): 
```

macOS, anahtar zinciri öğesine erişim için bir kez izin isteyebilir; Always Allow (Her Zaman İzin Ver) seçeneğini seçin.

Örnek:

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

## Kurulum

vphone-cli yalnızca Apple Silicon'lu Mac'lerde çalıştığı için yalnızca Apple Silicon (arm64) üzerindeki macOS desteklenir.

```
brew install securityvoid/tap/vphone-apps
```

Alternatif olarak [releases](https://github.com/securityvoid/vphone-apps/releases) sayfasından `darwin_arm64` arşivini indirin ve `vphone-apps` dosyasını `PATH` içine koyun.

## Derleme

Desteklenen platform: yalnızca Apple Silicon (arm64) üzerindeki macOS. cgo'lu Go 1.26.5 gerekir (Xcode komut satırı araçları).

```
go build ./cmd/vphone-apps
```

## Lisans

`vphone-apps`, MIT Lisansı altında yayımlanmıştır; bkz. [LICENSE](../../LICENSE). Üçüncü taraf lisansları: `vphone-apps --licenses`.
