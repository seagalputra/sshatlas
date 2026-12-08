BINARY  := sshatlas
VERSION ?= 0.1.0
LDFLAGS := -s -w -X main.version=$(VERSION)
DIST    := build

PLATFORMS := darwin/amd64 darwin/arm64 linux/amd64 linux/arm64

.PHONY: build release run test vet lint fmt nix-build nix-check clean

build:
	mkdir -p $(DIST)
	go build -trimpath -ldflags '$(LDFLAGS)' -o $(DIST)/$(BINARY) .

release:
	rm -rf $(DIST)
	mkdir -p $(DIST)
	@set -e; \
	for p in $(PLATFORMS); do \
		os=$${p%/*}; \
		arch=$${p#*/}; \
		name=$(BINARY)_$(VERSION)_$${os}_$${arch}; \
		GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 go build -trimpath -ldflags '$(LDFLAGS)' -o $(DIST)/$$name/$(BINARY) .; \
		tar -czf $(DIST)/$$name.tar.gz -C $(DIST)/$$name $(BINARY); \
		rm -rf $(DIST)/$$name; \
		printf 'built %s\n' "$(DIST)/$$name.tar.gz"; \
	done
	@cd $(DIST) && { command -v sha256sum >/dev/null 2>&1 && sha256sum *.tar.gz || shasum -a 256 *.tar.gz; } > checksums.txt

run:
	go run .

test:
	go test ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./...

fmt:
	golangci-lint fmt
	nixfmt flake.nix

nix-build:
	nix build

nix-check:
	nix flake check

clean:
	rm -rf $(DIST)
