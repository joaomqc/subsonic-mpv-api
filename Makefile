.PHONY: build run

build:
	go build -o subsonic-mpv-api ./cmd/server

run:
	go run ./cmd/server
