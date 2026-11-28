GOOS ?= $(shell go env GOHOSTOS)
GOARCH ?= $(shell go env GOHOSTARCH)
export GOOS GOARCH
export CGO_ENABLED := 0

ifeq ($(GOOS),windows)
EXE := .exe
endif

.PHONY: build
build: VERSION
	go build -trimpath -o bin/tginfo-bot$(EXE) .
