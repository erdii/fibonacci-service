CONTAINER_ENGINE := "podman"
VERSION := "v0.0.1"
IMAGE := "fibonacci-service"

run:
	go run ./cmd/fibonacci-service
.PHONY: run

binary:
	CGO_ENABLED=0 go build -o ./out/fibonacci-service ./cmd/fibonacci-service
.PHONY: binary

lint:
	golangci-lint fmt
	golangci-lint run ./...
.PHONY: lint

test:
	go test -v ./...
.PHONY: test

image:
	$(CONTAINER_ENGINE) build -t "$(IMAGE):$(VERSION)" -f config/images/fibonacci-service.Dockerfile .
.PHONY: image

run-image:
	$(CONTAINER_ENGINE) run --rm -p 8080:8080 "$(IMAGE):$(VERSION)"
.PHONY: run-image
