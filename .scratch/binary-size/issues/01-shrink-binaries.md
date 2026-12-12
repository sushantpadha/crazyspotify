# Shrink the app and daemon binaries

Status: needs-triage
Blocked by: None

The v0.1.0 `.deb` for Ubuntu 24.04 installs 28.9 MB: `crazyspotify` 12.2 MB and
`crazyspotify-librespot` 17.3 MB. debhelper already strips both, so build flags gain nothing:
`go build -trimpath -ldflags '-s -w'` gives the same 12.2 MB for the app. The savings have to come
from dependencies.

## Candidates (app)

The app links 43 modules. Likely heavy ones, to confirm by measuring:

- **viper** pulls in `go-toml`, `afero`, `pflag`, `cast`, `fsnotify`, `gotenv`, `locafero`,
  `mapstructure` and `conc`. We read one YAML file plus env overrides. `go.yaml.in/yaml/v3` is
  already linked, and `core/settings` already edits YAML nodes. Dropping viper is the biggest
  likely win, but it touches every config read (`core/utils`), so it needs care.
- **zerolog + lumberjack** for one log file.
- **pkg/errors**, which the stdlib (`fmt.Errorf` with `%w`) covers.
- `godbus/dbus` and `go-keyring` stay: the keyring login needs them.

## Candidates (daemon)

`go-librespot` is upstream code. Measure first; changes there have to stay small so the fork can
still merge upstream.

## Steps

1. Measure: per-package symbol sizes (`go tool nm -size -sort size`), or build with each candidate
   stubbed out, for both binaries. Write the numbers into this ticket.
2. Cut only what saves at least 1 MB, one dependency per commit, with `go test ./...` green after
   each.
3. Don't use UPX: it slows startup and some antivirus tools flag packed binaries.

## Acceptance criteria

- Measured before/after sizes for both binaries recorded here.
- No behaviour change: config precedence (file, then env, then defaults) and every config key in
  `docs/configuration.md` still work, covered by tests.

## Comments
