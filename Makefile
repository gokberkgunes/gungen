GO = go
PRIVILEGED := $(or $(SUDO_USER),$(SUDO_UID),$(filter 0,$(shell id -u)))
PREFIX = $(if $(PRIVILEGED),/usr/local,$(HOME)/.local)
BINDIR = $(PREFIX)/bin
DATADIR = $(PREFIX)/share/gungen
# Write personal config as the invoking user, even during a global install.
AS_CONFIG_USER = $(if $(SUDO_USER),sudo -H -u "$(SUDO_USER)" --)

all: build

build test: check-build-user

check-build-user:
	@test -z "$(PRIVILEGED)" || { echo "Run make as your regular user to compile or test." >&2; exit 1; }

build:
	CGO_ENABLED=0 $(GO) build -buildvcs=false -trimpath -ldflags '-s -w' -o gungen .

test:
	$(GO) vet ./...
	$(GO) test ./...

# Installation only copies files. Build first as your regular user.
install:
	@test -x gungen && test -f gungen || { echo "Run make as your regular user first." >&2; exit 1; }
	install -d "$(DESTDIR)$(BINDIR)" "$(DESTDIR)$(DATADIR)"
	install -m 755 gungen "$(DESTDIR)$(BINDIR)/gungen"
	install -m 644 doc/config "$(DESTDIR)$(DATADIR)/config.example"

	@$(AS_CONFIG_USER) sh -ec '\
		dir="$$1$${2:-$$HOME/.config}/gungen"; \
		umask 077; mkdir -p "$$dir"; \
		file="$$dir/config"; \
		if test -e "$$file" || test -L "$$file"; then file="$$file.new"; fi; \
		install -m 600 doc/config "$$file"' sh "$(DESTDIR)" "$(XDG_CONFIG_HOME)"

uninstall:
	$(RM) "$(DESTDIR)$(BINDIR)/gungen" "$(DESTDIR)$(DATADIR)/config.example"

clean:
	$(RM) gungen

.PHONY: all build test check-build-user install uninstall clean
