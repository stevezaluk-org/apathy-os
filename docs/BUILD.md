# Build & Release
Although I touched on quickly starting with apathy-os in the `README.md`, this document should serve as the authoritative source for building each of the components of apathy-os.

## Prerequisites
As stated in the README, Docker (and its various extensions) are required for building the components of apathy-os. You can find your distributions build instructions for installing the docker engine and its associating plugins [here](https://docs.docker.com/engine/install/).

### Contributing
If you are planning on contributing to apathy-os, you will need some other tools as well. Most of the time, you can keep your work consolidated within BuildKit, but the following is mandatory:

* A (recent) [Go](https://go.dev/dl) compiler
* [QEMU](https://www.qemu.org/download/) For starting apathy-os in a virtual machine

The following is recommended:
* [GenImage](https://github.com/pengutronix/genimage) - Builds filesystems and compiles them to ISO images
* [systemd-ukify](https://www.freedesktop.org/software/systemd/man/latest/ukify.html) - Builds Unified Kernel Images (UKIs)
* [squashfs-tools](https://github.com/plougher/squashfs-tools) - Builds SquashFS filesystem images (apathy-os's root fs uses squashfs)

## Components
apathy-os has been broken up into the following core components. Almost all of these rarely need to change between builds unless you are doing something custom, and all are pushed to the GitHub Container Registry so you can usually just pull these down.

### Core
* [The root filesystem](https://github.com/stevezaluk-org/apathy-os/tree/main/build/rootfs) - Contains all runtime binaries, libraries, and dependencies and it is what you will interact with the most.
* [The initramfs](https://github.com/stevezaluk-org/apathy-os/tree/main/build/initramfs) - Contains early boot binaries used before and to mount the root filesystem
* [The image](https://github.com/stevezaluk-org/apathy-os/tree/main/build/image) - Not technically a component but it is a Dockerfile responsible for assembling other components, building all of it into a UKI, and then finally a bootable image
* [The linux kernel](https://github.com/stevezaluk-org/apathy-os/tree/main/build/kernel) - Our custom build for the Linux Kernel. Currently version 6.19 with upgrade to 7.X.X slated in the future

### Libraries
* [glibc](https://github.com/stevezaluk-org/apathy-os/tree/main/build/toolchain) Otherwise known as the toolchain, it is a properly structured, from scratch, single-lib (64-bit only) build of glibc made with crosstools-ng
* [libcrypt](https://github.com/stevezaluk-org/apathy-os/tree/main/build/packages/libcrypt) Cryptographic library commonly used by C-based linux dependencies and a hard requirement for the `login` binary
* [libpam](https://github.com/stevezaluk-org/apathy-os/tree/main/build/packages/libpam) Library responsible for handling Pluggable-Authentication-Modules (PAM), also used by the `login` binary

### Binaries
Most of the userspace binaries found in apathy-os come from the following:
* [uutils-shadow](https://github.com/stevezaluk-org/apathy-os/tree/main/build/packages/uutils-shadow) Rust re-implementations of [shadow](https://github.com/shadow-maint/shadow)
* [uutils-coreutils](https://github.com/stevezaluk-org/apathy-os/tree/main/build/packages/uutils-coreutils) Rust re-impplementations of GNU [coreutils](https://github.com/coreutils/coreutils)
* [BusyBox](https://www.busybox.net/source.html) Used primarily in the initramfs but is still carried over to the root filesystem for compatability and usability. **This component is slated for removal at some point in the future**

Along with the above, we have our custom binaries:
* [initd](https://github.com/stevezaluk-org/apathy-os/tree/main/build/initd) The init system (PID 1) for apathy-os
* [netd](https://github.com/stevezaluk-org/apathy-os/tree/main/build/netd) The network manager (PID 1) for apathy-os


## Building

As stated previously, all components are built and pushed to the GitHub Container Registry. This assists in reducing build complexity and with build speed. Most components of apathy-os don't need to change frequently so including them in iterative builds does nothing but slow down iteration and progress.

With that being said, if you are attempting to modify apathy-os's bundled packages and/or root filesystem libraries, you will find yourself in a position where you need to rebuild them anyways. Ordering matters a lot in how you build apathy-os, since lots of packages depend on other ones. Right now, the package surface is small enough for me to manually list out the order in which things should be built.

All components depend on these being available:
1. Toolchain - glibc, and its dependencies (gcc). By far the longest build of them all. On a 24-core CPU, this can take upwards of 40 minutes, so really try to not rebuild this unless you absolutely have to
2. Base Image - See below
3. libcrypt 
4. libpam

After the above is built, these can build next since they depend on the above being available:
1. util-linux
2. uutils-coreutils
3. uutils-shadow

These components can be built without dependencies on the above:
1. Linux Kernel (6.19)
2. netd
3. initd

After **all** of the above is built, you can build the core components (in this order):
1. Root Filesystem
2. Initramfs - Needs rootfs available since the rootfs is built into a squashfs image and placed in the resulting initramfs CPIO
3. The image build

The `docker-bake.hcl` file abstracts most of this for you, however most of the above is pinned against there GHCR pushed variants. 

### Base Image
To ensure that all builds are reproducible, a base image is defined [here](https://github.com/stevezaluk-org/apathy-os/tree/main/build/packages/base) that centralizes all dependencies for other builds, and also has a copy of our toolchain present. In this build, various environment variables are set to ensure that C code compiled here is linked against our toolchain, and not debain's default.

### Linux Kernel
As the rest of the components are built here, the Linux Kernel is built using BuildKit. You can use the following command to build the Linux kernel:
```sh
make kernel
```

#### Kernel Config
Config files for the kernel can be found under `build/kernel/fragments`. Each fragment represents kernel config values that have been changed for apathy-os's custom kernel build. 

These config fragments are merged with the default values of the 6.19 kernel config, with our values taking precedent. If you don't find a config value set in one of these fragments, its safe to assume that its default is being used. 

This is done with `kconfig/merge_config.sh` and is executed with the following command found in `build/kernel/Dockerfile`:
```sh
# generate a default, and patch it with our fragments

RUN make defconfig && \
    scripts/kconfig/merge_config.sh -m .config fragments/*.fragment && \
    make olddefconfig
```

All fragments found in this directory are copied into the build context for the kernel config, so you can add new ones here without needing to modify the build machinery.

### rootfs, initramfs, and image
Ensure that you run all of the below from within the apathy-os project root, as it depends on both the `Makefile` and the `docker-bake.hcl` file being present in your present working directory.

To build the root filesystem, run the following command:
```sh
make rootfs
```

To build the initramfs, run the following command:
```sh
make initramfs
```

To build a bootable ISO iamge, run the following command:
```sh
make image
```

### Clean
To clean any build artifacts you have generated, run the following command. This will not remove UEFI files if you have ran `make uefi`:

```sh
make clean
```

After the above, you can find the resulting build artifacts under the directory `$PWD/out/apathy-os/image`:
* **disk.img** - The bootable image you just built
* **initrd.img** - A CPIO archive of the initramfs (non-compressed)
* **rootfs.squashfs** - A SquashFS filesystem image of the root filesystem
* **vmlinuz** - The compiled linux kernel 

### Caching
Given that apathy-os's build system is built on top of BuildKit, components are cached after you build them for the first time. This dramatically speeds up iteration when building but can sometimes result in stale builds.

To clear **all** build cache:
```sh
docker buildx prune -a -f
```

### Build Arguments
Each components for apathy-os exposes a number of build arguments that you can pass to modify the resulting component build. This is usually used for things like testing new component verions, however some other arguments can be found there as well. 

Each `Dockerfile` found under `build/` contains arguments with sane-defaults in the event that you build without using the `Makefile` or `docker-bake.hcl`, however please be advised that this is not supported.

The same build arguments that you can pass to those individual builds you can pass using the bake file as well. There are lots of them, so I wont bother listing them all but these are the ones you will probably care about:

* `TARGET` - The triplet to be used for toolchain builds. Defaults to `x86_64-unknown-linux-gnu`
* `BOOT_ARGS` - Boot arguments that get baked in to the UKI during `make image`
* `*_BUILDFLAGS` and `*_LDFLAGS` - Compiler and Linker flags that get passed to the Go compiler
* `*_VER` - The bare version number to use when fetching a dependency

### A note on BusyBox
BusyBox is not compiled from scatch as it is a statically compiled binary, so we don't need to worry about the runtime dependency mess that you usually need to worry about when building a dynamically linked binary.

This is pulled directly from there published container image at `busybox:<tag>`. If you want to use a different version of busybox, then pass `BUSYBOX_VER` to your initramfs and rootfs builds

### Known Issues
Right now there is one core known issue with the build process. Occasionally, when building a bootable image, the resulting UKI comes out truncated causing a kernel panic on boot complaining about init not being available.

I have spent hours of my life trying to determine why this happens and I have yet to be able to. If this occurs, clear your build cache and re-run the build again. The image build really needs to be updated to ensure that it can detect borked builds like this but as of the moment that is not the case.

## Running apathy-os
After you have built a bootable image, you can run this either in a virtual machine or directly on physical hardware. The default `Makefile` includes a target that will assist you in running this, and can be used for iterating during development:
```sh
make run
```

Running the above make target executes the below QEMU command:
```sh
qemu-system-x86_64 \
            -display gtk,show-tabs=on \ # Showing tabs lets you cycle between VGA and Serial
            -machine type=q35,accel=kvm \ # Use the modern q35 machine type and enable KVM acceleration
            -drive if=pflash,format=raw,readonly=on,file=$(DIST)/uefi/OVMF_CODE.fd \ # Pass UEFI firmware
            -drive if=pflash,format=raw,readonly=on,file=$(DIST)/uefi/OVMF_VARS.fd \ # Pass UEFI firmware
            -drive file=$(DIST)/image/disk.img,format=raw,if=virtio \ # Pass the bootable image and use virtio for its driver
            -m 2G \ # 2GB of memory
            -smp 1 # 1 CPU Core

```

### Testing Networking
One thing you may have noticed is that this command ommits any networking configuration. This is intentional as this is really supposed to be used for testing and experimentation and I didn't want to bake assumptions about a users home network into this command. Even without configuring networking, you can test the network manager as QEMU will always provide a network interface provided `eth0` along with a virtualized subnet and gateway that can reach the internet.

This however wont allow you to reach your LAN. If you are attempting to test LAN reachability, then I recommend configuring a TAP device and passing it to the virtual machine.

### UEFI
Please be aware that since apathy-os only supports UEFI, you must have UEFI fimrware present under `out/apathy-os/uefi`, before you start the virtual machine. If you are building on Fedora, you can do this with the following command. Please note that this does not work on other distributions and you may need to manually place these files here:
```sh
make uefi
```

## Exploring
Since each of our components are built as container images, you don't need to build a full image or boot a virtual machine to explore there layout and interact with there binaries/runtime dependencies.

Both the root filesystem and the initramfs have there default shells set to the one included with BusyBox (`busybox sh`), so you can build them and explore them with the following command:
```sh
docker run -it --rm ghcr.io/stevezaluk-org/apathy-os/rootfs:latest /usr/bin/sh
```