VERSION  := $(shell cat VERSION | tr -d '[:space:]')
COMMIT   := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE     := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
MODULE   := github.com/negineri/systemd-networkd-yaml
LDFLAGS  := -s -w \
	-X main.version=$(VERSION) \
	-X main.commit=$(COMMIT) \
	-X main.date=$(DATE)

BINARY   := networkctl-yaml

.PHONY: all build test lint clean snapshot help

all: build

## build: バイナリをビルドする
build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) .

## test: テストを実行する
test:
	go test ./...

## lint: golangci-lint を実行する
lint:
	golangci-lint run

## snapshot: goreleaser で全プラットフォーム向けのスナップショットビルドを実行する
snapshot:
	go tool goreleaser build --snapshot --clean

## clean: ビルド成果物を削除する
clean:
	rm -f $(BINARY)
	rm -rf dist/

## help: ターゲット一覧を表示する
help:
	@grep -E '^## ' Makefile | sed 's/^## //'
