BIN_DIR := bin
PREFIX  := /usr/local

.PHONY: all build tui daemon test tidy clean install uninstall

all: build

build: tui daemon

tui:
	go build -o $(BIN_DIR)/selfcontrol ./cmd/selfcontrol

daemon:
	go build -o $(BIN_DIR)/selfcontrold ./cmd/selfcontrold

test:
	go test ./...

tidy:
	go mod tidy

clean:
	rm -rf $(BIN_DIR)

# install puts binaries and the systemd unit in place and enables the daemon.
# Requires root.
install: build
	install -m 0755 $(BIN_DIR)/selfcontrold $(PREFIX)/bin/selfcontrold
	install -m 0755 $(BIN_DIR)/selfcontrol  $(PREFIX)/bin/selfcontrol
	install -d /etc/selfcontrol
	# Install the config only if absent, so existing blocklists aren't overwritten.
	[ -f /etc/selfcontrol/config.yaml ] || install -m 0644 configs/blocklists/example.yaml /etc/selfcontrol/config.yaml
	install -m 0644 deployments/systemd/selfcontrold.service /etc/systemd/system/selfcontrold.service
	systemctl daemon-reload
	systemctl enable --now selfcontrold
	@echo "Done. Status: systemctl status selfcontrold"

uninstall:
	-systemctl disable --now selfcontrold
	rm -f $(PREFIX)/bin/selfcontrold $(PREFIX)/bin/selfcontrol
	rm -f /etc/systemd/system/selfcontrold.service
	systemctl daemon-reload
