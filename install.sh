#!/usr/bin/env bash
set -euo pipefail

# Sator installer
#
# Usage:
#   ./install.sh                  # Build and install from local repo (or latest release outside repo)
#   ./install.sh --from-source    # Force build from local Go source checkout
#   ./install.sh --release        # Force download from GitHub Releases (verifies sator-<version>-checksums.txt)
#   curl -fsSL https://raw.githubusercontent.com/opus-domini/sator/main/install.sh | bash
#
# Environment variables:
#   REPO                 GitHub repository (default: opus-domini/sator)
#   INSTALL_DIR          Binary install directory (default: ~/.local/bin)
#   VERSION              Specific release version, with or without "v" (default: latest in release mode)
#   INSTALL_COMPLETION   Set to 0/false/no/off to skip shell completion installation
#
# This installer never uses sudo and never edits shell rc files (.bashrc/.zshrc).

APP="sator"
PROJECT="Sator"
REPO="${REPO:-opus-domini/sator}"
INSTALL_DIR="${INSTALL_DIR:-${HOME:?HOME is required}/.local/bin}"
VERSION="${VERSION:-}"
INSTALL_COMPLETION="${INSTALL_COMPLETION:-1}"
MODE="auto"

# --- Output helpers ---------------------------------------------------------

if [ -t 1 ]; then
  BOLD='\033[1m'
  RED='\033[0;31m'
  YELLOW='\033[0;33m'
  GREEN='\033[0;32m'
  CYAN='\033[0;36m'
  RESET='\033[0m'
else
  BOLD=''
  RED=''
  YELLOW=''
  GREEN=''
  CYAN=''
  RESET=''
fi

info() { printf '%b%s%b\n' "$CYAN" "$*" "$RESET"; }
ok() { printf '%b%s%b\n' "$GREEN" "$*" "$RESET"; }
warn() { printf '%bwarning: %s%b\n' "$YELLOW" "$*" "$RESET" >&2; }
fail() { printf '%berror: %s%b\n' "$RED" "$*" "$RESET" >&2; exit 1; }

usage() {
  cat <<EOF
${PROJECT} installer

Usage:
  install.sh [options]

Options:
  --from-source         Build and install from the local Go repository checkout
  --release             Download a binary and check its SHA-256 digest
  --version <vX.Y.Z>    Install a specific release tag (implies --release)
  --install-dir <dir>   Target bin directory (default: ${INSTALL_DIR})
  --no-completion       Skip shell completion installation
  -h, --help            Show this help message
EOF
}

# --- Argument parsing -------------------------------------------------------

while [ "$#" -gt 0 ]; do
  case "$1" in
    --from-source)
      MODE="source"
      shift
      ;;
    --release)
      MODE="release"
      shift
      ;;
    --version)
      [ "$#" -ge 2 ] || fail "--version requires a value"
      VERSION="$2"
      MODE="release"
      shift 2
      ;;
    --install-dir)
      [ "$#" -ge 2 ] || fail "--install-dir requires a value"
      INSTALL_DIR="$2"
      shift 2
      ;;
    --no-completion)
      INSTALL_COMPLETION="0"
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      fail "unknown option: $1 (run with --help for usage)"
      ;;
  esac
done

# --- Common helpers ---------------------------------------------------------

need() {
  command -v "$1" >/dev/null 2>&1 || fail "$1 is required"
}

is_false() {
  case "${1:-}" in
    0|false|FALSE|False|no|NO|No|off|OFF|Off) return 0 ;;
    *) return 1 ;;
  esac
}

normalize_version() {
  if [ "${1#v}" = "$1" ]; then
    printf 'v%s\n' "$1"
  else
    printf '%s\n' "$1"
  fi
}

checksum_tool() {
  if command -v sha256sum >/dev/null 2>&1; then
    printf 'sha256sum\n'
  elif command -v shasum >/dev/null 2>&1; then
    printf 'shasum\n'
  else
    return 1
  fi
}

detect_repo_root() {
  local script_path="${BASH_SOURCE[0]:-}"
  local candidate=""
  if [ -n "$script_path" ] && [ -f "$script_path" ]; then
    candidate="$(cd -- "$(dirname -- "$script_path")" && pwd)"
  elif [ -f "./go.mod" ] && [ -f "./cmd/${APP}/main.go" ]; then
    candidate="$(pwd)"
  fi
  if [ -n "$candidate" ] && [ -f "${candidate}/go.mod" ] && [ -f "${candidate}/cmd/${APP}/main.go" ]; then
    if grep -q '^module github.com/opus-domini/sator$' "${candidate}/go.mod"; then
      printf '%s\n' "$candidate"
      return 0
    fi
  fi
  return 1
}

