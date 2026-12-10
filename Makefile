APPS := $(notdir $(patsubst %/,%,$(wildcard apps/*/)))

SETUP_TARGETS  := $(addprefix setup-,$(APPS))
BUILD_TARGETS  := $(addprefix build-,$(APPS))
EXPORT_TARGETS := $(addprefix export-,$(APPS))
RM_TARGETS     := $(addprefix rm-,$(APPS))

.PHONY: help $(SETUP_TARGETS) $(BUILD_TARGETS) $(EXPORT_TARGETS) $(RM_TARGETS)

help:
	@echo "Usage:"
	@echo "  make setup-<app>   Full install (build + create + export)"
	@echo "  make build-<app>   Build image only"
	@echo "  make export-<app>  Re-export app to host menu"
	@echo "  make rm-<app>      Remove distrobox"
	@echo ""
	@echo "Available apps: $(APPS)"

$(SETUP_TARGETS): setup-%:
	./homelab.sh setup $*

$(BUILD_TARGETS): build-%:
	./homelab.sh build $*

$(EXPORT_TARGETS): export-%:
	./homelab.sh export $*

$(RM_TARGETS): rm-%:
	./homelab.sh rm $*
