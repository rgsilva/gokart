# GoKart for the PlayStation 2.
#
# `tinygo build -target ps2` compiles the Go code and links it with the
# ps2sdk gcc, which runs in the ps2dev/ps2dev Docker image through the ps2go
# wrapper unless a native toolchain is on PATH.
#
# The packages, the build settings and the PCSX2 harness come from the ps2go
# module (github.com/rgsilva/ps2go, the version in go.mod). Its ps2.mk lists
# the local settings: PS2DEV, TINYGO, IMAGE and PCSX2_DIR go in config.mk
# (gitignored) or on the command line. Use V=1 for verbose output.

.DEFAULT_GOAL := all

PS2GO ?= $(shell go mod download github.com/rgsilva/ps2go && go list -m -f '{{.Dir}}' github.com/rgsilva/ps2go)
include $(PS2GO)/ps2.mk

# The console programs: build/<name>.elf comes from $(pkg_<name>).
PROGRAMS = gokart netping
pkg_gokart = .
pkg_netping = ./netping

BUILD = build
# Flags and the library's version live here, so rebuild when they change.
MAKEFILES_ = Makefile go.mod go.sum $(PS2GO)/ps2.mk $(wildcard config.mk)

# Files in the module cache are not executable: the gcc wrapper runs from a
# copy in build/bin, which takes the place of $(PS2GO)/tools on PATH.
GCC_WRAPPER = $(BUILD)/bin/mips64r5900el-ps2-elf-gcc
TINYGO_ENV := $(subst PATH=$(PS2GO)/tools:,PATH=$(CURDIR)/$(BUILD)/bin:,$(TINYGO_ENV))

DOCKER = docker run --rm $(if $(MAKE_TERMOUT),-t) --user=$(shell id -u):$(shell id -g) \
         -v $(CURDIR):/src -w /src $(IMAGE)

