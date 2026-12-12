# R01: Rename lazyspotify → lazify

Status: ready-for-agent
Branch: t/r01-rename

## What to build

Rename everything per `.scratch/release/spec.md`:
- Go module `github.com/dubeyKartikay/lazyspotify` → `github.com/sushantpadha/lazify` (all imports, ldflags in Makefile/scripts).
- Binary `lazyspotify` → `lazify` (`cmd/lazify`), daemon binary `lazyspotify-librespot` → `lazify-librespot` (build scripts, packaged daemon path, `core/utils` resolution, doctor hints).
- Config dir, state dir, cache dir, log file names, `$XDG_RUNTIME_DIR/lazify/now-playing.json`, daemon DeviceName, env vars `LAZYSPOTIFY_*` → `LAZIFY_*`. No migration from the old dirs (clean break).
- User-visible strings (start screen, help, doctor output, CLI usage, errors) and test goldens (regenerate with `-update`, read the diff: only the name may change).
- `debian/` package name `lazify` (control, install, rules, changelog: new entry `0.1.0-1`, keep upstream copyright holder in `debian/copyright` and add the fork), `packaging/release-manifest.yaml` key names.
- Keep: `LICENSE` unchanged; hook env vars `LS_*`; keyring service default `spotify`.
- Do NOT touch README.md, docs/, .github/workflows, packaging/{homebrew,aur,rpm}, scripts/release/*macos*/*rpm*/*arch*/*homebrew*/*aur* (other tickets rewrite or delete those). `.scratch/` history stays as is. Update `CLAUDE.md` mentions of the binary/paths only.

## Acceptance criteria

- [ ] `git grep -i lazyspotify` only hits: LICENSE/copyright attribution, `.scratch/`, README/docs/workflows/out-of-scope packaging, and a short "formerly lazyspotify" note where useful.
- [ ] `make build` produces `target/lazify`; `go vet ./...` and `go test ./...` pass.
- [ ] Goldens regenerated, diff reviewed (name-only changes).
