#!/bin/sh
# mistah installer — single script that detects the user's OS/arch,
# downloads the matching release tarball, verifies its SHA-256 checksum
# against official checksums.txt, and installs the binary into
# /usr/local/bin (or MISTAH_PREFIX).
#
# Supports macOS (arm64, amd64) and Linux (amd64, arm64). Windows users
# install via Scoop or download the .zip from GitHub Releases directly —
# see mistah.sistematlan.com and README.md.
#
# Usage:
#   curl -fsSL https://mistah.sistematlan.com/install.sh | sh
#
# Optional environment variables:
#   MISTAH_VERSION   pin to a specific release (default: latest)
#   MISTAH_PREFIX    install location override (default: /usr/local/bin)
#   MISTAH_YES       skip the confirmation prompt (for CI/non-interactive use)

set -e

REPO="sistematlan/mistah"
DEFAULT_PREFIX="/usr/local/bin"

color() {
  if [ -t 1 ]; then
    printf "\033[%sm%s\033[0m" "$1" "$2"
  else
    printf "%s" "$2"
  fi
}

info()  { printf "%s %s\n" "$(color "1;34" "==>")" "$1"; }
ok()    { printf "%s %s\n" "$(color "1;32" "✓")" "$1"; }
warn()  { printf "%s %s\n" "$(color "1;33" "!")" "$1" >&2; }
error() { printf "%s %s\n" "$(color "1;31" "✗")" "$1" >&2; exit 1; }

require() {
  command -v "$1" >/dev/null 2>&1 || error "missing required tool: $1"
}

compute_sha256() {
  file="$1"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$file" | awk '{print $1}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$file" | awk '{print $1}'
  elif command -v openssl >/dev/null 2>&1; then
    openssl dgst -sha256 "$file" | awk '{print $NF}'
  else
    return 1
  fi
}

confirm() {
  if [ -n "$MISTAH_YES" ]; then
    return 0
  fi
  if ! REPLY="$( (exec < /dev/tty && printf "%s [y/N] " "$1" >/dev/tty && read -r line && printf "%s" "$line") 2>/dev/null )"; then
    warn "no interactive terminal detected; proceeding without confirmation (set MISTAH_YES=1 to silence this)"
    return 0
  fi
  case "$REPLY" in
    y|Y|yes|YES) return 0 ;;
    *) error "aborted by user" ;;
  esac
}

# ----------------------------------------------------------------------------
# Pre-flight checks
# ----------------------------------------------------------------------------

require curl
require uname
require tar
require mkdir
require install
require awk

OS_RAW="$(uname -s)"
case "$OS_RAW" in
  Darwin) OS="darwin" ;;
  Linux)  OS="linux" ;;
  *) error "mistah install.sh supports macOS and Linux. Detected: $OS_RAW (Windows users: use Scoop or download .zip from https://github.com/${REPO}/releases/latest)" ;;
esac

ARCH_RAW="$(uname -m)"
case "$ARCH_RAW" in
  arm64|aarch64) ARCH="arm64" ;;
  x86_64|amd64)  ARCH="amd64" ;;
  *) error "unsupported architecture: $ARCH_RAW" ;;
esac

# ----------------------------------------------------------------------------
# Resolve target version
# ----------------------------------------------------------------------------

VERSION="${MISTAH_VERSION:-}"
if [ -z "$VERSION" ]; then
  info "Resolving latest release..."
  VERSION="$(curl -fsSLI -o /dev/null -w '%{url_effective}' \
    "https://github.com/${REPO}/releases/latest" \
    | sed -E 's|.*/tag/(v[^/]+).*|\1|')"
  [ -n "$VERSION" ] || error "could not resolve latest version"
fi

VERSION_NO_V="${VERSION#v}"

ARCHIVE="mistah_${VERSION_NO_V}_${OS}_${ARCH}.tar.gz"
BASE_URL="https://github.com/${REPO}/releases/download/${VERSION}"
URL="${BASE_URL}/${ARCHIVE}"
CHECKSUMS_URL="${BASE_URL}/checksums.txt"

# ----------------------------------------------------------------------------
# Resolve install prefix
# ----------------------------------------------------------------------------

PREFIX="${MISTAH_PREFIX:-$DEFAULT_PREFIX}"
NEEDS_SUDO=0
SUDO=""

if [ ! -d "$PREFIX" ]; then
  if ! mkdir -p "$PREFIX" 2>/dev/null; then
    NEEDS_SUDO=1
  else
    rmdir "$PREFIX" 2>/dev/null || true
  fi
