ARG LINUX_VER="6.19"

FROM debian:stable-slim AS kernel-build
ARG LINUX_VER

WORKDIR /build

RUN apt-get update \
    && \
    apt-get install bc bison flex libssl-dev libelf-dev build-essential pkg-config gcc make tar gzip rsync -y

ADD https://codeload.github.com/torvalds/linux/tar.gz/refs/tags/v$LINUX_VER /build/linux.tar.gz

RUN tar -xvf linux.tar.gz -C . --strip-components=1 && rm linux.tar.gz

# Doing an entire build here probs wont make sense long term but it will do for now
COPY ./fragments /build/fragments

# generate a default, and patch it with our fragments
RUN make defconfig && \
    scripts/kconfig/merge_config.sh -m .config fragments/*.fragment && \
    make olddefconfig

RUN make -j $(nproc)

FROM scratch
ARG LINUX_VER

COPY --from=kernel-build /build/arch/x86_64/boot/bzImage /boot/vmlinuz
