# Broader test coverage

Status: needs-triage
Blocked by: None

Every lane shipped tests at the fake-daemon / view-snapshot seam, but the medium reviews still
found 9 to 11 real bugs per lane, and two bugs only showed up in a hand playtest. This ticket
closes the gaps that let those through.

## Where coverage is thin (`go test -cover ./...`, 2026-12-12)

| Package | Coverage | What it holds |
|---|---|---|
| `cli` | 10 % | subcommand parsing: `doctor`, `cache clear`, `version` |
| `ui/v1/mediacenter` | 29 % | panel states, full screen, typing focus |
| `spotify` | 35 % | Web API client, paging |
| `core/daemon` | 41 % | daemon process start, restart, crash capture |
| `core/player` | 42 % | player events |
| `ui/v1/common` | 46 % | key map, help |
| `librespot/models` | 49 % | daemon JSON models |
| `ui/v1/fullscreen` | 52 % | two-column view |

Well covered (85 % and up): `core/history`, `core/cache`, `core/lyrics`, `core/hooks`,
`core/playlistedit`, `ui/v1/overlay`, `ui/v1/lyrics`.

## What to build

1. **Fake daemon models async load.** The real daemon returns from `/player/play` before the track
   loads and drops a `seek`/`shuffle` sent too early (CLAUDE.md, test harness notes). The fake
   doesn't, which is how the resume bug passed the tests. Add an opt-in async mode to
   `internal/testkit/fakedaemon` and use it in the resume and queue-jump tests.
2. **Cross-feature key tests.** One table-driven app test that opens each text input (search,
   filter, playlist name, settings) and presses every single-letter feature key. Lane C's keys
   firing inside lane D's filter was this bug class.
3. **Thin packages above.** Raise `mediacenter`, `core/daemon`, `core/player` and `cli` to about
   70 %, testing behaviour through the harness, not private functions.
4. **Fake Web API per-id fixtures.** Every playlist/album/artist id returns the same fixture
   (`ponytail:` in `internal/testkit/fakewebapi/fakewebapi.go:51`). Key fixtures by id so tests can
   tell two playlists apart.
5. **Release smoke covers the TUI.** The release workflow runs `version` and `doctor`. Add a
   headless start against the demo fakes (`cmd/crazyspotify-demo`) that renders one frame and
   quits.

## Acceptance criteria

- Items 1, 2 and 4 land with at least one test each that fails on the old code.
- Packages in the table reach about 70 %, or the ticket notes why not.
- `make build` and `go test -race ./...` pass.

## Comments
