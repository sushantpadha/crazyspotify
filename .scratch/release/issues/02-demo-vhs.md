# R02: Demo mode + screenshots/GIFs

Status: resolved
Branch: t/r02-demo-vhs
Blocked by: 01

## What to build

A way to run the real UI against `internal/testkit/fakedaemon` + `fakewebapi` with a fictional
library, so VHS can record without a Spotify account or secrets. It must NOT ship in the release
binary: a separate `cmd/lazify-demo` (or a build tag) that starts the fakes, writes a throwaway
config/state dir (temp), skips auth, and runs the normal tea.Program. Fake data: invented artists,
albums, playlists, track names (no real people, no personal playlist names), enough rows for pages.
Fakes that need `*testing.T` get a small non-test constructor if necessary.

Then rewrite `docs/vhs/` tapes to use it (`Require lazify-demo`, 1280x720-ish, readable font)
and produce in `docs/assets/`:
- `hero.gif`: ~10–15 s tour: library → play a playlist track → cassette spinning → open queue → like.
- One PNG per headline feature (VHS `Screenshot`): player/cassette, library browse + side panel,
  full-screen two-column view with a pinned playlist, queue overlay (`Q`), settings overlay (`,`),
  search, filter (`f`), lyrics (`y`, use fake lyrics only, no network: if lyrics need lrclib, skip it),
  visualizer (`v`, fake cava from testdata if feasible, else skip), recent (`R`), themes (gruvbox).
- `make demo-assets` target running all tapes. Delete old `docs/assets/demos/*` and `lazyspotify-start.png`.
Look at every image yourself (Read tool) and redo any that is cut off, empty, or shows an error.

## Acceptance criteria

- [x] `go run ./cmd/lazify-demo` shows a working player with no network and no config.
- [x] `go build ./cmd/lazify` binary contains no demo code (separate main or tag).
- [x] Assets regenerated, each checked; list them with a one-line description in the ticket comments.
- [x] `make build`, `go vet ./...`, `go test ./...` pass.

## Comments

Demo: `cmd/lazify-demo` (`make demo`), seam `app.RunDemo` in `ui/v1/app/demo.go`. Regenerate with `make demo-assets` (needs vhs, ttyd, ffmpeg on PATH). Tapes in `docs/vhs/`. All data is invented; lyrics are generated in-process; the visualizer uses a fake cava script put first on PATH.

- `docs/assets/hero.gif` (1.3 MB, ~14 s): `P`, `Enter` (open playlist), `Down`, `Enter` (play), `Q` (queue), `Esc`, `L` (like), `n` (next).
- `screens/library.png`: library in the side panel, tracks of a playlist (`P`, `Enter`).
- `screens/player.png`: cassette only, playing a liked track (`y`, `v` off).
- `screens/lyrics.png`: synced lyrics under the cassette (`y`).
- `screens/visualizer.png`: bar visualizer along the bottom (`v`).
- `screens/queue.png`: queue overlay with two queued tracks (`a` in the library) above up-next (`Q`).
- `screens/settings.png`: settings overlay (`,`).
- `screens/search.png`: search results for "lantern", tracks tab (`P`, `/`, `Enter`, `Tab`).
- `screens/filter.png`: filter typed into a track list (`f`, "kitchen").
- `screens/recent.png`: recent tracks tab with seeded history (`P`, `Tab` x4).
- `screens/fullscreen.png`: full-screen two-column view with a pinned playlist (`P` x2, `Down`, `t`).
- `screens/theme-gruvbox.png`: gruvbox theme, `lazify-demo -theme gruvbox`.

Gotchas: vhs `Screenshot` writes nothing unless a `Sleep` follows it. `go build ./cmd/lazify` links no demo code (checked with `go tool nm`).
