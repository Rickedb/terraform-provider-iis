NAME     := iis
BINARY   := terraform-provider-$(NAME)
VERSION  ?= 0.1.0
OS_ARCH  := $(shell go env GOOS)_$(shell go env GOARCH)

.PHONY: default build install docs fmt test testacc lint release-snapshot publish-hcp clean

default: build

## build: compile the provider into the repo root
build:
	go build -o $(BINARY)

## install: build and place the provider in the local filesystem mirror, so a
## configuration can use source = "local/rickedb/iis"
install: build
	mkdir -p ~/.terraform.d/plugins/local/rickedb/$(NAME)/$(VERSION)/$(OS_ARCH)
	cp $(BINARY) ~/.terraform.d/plugins/local/rickedb/$(NAME)/$(VERSION)/$(OS_ARCH)/$(BINARY)_v$(VERSION)

## docs: regenerate docs/ from the schema and examples/ (needs terraform on PATH)
docs:
	go generate ./...

## fmt: format Go sources and the Terraform examples
fmt:
	gofmt -w .
	terraform fmt -recursive ./examples/ ./samples/

## test: unit tests, no external dependencies
test:
	go test ./... $(TESTARGS)

## testacc: e2e acceptance tests against the real IIS host in .env.e2e
testacc:
	./scripts/run-e2e.sh

## lint: vet and validate the release config
lint:
	go vet ./...
	goreleaser check

## release-snapshot: build the full release locally, unsigned, into dist/
release-snapshot:
	goreleaser release --snapshot --clean --skip=sign,publish

## publish-hcp: push dist/ to the HCP Terraform private registry
publish-hcp:
	./scripts/publish-hcp.sh --dist dist

clean:
	rm -rf dist $(BINARY) $(BINARY).exe
