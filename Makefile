.PHONY: build test test-demos bench lint lint-fix fmt

CS16_DEMO_DIR ?= $(HOME)/.local/share/Steam/steamapps/common/Half-Life/cstrike

build:
	@go build -trimpath -o ./bin/cs16hl ./cmd/cs16hl

test:
	@go test ./...

test-demos:
	@CS16_DEMO_DIR=$(CS16_DEMO_DIR) go test -tags demos -count=1 ./...

bench:
	@CS16_DEMO_DIR=$(CS16_DEMO_DIR) go test -tags demos -run '^$$' -bench . -benchmem ./...

lint:
	@golangci-lint run

lint-fix:
	@golangci-lint run --fix

fmt:
	@gofmt -w .
