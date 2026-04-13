VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BINARY  = claudio-assistant-os
INSTALL_DIR = $(HOME)/.claudio/plugins

build:
	go build -ldflags "-X main.Version=$(VERSION)" -o $(BINARY) ./cmd/claudio-assistant-os

install: build
	mkdir -p $(INSTALL_DIR)
	cp $(BINARY) $(INSTALL_DIR)/$(BINARY)
	codesign --force --sign - $(INSTALL_DIR)/$(BINARY)

clean:
	rm -f $(BINARY)

.PHONY: build install clean
