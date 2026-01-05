.PHONY: run build

run: build
	./bin/game

build:
	go build -o bin/