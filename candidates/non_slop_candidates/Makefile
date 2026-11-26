# AI-GENERATED-BEGIN: v=1; task="build Candidate shared library"; reviewer="Phil Mansfield"; tool="Codex"; review="pending"
GO ?= go
GOOS := $(shell $(GO) env GOOS)

ifeq ($(GOOS),darwin)
LIBRARY := libcandidates.dylib
else ifeq ($(GOOS),linux)
LIBRARY := libcandidates.so
else
$(error unsupported GOOS: $(GOOS))
endif

.PHONY: all test clean

all: $(LIBRARY)

$(LIBRARY): $(wildcard *.go) ../go.mod $(wildcard ../go.sum)
	$(GO) build -buildmode=c-shared -o $@ wrapper.go

test:
	$(GO) test ./...

clean:
	rm -f libcandidates.dylib libcandidates.so libcandidates.h
# AI-GENERATED-END
