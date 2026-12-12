# R05: Fresh-eyes install check

Status: ready-for-agent
Blocked by: 04

A no-context reviewer follows the README in a clean `ubuntu:24.04` / `26.04` container with the locally
built `.deb` (no Spotify account): install, run `lazify version`, `lazify doctor`, read the setup steps.
Reports every point where it got stuck. Orchestrator fixes them.
