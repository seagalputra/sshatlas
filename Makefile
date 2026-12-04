BINARY  := sshm
VERSION ?= 0.1.0
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build run test vet lint fmt nix-build nix-check clean

build:
	go build -trimpath -ldflags '$(LDFLAGS)' -o $(BINARY) .

run:
	go run .

test:
	go test ./...

vet:
	go vet ./...

lint:
	golangci-lint run

fmt:
	gofmt -w *.go
	nixfmt flake.nix

nix-build:
	nix build

nix-check:
	nix flake check

clean:
	rm -f $(BINARY)
