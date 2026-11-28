# requirements.md — docs/specs/i18n/
> vphone-apps

## Overview
`README.md` is translated into ten languages, laid out like vphone-cli (`Documents/<lang>/README.md` plus an index), so security researchers and reversers can read what the tool does and how to run it in their own language.

## Operator ask
- 2026-11-28: "Please build multi-language Readme/docs similar to ../vphone-cli. List the languages you plan on covering. Include at minimum what vphone-cli does, but also suggest other languages that would likely be beneficial for the security research/reversing community." Approved set and vphone-cli layout; translations must be kept in sync; testing must validate translation quality as far as possible.

## Actors
- **Reader**: a researcher reading the README in their language.
- **Maintainer**: changes `README.md` and must update every translation.

## Dependencies
- **DEP-I18N-001**: relies on release REQ-REL-002 (the archive ships `README.md` including its switcher line, and does not ship the translations).

## Functional Requirements

### Languages and layout
- **REQ-I18N-001**: English `README.md` (repository root) is the source. Translations are `Documents/<code>/README.md` for these codes and names: `zh` 简体中文, `zh-TW` 繁體中文, `ja` 日本語, `ko` 한국어, `ru` Русский, `es` Español, `pt-BR` Português (Brasil), `de` Deutsch, `fr` Français, `tr` Türkçe. `Documents/README.md` is an index table (language, link) that contains the sentence "English is the source. A change to README.md needs the same change in every translation."
  - _Acceptance_: a test fails when any of the ten files or the index (with a link to each) is missing, or when `Documents/README.md` lacks that sentence.
- **REQ-I18N-002**: The first line of `README.md` and of every translation is a right-aligned `<div align="right">` language switcher listing all eleven languages by native name, in the order of REQ-I18N-001 with English first, the current language bold and unlinked, the others relative links to their README.
  - _Acceptance_: a test fails when a file's first line differs from the switcher generated for its language, or any link target does not exist.

### Fidelity
- **REQ-I18N-003**: Each translation has the same structure as `README.md`: the same number of headings, the same fenced code blocks byte for byte (commands, flags, prompts and sample output are CLI output and stay English), and the same set of external `http(s)` URLs. Product, tool and license names (`vphone-apps`, ipatool, unfairplay, vphone-cli, FairPlay, MIT, Apache-2.0), command names, flags and file names are never translated. Relative links to repository files point at the correct path from `Documents/<code>/`.
  - _Acceptance_: a test fails on any structural difference, so a `README.md` edit without matching translation edits fails the build.
- **REQ-I18N-004**: Each translation carries the Lawful use section with the same meaning as the English text (legal use only, consult an attorney, no responsibility for misuse); the meaning is translated, not the English wording's typos.
  - _Acceptance_: the testing-stage back-translation review (TASK-I18N-004) finds the meaning preserved for every language.

## Non-Functional Requirements
- **NFR-I18N-001**: Translation quality: natural technical register as used by native security researchers, correct terminology, no machine-translation artifacts.
  - _Measurement_: each translation is independently back-translated to English by a separate reviewer and compared with the source; every discrepancy is fixed.
