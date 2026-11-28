# tasks.md — docs/specs/i18n/
> vphone-apps

## Legend
- [ ] Not started
- [~] In progress
- [x] Complete
- [!] Blocked — reason noted inline

---

*Depends on*: **DEP-I18N-001** — release set exists.

## Phase 1: Structure
*Goal*: layout, switcher, test.

- [x] **TASK-I18N-001** [REQ-I18N-001, REQ-I18N-002, REQ-I18N-003]: Add the switcher as line 1 of `README.md` only; create `Documents/README.md` as the index table (containing the REQ-I18N-001 sentence) with no switcher; add `TestI18NLayout` and `TestI18NFidelity` in `internal/repo/readme_i18n_test.go` per the design.
  - _Output_: those three files.
  - _Reuse_: `internal/repo/repo_test.go` (package `repo`, and its repo-root helper if any).
  - _Verify_: `go test ./internal/repo -run I18N -v` lists both tests and fails listing the ten missing translations; it passes after TASK-I18N-002.

## Phase 2: Translations
*Goal*: ten translated READMEs.

- [x] **TASK-I18N-002** [REQ-I18N-001, REQ-I18N-002, REQ-I18N-003, REQ-I18N-004, NFR-I18N-001]: Translate `README.md` into the ten languages, one subagent per language, following the design's method; each subagent prompt includes the translation method content from design.md (English-only terms, register, link-rewrite rule).
  - _Output_: ten `Documents/<code>/README.md`.
  - _Verify_: `go test ./internal/repo -run I18N` passes.

## Phase 3: Quality
*Goal*: validated translations (run in the testing stage).

- [x] **TASK-I18N-003** [REQ-I18N-003]: Run `go test ./...`; confirm the test fails when a code block, a URL or a heading is changed in one translation.
  - _Verify_: three deliberate edits each fail the test, and each failure output contains the translation path and the difference kind; reverted.
- [x] **TASK-I18N-004** [REQ-I18N-004, NFR-I18N-001]: For each language a separate subagent, given only the translation, back-translates it to English; a comparison against the source lists discrepancies; fix them and repeat until none remain. Also check each file for untranslated English prose, wrong terminology, and mixed languages.
  - _Output_: `docs/specs/i18n/reviews/backtranslation-<code>.md` per language (discrepancy list with status per item).
  - _Verify_: ten report files exist, each with zero open discrepancies.
