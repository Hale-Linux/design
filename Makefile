# hale-design, the ready designs and what they need in KDE. See README.md.
GO      ?= go
PREFIX  ?= /usr
DESTDIR ?=
usr     := $(DESTDIR)$(PREFIX)

.PHONY: build check install

build:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "-s -w" -o build/hale-design ./cmd/hale-design

# One test goes from every design to every other one, and each file on these ways has to reach the disk. On a slow disk
# that takes longer than the ten minutes that go gives.
check: build
	@test -z "$$(gofmt -l cmd internal tests)" || { gofmt -l cmd internal tests; echo "run gofmt"; exit 1; }
	$(GO) vet ./...
	$(GO) test -timeout 30m ./...

install:
	install -D -m 755 -t $(usr)/bin build/hale-design
	install -D -m 644 -t $(usr)/share/hale/designs designs/*.json
	install -D -m 644 -t $(usr)/lib/systemd/user systemd/hale-design.service
	install -d $(usr)/share/kwin/scripts
	cp -r --no-preserve=ownership kwin/hale-gaps $(usr)/share/kwin/scripts/
