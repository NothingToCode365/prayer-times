# Build targets for the prayer-times kiosk.
.PHONY: build build-arm64 build-amd64 test vet clean

# Build for the host architecture.
build:
	go build -o bin/prayer-times ./cmd/prayer-times

# Cross-compile for the Raspberry Pi (ARM64).
build-arm64:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o bin/prayer-times-arm64 ./cmd/prayer-times

# Build for x86-64 Linux (dev/testing).
build-amd64:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/prayer-times-amd64 ./cmd/prayer-times

test:
	go test ./...

vet:
	go vet ./...

clean:
	rm -rf bin/