install_binary() {
  local src="$1"
  local dst="${INSTALL_DIR}/${APP}"
  mkdir -p "$INSTALL_DIR"
  if command -v install >/dev/null 2>&1; then
    install -m 0755 "$src" "$dst"
  else
    cp "$src" "$dst"
    chmod 0755 "$dst"
  fi
  ok "Installed ${PROJECT} to ${dst}"
}

install_from_source() {
  local root="$1"
  need go

  local build_version="dev"
  local build_commit=""
  if command -v git >/dev/null 2>&1 && git -C "$root" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    build_commit="$(git -C "$root" rev-parse --short HEAD 2>/dev/null || true)"
    local exact_tag=""
    exact_tag="$(git -C "$root" describe --tags --exact-match 2>/dev/null || true)"
    # Only a clean release checkout may advertise a numbered baseline.
    local changes
    if [[ "$exact_tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] &&
       changes="$(git -C "$root" status --porcelain --untracked-files=normal)" &&
       [ -z "$changes" ]; then
      build_version="${exact_tag#v}"
    fi
  fi

  local tmp
  tmp="$(mktemp -d)"
  cleanup_dir="$tmp"
  trap 'rm -rf -- "$cleanup_dir"' EXIT

  info "Building ${PROJECT} from source (${root})..."
  local ldflags="-s -w -X github.com/opus-domini/sator/pkg/sator.version=${build_version} -X github.com/opus-domini/sator/pkg/sator.commit=${build_commit}"
  (cd "$root" && CGO_ENABLED=0 go build -trimpath -ldflags="$ldflags" -o "${tmp}/${APP}" "./cmd/${APP}")
  [ -x "${tmp}/${APP}" ] || fail "go build did not produce an executable ${APP} binary"
  install_binary "${tmp}/${APP}"
}

gh_ready() {
  command -v gh >/dev/null 2>&1 && env -u GITHUB_TOKEN gh auth status --hostname github.com >/dev/null 2>&1
}

install_from_release() {
  local os=""
  case "$(uname -s)" in
    Linux) os="linux" ;;
    Darwin) os="darwin" ;;
    *) fail "unsupported operating system: $(uname -s)" ;;
  esac

  local arch=""
  case "$(uname -m)" in
    x86_64|amd64) arch="amd64" ;;
    aarch64|arm64) arch="arm64" ;;
    *) fail "unsupported architecture: $(uname -m)" ;;
  esac

  need awk
  need tar
  local cksum
  cksum="$(checksum_tool)" || fail "sha256sum or shasum is required to verify the release archive"

  local use_gh=0
  if gh_ready; then
    use_gh=1
  else
    need curl
  fi

  local ver="$VERSION"
  if [ -z "$ver" ]; then
    info "Fetching latest ${PROJECT} release from ${REPO}..."
    if [ "$use_gh" -eq 1 ]; then
      ver="$(env -u GITHUB_TOKEN gh release view --repo "$REPO" --json tagName --jq .tagName 2>/dev/null || true)"
    else
      # Read the entire response. Exiting early can break curl's pipe and fail
      # the installation under pipefail on releases with many assets.
      ver="$(curl -fsSL --retry 3 --retry-delay 2 "https://api.github.com/repos/${REPO}/releases/latest" \
        | awk -F'"' '$2 == "tag_name" { print $4 }')"
    fi
  fi
  [ -n "$ver" ] || fail "could not resolve a published release for ${REPO}; run ./install.sh --from-source inside the repo or set VERSION=vX.Y.Z"

  ver="$(normalize_version "$ver")"
  if [[ ! "$ver" =~ ^v[0-9]+\.[0-9]+\.[0-9]+([.-][0-9A-Za-z.-]+)?$ ]]; then
    fail "invalid release version: ${ver}; expected vMAJOR.MINOR.PATCH"
  fi
  local asset_version="${ver#v}"
  local archive="${APP}-${asset_version}-${os}-${arch}.tar.gz"
  local checksums_file="${APP}-${asset_version}-checksums.txt"

  local tmp
  tmp="$(mktemp -d)"
  cleanup_dir="$tmp"
  trap 'rm -rf -- "$cleanup_dir"' EXIT

  info "Downloading ${PROJECT} ${ver} (${os}/${arch})..."
  if [ "$use_gh" -eq 1 ]; then
    env -u GITHUB_TOKEN gh release download "$ver" --repo "$REPO" --dir "$tmp" \
      --pattern "$archive" --pattern "$checksums_file" \
      || fail "failed to download ${archive} and ${checksums_file} for ${ver}"
  else
    local base_url="https://github.com/${REPO}/releases/download/${ver}"
    curl -fsSL --retry 3 --retry-delay 2 -o "${tmp}/${archive}" "${base_url}/${archive}" \
      || fail "download failed; check that ${ver} exists"
    curl -fsSL --retry 3 --retry-delay 2 -o "${tmp}/${checksums_file}" "${base_url}/${checksums_file}" \
      || fail "${checksums_file} is required; refusing to install an unverified archive"
  fi

  local target_checksum="${tmp}/${APP}-target-checksum.txt"
  awk -v target="$archive" '
    NF >= 2 {
      file = $NF
      gsub(/^\*/, "", file)
      checksum = $1
      gsub(/[0-9a-fA-F]/, "", checksum)
      if (file == target && length($1) == 64 && checksum == "") {
        print tolower($1) "  " target
      }
    }
  ' "${tmp}/${checksums_file}" > "$target_checksum"

  [ "$(wc -l < "$target_checksum")" -eq 1 ] \
    || fail "expected exactly one valid checksum entry for ${archive} in ${checksums_file}"

  info "Verifying release checksum..."
  if [ "$cksum" = "sha256sum" ]; then
    (cd "$tmp" && sha256sum -c "$(basename "$target_checksum")") || fail "checksum verification failed"
  else
    (cd "$tmp" && shasum -a 256 -c "$(basename "$target_checksum")") || fail "checksum verification failed"
  fi
  ok "Checksum verified for ${archive}"

  tar -xzf "${tmp}/${archive}" -C "$tmp" "$APP" || fail "archive extraction failed"
  [ -x "${tmp}/${APP}" ] || fail "archive did not contain an executable ${APP} binary"
  install_binary "${tmp}/${APP}"
}

