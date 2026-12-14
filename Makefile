BINARY := gident
PKG := ./cmd/gident

.PHONY: build test vet run install demo clean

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

demo: build
	PATH="$(CURDIR)/bin:$$PATH" vhs docs/demo.tape

clean:
	rm -rf bin dist
