---
name: release-hard-gate
description: crazyspotify GitHub Actions are manual-only; never start a release/tag/publish without an explicit yes each time
metadata:
  node_type: memory
  type: feedback
  originSessionId: cb430b15-0ffd-49dd-9dff-d7f8bdac0ce0
  modified: 2026-12-12T16:34:37.429Z
---

All GitHub Actions workflows stay `workflow_dispatch` only (no push/PR/tag/schedule triggers). Never run the release workflow, push a release tag or publish a GitHub Release without asking the user and getting an explicit yes for that specific version, every time.

**Why:** user wants releases only when they are confident in a new version (stated 2026-12-12).
**How to apply:** prepare everything, list exact commands, stop and ask. Also recorded in the repo's AGENTS.md and docs/distribution.md. Related: [[push-own-forks-only]].
