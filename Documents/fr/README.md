<div align="right"><a href="../../README.md">English</a> · <a href="../zh/README.md">简体中文</a> · <a href="../zh-TW/README.md">繁體中文</a> · <a href="../ja/README.md">日本語</a> · <a href="../ko/README.md">한국어</a> · <a href="../ru/README.md">Русский</a> · <a href="../es/README.md">Español</a> · <a href="../pt-BR/README.md">Português (Brasil)</a> · <a href="../de/README.md">Deutsch</a> · <strong>Français</strong> · <a href="../tr/README.md">Türkçe</a></div>

# vphone-apps

`vphone-apps` recherche des apps sur l'App Store, télécharge une app, retire son chiffrement FairPlay et l'installe sur un iPhone virtuel [vphone](https://github.com/Lakr233/vphone-cli) en cours d'exécution, en une seule commande, en s'appuyant sur des projets open source existants.

## Usage licite

Veuillez n'utiliser vphone-apps qu'à des fins légales et licites, telles que permises par la législation locale. Consultez votre avocat pour toute question sur ce que cela inclut ou non. L'outil vphone-apps n'est pas responsable de votre mauvaise utilisation.

## Bâti sur

Inspiré de l'article de [Darkwirelabs](https://www.darkwirelabs.com), ["From an encrypted App Store app to a running app on vphone”](https://www.darkwirelabs.com/articles/from-app-store-to-virtual-iphone-with-vphone/), 
vphone-apps assemble plusieurs outils open source afin de faciliter l'installation d'apps iOS depuis l'App Store sur un iPhone virtualisé fonctionnant sur [vphone-cli](https://github.com/Lakr233/vphone-cli). L'essentiel du travail a été accompli par les projets sur lesquels il repose. vphone-apps n'est qu'une interface qui rend le processus transparent :

- **[ipatool](https://github.com/majd/ipatool)** par Majd Alfhaily, MIT. Fournit la connexion à l'App Store, la recherche, l'acquisition de licence et le téléchargement de l'IPA. Utilisé comme bibliothèque Go. 
- **[unfairplay](https://github.com/DrWhax/unfairplay)** par DrWhax et ses contributeurs, MIT avec des composants Apache-2.0 (DarkPhoenix) et MIT (macOSFairFree). Fournit l'enrôlement initial (une seule fois) et le déchiffrement FairPlay de l'IPA.
- [**organicmaps**](https://github.com/organicmaps/organicmaps) par biodranik, Apache-2.0. Utilisé comme application d'exemple pour permettre à unfairplay de déchiffrer les applications. Il est ajouté, puis nettoyé, durant le processus de configuration.  
- **[vphone-cli](https://github.com/Lakr233/vphone-cli) et son démon invité vphoned** par Lakr233, MIT. Fournissent l'iPhone virtuel ainsi que ses services d'installation et de lancement. Utilisés via le protocole de contrôle documenté `vphone.sock`.


Textes complets des licences : `vphone-apps --licenses` (également le fichier `NOTICE`).

## Utilisation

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

Les invites de connexion et de sudo sont envoyées sur stderr :

```
Apple Account email: 
Apple Account password: 
Apple 2FA code: 
Mac login password (for sudo): 
```

macOS peut demander une fois l'accès à l'élément du trousseau ; choisissez Toujours autoriser.

Exemple :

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

Seul macOS sur Apple Silicon (arm64) est pris en charge, car vphone-cli ne fonctionne que sur les Mac Apple Silicon.

```
brew install securityvoid/tap/vphone-apps
```

Ou téléchargez l'archive `darwin_arm64` depuis la page des [releases](https://github.com/securityvoid/vphone-apps/releases) et placez `vphone-apps` dans votre `PATH`.

## Compilation

Plateforme prise en charge : macOS sur Apple Silicon (arm64) uniquement. Nécessite Go 1.26.5 avec cgo (outils en ligne de commande Xcode).

```
go build ./cmd/vphone-apps
```

## Licence

`vphone-apps` est publié sous licence MIT ; voir [LICENSE](../../LICENSE). Licences tierces : `vphone-apps --licenses`.
