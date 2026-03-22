.PHONY: run build test clean schemathesis schemathesis-linux schemathesis-mac demo-test

SCRIPTS_DIR := $(shell dirname $(realpath $(lastword $(MAKEFILE_LIST))))/.scripts

run:
	go run main.go

build:
	go build -o todo-api .

test:
	go test -v ./...

clean:
	rm -f todo-api todos.db

schemathesis-linux:
	docker run --network host \
		-v $(shell pwd)/openapi.yaml:/app/openapi.yaml \
		ghcr.io/schemathesis/schemathesis:stable \
		run -w auto /app/openapi.yaml --url http://localhost:8080

schemathesis-mac:
	docker run \
		-v $(shell pwd)/openapi.yaml:/app/openapi.yaml \
		ghcr.io/schemathesis/schemathesis:stable \
		run -w auto /app/openapi.yaml --url http://host.docker.internal:8080

schemathesis: schemathesis-linux

demo-test:
	@bash $(SCRIPTS_DIR)/demo-test.sh