# Raw GS textures made from the PNGs (rules below).
RAW_FILES = $(patsubst %.png,%.raw,$(wildcard assets/*.png)) \
	assets/kart_red.clut.raw assets/hero_red.clut.raw \
	assets/kart.mask.raw assets/hero.mask.raw

.PHONY: all $(PROGRAMS) gokart-server iso test check check-net check-visual visual-refs clean
.DELETE_ON_ERROR:

all: $(PROGRAMS) gokart-server

$(PROGRAMS): %: $(BUILD)/%.elf
gokart-server: $(BUILD)/gokart-server

$(GCC_WRAPPER): $(PS2GO)/tools/mips64r5900el-ps2-elf-gcc
	$(Q)mkdir -p $(@D)
	$(Q)install -m 755 $< $@

GO_SOURCES := $(shell find . $(PS2GO) \( -name '*.go' -o -name '*.c' -o -name '*.h' -o -name '*.S' -o -name '*.fnt' \) -not -path '*/build/*' -not -path './server/*')
$(BUILD)/%.elf: $(GO_SOURCES) $(PS2GO_IRX) $(RAW_FILES) $(MAKEFILES_) | $(GCC_WRAPPER)
	$(call ps2go_build,$@,$(pkg_$*))

# The server, a normal Go program for the host, static.
$(BUILD)/gokart-server: $(wildcard server/*.go server/*.html sim/*.go sim/proto/*.go) go.mod go.sum
	$(Q)mkdir -p $(@D)
	CGO_ENABLED=0 go build -o $@ ./server

# Raw GS textures (CT32, alpha 0..0x80; CT16 for *.16.png) from the PNGs
# next to them. They are tracked in git; the rules keep them current (and
# make must not delete them as intermediates).
.SECONDARY: $(RAW_FILES)
%.16.raw: %.16.png $(PS2GO)/tools/png2raw.py
	@echo "  PNG2RAW $@ (CT16)"
	$(Q)$(PNG2RAW) --ct16 $< $@
# The kart sheets are 8-bit indices with their red palette made at the same
# time. recolor.py then classifies the CSM1 entries for runtime palettes.
assets/%.t8.raw assets/%_red.clut.raw &: assets/%.t8.png $(PS2GO)/tools/png2raw.py
	@echo "  PNG2RAW assets/$*.t8.raw (T8)"
	$(Q)$(PNG2RAW) --t8 --clut assets/$*_red.clut.raw $< assets/$*.t8.raw
assets/%.mask.raw: assets/%_red.clut.raw tools/recolor.py $(PS2GO)/tools/png2raw.py
	@echo "  RECOLOR $@ (mask)"
	$(Q)PYTHONPATH=$(PS2GO)/tools $(PYTHON) tools/recolor.py --mask $< $@
# The cover fills the screen with a sky: it needs the dither.
assets/cover.16.raw: assets/cover.16.png $(PS2GO)/tools/png2raw.py
	@echo "  PNG2RAW $@ (CT16, dithered)"
	$(Q)$(PNG2RAW) --ct16 --dither $< $@
%.raw: %.png $(PS2GO)/tools/png2raw.py
	@echo "  PNG2RAW $@"
	$(Q)$(PNG2RAW) $< $@

# A stripped copy of a program, for a disc or a memory card.
# build/<name>.elf keeps its symbols, which the harness resolves addresses
# with. The ps2sdk strip runs in the image unless one is on PATH.
STRIP ?= $(if $(shell command -v mips64r5900el-ps2-elf-strip 2>/dev/null),mips64r5900el-ps2-elf-strip,$(DOCKER) mips64r5900el-ps2-elf-strip)
$(BUILD)/%.strip.elf: $(BUILD)/%.elf
	@echo "  STRIP   $@"
	$(Q)cp $< $@
	$(Q)$(STRIP) --strip-debug $@
strip-%: $(BUILD)/%.strip.elf ;
.SECONDARY: $(patsubst %,$(BUILD)/%.strip.elf,$(PROGRAMS))

# The bootable disc image: SYSTEM.CNF and the stripped ELF.
$(BUILD)/gokart.iso: $(BUILD)/gokart.strip.elf $(PS2GO)/tools/mkiso.py
	@echo "  MKISO   $@"
	$(Q)$(MKISO) -n GOKART.ELF -v gokart $@ $<
iso: $(BUILD)/gokart.iso

# The simulation, the protocol and the server, on the host.
test:
	go test ./sim/... ./server/...

# Boot the game in PCSX2 (headless) until the splash is up.
check: $(BUILD)/gokart.elf
	$(PS2TEST) --until 'screen 0 ready' --timeout 60 $<

# Network checks in PCSX2 with the emulated ethernet, against the server
# started here for the length of each run.
WITH_SERVER = $(BUILD)/gokart-server -beacon=false > /dev/null 2>&1 & s=$$!; trap "kill $$s" EXIT;
VISUAL = --shots-dir $(BUILD)/visual --visual tests/visual
check-net: $(BUILD)/netping.elf $(BUILD)/gokart.elf $(BUILD)/gokart-server
	$(WITH_SERVER) $(PS2TEST) --net --until 'ping 3:' --timeout 90 $(BUILD)/netping.elf
	$(WITH_SERVER) $(PS2TEST) --net $(VISUAL)/gokart-net.steps $(BUILD)/gokart.elf

# Visual checks: PCSX2 renders (software renderer), the harness presses
# buttons and takes screenshots as tests/visual/*.steps say, and compares
# them with the reference images next to them. The captures land in
# build/visual (with a .diff.png for a mismatch). `make visual-refs` rewrites
# the references after an intended change: look at them before committing.
check-visual: $(BUILD)/gokart.elf
	$(PS2TEST) $(VISUAL)/gokart.steps $<
	$(PS2TEST) $(VISUAL)/gokart-versus.steps $<
	$(PS2TEST) --timeout 600 $(VISUAL)/gokart-names.steps $<
	$(PS2TEST) --timeout 600 $(VISUAL)/gokart-campaign.steps $<
visual-refs: $(BUILD)/gokart.elf $(BUILD)/gokart-server
	$(PS2TEST) --update $(VISUAL)/gokart.steps $<
	$(PS2TEST) --update $(VISUAL)/gokart-versus.steps $<
	$(PS2TEST) --timeout 600 --update $(VISUAL)/gokart-names.steps $<
	$(PS2TEST) --timeout 600 --update $(VISUAL)/gokart-campaign.steps $<
	$(WITH_SERVER) $(PS2TEST) --net --update $(VISUAL)/gokart-net.steps $<

# One screenshot of a program, in build/visual, taken when it prints AT (or
# after 3 seconds).
screenshot-%: $(BUILD)/%.elf
	$(PS2TEST) --screenshot $(BUILD)/visual/$*.png $(if $(AT),--until '$(AT)') $<

# Run a program for TIMEOUT seconds and stream its serial output.
run-%: $(BUILD)/%.elf
	$(PS2TEST) --run $<

clean:
	rm -rf $(BUILD)
