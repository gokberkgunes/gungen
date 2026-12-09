GO = go
PRIVILEGED := $(or $(SUDO_USER),$(SUDO_UID),$(filter 0,$(shell id -u)))
PREFIX = $(if $(PRIVILEGED),/usr/local,$(HOME)/.local)
BINDIR = $(PREFIX)/bin
# Gungen writes missing config files itself. A global install also writes
# them, as the invoking user, and offers changed samples as .new files.
CONFIG_FILES = gungen.conf input.conf
AS_CONFIG_USER = $(if $(SUDO_USER),sudo -H -u "$(SUDO_USER)" --)
CONFIG_DIR_SH = dir="$$1$${2:-$$HOME/.config}/gungen"; shift 2
CONFIG_ARGS = sh "$(DESTDIR)" "$(XDG_CONFIG_HOME)" $(CONFIG_FILES)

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
	install -d "$(DESTDIR)$(BINDIR)"
	install -m 755 gungen "$(DESTDIR)$(BINDIR)/gungen"
ifneq ($(PRIVILEGED),)
	@$(AS_CONFIG_USER) sh -ec '$(CONFIG_DIR_SH); umask 077; mkdir -p "$$dir"; \
		for name; do \
			file="$$dir/$$name"; \
			if test -e "$$file" || test -L "$$file"; then \
				if cmp -s "doc/$$name" "$$file"; then continue; fi; \
				file="$$file.new"; \
			fi; \
			install -m 600 "doc/$$name" "$$file"; echo "Wrote $$file"; \
		done' $(CONFIG_ARGS)
endif

uninstall:
	$(RM) "$(DESTDIR)$(BINDIR)/gungen"
ifneq ($(PRIVILEGED),)
	@$(AS_CONFIG_USER) sh -ec '$(CONFIG_DIR_SH); for name; do rm -f "$$dir/$$name.new"; done' $(CONFIG_ARGS)
endif

clean:
	$(RM) gungen

.PHONY: all build test check-build-user install uninstall clean
