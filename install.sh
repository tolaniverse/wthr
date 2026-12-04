#!/bin/sh
# Install wthr from GitHub Releases on Linux, macOS or FreeBSD.
#
#   curl -fsSL https://raw.githubusercontent.com/tolaniverse/wthr/main/install.sh | sh
#
# Environment:
#   WTHR_VERSION      release tag to install, e.g. v0.1.0 (default: latest)
#   WTHR_INSTALL_DIR  where to put the binary (default: ~/.local/bin)
#
# Windows: use install.ps1 instead.
set -eu

REPO="tolaniverse/wthr"
INSTALL_DIR="${WTHR_INSTALL_DIR:-$HOME/.local/bin}"

say() { printf 'wthr: %s\n' "$*" >&2; }
die() { say "error: $*"; exit 1; }

need() { command -v "$1" >/dev/null 2>&1; }

fetch() { # fetch URL DEST
	if need curl; then
		curl -fsSL --proto '=https' --tlsv1.2 -o "$2" "$1"
	elif need wget; then
		wget -q --https-only -O "$2" "$1"
	else
		die "curl or wget is required"
	fi
}

latest_tag() {
	# The /releases/latest page redirects to /releases/tag/<tag>; this avoids API rate limits.
	url="https://github.com/$REPO/releases/latest"
	if need curl; then
		final=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$url")
	else
		final=$(wget -q --spider -S "$url" 2>&1 | sed -n 's/^ *[Ll]ocation: *//p' | tail -n 1)
	fi
	tag=${final##*/}
	case "$tag" in
		v[0-9]*) printf '%s' "$tag" ;;
		*) die "could not find the latest release (no releases yet?)" ;;
	esac
}

sha256() {
	if need sha256sum; then
		sha256sum "$1" | cut -d ' ' -f 1
	elif need shasum; then
		shasum -a 256 "$1" | cut -d ' ' -f 1
	elif need sha256; then # FreeBSD
		sha256 -q "$1"
	else
		die "no sha256 tool found (sha256sum, shasum or sha256)"
	fi
}

main() {
	case "$(uname -s)" in
		Linux) os=linux ;;
		Darwin) os=darwin ;;
		FreeBSD) os=freebsd ;;
		*) die "unsupported OS $(uname -s); on Windows use install.ps1" ;;
	esac
	case "$(uname -m)" in
		x86_64 | amd64) arch=amd64 ;;
		arm64 | aarch64) arch=arm64 ;;
		*) die "unsupported architecture $(uname -m)" ;;
	esac

	tag="${WTHR_VERSION:-}"
	[ -n "$tag" ] || tag=$(latest_tag)
	case "$tag" in v*) ;; *) tag="v$tag" ;; esac
	version=${tag#v}

	asset="wthr_${version}_${os}_${arch}.tar.gz"
	base="https://github.com/$REPO/releases/download/$tag"

	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT INT TERM

	say "downloading $asset"
	fetch "$base/$asset" "$tmp/$asset"
	fetch "$base/checksums.txt" "$tmp/checksums.txt"

	want=$(awk -v f="$asset" '$2 == f { print $1 }' "$tmp/checksums.txt")
	[ -n "$want" ] || die "$asset is not listed in checksums.txt"
	got=$(sha256 "$tmp/$asset")
	[ "$want" = "$got" ] || die "checksum mismatch for $asset (want $want, got $got)"

	tar -xzf "$tmp/$asset" -C "$tmp" wthr
	mkdir -p "$INSTALL_DIR"
	# Write next to the target, then rename, so a running wthr is never half-written.
	cp "$tmp/wthr" "$INSTALL_DIR/.wthr.new"
	chmod 755 "$INSTALL_DIR/.wthr.new"
	mv -f "$INSTALL_DIR/.wthr.new" "$INSTALL_DIR/wthr"

	say "installed $tag to $INSTALL_DIR/wthr"
	case ":$PATH:" in
		*":$INSTALL_DIR:"*) ;;
		*) say "note: $INSTALL_DIR is not on your PATH; add it to your shell profile" ;;
	esac
}

main "$@"
