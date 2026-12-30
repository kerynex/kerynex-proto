.PHONY: build test generate

build:
	go build ./...

test:
	go test ./...

generate:
	cd proto && buf generate --template buf.gen.go.yaml
	cd proto && buf generate --template buf.gen.connect.yaml
