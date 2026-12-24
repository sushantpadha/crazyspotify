DAEMON := $(CURDIR)/target/crazyspotify-librespot
# Compile in the locally built daemon (scripts/dev-daemon.sh) when it exists.
LDFLAGS := $(if $(wildcard $(DAEMON)),-ldflags "-X github.com/sushantpadha/crazyspotify/buildinfo.PackagedDaemonPath=$(DAEMON)")

run:
	go run $(LDFLAGS) ./cmd/crazyspotify/main.go

build:
	mkdir -p target
	go build $(LDFLAGS) -o target/crazyspotify ./cmd/crazyspotify/main.go

daemon:
	scripts/dev-daemon.sh

# Build the daemon and the app from this checkout and run it on your account.
try:
	@scripts/try.sh

.PHONY: run build daemon try

# Demo UI on invented data, no account needed. See docs/vhs.
demo:
	go run ./cmd/crazyspotify-demo

# Regenerate docs/assets (needs vhs, ttyd, ffmpeg on PATH).
demo-assets:
	mkdir -p target/vhs docs/assets/screens
	go build -o target/crazyspotify-demo ./cmd/crazyspotify-demo
	for t in hero screens themes; do PATH="$(CURDIR)/target:$$PATH" vhs docs/vhs/$$t.tape || exit 1; done

.PHONY: demo demo-assets

# Prompt-driven UI scenarios. `make qa` runs all, `make qa S="01 09"` a subset. Needs claude and tmux.
qa:
	scripts/qa.sh $(S)

.PHONY: qa

# Live scenarios against the real daemon and your Spotify account. Plays audio. Log in once with
# `make qa-live-login`, then `make qa-live` or `make qa-live S=03`.
qa-live:
	scripts/qa.sh --live $(S)

qa-live-login:
	scripts/qa-live-login.sh

.PHONY: qa-live qa-live-login
