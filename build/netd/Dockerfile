ARG SEMVER="undefined-docker"
ARG COMMITSHA="undefined-docker"
ARG BUILDTIME="undefined-docker"

FROM golang:1.26.10-alpine AS netd-build
ARG NETD_BUILDFLAGS="-v"
ARG NETD_LDFLAGS="-s -w"
ARG SEMVER
ARG COMMITSHA
ARG BUILDTIME

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    VERSIONPKG="github.com/stevezaluk-org/apathy-os/internal/version"

WORKDIR /build

# Needs docker-ignore
COPY . .

RUN go build -o netd \
    $NETD_BUILDFLAGS \
    -ldflags="$NETD_LDFLAGS -X $VERSIONPKG.SemVer=$SEMVER -X $VERSIONPKG.CommitSHA=$COMMITSHA -X $VERSIONPKG.BuildDate=$BUILDTIME" \
    ./build/netd && \
    chmod +x netd

FROM gcr.io/distroless/static-debian13:latest

WORKDIR /app
COPY --from=netd-build /build/netd /app/netd

ENTRYPOINT ["netd"]
