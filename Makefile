BINARY := gident
PKG := ./cmd/gident

.PHONY: build test vet run install clean

build:
	go build -o bin/$(BINARY) $(PKG)

test:
	go test ./...

vet:
	go vet ./...

run:
	go run $(PKG)

install:
	go install $(PKG)

clean:
	rm -rf bin dist
