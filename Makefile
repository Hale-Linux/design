# hale-design, the ready designs and what they need in KDE. See README.md.
GO      ?= go
PREFIX  ?= /usr
DESTDIR ?=
usr     := $(DESTDIR)$(PREFIX)

.PHONY: build check older install

build:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "-s -w" -o build/hale-design ./cmd/hale-design

check: build
	@test -z "$$(gofmt -l cmd internal tests)" || { gofmt -l cmd internal tests; echo "run gofmt"; exit 1; }
	$(GO) vet ./...
	$(GO) test ./...

# With the real program of 0.2; needs the history of the repository.
older:
	bash tests/older.sh

install:
	install -D -m 755 -t $(usr)/bin build/hale-design
	install -D -m 644 -t $(usr)/share/hale/designs designs/*.json
	for d in designs/*.widgets; do if [ -d "$$d" ]; then cp -r --no-preserve=ownership "$$d" $(usr)/share/hale/designs/; fi; done
	install -D -m 644 -t $(usr)/lib/systemd/user systemd/hale-design.service
	install -d $(usr)/share/kwin/scripts
	cp -r --no-preserve=ownership kwin/hale-gaps $(usr)/share/kwin/scripts/
