.PHONY: build test race vet demo
build:
	go build -o go-trust ./cmd/go-trust

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

demo:
	bash scripts/demo_all.sh
