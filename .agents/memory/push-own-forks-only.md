---
name: push-own-forks-only
description: "lazyspotify: pushes to origin and the daemon's fork need no confirmation; never push upstream"
metadata:
  node_type: memory
  type: feedback
  originSessionId: b3bca15b-0c03-4cbd-88c4-45b92e88221a
  modified: 2026-12-13T12:32:59.235Z
---

Remote layout is in the repo's AGENTS.md ("Two repos"). In ../go-librespot, push to `fork` (sushantpadha/go-librespot), never its `origin` (upstream).

The user said (2026-12-12): "Please anything u want to my own clones and forks not upstream" and "my work will live in non-main branches and official pushes go here."

**Why:** user owns crazyspotify and the daemon fork; dubeyKartikay's repos belong to someone else. Merging back into lazyspotify is a future plan, done by PR (issue #4), not push.
**How to apply:** pushes to `origin` (any branch) and the daemon's `fork` need no confirmation, except release tags, which [[release-hard-gate]] covers. Never push to `upstream`. Deleting remote branches still needs a yes each time.
