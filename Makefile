VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE    ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -s -w \
	-X github.com/connorhartland/bbp/cmd.version=$(VERSION) \
	-X github.com/connorhartland/bbp/cmd.commit=$(COMMIT) \
	-X github.com/connorhartland/bbp/cmd.date=$(DATE)

.PHONY: build clean test lint docker-build docker-run

build:
	go build -ldflags '$(LDFLAGS)' -o bin/bbp .

clean:
	rm -rf bin/

test:
	go test ./...

lint:
	golangci-lint run ./...

docker-build:
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg COMMIT=$(COMMIT) \
		--build-arg DATE=$(DATE) \
		-t bbp:latest .

docker-run:
	docker run --rm \
		-e BITBUCKET_USERNAME \
		-e BITBUCKET_APP_PASSWORD \
		-e BITBUCKET_WORKSPACE \
		bbp:latest $(ARGS)
