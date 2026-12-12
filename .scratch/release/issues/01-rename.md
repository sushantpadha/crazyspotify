# R01: Rename lazyspotify → lazify

Status: resolved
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

## Comments

Done on t/r01-rename. `git grep -i lazyspotify` still matches only: LICENSE/README/docs/.github/.scratch,
packaging/{homebrew,aur,rpm} and the macos/rpm/arch/homebrew/aur release scripts (other tickets), plus
CLAUDE.md line 3 (upstream name "dubeyKartikay/lazyspotify", intentional). `scripts/release/build-lazyspotify.sh`
was renamed to `build-lazify.sh`; the out-of-scope arch/macos scripts still call the old name and will
break until they are deleted. `packaging/release-manifest.yaml` key is now `lazify_version`; its
daemon_repo/tag/commit are unchanged (a later ticket repins). debian/copyright keeps Kartikay Dubey and
adds a fork line. Golden diffs: name changes and re-centred padding only.