elif [ ! -w "$PREFIX" ]; then
  if [ "$PREFIX" = "$DEFAULT_PREFIX" ]; then
    NEEDS_SUDO=1
  else
    error "$PREFIX is not writable"
  fi
fi

# ----------------------------------------------------------------------------
# Explain the plan, then pause for confirmation
# ----------------------------------------------------------------------------

printf "\n"
info "mistah will:"
printf "    1. Download %s\n" "$(color 1 "$ARCHIVE")"
printf "       from %s\n" "$URL"
printf "    2. Verify its SHA-256 checksum against %s\n" "$(color 1 "checksums.txt")"
if [ "$NEEDS_SUDO" -eq 1 ]; then
  printf "    3. Install the %s binary to %s %s\n" \
    "$(color 1 "mistah")" "$(color 1 "$PREFIX/mistah")" "$(color "1;33" "(requires sudo)")"
else
  printf "    3. Install the %s binary to %s\n" "$(color 1 "mistah")" "$(color 1 "$PREFIX/mistah")"
fi
printf "\n"
printf "  No other files are touched. No telemetry is sent. Audit this script:\n"
printf "    %s\n\n" "$(color 1 "https://mistah.sistematlan.com/install.sh")"

confirm "Proceed with installation?"

if [ "$NEEDS_SUDO" -eq 1 ]; then
  SUDO="sudo"
  info "requesting sudo to write to $PREFIX"
fi

mkdir -p "$PREFIX" 2>/dev/null || $SUDO mkdir -p "$PREFIX"

# ----------------------------------------------------------------------------
# Download, verify SHA-256, and install
# ----------------------------------------------------------------------------

TMP="$(mktemp -d -t mistah.XXXXXX)"
trap 'rm -rf "$TMP"' EXIT INT TERM

info "Downloading mistah ${VERSION} (${OS}/${ARCH})..."
if ! curl -fsSL -o "$TMP/$ARCHIVE" "$URL"; then
  if [ "$OS" = "linux" ] && [ "$ARCH" = "arm64" ]; then
    error "linux/arm64 archive not found in ${VERSION} (published starting v0.7.0+; meanwhile run: go install github.com/${REPO}@latest)"
  fi
  error "download failed: $URL"
fi

info "Verifying SHA-256 checksum..."
if curl -fsSL -o "$TMP/checksums.txt" "$CHECKSUMS_URL"; then
  EXPECTED_HASH="$(awk -v target="$ARCHIVE" '$2 == target || $2 == "*"target {print $1; exit}' "$TMP/checksums.txt")"
  if [ -z "$EXPECTED_HASH" ]; then
    error "checksum entry for $ARCHIVE not found in checksums.txt"
  fi
  if ACTUAL_HASH="$(compute_sha256 "$TMP/$ARCHIVE")"; then
    if [ "$ACTUAL_HASH" != "$EXPECTED_HASH" ]; then
      error "SHA-256 mismatch for $ARCHIVE! expected=$EXPECTED_HASH actual=$ACTUAL_HASH"
    fi
    ok "SHA-256 verified (${ACTUAL_HASH})"
  else
    warn "neither sha256sum, shasum, nor openssl found; falling back to tar integrity check"
  fi
else
  error "could not download checksums.txt from $CHECKSUMS_URL"
fi

tar -tzf "$TMP/$ARCHIVE" >/dev/null 2>&1 || error "archive is corrupt or empty"

info "Extracting..."
tar -xzf "$TMP/$ARCHIVE" -C "$TMP"

[ -f "$TMP/mistah" ] || error "binary 'mistah' not found in archive"

info "Installing to $PREFIX/mistah..."
$SUDO install -m 0755 "$TMP/mistah" "$PREFIX/mistah"

if [ "$OS" = "darwin" ]; then
  xattr -d com.apple.quarantine "$PREFIX/mistah" 2>/dev/null || true
fi

ok "mistah ${VERSION} installed at $PREFIX/mistah"

case ":$PATH:" in
  *":$PREFIX:"*)
    printf "\n  Try it now:\n    %s\n\n" "$(color 1 "mistah")"
    ;;
  *)
    warn "$PREFIX is not in your PATH"
    printf "  Add this line to ~/.zshrc or ~/.bashrc:\n"
    printf "    %s\n\n" "$(color 1 "export PATH=\"$PREFIX:\$PATH\"")"
    ;;
esac

printf "  Docs:    https://mistah.sistematlan.com\n"
printf "  Issues:  https://github.com/${REPO}/issues\n"
