VERSION ?= $(shell cat VERSION)
LDFLAGS := -s -w -X github.com/Sajid-tech/command-shortner-cli/version.Version=$(VERSION)

.PHONY: build install test unit e2e npm-test lint fmt vet clean npm-local website

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o boost ./cmd/boost

install:
	go install -trimpath -ldflags "$(LDFLAGS)" ./cmd/boost

test: unit e2e

unit:
	go test $$(go list ./... | grep -v /test/)

e2e:
	go test ./test/e2e/...

npm-test:
	test/npm/install_test.sh $(VERSION)-local

lint: vet
	@test -z "$$(gofmt -l .)" || (echo "these files need gofmt:"; gofmt -l .; exit 1)
	golangci-lint run

vet:
	go vet ./...

fmt:
	gofmt -w .

website:
	go run ./tools/sitegen -out dist/website
	@echo "preview: python3 -m http.server 8000 -d dist/website  then open http://localhost:8000"

npm-local:
	node scripts/npm/build.mjs $(VERSION) --current

clean:
	go clean
	rm -f boost boost.exe
	rm -rf ./dist
