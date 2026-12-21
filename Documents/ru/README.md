<div align="right"><a href="../../README.md">English</a> · <a href="../zh/README.md">简体中文</a> · <a href="../zh-TW/README.md">繁體中文</a> · <a href="../ja/README.md">日本語</a> · <a href="../ko/README.md">한국어</a> · <strong>Русский</strong> · <a href="../es/README.md">Español</a> · <a href="../pt-BR/README.md">Português (Brasil)</a> · <a href="../de/README.md">Deutsch</a> · <a href="../fr/README.md">Français</a> · <a href="../tr/README.md">Türkçe</a></div>

# vphone-apps

`vphone-apps` ищет приложения в App Store, скачивает приложение, снимает с него шифрование FairPlay и устанавливает на запущенный виртуальный iPhone [vphone](https://github.com/Lakr233/vphone-cli) одной командой, опираясь на существующие проекты с открытым исходным кодом.

## Законное использование

Пожалуйста, используйте vphone-apps только в законных целях, разрешённых в вашей юрисдикции. Если у вас есть вопросы о том, что сюда входит, а что нет, обратитесь к своему юристу. Авторы vphone-apps не несут ответственности за ваше ненадлежащее использование.

## На чём построено
Проект вдохновлён статьёй [Darkwirelabs](https://www.darkwirelabs.com) [«От зашифрованного приложения из App Store до работающего приложения на vphone»](https://www.darkwirelabs.com/articles/from-app-store-to-virtual-iphone-with-vphone/).
vphone-apps объединяет несколько инструментов с открытым исходным кодом, чтобы упростить установку iOS-приложений из App Store на виртуализированный iPhone под управлением [vphone-cli](https://github.com/Lakr233/vphone-cli). Основную работу выполнили проекты, на которые он опирается. vphone-apps — лишь интерфейс, который делает этот процесс бесшовным:

- **[ipatool](https://github.com/majd/ipatool)**, автор Majd Alfhaily, MIT. Обеспечивает вход в App Store, поиск, получение лицензии и загрузку IPA. Используется как Go-библиотека.
- **[unfairplay](https://github.com/DrWhax/unfairplay)**, авторы DrWhax и участники проекта, MIT, с компонентами под Apache-2.0 (DarkPhoenix) и MIT (macOSFairFree). Обеспечивает одноразовую регистрацию (enrollment) и расшифровку FairPlay для IPA.
- [**organicmaps**](https://github.com/organicmaps/organicmaps), автор biodranik, Apache-2.0. Служит образцом приложения, на котором unfairplay расшифровывает приложения. Добавляется и удаляется в ходе настройки.
- **[vphone-cli](https://github.com/Lakr233/vphone-cli) и его гостевой демон vphoned**, автор Lakr233, MIT. Предоставляют виртуальный iPhone, а также службы установки и запуска. Используются через документированный протокол управления `vphone.sock`.


Полные тексты лицензий: `vphone-apps --licenses` (также в файле `NOTICE`).

## Использование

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

Запросы на вход и ввод пароля sudo выводятся в stderr:

```
Apple Account email: 
Apple Account password: 
Apple 2FA code: 
Mac login password (for sudo): 
```

macOS может один раз запросить доступ к элементу связки ключей; выберите «Всегда разрешать».

Пример:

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

## Установка

Поддерживается только macOS на Apple Silicon (arm64), поскольку vphone-cli работает только на Mac с Apple Silicon.

```
brew install securityvoid/tap/vphone-apps
```

Либо скачайте архив `darwin_arm64` со страницы [релизов](https://github.com/securityvoid/vphone-apps/releases) и поместите `vphone-apps` в `PATH`.

## Сборка

Поддерживаемая платформа: только macOS на Apple Silicon (arm64). Требуется Go 1.26.5 с cgo (инструменты командной строки Xcode).

```
go build ./cmd/vphone-apps
```

## Лицензия

`vphone-apps` распространяется по лицензии MIT; см. [LICENSE](../../LICENSE). Лицензии сторонних компонентов: `vphone-apps --licenses`.
