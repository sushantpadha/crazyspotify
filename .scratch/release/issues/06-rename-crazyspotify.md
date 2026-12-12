# R06: Rename lazify → crazyspotify

Status: ready-for-agent
Branch: t/r06-crazyspotify
Blocked by: 02, 03

Same as R01, now lazify → crazyspotify everywhere it landed (module `github.com/sushantpadha/crazyspotify`,
binaries `crazyspotify`, `crazyspotify-librespot`, `crazyspotify-demo`, dirs, `CRAZYSPOTIFY_*` env vars,
debian package, workflow asset names `crazyspotify_<ver>_amd64.deb`, install.sh, CHANGELOG, distribution doc,
daemon tag `v0.8.0-crazyspotify.1`, docs/configuration.md, VHS tapes). Regenerate goldens and demo assets.
Keep `LS_*` hook vars. `.scratch/` history unchanged except this lane's spec.
