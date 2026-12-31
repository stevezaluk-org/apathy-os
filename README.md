<!-- PROJECT LOGO -->
<br />
<div align="center">
<h3 align="center">Apathy-OS</h3>

  <p align="center">
      An immutable, from-scratch Linux Distribution
    <a href="https://github.com/stevezaluk-org/apathy-os/tree/main/docs"><strong>Explore the docs »</strong></a>
  </p>
</div>

## About The Project

Apathy-OS is an immutable, from-scratch Linux Distribuion focused on providing a unified, automated, and fully declarative foundation for deploying high performance applications on top of. Apathy-OS features its own init, service manager, network manager, and pre-boot execution environment 

## Building

All Apathy-OS components are distributed as container images, which makes building simple and nearly dependency free. This quick start will walk you through building a bootable disk image

### Prerequisites

Docker is the only core dependency to building a bootable disk image. You can find your distributions build instructions for installing the docker engine and its associating plugins [here](https://docs.docker.com/engine/install/).

If you are building on macOS, you will need to install [Docker Desktop](https://docs.docker.com/get-docker/desktop/). Building on Windows has not been tested and is entirely unsupported.

### Build
A full apathy-os install contains multiple dependencies, libraries, and tools. However, to simply get a bootable disk image only three components need to be built: the root filesystem, the initramfs, and the image itself. Given that apathy-os is immutable, its root filesytsem uses squashfs and is compressed into the initramfs so it must be built first.

1. Clone the repo
   ```sh
   git clone git@github.com:stevezaluk-org/apathy-os.git && cd apathy-os/
   ```
2. Build the root filesystem
   ```sh
   make rootfs
   ```
3. Build the initramfs
   ```js
   make initramfs
   ```
4. Make a bootable disk image
   ```sh
   make image
   ```

### Running apathy-os in QEMU
The `Makefile` at the root of the project directory provides a phony target for booting a disk image in QEMU. You will need QEMU installed: on Linux through your distribution's package manager, and on macOS through [Homebrew](https://brew.sh):
```sh
brew install qemu
```

The `Makefile` picks its QEMU settings based on the host it runs on. Any of them can be overridden on the command line, e.g. `make run QEMU_ACCEL=tcg`:

| Variable       | Linux                          | macOS                                             |
| -------------- | ------------------------------ | ------------------------------------------------- |
| `QEMU_DISPLAY` | `gtk,show-tabs=on`             | `cocoa`                                           |
| `QEMU_ACCEL`   | `kvm`                          | `hvf:tcg`                                         |
| `OVMF_CODE`    | `/usr/share/OVMF/OVMF_CODE.fd` | `$(brew --prefix)/share/qemu/edk2-x86_64-code.fd` |
| `OVMF_VARS`    | `/usr/share/OVMF/OVMF_VARS.fd` | unset                                             |

#### UEFI
Apathy-OS does not support BIOS, so you must provide UEFI firmware to boot the image in QEMU. This is usually done using [OVMF](https://www.tianocore.org/tianocore-wiki.github.io/platforms-packages/platform-ports/ovmf.html). The following target copies the firmware that `OVMF_CODE` and `OVMF_VARS` point to into `out/apathy-os/uefi`, where `make run` looks for it:
```sh
make uefi
```

On Linux, install OVMF through your package manager first. This has only been tested on Fedora. If your distribution installs the firmware somewhere other than `/usr/share/OVMF`, point the `Makefile` at it:
```sh
make uefi OVMF_CODE=/path/to/OVMF_CODE.fd OVMF_VARS=/path/to/OVMF_VARS.fd
```

On macOS, Homebrew's QEMU already bundles the firmware, so there is nothing else to install. QEMU 11.2 stopped shipping an x86 vars file, so `OVMF_VARS` is left unset there and only the code file is used. The firmware boots without it.

#### Booting the image
After you have built your disk image, you can use the following target to start apathy-os in a virtual machine. Please be aware that while testing networking configuration is supported here, this virtual machine is not provided a TAP interface or anything similar, so network traffic will be restricted to QEMU's default networking configuration.
```sh
make run
```

On an Apple Silicon Mac, QEMU prints the following when it starts. This is expected: `hvf` can only accelerate x86 guests on Intel Macs, so QEMU falls back to emulating the machine in software. It works, but booting is much slower than with KVM on Linux.
```
qemu-system-x86_64: invalid accelerator hvf
qemu-system-x86_64: falling back to tcg
```

### Booting on a physical machine
If you wish to boot apathy-os on a physical machine, you can use the `dd` command to write image to a disk. Please note that apathy-os does not feature and installer yet, so the disk you write this to will be the primary boot disk.
```sh
dd if=out/apathy-os/image/disk.img of=/dev/<disk> status=progress
```

### Making a release
Apathy-OS uses [go-releaser]() to generate release builds. You can make a local snapshot of this release build using the following:
```sh
make snapshot
```

## License
Apathy-OS's own source code is distributed under the [MIT License](LICENSE).

Apathy-OS images also bundle third-party software, and each component keeps its own license:
- **The Linux kernel** is distributed under the **GNU General Public License, version 2 only**.
- **All other bundled components** (BusyBox, glibc, util-linux, Linux-PAM, libxcrypt, uutils, systemd-boot, Go modules, and so on) are distributed **under their respective licenses**.


## Contact

Steven A. Zaluk - [LinkedIn](https://www.linkedin.com/in/stevezaluk/) - szaluk@stevenzaluk.com

Project Link: [apathy-os](https://github.com/stevezaluk-org/apathy-os)
