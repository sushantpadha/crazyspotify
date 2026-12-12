# For you when you're back

Overnight run started 2026-12-12 01:45. Newest at the bottom.

## Needs you

- **J/K at a page edge:** moving a song stops at the edge of the loaded page (10 rows in the side panel)
  with "Can't move there". Moving across pages needs its own design. OK as is, or want it?

## To try / review

- **Full screen (settings/03)**, on `lane/settings`: `P` cycles closed → side → full; `t` pins a playlist;
  `+` then adds straight to it.

## Decisions I made for you (veto if you disagree)

- With a pinned playlist, `tab` switches column focus and library tabs move to `shift+tab`. No pin: `tab` unchanged.
- Transport keys (space, p, n, N, s) now also work with the side panel open.
- Zen inside full screen falls back to the side layout.
- Wide side panel capped so the cassette still fits (80x24 lost it otherwise).
- `D` on a collaborative playlist says "Unfollow" (same Spotify action as delete; only the word differs).
- `D` on a playlist not in your library says "Not in your library: <name>".
- Pinned list shows first 100 tracks, no paging. Date-added column only when daemon sends it.

## Log
- 01:50 lane/shipping reviewed + fixed (`35aefea`, pushed): crash screen now fits 80x24. Rest checked clean.
  Known minor: a background cache refresh in flight can rewrite a page just invalidated (narrow window, left).
- 02:05 settings/03 merged into lane/settings (`6ccad3a`, pushed). Ticket branch `t/f03-full-screen` on fork still holds the old WIP (force-push blocked); harmless, content is in the lane.
- 02:40 lane/settings review fixes (`4f6a260`): live theme change now restyles filter box, title box, player buttons, pinned list.
- 02:55 lane/settings and lane/shipping merged into `main` (`156ebbb`), all tests pass, pushed. Settings menu gained a "Clear cache" row.
- Stopped here: everything left (playlists/02, release) waits on the live playlist check above.
- Live playlist check passed on your running daemon (create/rename/remove `lazyspotify-test`; test playlist gone).
- playlists/02 built (`ac2bffc`); review round running.
- playlists review fix (`7ded7dc`): `x` waits while J/K moves are still saving ("Still saving moves, try again").
- lane/playlists merged into `main` (`b6c3ac7`), all tests pass (race), pushed. Lanes F, G, E1/E2 all on main.
- Left: shipping/04 release (tags + GitHub Release on your fork), waiting for your go.
