<div align="right"><a href="../../README.md">English</a> · <a href="../zh/README.md">简体中文</a> · <a href="../zh-TW/README.md">繁體中文</a> · <a href="../ja/README.md">日本語</a> · <a href="../ko/README.md">한국어</a> · <a href="../ru/README.md">Русский</a> · <a href="../es/README.md">Español</a> · <strong>Português (Brasil)</strong> · <a href="../de/README.md">Deutsch</a> · <a href="../fr/README.md">Français</a> · <a href="../tr/README.md">Türkçe</a></div>

# vphone-apps

O `vphone-apps` pesquisa na App Store, baixa um app, remove a criptografia FairPlay dele e o instala em um iPhone virtual [vphone](https://github.com/Lakr233/vphone-cli) em execução, tudo em um único comando e reaproveitando projetos open source existentes.

## Uso legal

Use o vphone-apps somente para fins legais e lícitos, conforme permitido pela legislação do seu país ou região. Consulte um advogado em caso de dúvida sobre o que isso inclui ou não. O vphone-apps não se responsabiliza pelo uso indevido que você fizer dele.

## Baseado em

Inspirado no artigo da [Darkwirelabs](https://www.darkwirelabs.com), ["From an encrypted App Store app to a running app on vphone"](https://www.darkwirelabs.com/articles/from-app-store-to-virtual-iphone-with-vphone/),
o vphone-apps reúne várias ferramentas open source para facilitar a instalação de apps iOS da App Store em um iPhone virtualizado rodando no [vphone-cli](https://github.com/Lakr233/vphone-cli). Todo o trabalho pesado foi feito pelos projetos em que ele se apoia. O vphone-apps é apenas uma interface que torna o processo fluido:

- **[ipatool](https://github.com/majd/ipatool)** por Majd Alfhaily, MIT. Fornece login na App Store, busca, obtenção de licença e download do IPA. Usado como biblioteca Go.
- **[unfairplay](https://github.com/DrWhax/unfairplay)** por DrWhax e colaboradores, MIT com componentes Apache-2.0 (DarkPhoenix) e MIT (macOSFairFree). Fornece o registro único (enrollment) e a descriptografia FairPlay do IPA.
- [**organicmaps**](https://github.com/organicmaps/organicmaps) por biodranik, Apache-2.0. Usado como app de exemplo para permitir que o unfairplay descriptografe apps. É adicionado e removido durante o processo de configuração.
- **[vphone-cli](https://github.com/Lakr233/vphone-cli) e seu daemon do sistema convidado vphoned** por Lakr233, MIT. Fornecem o iPhone virtual e seus serviços de instalação e inicialização. Usados por meio do protocolo de controle documentado do `vphone.sock`.


Textos completos das licenças: `vphone-apps --licenses` (também no arquivo `NOTICE`).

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

Os prompts de login e de sudo vão para o stderr:

```
Apple Account email: 
Apple Account password: 
Apple 2FA code: 
Mac login password (for sudo): 
```

O macOS pode pedir uma vez acesso ao item do keychain; escolha Sempre permitir.

Exemplo:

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

## Instalação

Há suporte apenas para macOS em Apple Silicon (arm64), pois o vphone-cli roda somente em Macs com Apple Silicon.

```
brew install securityvoid/tap/vphone-apps
```

Ou baixe o pacote `darwin_arm64` na página de [releases](https://github.com/securityvoid/vphone-apps/releases) e coloque o `vphone-apps` no seu `PATH`.

## Compilação

Plataforma suportada: somente macOS em Apple Silicon (arm64). Requer Go 1.26.5 com cgo (ferramentas de linha de comando do Xcode).

```
go build ./cmd/vphone-apps
```

## Licença

O `vphone-apps` é distribuído sob a licença MIT; veja [LICENSE](../../LICENSE). Licenças de terceiros: `vphone-apps --licenses`.
