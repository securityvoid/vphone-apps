<div align="right"><a href="../../README.md">English</a> · <a href="../zh/README.md">简体中文</a> · <a href="../zh-TW/README.md">繁體中文</a> · <a href="../ja/README.md">日本語</a> · <a href="../ko/README.md">한국어</a> · <a href="../ru/README.md">Русский</a> · <a href="../es/README.md">Español</a> · <a href="../pt-BR/README.md">Português (Brasil)</a> · <strong>Deutsch</strong> · <a href="../fr/README.md">Français</a> · <a href="../tr/README.md">Türkçe</a></div>

# vphone-apps

`vphone-apps` durchsucht den App Store, lädt eine App herunter, entfernt ihre FairPlay-Verschlüsselung und installiert sie mit einem einzigen Befehl auf einem laufenden virtuellen iPhone von [vphone](https://github.com/Lakr233/vphone-cli) – auf Basis bestehender Open-Source-Projekte.

## Rechtmäßige Nutzung

Bitte verwenden Sie vphone-apps ausschließlich für legale und rechtmäßige Zwecke, die an Ihrem Standort zulässig sind. Wenden Sie sich an Ihren Rechtsanwalt, wenn Sie Fragen dazu haben, was das einschließt oder nicht. vphone-apps übernimmt keine Verantwortung für einen Missbrauch durch Sie.

## Basiert auf

Inspiriert vom Artikel von [Darkwirelabs](https://www.darkwirelabs.com), ["From an encrypted App Store app to a running app on vphone”](https://www.darkwirelabs.com/articles/from-app-store-to-virtual-iphone-with-vphone/),
fügt vphone-apps mehrere Open-Source-Werkzeuge zusammen, um die Installation von iOS-Apps aus dem App Store auf einem virtualisierten iPhone unter [vphone-cli](https://github.com/Lakr233/vphone-cli) zu vereinfachen. Die eigentliche Arbeit haben die zugrunde liegenden Projekte geleistet. vphone-apps ist lediglich eine Oberfläche, die den Ablauf nahtlos macht:

- **[ipatool](https://github.com/majd/ipatool)** von Majd Alfhaily, MIT. Stellt App-Store-Login, Suche, Lizenzerwerb und IPA-Download bereit. Wird als Go-Bibliothek verwendet.
- **[unfairplay](https://github.com/DrWhax/unfairplay)** von DrWhax und Mitwirkenden, MIT mit Komponenten unter Apache-2.0 (DarkPhoenix) und MIT (macOSFairFree). Stellt die einmalige Registrierung (Enrollment) und die FairPlay-Entschlüsselung der IPA bereit.
- [**organicmaps**](https://github.com/organicmaps/organicmaps) von biodranik, Apache-2.0. Dient als Beispielanwendung, damit unfairplay Anwendungen entschlüsseln kann. Sie wird im Rahmen des Setups hinzugefügt und wieder aufgeräumt.
- **[vphone-cli](https://github.com/Lakr233/vphone-cli) und sein Gast-Daemon vphoned** von Lakr233, MIT. Stellen das virtuelle iPhone sowie dessen Installations- und Startdienste bereit. Die Anbindung erfolgt über das dokumentierte Steuerprotokoll `vphone.sock`.


Vollständige Lizenztexte: `vphone-apps --licenses` (ebenso in der Datei `NOTICE`).

## Verwendung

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

Eingabeaufforderungen zu Anmeldung und sudo werden auf stderr ausgegeben:

```
Apple Account email: 
Apple Account password: 
Apple 2FA code: 
Mac login password (for sudo): 
```

macOS fragt möglicherweise einmalig nach Zugriff auf den Schlüsselbund-Eintrag; wählen Sie „Immer erlauben“.

Beispiel:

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

## Installation

Unterstützt wird nur macOS auf Apple Silicon (arm64), da vphone-cli ausschließlich auf Macs mit Apple Silicon läuft.

```
brew install securityvoid/tap/vphone-apps
```

Alternativ laden Sie das Archiv `darwin_arm64` von der Seite [Releases](https://github.com/securityvoid/vphone-apps/releases) herunter und legen `vphone-apps` in Ihren `PATH`.

## Build

Unterstützte Plattform: ausschließlich macOS auf Apple Silicon (arm64). Erfordert Go 1.26.5 mit cgo (Xcode Command Line Tools).

```
go build ./cmd/vphone-apps
```

## Lizenz

`vphone-apps` wird unter der MIT-Lizenz veröffentlicht; siehe [LICENSE](../../LICENSE). Lizenzen von Drittanbietern: `vphone-apps --licenses`.
