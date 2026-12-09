.PHONY: build test vet install
build:
	mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -o bin/guardgo ./cmd/guardgo
test:
	go test -count=1 ./...
vet:
	go vet ./...
install:
	CGO_ENABLED=0 go install ./cmd/guardgo
.PHONY: release
release:
	./scripts/build-release.sh
.PHONY: packages
packages: release
	python3 scripts/package-release.py

# Documentation is a separate Go/Hugo toolchain; no runtime dependency.
DOCS_OUT ?= .docs-preview
DOCS_BASE_URL ?= http://localhost:1313/
.PHONY: docs-lint docs-test docs-prepare docs-preview docs-build
docs-lint:
	go run ./tools/docsite lint

docs-test:
	go test ./tools/docsite/...

docs-prepare:
	go run ./tools/docsite prepare --out "$(DOCS_OUT)" --base-url "$(DOCS_BASE_URL)"

docs-preview:
	go run ./tools/docsite preview --out "$(DOCS_OUT)" --base-url "$(DOCS_BASE_URL)"

docs-build:
	go run ./tools/docsite build --out "$(DOCS_OUT)" --base-url "$(DOCS_BASE_URL)"

.PHONY: refresh-demo
refresh-demo:
	./scripts/refresh-demo.sh
