# crazyspotify

Fork of `dubeyKartikay/lazyspotify` (Go, Bubble Tea v2 + lipgloss v2), driving our patched
daemon (a go-librespot fork). Target: Ubuntu 24.04/26.04, a handful of users. v0.3.0 is released.

## Ground rules

- **Releases are a hard gate.** GitHub Actions workflows are manual only (`workflow_dispatch`);
  never add push, pull_request, tag or schedule triggers. Never run `gh workflow run release.yml`,
  push a release tag or publish a GitHub Release without asking the user first and getting an
  explicit yes for that version, every time. Prepare everything, list the exact commands, stop.
  Steps: `docs/distribution.md`.

- **Two repos.** `app` = this repo (remote `origin` = sushantpadha/crazyspotify, `upstream` =
  dubeyKartikay/lazyspotify, fetch only). `daemon` = `../go-librespot`, branch `lazyspotify-queue`.
  In the daemon checkout `origin` is **upstream**: push only to remote `fork`
  (sushantpadha/go-librespot). Daemon work blocks the app-side ticket that needs it. Daemon tests
  need `go test -tags "test_unit test_integration" ./...`. A daemon change ships only after a new
  daemon tag and a manifest pin bump.
- **Daemon before Web API.** Web API dev-mode quota is small and shared per developer account. The
  app uses the daemon for queue, repeat, output, liked songs and playlist edits
  (`librespot/api_client_lane_c.go`). Daemon API: `../go-librespot/api-spec.yml`.
- **Hot files stay thin wiring**: `ui/v1/app/model.go`, `ui/v1/app/update.go`, `ui/v1/app/view.go`,
  `ui/v1/common/keys.go`, `ui/v1/mediapanel/model.go`. Logic goes in new packages. These are
  merge-conflict magnets when lanes run in parallel. App-level features plug in through the
  `feature` interface in `ui/v1/app/features.go`, one file per feature (`queue.go`, `like.go`, ...).
- **Keys**: every binding is in `ui/v1/common/keys.go` (`shift+tab` with a pin is in
  `ui/v1/mediacenter/workspace.go`). Check both before binding a new key, and add it to the README
  key tables.
- **On-disk state goes through `core/state`**. Every persisted file uses its `Load`/`Save`.
- **Every ticket ships tests** at the fake-daemon / view-snapshot seam. `make build` and
  `go test ./...` pass before a ticket is done.
- **Branches**: one per ticket, `t/<lane><NN>-<slug>`, built by a subagent (mid-tier model: Claude `sonnet`; Codex GPT-6.2 Sol low-medium) in its own
  worktree and merged into the lane's integration branch `lane/<lane-slug>`. See the flow in the
  roadmap. Fix rounds and scans also go to mid-tier subagents too.
- **Prose** (README, docs, changelog) is plain and dry: no jokes or puns. Run `/unslop` on it.
  When the user has edited text on GitHub, keep their wording.

## Start here

`.scratch/HANDOFF.md` holds the current state and next step; keep it current at the end of each
session. `.scratch/ROADMAP.md` holds the lane flow and status; read it before any grill, spec,
ticket or build session. `.scratch/DECISIONS.md` holds what the app does and why.

## Test harness notes

