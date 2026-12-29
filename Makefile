build:
	@cd hotkey
	@go mod tidy
	@cd ../
	go build -ldflags '-s -w -H=windowsgui -X main.autoStartFlag=true' -o tool.exe