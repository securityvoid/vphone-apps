<div align="right"><a href="../../README.md">English</a> · <a href="../zh/README.md">简体中文</a> · <a href="../zh-TW/README.md">繁體中文</a> · <a href="../ja/README.md">日本語</a> · <strong>한국어</strong> · <a href="../ru/README.md">Русский</a> · <a href="../es/README.md">Español</a> · <a href="../pt-BR/README.md">Português (Brasil)</a> · <a href="../de/README.md">Deutsch</a> · <a href="../fr/README.md">Français</a> · <a href="../tr/README.md">Türkçe</a></div>

# vphone-apps

`vphone-apps`는 App Store에서 앱을 검색하고 내려받아 FairPlay 암호화를 제거한 뒤, 실행 중인 [vphone](https://github.com/Lakr233/vphone-cli) 가상 iPhone에 설치합니다. 기존 오픈 소스 프로젝트를 활용해 이 모든 과정을 명령 한 번으로 처리합니다.

## 적법한 사용

vphone-apps는 반드시 관할 지역의 법률이 허용하는 합법적인 목적으로만 사용하십시오. 어떤 사용이 여기에 해당하는지 궁금한 점이 있다면 변호사와 상담하십시오. vphone-apps는 사용자 본인의 오용에 대해 책임지지 않습니다.

## 기반 프로젝트

[Darkwirelabs](https://www.darkwirelabs.com)의 글 ["From an encrypted App Store app to a running app on vphone”](https://www.darkwirelabs.com/articles/from-app-store-to-virtual-iphone-with-vphone/)에서 영감을 받았습니다.
vphone-apps는 여러 오픈 소스 도구를 엮어, [vphone-cli](https://github.com/Lakr233/vphone-cli) 위에서 구동되는 가상화된 iPhone에 App Store의 iOS 앱을 더 쉽게 설치할 수 있게 합니다. 핵심 작업은 모두 의존하는 프로젝트들이 해낸 것이며, vphone-apps는 이 과정을 매끄럽게 이어 주는 인터페이스일 뿐입니다.

- **[ipatool](https://github.com/majd/ipatool)** — Majd Alfhaily 제작, MIT. App Store 로그인, 검색, 라이선스 획득, IPA 다운로드를 제공합니다. Go 라이브러리로 사용합니다.
- **[unfairplay](https://github.com/DrWhax/unfairplay)** — DrWhax 및 기여자들 제작, MIT이며 Apache-2.0(DarkPhoenix)과 MIT(macOSFairFree) 구성 요소를 포함합니다. 1회성 등록(enrollment)과 IPA의 FairPlay 복호화를 제공합니다.
- [**organicmaps**](https://github.com/organicmaps/organicmaps) — biodranik 작, Apache-2.0. unfairplay가 애플리케이션을 복호화할 수 있도록 샘플 애플리케이션으로 사용합니다. 설정 과정에서 추가되었다가 정리됩니다.
- **[vphone-cli](https://github.com/Lakr233/vphone-cli)와 게스트 데몬 vphoned** — Lakr233 제작, MIT. 가상 iPhone과 설치 및 실행 서비스를 제공합니다. 문서화된 `vphone.sock` 제어 프로토콜을 통해 사용합니다.


전체 라이선스 전문: `vphone-apps --licenses` (`NOTICE` 파일에도 있습니다).

## 사용법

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

로그인 및 sudo 프롬프트는 stderr로 출력됩니다.

```
Apple Account email: 
Apple Account password: 
Apple 2FA code: 
Mac login password (for sudo): 
```

macOS가 키체인 항목에 대한 접근 권한을 한 번 물을 수 있습니다. 이때 "항상 허용"을 선택하십시오.

예시:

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

## 설치

vphone-cli는 Apple Silicon Mac에서만 실행되므로, Apple Silicon(arm64) 기반 macOS만 지원합니다.

```
brew install securityvoid/tap/vphone-apps
```

또는 [releases](https://github.com/securityvoid/vphone-apps/releases) 페이지에서 `darwin_arm64` 아카이브를 내려받아 `vphone-apps`를 `PATH`에 두십시오.

## 빌드

지원 플랫폼은 Apple Silicon(arm64) 기반 macOS뿐입니다. cgo를 지원하는 Go 1.26.5(Xcode 명령줄 도구)가 필요합니다.

```
go build ./cmd/vphone-apps
```

## 라이선스

`vphone-apps`는 MIT License로 배포됩니다. [LICENSE](../../LICENSE)를 참고하십시오. 서드파티 라이선스: `vphone-apps --licenses`.
