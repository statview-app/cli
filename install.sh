#!/bin/sh
# Statview CLI installer.
#
# Downloads the latest release binary for your platform and installs it onto
# your PATH. Usage:
#
#   curl -fsSL https://raw.githubusercontent.com/statview-app/cli/main/install.sh | sh
#
# Environment overrides:
#   STATVIEW_INSTALL_DIR   target directory (default: /usr/local/bin)
#   STATVIEW_VERSION       release tag to install (default: latest)
set -eu

REPO="statview-app/cli"
BINARY="statview"
INSTALL_DIR="${STATVIEW_INSTALL_DIR:-/usr/local/bin}"
VERSION="${STATVIEW_VERSION:-latest}"

fail() {
	echo "error: $1" >&2
	exit 1
}

# Detect OS.
os="$(uname -s)"
case "$os" in
	Darwin) os="darwin" ;;
	Linux) os="linux" ;;
	*) fail "unsupported operating system: $os (only macOS and Linux are supported)" ;;
esac

# Detect architecture.
arch="$(uname -m)"
case "$arch" in
	x86_64 | amd64) arch="amd64" ;;
	arm64 | aarch64) arch="arm64" ;;
	*) fail "unsupported architecture: $arch (only amd64 and arm64 are supported)" ;;
esac

asset="${BINARY}-${os}-${arch}"

# Build the download URL. "latest" uses GitHub's stable redirect; a pinned
# version uses the tagged download path.
if [ "$VERSION" = "latest" ]; then
	url="https://github.com/${REPO}/releases/latest/download/${asset}"
else
	url="https://github.com/${REPO}/releases/download/${VERSION}/${asset}"
fi

# Pick a downloader.
if command -v curl >/dev/null 2>&1; then
	download() { curl -fsSL "$1" -o "$2"; }
elif command -v wget >/dev/null 2>&1; then
	download() { wget -qO "$2" "$1"; }
else
	fail "neither curl nor wget found; please install one and retry"
fi

tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT

echo "Downloading ${asset} (${VERSION})..."
download "$url" "$tmp" || fail "failed to download $url"
chmod +x "$tmp"

# Install, escalating to sudo only when the target directory is not writable.
target="${INSTALL_DIR}/${BINARY}"
if [ -w "$INSTALL_DIR" ] || { [ ! -e "$INSTALL_DIR" ] && mkdir -p "$INSTALL_DIR" 2>/dev/null; }; then
	install -m 0755 "$tmp" "$target"
elif command -v sudo >/dev/null 2>&1; then
	echo "Elevating with sudo to write to ${INSTALL_DIR}..."
	sudo install -m 0755 "$tmp" "$target"
else
	fail "cannot write to ${INSTALL_DIR} and sudo is not available; set STATVIEW_INSTALL_DIR to a writable location"
fi

echo "Installed ${BINARY} to ${target}"
"$target" --version 2>/dev/null || true
