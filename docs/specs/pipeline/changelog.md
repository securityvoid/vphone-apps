# changelog.md — docs/specs/pipeline/

| Version | Date | Change |
|---|---|---|
| 0.1.0 | 2026-11-06 | Pipeline spec set: login, search and install from App Store to a running vphone VM |
| 0.1.1 | 2026-11-07 | unfairplay now consumed from upstream v0.2.1 (PR #28 merged); fork references removed |
| 0.2.0 | 2026-11-27 | Opt-in saved Apple Account credentials in the Keychain (REQ-PIPE-013) and automatic re-login for `search` and `install` (REQ-PIPE-014) |
| 0.3.0 | 2026-11-29 | `install` takes exactly one bundle id; `--id` and search-term selection removed (REQ-PIPE-003) |
| 0.4.0 | 2026-11-29 | `--keep` keeps the decrypted IPA whenever decrypt succeeded, even if push, install or launch fails (REQ-PIPE-011) |
