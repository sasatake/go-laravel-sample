#!/bin/sh
# Installs the Laravel CLI into ./bin of this repository only.
# Unlike https://laravel.com/install.sh, it never touches ~/.laravel,
# shell PATH settings, or ~/.config/laravel-cli.
#
# Checksums are copied from the official installer for the same version.
# To upgrade, update VERSION and the checksums from
# https://github.com/laravel/cli-releases/releases/download/v<VERSION>/sha256.sum
set -eu

VERSION="0.5.1"
BASE_URL="https://github.com/laravel/cli-releases/releases/download/v${VERSION}"

root=$(cd "$(dirname "$0")/.." && pwd)
dest="$root/bin/laravel"

case "$(uname -s)-$(uname -m)" in
    Darwin-arm64)
        target="aarch64-apple-darwin"
        sha256="ad5008e36b805424642f49965c1f38f38dc879469ae73b1b6772b8311915a46a" ;;
    Darwin-x86_64)
        target="x86_64-apple-darwin"
        sha256="11a71ddffd3d65ca3a2ae4ac4f605534ad29a00e8bd321a4f504b2ebe2bcec7e" ;;
    Linux-aarch64 | Linux-arm64)
        target="aarch64-unknown-linux-gnu"
        sha256="a5444b9d590ff6b3102a505e89ef91ccf10501f14cc35857783e92b2d045c104" ;;
    Linux-x86_64)
        target="x86_64-unknown-linux-gnu"
        sha256="9fadac74a7afda50156612535a4e40c4bd29a3d6023dba0985ba88c2f6c28350" ;;
    *)
        echo "unsupported platform: $(uname -s) $(uname -m)" >&2
        exit 1 ;;
esac

if [ -x "$dest" ] && "$dest" --version 2>/dev/null | grep -qx "Laravel CLI ${VERSION}"; then
    echo "Laravel CLI ${VERSION} is already installed at bin/laravel"
    exit 0
fi

archive="laravel-cli-${target}.tar.xz"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "Downloading ${archive} (v${VERSION})..."
curl -fsSL "${BASE_URL}/${archive}" -o "$tmp/$archive"

if command -v sha256sum >/dev/null 2>&1; then
    actual=$(sha256sum "$tmp/$archive" | cut -d' ' -f1)
else
    actual=$(shasum -a 256 "$tmp/$archive" | cut -d' ' -f1)
fi
if [ "$actual" != "$sha256" ]; then
    echo "checksum mismatch for ${archive}: expected ${sha256}, got ${actual}" >&2
    exit 1
fi

tar -xJf "$tmp/$archive" -C "$tmp"
mkdir -p "$root/bin"
install -m 755 "$tmp/laravel-cli-${target}/laravel" "$dest"

"$dest" --version
