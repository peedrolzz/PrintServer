# PrintServer build pipeline.
#
# Default target: cross-compiled arm64 binaries ready for Raspberry Pi 3B+.
# `make deb` packages them into a .deb that drops cleanly into the imager.

VERSION ?= 0.3.2
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo manual)
DATE    := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w \
  -X github.com/printserver/printserver/internal/version.Version=$(VERSION) \
  -X github.com/printserver/printserver/internal/version.Commit=$(COMMIT) \
  -X github.com/printserver/printserver/internal/version.BuildDate=$(DATE)

GOFLAGS := -trimpath -mod=readonly
TARGETS := bridge portal discover helper tool
BIN_DIR := dist/bin/arm64
PKG_DIR := dist/pkg

# Without these dependencies make reuses old binaries even after the code or
# the templates embedded in the portal change.
GO_SOURCES := $(shell find cmd pkg internal -type f -name '*.go')
TEMPLATE_SOURCES := $(shell find cmd/portal/templates -type f -name '*.html')

export CGO_ENABLED=0
export GOOS=linux
export GOARCH=arm64

.PHONY: all
all: $(addprefix $(BIN_DIR)/, $(addprefix printserver-, $(TARGETS)))

$(BIN_DIR)/printserver-%: $(GO_SOURCES) $(TEMPLATE_SOURCES)
	@mkdir -p $(BIN_DIR)
	go build $(GOFLAGS) -ldflags='$(LDFLAGS)' -o $@ ./cmd/$*

.PHONY: host
host:
	@mkdir -p dist/bin/host
	GOOS=linux GOARCH=amd64 go build $(GOFLAGS) -ldflags='$(LDFLAGS)' -o dist/bin/host/printserver-bridge   ./cmd/bridge
	GOOS=linux GOARCH=amd64 go build $(GOFLAGS) -ldflags='$(LDFLAGS)' -o dist/bin/host/printserver-portal   ./cmd/portal
	GOOS=linux GOARCH=amd64 go build $(GOFLAGS) -ldflags='$(LDFLAGS)' -o dist/bin/host/printserver-discover ./cmd/discover
	GOOS=linux GOARCH=amd64 go build $(GOFLAGS) -ldflags='$(LDFLAGS)' -o dist/bin/host/printserver-helper   ./cmd/helper
	GOOS=linux GOARCH=amd64 go build $(GOFLAGS) -ldflags='$(LDFLAGS)' -o dist/bin/host/printserver-tool     ./cmd/tool

