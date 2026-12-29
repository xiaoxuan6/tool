VERSION := $(shell git describe --tags --abbrev=0)

build:
	@cd hotkey
	@go mod tidy
	@cd ../
	go build -ldflags="-s -w -H=windowsgui -X main.autoStartFlag=true -X main.version=$(VERSION)" -o tool.exe

build-dev:
	rm -rf dist/
	goreleaser release --snapshot