<div align="right"><a href="../../README.md">English</a> · <a href="../zh/README.md">简体中文</a> · <a href="../zh-TW/README.md">繁體中文</a> · <a href="../ja/README.md">日本語</a> · <a href="../ko/README.md">한국어</a> · <a href="../ru/README.md">Русский</a> · <strong>Español</strong> · <a href="../pt-BR/README.md">Português (Brasil)</a> · <a href="../de/README.md">Deutsch</a> · <a href="../fr/README.md">Français</a> · <a href="../tr/README.md">Türkçe</a></div>

# vphone-apps

`vphone-apps` busca en la App Store, descarga una app, elimina su cifrado FairPlay y la instala en un iPhone virtual [vphone](https://github.com/Lakr233/vphone-cli) en ejecución, todo con un solo comando y apoyándose en proyectos de código abierto existentes.

## Uso lícito

Ten presente que debes utilizar vphone-apps únicamente con fines legales y lícitos, conforme a lo permitido en tu jurisdicción. Consulta a tu abogado si tienes dudas sobre lo que esto incluye o no. vphone-apps no se hace responsable del mal uso que hagas de él.

## Construido sobre
Inspirado en el artículo de [Darkwirelabs](https://www.darkwirelabs.com), ["From an encrypted App Store app to a running app on vphone”](https://www.darkwirelabs.com/articles/from-app-store-to-virtual-iphone-with-vphone/),
vphone-apps integra varias herramientas de código abierto para facilitar la instalación de apps de iOS desde la App Store en un iPhone virtualizado que se ejecuta sobre [vphone-cli](https://github.com/Lakr233/vphone-cli). Todo el trabajo duro lo hicieron los proyectos en los que se apoya; vphone-apps es solo una interfaz que hace el proceso fluido:

- **[ipatool](https://github.com/majd/ipatool)** de Majd Alfhaily, MIT. Proporciona inicio de sesión en la App Store, búsqueda, adquisición de licencias y descarga de IPA. Se usa como biblioteca de Go.
- **[unfairplay](https://github.com/DrWhax/unfairplay)** de DrWhax y colaboradores, MIT con componentes Apache-2.0 (DarkPhoenix) y MIT (macOSFairFree). Proporciona el registro inicial (una sola vez) y el descifrado FairPlay de la IPA.
- [**organicmaps**](https://github.com/organicmaps/organicmaps) de biodranik, Apache-2.0. Se utiliza como aplicación de muestra para que unfairplay pueda descifrar aplicaciones. Se agrega y se limpia como parte del proceso de configuración.
- **[vphone-cli](https://github.com/Lakr233/vphone-cli) y su daemon invitado vphoned** de Lakr233, MIT. Proporcionan el iPhone virtual y sus servicios de instalación y lanzamiento. Se usa mediante el protocolo de control documentado de `vphone.sock`.


Textos completos de las licencias: `vphone-apps --licenses` (también en el archivo `NOTICE`).

## Uso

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

Las solicitudes de inicio de sesión y de sudo se envían a stderr:

```
Apple Account email: 
Apple Account password: 
Apple 2FA code: 
Mac login password (for sudo): 
```

macOS puede pedir una vez acceso al elemento del llavero; elige Permitir siempre.

Ejemplo:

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

## Instalación

Solo se admite macOS en Apple Silicon (arm64), porque vphone-cli únicamente se ejecuta en Macs con Apple Silicon.

```
brew install securityvoid/tap/vphone-apps
```

O descarga el archivo `darwin_arm64` desde la página de [releases](https://github.com/securityvoid/vphone-apps/releases) y coloca `vphone-apps` en tu `PATH`.

## Compilación

Plataforma admitida: solo macOS en Apple Silicon (arm64). Requiere Go 1.26.5 con cgo (herramientas de línea de comandos de Xcode).

```
go build ./cmd/vphone-apps
```

## Licencia

`vphone-apps` se publica bajo la licencia MIT; consulta [LICENSE](../../LICENSE). Licencias de terceros: `vphone-apps --licenses`.
