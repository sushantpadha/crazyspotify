# R02: Demo mode + screenshots/GIFs

Status: ready-for-agent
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

- [ ] `go run ./cmd/lazify-demo` shows a working player with no network and no config.
- [ ] `go build ./cmd/lazify` binary contains no demo code (separate main or tag).
- [ ] Assets regenerated, each checked; list them with a one-line description in the ticket comments.
- [ ] `make build`, `go vet ./...`, `go test ./...` pass.
