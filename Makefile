BUILD := go build -trimpath -ldflags="-s -w"

.PHONY: fmt lint unit check build smoke

fmt:
	gofmt -w .

lint:
	go vet ./...

unit:
	go test ./... -count=1

check: fmt lint unit

build:
	$(BUILD) -o bin/canaryctl ./cmd/canaryctl
	$(BUILD) -o bin/mcproxy ./cmd/mcproxy

smoke: build
	./bin/canaryctl mint --seed 1 --run smoke > testdata/smoke/canaries.json
	./bin/canaryctl audit --canaries testdata/smoke/canaries.json --spool testdata/smoke/
