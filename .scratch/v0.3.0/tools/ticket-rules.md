# Rules for a ticket subagent (crazyspotify)

You implement ONE ticket in an existing git worktree, on the branch already checked out there.

- Work only inside your worktree path. Never touch the main checkout itself, other worktrees or
  ../go-librespot. Use absolute paths; the shell may start elsewhere.
- Read CLAUDE.md in the worktree first (ground rules, test harness notes), then GLOSSARY.md, the spec,
  and the issue text. The spec wins over the issue where they differ, and over any older plan.
- Test-first: write a failing test, see it fail for the right reason, make it pass. Tests sit at the
  fake-daemon / view-snapshot seam where possible. Cover every acceptance item in the issue.
- Keep hot files thin (listed in CLAUDE.md): wiring only, logic elsewhere.
- Follow the style around you. Comments are short and say why. Plain, dry prose, no jokes.
- Goldens: regenerate with `go test ./ui/v1/app/ -update` only for changes you intend, and read the
  golden diff. A golden that changed for no reason you can name is a bug. Never weaken, skip or delete
  a test to get green. If an existing test must change because the spec changed behaviour, say so.
- Do not run any GitHub write, `git push`, workflow, `make qa-live`, or anything on the daemon repo.
  Do not use the network for anything but Go modules. Do not spawn further agents.
- Don't start, stop or kill processes you didn't start. The machine has 4 cores and other agents may be
  working: no `-count=50` stress loops over whole suites.
- Before finishing: `gofmt -l .` prints nothing; `make build`, `go vet ./...` and `go test ./...` pass.
- Commit on your branch in one or a few commits, conventional style (`feat(recent): ... (#21)`). End
  each commit message with the attribution lines your own session gives you.
  Do not commit build output or scratch files. Leave the tree clean.
- Do not edit .scratch/, CHANGELOG.md or CLAUDE.md unless the ticket says so. README key tables: yes,
  when you add a key.
- Your final message (it goes to the orchestrator, who reads the diff): under 250 words. Commit hashes,
  what you built, anything you decided that the spec does not cover, anything not done or uncertain,
  existing tests or goldens you changed and why, final test result. Report honestly.
