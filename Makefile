PREFIX ?= $(HOME)/.local
BINDIR ?= $(PREFIX)/bin

.PHONY: build test install

build:
	go build -o holdamp .

test:
	go test ./...

install: build
	install -Dm755 holdamp $(BINDIR)/holdamp
	install -Dm644 contrib/holdamp.service $(HOME)/.config/systemd/user/holdamp.service
	install -Dm644 contrib/cliamp.service $(HOME)/.config/systemd/user/cliamp.service
