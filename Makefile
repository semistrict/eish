.PHONY: build install test clean

export GOFLAGS := -buildvcs=false

build:
	go build -o bin/eish .

install:
	go install .

test:
	go test ./...

clean:
	rm -rf bin/
