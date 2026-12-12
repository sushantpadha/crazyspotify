# R06: Rename lazify → crazyspotify

Status: resolved
Branch: t/r06-crazyspotify
Blocked by: 02, 03

Same as R01, now lazify → crazyspotify everywhere it landed (module `github.com/sushantpadha/crazyspotify`,
binaries `crazyspotify`, `crazyspotify-librespot`, `crazyspotify-demo`, dirs, `CRAZYSPOTIFY_*` env vars,
debian package, workflow asset names `crazyspotify_<ver>_amd64.deb`, install.sh, CHANGELOG, distribution doc,
daemon tag `v0.8.0-crazyspotify.1`, docs/configuration.md, VHS tapes). Regenerate goldens and demo assets.
Keep `LS_*` hook vars. `.scratch/` history unchanged except this lane's spec.

## Comments

- Mechanical rename lazify -> crazyspotify (module, cmd dirs, binaries, env vars, debian, manifest key `crazyspotify_version`, daemon_tag v0.8.0-crazyspotify.1, docs, tapes). Display string is now "Crazyspotify: The cutest terminal music player". Goldens regenerated (name and padding only), demo assets regenerated and checked by eye. CHANGELOG notes the rename from lazyspotify.
