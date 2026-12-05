#!/bin/sh
# Installs the Laravel CLI into ./bin of this repository only.
# Unlike https://laravel.com/install.sh, it never touches ~/.laravel,
# shell PATH settings, or ~/.config/laravel-cli.
#
# Usage:
#   scripts/install-laravel-cli.sh                    install the pinned version
#   scripts/install-laravel-cli.sh --upgrade          pin the latest release, then install it
#   scripts/install-laravel-cli.sh --upgrade 0.6.0    pin a specific release, then install it
#
# --upgrade rewrites VERSION and the checksums below from the release's
# sha256.sum, so the change shows up as a diff to review and commit.
set -eu

VERSION="0.5.1"
SHA256_AARCH64_APPLE_DARWIN="ad5008e36b805424642f49965c1f38f38dc879469ae73b1b6772b8311915a46a"
SHA256_X86_64_APPLE_DARWIN="11a71ddffd3d65ca3a2ae4ac4f605534ad29a00e8bd321a4f504b2ebe2bcec7e"
SHA256_AARCH64_UNKNOWN_LINUX_GNU="a5444b9d590ff6b3102a505e89ef91ccf10501f14cc35857783e92b2d045c104"
SHA256_X86_64_UNKNOWN_LINUX_GNU="9fadac74a7afda50156612535a4e40c4bd29a3d6023dba0985ba88c2f6c28350"

REPO="laravel/cli-releases"
TARGETS="aarch64-apple-darwin x86_64-apple-darwin aarch64-unknown-linux-gnu x86_64-unknown-linux-gnu"

script="$(cd "$(dirname "$0")" && pwd)/$(basename "$0")"
root=$(cd "$(dirname "$script")/.." && pwd)
dest="$root/bin/laravel"

sha256_of() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$1" | cut -d' ' -f1
    else
        shasum -a 256 "$1" | cut -d' ' -f1
    fi
}

# e.g. aarch64-apple-darwin -> SHA256_AARCH64_APPLE_DARWIN
checksum_var() {
    printf 'SHA256_%s' "$1" | tr 'a-z-' 'A-Z_'
}

upgrade() {
    want=${1:-}
    if [ -z "$want" ]; then
        want=$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" |
            sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"v\{0,1\}\([^"]*\)".*/\1/p' | head -n 1)
        if [ -z "$want" ]; then
            echo "could not determine the latest release of ${REPO}" >&2
            exit 1
        fi
    fi
    want=${want#v}
    if ! printf '%s\n' "$want" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$'; then
        echo "invalid version: ${want}" >&2
        exit 1
    fi

    tmp=$(mktemp -d)
    trap 'rm -rf "$tmp"' EXIT

    echo "Fetching checksums for v${want}..."
    if ! curl -fsSL "https://github.com/${REPO}/releases/download/v${want}/sha256.sum" -o "$tmp/sha256.sum"; then
        echo "release v${want} of ${REPO} has no sha256.sum" >&2
        exit 1
    fi

    cp "$script" "$tmp/script"
    sed "s/^VERSION=\".*\"\$/VERSION=\"${want}\"/" "$tmp/script" > "$tmp/next" && mv "$tmp/next" "$tmp/script"
    for target in $TARGETS; do
        sum=$(sed -n "s/^\([0-9a-f]\{64\}\) [ *]\{0,1\}laravel-cli-${target}\.tar\.xz\$/\1/p" "$tmp/sha256.sum")
        if [ -z "$sum" ]; then
            echo "sha256.sum for v${want} has no entry for ${target}" >&2
            exit 1
        fi
        var=$(checksum_var "$target")
        sed "s/^${var}=\".*\"\$/${var}=\"${sum}\"/" "$tmp/script" > "$tmp/next" && mv "$tmp/next" "$tmp/script"
    done

    if cmp -s "$script" "$tmp/script"; then
        echo "Already pinned to v${want}"
    else
        # Replace via rename so the running shell keeps reading the old file.
        chmod 755 "$tmp/script"
        mv "$tmp/script" "$script"
        echo "Pinned Laravel CLI v${VERSION} -> v${want} in scripts/$(basename "$script")"
    fi
    rm -rf "$tmp"
    trap - EXIT
    exec "$script"
}

case "${1:-}" in
    "") ;;
    --upgrade) upgrade "${2:-}" ;;
    -h | --help) sed -n '2,12p' "$script" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) echo "unknown option: $1 (see --help)" >&2; exit 1 ;;
esac

case "$(uname -s)-$(uname -m)" in
    Darwin-arm64) target="aarch64-apple-darwin" ;;
    Darwin-x86_64) target="x86_64-apple-darwin" ;;
    Linux-aarch64 | Linux-arm64) target="aarch64-unknown-linux-gnu" ;;
    Linux-x86_64) target="x86_64-unknown-linux-gnu" ;;
    *)
        echo "unsupported platform: $(uname -s) $(uname -m)" >&2
        exit 1 ;;
esac
eval "sha256=\$$(checksum_var "$target")"

if [ -x "$dest" ] && "$dest" --version 2>/dev/null | grep -qx "Laravel CLI ${VERSION}"; then
    echo "Laravel CLI ${VERSION} is already installed at bin/laravel"
    exit 0
fi

archive="laravel-cli-${target}.tar.xz"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "Downloading ${archive} (v${VERSION})..."
curl -fsSL "https://github.com/${REPO}/releases/download/v${VERSION}/${archive}" -o "$tmp/$archive"

actual=$(sha256_of "$tmp/$archive")
if [ "$actual" != "$sha256" ]; then
    echo "checksum mismatch for ${archive}: expected ${sha256}, got ${actual}" >&2
    exit 1
fi

tar -xJf "$tmp/$archive" -C "$tmp"
mkdir -p "$root/bin"
install -m 755 "$tmp/laravel-cli-${target}/laravel" "$dest"

"$dest" --version