- App-level tests: `newHarness(t, w, h)` in `ui/v1/app/harness_test.go`. Use `h.Key`, `h.Emit`, `h.View`, `assertGolden`; regenerate goldens with `go test ./ui/v1/app/ -update` and read the diff before committing.
- The harness runs cmds synchronously and drops every `tea.Tick`, so time never advances. Features that depend on elapsed time (history's 30 s rule, resume's 15 s save) need an injectable clock or must be driven by events, not wall time.
- `fakedaemon.Reset()` after startup drops readiness-poll requests before asserting request sequences.
- Test binaries start from `DefaultConfig()` with XDG config/state/cache pointed at a fresh temp dir (`isolateForTests` in `core/utils/app_config.go`); the user's real dirs are never read. Vary config with `t.Cleanup(utils.SetConfig(cfg))` (not parallel-safe); `core/utils/test_isolation_test.go` guards this.
- Time-driven features take an injected `now func() time.Time` and are advanced from `ticker.TickMsg` and player events (see `core/history`, `core/session`). In tests: `useFakeClock` + `h.listen(clk, d)`.
- Restarts: `newHarnessIn(t, dir, w, h)` reuses a state dir; `newHarnessWith(..., setup)` runs a step before startup (e.g. force a daemon error). `h.startup` holds requests sent during startup.
- External processes (cava): fake script in `testdata`, `newHarness` empties `PATH`, long-running reader cmds run in the background like `waitForPlayerEvent`.
- The real daemon loads tracks asynchronously: `/player/play` returns before the track is loaded, and a `seek`/`shuffle` sent right after is silently dropped. Wait for the `metadata` event before follow-up commands. The fake daemon doesn't model this, so assert request order around `h.Emit`.
- Album/playlist context rule: `models.IsReplayableContext`. Don't re-implement it.
- `make run` keeps skins in `.skins/` but still writes the real `config.yml`: try skins only in tests and the demo.
- `core/state`: the envelope version is fixed; version your own data inside it.
- View goldens strip ANSI, so they miss colour changes. Use the `theme_*.ansi.golden` files for colour.

## UI scenarios

`make qa` runs the prompt-driven end-to-end scenarios in `qa/scenarios/` against the demo build. See `qa/README.md`.

Ask the user before every `make qa-live` run: it plays audio on their Spotify account.

## Orchestration notes

- Ticket worktrees: the orchestrator runs `git worktree add -b t/<...> .claude/worktrees/<...> lane/<slug>` (`.claude/worktrees` is Claude Code's worktree dir; use the agent's own elsewhere) and hands the path to the subagent. The agent's built-in worktree isolation (Claude Code: `isolation: worktree`) branches from `origin/main`, which lacks lane work.
- Parallel tickets that touch the same hot files: tell the later finisher to `git merge lane/<slug>` in its worktree before its final commit, so it resolves its own conflicts.
- Reviews at `medium` find real bugs every lane (10 or more each). Budget one fix round per lane.
- After merging two lanes, test their keys against each other's text inputs. Lane C's `a`/`L`/`+`/`Q` fired inside lane D's `f` filter because `textInputFocused()` only knew about search. Any new text input must be reported by `mediaCenter.TypingActive()` / `textInputFocused()`.
- `core/utils` config loads before the logger: report config problems via `utils.ConfigWarnings()`.
- Lane C POSTs don't retry on 5xx (a retried `add_tracks`/`output` double-applies). Keep it that way for non-idempotent calls.
- The daemon's shared metadata fetcher is nil unless `metadata.enabled` (off in our generated config). Anything needing track names must not rely on it.
- Before calling a playtest report a daemon bug, GET `/status` and `/player/queue` on the live daemon (port 4040). The queue "skipping" report was correct playback of a queued track that was also in the context.
- Verify agent claims about third-party parsing (YAML, viper) and about the real binaries with a throwaway test. An agent assumed an unquoted `#hex` reached the code as `""`, but viper drops the key; another assumed the daemon has `--version`.
- Check claims in README drafts against the code. The first README draft had three wrong keys.
- GitHub container jobs run steps under `dash`; workflows set `bash` as the default shell.

## Agent skills

### Issue tracker

Tickets live as GitHub Issues on sushantpadha/crazyspotify (`gh ... -R sushantpadha/crazyspotify`).
Specs and the handoff, roadmap and decisions files stay in `.scratch/`. See `docs/agents/issue-tracker.md`.

### Triage labels

Default canonical labels (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`), applied as GitHub labels. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` at the root. `docs/adr/` doesn't exist yet; `/domain-modeling` creates it
when a hard-to-reverse decision needs recording. See `docs/agents/domain.md`.
