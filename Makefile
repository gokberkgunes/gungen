GO = go

all: build

build:
	CGO_ENABLED=0 $(GO) build -buildvcs=false -trimpath -o gungen .

test:
	$(GO) vet ./...
	$(GO) test ./...

clean:
	rm -f gungen

.PHONY: all build test clean
