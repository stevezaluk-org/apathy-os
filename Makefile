RELEASE ?= "release"

DIST=$(shell pwd)/out/apathy-os

comma := ,

# Host specific QEMU settings. Any of these can be overridden, e.g. `make run QEMU_ACCEL=tcg`
ifeq ($(shell uname -s),Darwin)
QEMU_DISPLAY ?= cocoa
# hvf can only run x86 guests on Intel Macs, so Apple Silicon falls back to (slow) emulation
QEMU_ACCEL ?= hvf:tcg
OVMF_CODE ?= $(shell brew --prefix)/share/qemu/edk2-x86_64-code.fd
# QEMU 11.2 stopped shipping an x86 vars file. The firmware boots without one, so leave it unset
OVMF_VARS ?=
else
QEMU_DISPLAY ?= gtk,show-tabs=on
QEMU_ACCEL ?= kvm
OVMF_CODE ?= /usr/share/OVMF/OVMF_CODE.fd
OVMF_VARS ?= /usr/share/OVMF/OVMF_VARS.fd
endif

.PHONY: image
image:
	docker buildx bake image

.PHONY: initd
initd:
	docker buildx bake go-initd

.PHONY: initramfs
initramfs:
	docker buildx bake initramfs

.PHONY: kernel
kernel:
	docker buildx bake kernel

.PHONY: rootfs
rootfs:
	docker buildx bake rootfs

.PHONY: serviced
serviced:
	docker buildx bake go-serviced

.PHONY: toolchain
toolchain:
	docker buildx bake toolchain

.PHONY: uefi
uefi: # must have UEFI firmware installed. Tested against Fedora, macOS uses the firmware bundled with Homebrew's QEMU
	if [ ! -f "$(OVMF_CODE)" ] || { [ -n "$(OVMF_VARS)" ] && [ ! -f "$(OVMF_VARS)" ]; }; then \
		echo "[error] UEFI firmware not found at: $(OVMF_CODE) $(OVMF_VARS)"; \
		echo "Install it through your package manager, or set OVMF_CODE and OVMF_VARS"; \
		exit 1; \
	fi
	mkdir -p $(DIST)/uefi
	install -m 644 "$(OVMF_CODE)" $(DIST)/uefi/OVMF_CODE.fd
	$(if $(OVMF_VARS),install -m 644 "$(OVMF_VARS)" $(DIST)/uefi/OVMF_VARS.fd)

.PHONY: clean-uefi
.SILENT:
	rm -rf $(DIST)/uefi

.PHONY: run
run: # must have QEMU installed
	qemu-system-x86_64 \
				-display $(QEMU_DISPLAY) \
				-machine type=q35,accel=$(QEMU_ACCEL) \
				-drive if=pflash,format=raw,readonly=on,file=$(DIST)/uefi/OVMF_CODE.fd \
				$(if $(OVMF_VARS),-drive if=pflash$(comma)format=raw$(comma)readonly=on$(comma)file=$(DIST)/uefi/OVMF_VARS.fd) \
				-drive file=$(DIST)/image/disk.img,format=raw,if=virtio \
				-m 2G \
				-smp 1

.PHONY: clean
.SILENT:
clean:
	rm -rf $(DIST)/image
	rm -rf $(shell pwd)/dist

.PHONY: ci
ci: # must have `act` installed
	act pull_request -W .github/workflows/ci.yml

.PHONY: snapshot
snapshot: # must have go-releaser installed
	goreleaser release --clean --snapshot

.PHONY: license
license: # must have addlicense installed
	addlicense -ignore ".github/**" -ignore ".goreleaser.yaml" -ignore "build/**" -ignore "**.md" -ignore "docker-bake.hcl" -f LICENSE .

.PHONY: clear-cache
clear-cache:
	docker builder prune -a -f
