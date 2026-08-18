#!/bin/sh
set -eu

REPOSITORY="Jcaltamar/RPI-PXE"
RPI_PXE_VERSION="${RPI_PXE_VERSION:-v0.1.0-alpha.2}"
INSTALL_DIR="${RPI_PXE_INSTALL_DIR-/usr/local/bin}"
ASSET=""
BINARY_NAME="rpi-pxe"
TMP_DIR=""
STAGED_PATH=""
USE_SUDO=0

fail() {
    printf 'rpi-pxe installer: %s\n' "$*" >&2
    exit 1
}

validate_install_dir() {
    [ -n "$1" ] || fail "RPI_PXE_INSTALL_DIR must be a non-empty absolute POSIX path."

    case "$1" in
    /*) ;;
    *) fail "RPI_PXE_INSTALL_DIR must be an absolute POSIX path (received: $1)." ;;
    esac

    [ "$1" != "/" ] || fail "RPI_PXE_INSTALL_DIR must not be /."

    control_chars=$(printf '\001\002\003\004\005\006\007\010\011\012\013\014\015\016\017\020\021\022\023\024\025\026\027\030\031\032\033\034\035\036\037\177')
    case "$1" in
    *["$control_chars"]*) fail "RPI_PXE_INSTALL_DIR must not contain newline or control characters." ;;
    esac
}

validate_install_dir "$INSTALL_DIR"

cleanup() {
    if [ -n "$TMP_DIR" ] && [ -d "$TMP_DIR" ]; then
        rm -rf -- "$TMP_DIR"
    fi

    if [ -n "$STAGED_PATH" ] && [ -e "$STAGED_PATH" ]; then
        if [ "$USE_SUDO" -eq 1 ]; then
            sudo rm -f -- "$STAGED_PATH" >/dev/null 2>&1 || true
        else
            rm -f -- "$STAGED_PATH" >/dev/null 2>&1 || true
        fi
    fi
}
trap cleanup 0
trap 'exit 1' HUP INT TERM

OS=$(uname -s)
[ "$OS" = "Linux" ] || fail "Linux is required."
ARCH=$(uname -m)
case "$ARCH" in
x86_64 | amd64) ASSET="rpi-pxe_linux_amd64" ;;
aarch64 | arm64) ASSET="rpi-pxe_linux_arm64" ;;
*) fail "unsupported Linux architecture: $ARCH (supported architectures: x86_64, amd64, aarch64, arm64)." ;;
esac
PLATFORM="$OS/$ARCH"

command -v curl >/dev/null 2>&1 || fail "curl is required."
command -v sha256sum >/dev/null 2>&1 || fail "sha256sum is required."
command -v install >/dev/null 2>&1 || fail "install is required."

case "$RPI_PXE_VERSION" in
v[0-9]*) ;;
*) fail "RPI_PXE_VERSION must be a release tag beginning with 'v' followed by a number." ;;
esac
case "$RPI_PXE_VERSION" in
*[!0-9A-Za-z._-]*) fail "RPI_PXE_VERSION may contain only letters, numbers, dots, underscores, or hyphens." ;;
esac

TMP_DIR=$(mktemp -d -- "${TMPDIR:-/tmp}/rpi-pxe-install.XXXXXX") || fail "could not create a temporary directory."
BASE_URL="https://github.com/${REPOSITORY}/releases/download/${RPI_PXE_VERSION}"

printf 'Detected platform %s; selected release asset %s.\n' "$PLATFORM" "$ASSET"
printf 'Downloading rpi-pxe %s...\n' "$RPI_PXE_VERSION"
curl -fsSL "$BASE_URL/$ASSET" -o "$TMP_DIR/$ASSET" || fail "could not download $ASSET for $RPI_PXE_VERSION."
curl -fsSL "$BASE_URL/SHA256SUMS" -o "$TMP_DIR/SHA256SUMS" || fail "could not download SHA256SUMS for $RPI_PXE_VERSION."

EXPECTED_SUM=$(awk -v asset="$ASSET" '$2 == asset || $2 == "*" asset { print $1; found = 1; exit } END { if (!found) exit 1 }' "$TMP_DIR/SHA256SUMS") || fail "SHA256SUMS does not contain an entry for $ASSET."
[ "${#EXPECTED_SUM}" -eq 64 ] || fail "the checksum for $ASSET is malformed."
case "$EXPECTED_SUM" in
*[!0-9A-Fa-f]*) fail "the checksum for $ASSET is malformed." ;;
esac

(
    cd "$TMP_DIR"
    printf '%s  %s\n' "$EXPECTED_SUM" "$ASSET" | sha256sum -c -
) || fail "checksum verification failed; nothing was installed."

if [ ! -d "$INSTALL_DIR" ]; then
    if ! mkdir -p -- "$INSTALL_DIR" 2>/dev/null; then
        command -v sudo >/dev/null 2>&1 || fail "cannot create $INSTALL_DIR and sudo is unavailable."
        sudo mkdir -p -- "$INSTALL_DIR" || fail "could not create $INSTALL_DIR."
    fi
fi

[ -d "$INSTALL_DIR" ] || fail "$INSTALL_DIR is not a directory."

if [ ! -w "$INSTALL_DIR" ]; then
    command -v sudo >/dev/null 2>&1 || fail "$INSTALL_DIR is not writable and sudo is unavailable."
    USE_SUDO=1
fi

DESTINATION="$INSTALL_DIR/$BINARY_NAME"

if [ "$USE_SUDO" -eq 1 ]; then
    STAGED_PATH=$(sudo mktemp -- "$INSTALL_DIR/.rpi-pxe.install.XXXXXX") || fail "could not create a staging file in $INSTALL_DIR."
    sudo install -m 0755 -- "$TMP_DIR/$ASSET" "$STAGED_PATH" || fail "could not stage the binary in $INSTALL_DIR."
    sudo mv -f -- "$STAGED_PATH" "$DESTINATION" || fail "could not install $DESTINATION."
else
    STAGED_PATH=$(mktemp -- "$INSTALL_DIR/.rpi-pxe.install.XXXXXX") || fail "could not create a staging file in $INSTALL_DIR."
    install -m 0755 -- "$TMP_DIR/$ASSET" "$STAGED_PATH" || fail "could not stage the binary in $INSTALL_DIR."
    mv -f -- "$STAGED_PATH" "$DESTINATION" || fail "could not install $DESTINATION."
fi
STAGED_PATH=""

printf 'Installed rpi-pxe %s to %s\n' "$RPI_PXE_VERSION" "$DESTINATION"
printf 'This alpha is non-operational and performs no PXE deployment. Safe next command: %s inventory\n' "$DESTINATION"
