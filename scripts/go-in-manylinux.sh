#!/usr/bin/env bash
# The `go` that goreleaser runs for the Linux release builds (`gobinary` in .goreleaser.linux-*.yml).
#
# Powerpipe links DuckDB with cgo, so a Linux binary needs the glibc of the machine that built it. To run on RHEL 8 and its
# family (glibc 2.28), `go build` runs inside the PyPA manylinux_2_28 image, named by MANYLINUX_IMAGE and pinned by digest.
# The image has the C compilers but no Go, so the runner's own Go (the one setup-go installed from go.mod's `toolchain` line,
# or MANYLINUX_GOROOT) is mounted into it: Go itself is a static binary, and only the C parts need the old glibc.
#
# Anything but `go build` (goreleaser asks `go` other things too) runs on the runner as plain `go`.
#
# Usage, as goreleaser calls it: go-in-manylinux.sh build [flags] -o <path> <package>
#   MANYLINUX_IMAGE   required: the image, ending in @sha256:<digest>
#   MANYLINUX_GOROOT  optional: the Go to mount (default: `go env GOROOT`). Must be a Linux Go of the image's architecture.
#   GOOS, GOARCH      set by goreleaser: GOOS must be linux, and GOARCH picks the container platform.
set -euo pipefail

if [ "${1:-}" != build ]; then
  exec go "$@"
fi

fail() { echo "go-in-manylinux: $*" >&2; exit 1; }

image="${MANYLINUX_IMAGE:-}"
[[ "$image" =~ ^[a-z0-9][a-z0-9._/-]*(:[A-Za-z0-9._-]+)?@sha256:[0-9a-f]{64}$ ]] \
  || fail "MANYLINUX_IMAGE must be an image pinned by digest (name@sha256:<64 hex digits>), got '${image}'"
[ "${GOOS:-}" = linux ] || fail "GOOS must be linux, got '${GOOS:-}'"
case "${GOARCH:-}" in
  amd64|arm64) ;;
  *) fail "GOARCH must be amd64 or arm64, got '${GOARCH:-}'" ;;
esac

goroot="${MANYLINUX_GOROOT:-$(go env GOROOT)}"
[ -x "$goroot/bin/go" ] || fail "no Go at $goroot/bin/go"
gomodcache="$(go env GOMODCACHE)"
gocache="$(go env GOCACHE)"
mkdir -p "$gomodcache" "$gocache"
repo="$(pwd -P)"

# The repo, the module cache and the build cache are mounted at their own paths, so every path in the arguments (`-o dist/...`)
# and in the build's output means the same inside and outside. The container runs as the caller, so the files it writes are theirs.
# `-e NAME` passes a variable on only when goreleaser or the runner set it.
exec docker run --rm \
  --platform "linux/${GOARCH}" \
  --user "$(id -u):$(id -g)" \
  -v "$goroot:/goroot:ro" \
  -v "$repo:$repo" \
  -v "$gomodcache:$gomodcache" \
  -v "$gocache:$gocache" \
  -w "$repo" \
  -e HOME=/tmp \
  -e GOROOT=/goroot \
  -e GOTOOLCHAIN=local \
  -e GOMODCACHE="$gomodcache" \
  -e GOCACHE="$gocache" \
  -e GIT_CONFIG_COUNT=1 -e GIT_CONFIG_KEY_0=safe.directory -e GIT_CONFIG_VALUE_0="$repo" \
  -e GOOS -e GOARCH -e GOAMD64 -e GOARM64 -e CGO_ENABLED -e CC -e CXX \
  -e CGO_CFLAGS -e CGO_CPPFLAGS -e CGO_CXXFLAGS -e CGO_LDFLAGS -e GOFLAGS \
  "$image" /goroot/bin/go "$@"
