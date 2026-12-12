# Known limits shipped in v0.1.0

Status: needs-triage
Blocked by: None

Limits we accepted to ship v0.1.0. Each one is narrow, but they persist across releases and no
lane owns them. Triage picks which become tickets; the rest stay listed here and in
`.scratch/DECISIONS.md` ("Known limits, accepted").

## The list

1. **`J`/`K` stop at the loaded page edge.** Moving a song past row 10 of the side panel says
   "Can't move there". A cross-page move needs a design: fetch the neighbouring page first, or
   send the daemon an absolute index. Needs a user grill (feature question).
2. **Failed `J`/`K` move leaves the list out of order** until the next refetch. Fix: refetch the
   playlist page on a failed move.
3. **Resume after a failed load.** If the paused load fails, the pending seek stays until the next
   metadata event; playing that track later jumps to the old position with shuffle on. See the
   `ponytail:` comment at `ui/v1/app/session.go:33`.
4. **Cache refresh race.** A background refresh already in flight can rewrite a page that
   `Invalidate` or `cache clear` just removed.
5. **Symlinked `config.yml`.** Saving settings replaces the file atomically
   (`core/settings/yamlfile.go`), which turns a symlink into a regular file. Dotfile users hit this.
6. **`doctor --no-network` is a no-op.** Accepted for the release smoke test; no check uses the
   network today.
7. **Mono theme** shows errors in the same white as titles. Theme colours can't be set from env
   vars.
8. **Lyrics cache** is keyed by track URI only, so switching `lyrics.provider` keeps old results.
   Harmless while lrclib is the only provider.
9. **One uncached `/me` call per launch** (user-id scoping for the cache).
10. **Paging limits.** The `+` picker loads one page of 500 playlists (`ui/v1/app/playlist.go:21`); the
    pinned list shows the first 100 tracks (`ui/v1/app/workspace.go:22`).

## Acceptance criteria

- Each item is either turned into its own ticket with a `Status:` or marked `wontfix` here with a
  reason.
- Item 1 is grilled with the user before any build.

## Comments
