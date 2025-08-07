# Fibonacci Service

## API

An http based API is exposed on port 8080.

`GET /{n}` -> get first n fibonacci numbers
`GET /metrics` -> get metrics in prometheus compatible format

## How to build

- portable binary without cgo: `make binary`
- container image: `make image`

## How to test

- unit: `make test`

## How to run

- locally: `make run`
- in container runtime: `make run-image`

## How to deploy

- Build binary without cgo, copy it to server and run it there.
- Build container image, push it somewhere and deploy with container orchestrator of your choice.
- The server expects http requests on port 8080.

## Caveats

- instrumentation is very basic and is lacking tests
- cache in-flight request locking is very basic
- request handlers are lacking tests
- lacking integration tests
- lacking kubernetes deployment manifests
- lacking apispec
- lacking configuration
- lacking structured request logging
