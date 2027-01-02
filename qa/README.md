# UI scenarios

Each file in `qa/scenarios/` is one thing a user does, run by a fresh Claude Code process
against the demo build (`cmd/crazyspotify-demo`, an invented library and fake daemon). The
runner drives the real UI through tmux and never reads the Go source.

```sh
make qa                    # all scenarios
make qa S="01 09"          # a subset, by number or slug
scripts/qa.sh -j 4 05      # four at a time
```

It needs `claude` and `tmux` on PATH. Each run builds the demo, runs one `qa-runner` process per
scenario, then one `qa-judge` process over all of them. Output goes to `qa/results/<timestamp>/`
(ignored by git); read `summary.md` first.

## How a run works

- A scenario has Goal, Setup, Steps, Checks and Rubric. Steps are `qa/drive.sh` calls
  (`keys`, `text`, `snap`, `resize`).
- Checks are deterministic and frozen before the run. The script records the commit and a hash of
  each scenario in `prereg.txt` and warns when `qa/` has uncommitted changes. Edit a scenario
  between runs, never during one.
- The runner gets the scenario without its Rubric and writes `result.md`: PASS, ISSUES or BLOCKED
  per check, each with a snapshot file.
- The judge gets only the Rubric and the saved snapshots, with no source, checks or runner
  verdicts. It scores each item 1 to 5 in `judge.txt`. Snapshots are plain text, so it cannot
  score colour.
- The summary table lists the runner verdict and counts per scenario and the judge's mean.

## Writing a scenario

Check every key against `ui/v1/common/keys.go` and the README tables. Name snapshots in the steps
and cite them in checks and rubric items. Keep rubric items to 3 to 6 and subjective. Use only
strings the demo library has (`Paper Compass`, `Late Night Compile`, `The Lantern Ledger`).
Settings are changed through the Settings menu (`,`), since the demo takes only `--theme` and `play ...`.

## Limits

- The demo lyrics are short, so `wrap` and `wide` differ from `truncate` only by row spacing.
- The player title scrolls, so a check on a title can miss it mid-scroll. Prefer the timer or toasts.
- Runs use model tokens; a full pass of 16 scenarios is the cost of 16 short agent sessions.
- Results vary between runs. A single ISSUES verdict is a lead to check by hand, not proof.

## Live scenarios

`qa/live/scenarios/` holds scenarios that run the real app against a daemon built from `../go-librespot`
(or `DAEMON_SRC`) and your Spotify account. They have the same format and runner rules as the demo
ones, and also read the daemon's `/status` and `/player/queue` through `qa/drive.sh daemon`.
They play audio and show up on your other Spotify devices. The suite asks y/N before it starts.

```sh
make qa-live-login         # once: log in to the test setup
make qa-live               # all live scenarios, one at a time
make qa-live S=03          # one scenario
```

Everything lives in `.qa-live/` (ignored by git): test config, login, daemon state, logs, the
built binaries and `results/<timestamp>/`. The test app uses port 4041 and the device name
`crazyspotify-qa`, so your normal session can stay open. Scenarios only play, pause, seek, skip,
queue, shuffle, repeat and restart the app. They never like, edit playlists or move playback to
another device. Agents ask before every live run.