install_shell_completion() {
  local bin="$1"
  if is_false "$INSTALL_COMPLETION"; then
    info "Skipping shell completion because INSTALL_COMPLETION=${INSTALL_COMPLETION}"
    return 0
  fi

  local shell_name
  shell_name="$(basename "${SHELL:-}")"
  local dest=""
  case "$shell_name" in
    bash)
      dest="${XDG_DATA_HOME:-${HOME}/.local/share}/bash-completion/completions/${APP}"
      ;;
    zsh)
      dest="${XDG_DATA_HOME:-${HOME}/.local/share}/zsh/site-functions/_${APP}"
      ;;
    fish)
      dest="${XDG_CONFIG_HOME:-${HOME}/.config}/fish/completions/${APP}.fish"
      ;;
    *)
      info "Skipping shell completion for unrecognized shell (${shell_name:-unknown})"
      return 0
      ;;
  esac

  mkdir -p "$(dirname "$dest")"
  local tmp_comp="${dest}.tmp.$$"
  if "$bin" completion "$shell_name" > "$tmp_comp"; then
    mv "$tmp_comp" "$dest"
    ok "Installed ${shell_name} completion to ${dest}"
  else
    rm -f "$tmp_comp"
    warn "could not install ${shell_name} completion"
  fi
}

# --- Main -------------------------------------------------------------------

if [ "$(id -u)" -eq 0 ]; then
  fail "run as your normal user, not root or sudo"
fi

if [ "$MODE" = "auto" ]; then
  if [ -n "$VERSION" ]; then
    MODE="release"
  elif REPO_ROOT="$(detect_repo_root)"; then
    MODE="source"
  else
    MODE="release"
  fi
fi

case "$MODE" in
  source)
    REPO_ROOT="$(detect_repo_root)" || fail "--from-source must be run inside a local ${APP} checkout"
    install_from_source "$REPO_ROOT"
    ;;
  release)
    install_from_release
    ;;
  *)
    fail "invalid install mode: ${MODE}"
    ;;
esac

TARGET="${INSTALL_DIR}/${APP}"
install_shell_completion "$TARGET"

case ":${PATH:-}:" in
  *":${INSTALL_DIR}:"*) ok "${APP} is available on PATH" ;;
  *) warn "${INSTALL_DIR} is not on PATH; add: export PATH=\"${INSTALL_DIR}:\$PATH\"" ;;
esac

INSTALLED_VERSION="$("$TARGET" version 2>/dev/null || true)"
printf '\n%b%s installed:%b\n' "$BOLD" "$PROJECT" "$RESET"
cat <<EOF
  binary:  ${TARGET}
  version: ${INSTALLED_VERSION:-unknown}

Preview your first project (no files written; works without Faber):
  ${APP} new orders --api --storage --dry-run --json

Install Faber before creating a project on disk:
  https://opus-domini.github.io/faber/#/getting-started/installation
EOF
