.PHONY: build install test clean

export GOFLAGS := -buildvcs=false

build:
	go build -o bin/eish .

install:
	go install .
	$(shell go env GOPATH)/bin/eish install ~/.local/bin

test:
	go test ./...

clean:
	rm -rf bin/
