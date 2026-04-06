.PHONY: build test install clean

build:
	go build -o oncell ./cmd/oncell

test:
	go test ./... -v

install:
	go install ./cmd/oncell

clean:
	rm -f oncell
	go clean