.PHONY: deb
deb: all
	@rm -rf $(PKG_DIR)/printserver_$(VERSION)_arm64
	@mkdir -p $(PKG_DIR)/printserver_$(VERSION)_arm64/DEBIAN
	@mkdir -p $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/bin
	@mkdir -p $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/local/sbin
	@mkdir -p $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/systemd/system
	@mkdir -p $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/udev/rules.d
	@mkdir -p $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/printserver
	@mkdir -p $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/avahi/services
	@mkdir -p $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/share/ppd/printserver
	@mkdir -p $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/lib/cups/filter
	@mkdir -p $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/share/cups/mime
	@mkdir -p $(PKG_DIR)/printserver_$(VERSION)_arm64/var/lib/printserver
	install -m 0755 $(BIN_DIR)/printserver-bridge   $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/bin/
	install -m 0755 $(BIN_DIR)/printserver-portal   $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/bin/
	install -m 0755 $(BIN_DIR)/printserver-discover $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/bin/
	install -m 0755 $(BIN_DIR)/printserver-helper   $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/bin/
	install -m 0755 $(BIN_DIR)/printserver-tool     $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/bin/
	install -m 0755 scripts/printserver-firstboot              $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/local/sbin/
	# seal-image is an image-station tool: it never goes to a field Pi.
	install -m 0755 scripts/printserver-apply-network-config   $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/local/sbin/
	install -m 0755 scripts/printserver-update-issue           $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/local/sbin/
	install -m 0755 scripts/printserver-set-mode               $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/local/sbin/
	install -m 0755 scripts/printserver-set-bridge-mode        $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/local/sbin/
	install -m 0755 scripts/printserver-set-discovery          $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/local/sbin/
	install -m 0755 scripts/printserver-watchdog               $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/local/sbin/
	install -m 0755 scripts/printserver-recovery               $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/local/sbin/
	install -m 0755 scripts/printserver-wifi-scan              $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/local/sbin/
	install -m 0755 scripts/printserver-hostname               $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/local/sbin/
	install -m 0755 scripts/printserver-wifi-profile           $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/local/sbin/
	install -m 0755 filter/printserver-fitpdf                 $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/lib/cups/filter/
	install -m 0644 mime/printserver.convs                    $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/share/cups/mime/
	install -m 0755 filter/printserver-gstopcl                $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/lib/cups/filter/
	install -m 0644 ppd/*.ppd                                 $(PKG_DIR)/printserver_$(VERSION)_arm64/usr/share/ppd/printserver/
	install -m 0644 systemd/printserver-bridge.service    $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/systemd/system/
	install -m 0644 systemd/printserver-portal.service    $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/systemd/system/
	install -m 0644 systemd/printserver-discover.service  $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/systemd/system/
	install -m 0644 systemd/printserver-firstboot.service $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/systemd/system/
	install -m 0644 systemd/printserver-helper.service         $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/systemd/system/
	install -m 0644 systemd/printserver-network.service        $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/systemd/system/
	install -m 0644 systemd/printserver-hotspot.service        $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/systemd/system/
	install -m 0644 systemd/printserver-hotspot-dns.service    $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/systemd/system/
	install -m 0644 systemd/printserver-issue.service          $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/systemd/system/
	install -m 0644 systemd/printserver-watchdog.service       $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/systemd/system/
	install -m 0644 systemd/printserver-watchdog.timer         $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/systemd/system/
	install -m 0644 systemd/printserver-recovery.service       $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/systemd/system/
	install -m 0644 systemd/printserver-hostname.service       $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/systemd/system/
	install -m 0644 systemd/printserver-wifi-scan.service      $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/systemd/system/
	install -m 0644 udev/90-printserver.rules                  $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/udev/rules.d/
	install -m 0755 scripts/deb-postinst $(PKG_DIR)/printserver_$(VERSION)_arm64/DEBIAN/postinst
	install -m 0755 scripts/deb-postrm   $(PKG_DIR)/printserver_$(VERSION)_arm64/DEBIAN/postrm
	# printers.json is machine state (printers and ports), not configuration:
	# the package does not ship it. The postinst creates an empty one only if none exists,
	# so an upgrade never prompts or overwrites anything.
	install -m 0644 config/nftables.conf $(PKG_DIR)/printserver_$(VERSION)_arm64/etc/printserver/nftables.conf
	# Local firewall rules are configured on the Pi. Without conffiles dpkg
	# overwrites them on every upgrade.
	printf '/etc/printserver/nftables.conf\n' > $(PKG_DIR)/printserver_$(VERSION)_arm64/DEBIAN/conffiles
	# NOTE: firstboot.flag is created by the postinst only on FRESH installs,
	# not on upgrades, so cloned SDs still boot with per-device credentials
	# but upgrading an already provisioned Pi does NOT re-run firstboot.
	echo "Package: printserver"             >  $(PKG_DIR)/printserver_$(VERSION)_arm64/DEBIAN/control
	echo "Version: $(VERSION)"              >> $(PKG_DIR)/printserver_$(VERSION)_arm64/DEBIAN/control
	echo "Section: net"                     >> $(PKG_DIR)/printserver_$(VERSION)_arm64/DEBIAN/control
	echo "Priority: optional"               >> $(PKG_DIR)/printserver_$(VERSION)_arm64/DEBIAN/control
	echo "Architecture: arm64"              >> $(PKG_DIR)/printserver_$(VERSION)_arm64/DEBIAN/control
	echo "Maintainer: PrintServer <printserver@example.org>" >> $(PKG_DIR)/printserver_$(VERSION)_arm64/DEBIAN/control
	echo "Depends: systemd, network-manager, hostapd, dnsmasq, avahi-daemon, openssl, rfkill, iproute2, iw, cups, cups-filters, ghostscript, printer-driver-sag-gdi" >> $(PKG_DIR)/printserver_$(VERSION)_arm64/DEBIAN/control
	echo "Description: PrintServer, provisional USB print service for Raspberry Pi 3" >> $(PKG_DIR)/printserver_$(VERSION)_arm64/DEBIAN/control
	# Directories are always 0755: CUPS refuses filters in a group-writable
	# directory, and the builder's umask must not leak into the package.
	find $(PKG_DIR)/printserver_$(VERSION)_arm64 -type d -exec chmod 0755 {} +
	dpkg-deb --build --root-owner-group $(PKG_DIR)/printserver_$(VERSION)_arm64

.PHONY: test
test:
	GOOS=linux GOARCH=amd64 go test $(GOFLAGS) ./...

.PHONY: lint
lint:
	go vet ./...
	gofmt -l . | tee /dev/stderr | awk 'NF{exit 1}'

.PHONY: ci-scan
ci-scan:
	@echo "== CI image security scan =="
	@! grep -rE 'NOPASSWD:\s*ALL' systemd udev scripts | grep -vE '^[^:]+:\s*#|audit\.sh:|"[^"]*NOPASSWD' || (echo 'sudo NOPASSWD ALL found'; exit 1)
	@! find . \( -path ./.git -o -path ./dist \) -prune -o \( -name '.bash_history' -o -name '*.backup*' -o -name '*.bak' \) -print | grep -q . || (echo 'stray file found'; exit 1)
	@! find . -mindepth 1 -maxdepth 1 -name '.*' ! -name .git ! -name .gitignore ! -name .github ! -name .interface-design | grep -q . || (echo 'unexpected hidden folder found'; exit 1)
	@! grep -rE 'AGENT_TOKEN\s*=\s*"[^"]+"' . 2>/dev/null | grep -v _test.go | grep -q . || (echo 'hardcoded token'; exit 1)
	@! grep -q 'DeviceAllow=char-[0-9]' systemd/printserver-bridge.service || (echo 'numeric DeviceAllow does not resolve in systemd'; exit 1)
	@echo "ci-scan ok"

.PHONY: clean
clean:
	rm -rf dist
