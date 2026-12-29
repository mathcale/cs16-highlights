.PHONY: build docker-render-image app-dev app-build app-package app-install app-uninstall test coverage test-demos bench lint lint-fix fmt

CS16_DEMO_DIR ?= $(HOME)/.local/share/Steam/steamapps/common/Half-Life/cstrike

build:
	@go build -trimpath -o ./bin/cs16hl ./cmd/cs16hl

docker-render-image:
	@docker build -t cs16hl-render .

app-dev:
	@wails3 dev -config ./build/config.yml

app-build:
	@wails3 build

app-package:
	@wails3 package

app-install:
	@./scripts/install.sh

app-uninstall:
	@./scripts/install.sh --uninstall

test:
	@go test ./...

coverage:
	@./scripts/coverage.sh

test-demos:
	@CS16_DEMO_DIR=$(CS16_DEMO_DIR) go test -tags demos -count=1 ./...

bench:
	@CS16_DEMO_DIR=$(CS16_DEMO_DIR) go test -tags demos -run '^$$' -bench . -benchmem ./...

lint:
	@golangci-lint run

lint-fix:
	@golangci-lint run --fix

fmt:
	@golangci-lint fmt
