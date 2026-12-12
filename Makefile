DAEMON := $(CURDIR)/target/lazify-librespot
# Compile in the locally built daemon (scripts/dev-daemon.sh) when it exists.
LDFLAGS := $(if $(wildcard $(DAEMON)),-ldflags "-X github.com/sushantpadha/lazify/buildinfo.PackagedDaemonPath=$(DAEMON)")

run:
	go run $(LDFLAGS) ./cmd/lazify/main.go

build:
	mkdir -p target
	go build $(LDFLAGS) -o target/lazify ./cmd/lazify/main.go

daemon:
	scripts/dev-daemon.sh

.PHONY: run build daemon
