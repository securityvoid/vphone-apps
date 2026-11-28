# design.md — docs/specs/i18n/
> vphone-apps

## Architecture Overview
Static Markdown files plus one Go test. No runtime code.

## Data Models
| Path | Content |
|---|---|
| `README.md` | English source, first line is the switcher |
| `Documents/README.md` | index table, English-is-source and sync rule; contains the REQ-I18N-001 sentence |
| `Documents/<code>/README.md` | translation, first line is its switcher |

### Switcher
`<div align="right">` + the eleven entries joined by ` · ` + `</div>`. The current language is `<strong>Name</strong>`; others are `<a href="P">Name</a>` where P is `Documents/<code>/README.md` from the root `README.md`, `../../README.md` for English from a translation, and `../<code>/README.md` between translations.

### Test `internal/repo/readme_i18n_test.go`
Holds the language table (code, name), and two test functions, so `-run I18N` matches both:
- `TestI18NLayout`: translation files exist, the index file links each translation and contains the REQ-I18N-001 sentence, each file's switcher equals the expected one, relative links in each file resolve to existing files.
- `TestI18NFidelity`: for each translation against `README.md`: heading count (lines starting `#` outside fences), fenced code blocks (equal slices of strings), set of `http(s)://` URLs.

Tests fail, never skip. Each failure message names the translation path, the difference kind (missing file, switcher, heading count, code block index, URL, link, index sentence) with expected and actual values, and tells the maintainer to apply the `README.md` change to that file.

## Translation method
Each translation subagent prompt includes:
- English-only terms: vphone-apps, ipatool, unfairplay, vphone-cli, FairPlay, MIT, Apache-2.0, command names, flags, file names, anything in code blocks.
- Register: the natural technical register of native security researchers, no machine-translation artifacts.
- Link rewriting: relative repository links are rewritten from `Documents/<code>/README.md`, e.g. `LICENSE` becomes `../../LICENSE`; external URLs unchanged.

One subagent per language translates `README.md`; a different subagent per language back-translates it blind (without the source) for the testing stage.

## Requirement traceability
| Requirement | Design element |
|---|---|
| REQ-I18N-001 | Data Models, index file |
| REQ-I18N-002 | Switcher |
| REQ-I18N-003 | Test |
| REQ-I18N-004, NFR-I18N-001 | Translation method |
