GO ?= go
PACK = $(GO) run ./cmd/wowpack

.PHONY: build all test list addon profile new
build:
	$(PACK) build
all:
	$(PACK) all
test:
	$(GO) vet ./...
	$(GO) test -count=1 ./...
list:
	$(PACK) list
addon:
	$(PACK) one "$(ID)"
profile:
	$(PACK) profile "$(NAME)"
new:
	$(PACK) new "$(ID)" "$(CMD)"
