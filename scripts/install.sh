#!/bin/sh
set -e
set -o noglob

GITHUB_URL=https://github.com/boeing-ai-gateway/boeingbot/releases
DOWNLOADER=
SHA=
ARCH=
SUFFIX=
EXT=
SUDO=sudo

# --- helper functions for logs ---
info() {
  echo '[INFO] ' "$@"
}

warn() {
  echo '[WARN] ' "$@" >&2
}

fatal() {
  echo '[ERROR] ' "$@" >&2
  exit 1
}

# --- define needed environment variables ---
setup_env() {
  # --- don't use sudo if we are already root ---
  if [ $(id -u) -eq 0 ]; then
    SUDO=
  fi

  # --- use binary install directory if defined or create default ---
  if [ -n "${INSTALL_BOEINGBOT_BIN_DIR}" ]; then
    BIN_DIR=${INSTALL_BOEINGBOT_BIN_DIR}
  else
    # --- use /usr/local/bin if root can write to it, otherwise use /opt/bin if it exists
    BIN_DIR=/usr/local/bin
    if ! $SUDO sh -c "touch ${BIN_DIR}/boeingbot-ro-test && rm -rf ${BIN_DIR}/boeingbot-ro-test"; then
      if [ -d /opt/bin ]; then
        BIN_DIR=/opt/bin
      fi
    fi
  fi
}

# --- set arch and suffix, fatal if architecture not supported ---
setup_verify_arch() {
  if [ -z "$ARCH" ]; then
    PLATFORM=$(uname)
    EXT=".tar.gz"

    case $PLATFORM in
    Linux)
      PLATFORM="linux"
      ;;
    Darwin)
      PLATFORM="darwin"
      ARCH=all
      ;;
    Windows)
      PLATFORM="windows"
      EXT=".zip"
      ;;
    *)
      fatal "Unsupported platform $PLATFORM"
      ;;
    esac
  fi

  if [ -z "$ARCH" ]; then
    ARCH=$(uname -m)

    case $ARCH in
    amd64)
      ARCH=x86_64
      ;;
    x86_64)
      ARCH=x86_64
      ;;
    arm64)
      ARCH=arm64
      ;;
    aarch64)
      ARCH=arm64
      ;;
    *)
      fatal "Unsupported architecture $ARCH"
      ;;
    esac
  fi

  SUFFIX=_${PLATFORM}_${ARCH}
}

# --- verify existence of network downloader executable ---
verify_downloader() {
  # Return failure if it doesn't exist or is no executable
  [ -x "$(command -v $1)" ] || return 1

  # Set verified executable as our downloader program and return success
  DOWNLOADER=$1
  return 0
}

verify_sha() {
  # Return failure if it doesn't exist or is no executable
  [ -x "$(command -v $1)" ] || return 1

  # Set verified executable as our sha program and return success
  SHA=$1
  return 0
}

get_sha() {
  if [ "${SHA}" = "shasum" ]; then
    $SHA -a 256 $1
  else
    $SHA $1
  fi
}

# --- create temporary directory and cleanup when done ---
setup_tmp() {
  TMP_DIR=$(mktemp -d -t boeingbot-install.XXXXXXXXXX)
  TMP_HASH=${TMP_DIR}/boeingbot.hash
  TMP_ARCHIVE=${TMP_DIR}/boeingbot${EXT}
  cleanup() {
    code=$?
    set +e
    trap - EXIT
    rm -rf ${TMP_DIR}
    exit $code
  }
  trap cleanup INT EXIT
}

# --- get latest boeingbot version ---
get_release_version() {
  info "Finding latest release"
  case $DOWNLOADER in
  curl)
    VERSION_BOEINGBOT=$(curl -w '%{url_effective}' -L -s -S 'https://github.com/boeing-ai-gateway/boeingbot/releases/latest/download' -o /dev/null | sed -e 's|.*/||')
    ;;
  wget)
    VERSION_BOEINGBOT=$(wget -SqO /dev/null 'https://github.com/boeing-ai-gateway/boeingbot/releases/latest/download' 2>&1 | grep -i Location | sed -e 's|.*/||')
    ;;
  *)
    fatal "Incorrect downloader executable '$DOWNLOADER'"
    ;;
  esac
  info "Using ${VERSION_BOEINGBOT} as release"
  ARCHIVE_URL="${GITHUB_URL}/download/${VERSION_BOEINGBOT}/boeingbot${SUFFIX}${EXT}"
  download ${TMP_ARCHIVE} ${ARCHIVE_URL}
}

# --- download from github url ---
download() {
  [ $# -eq 2 ] || fatal 'download needs exactly 2 arguments'

  case $DOWNLOADER in
  curl)
    curl -o $1 -sfL $2
    ;;
  wget)
    wget -qO $1 $2
    ;;
  *)
    fatal "Incorrect executable '$DOWNLOADER'"
    ;;
  esac

  # Abort if download command failed
  [ $? -eq 0 ] || fatal 'Download failed'
}

# --- download hash from github url ---
download_hash() {

  HASH_URL=${GITHUB_URL}/download/${VERSION_BOEINGBOT}/boeingbot_${VERSION_BOEINGBOT}_checksums.txt

  info "Downloading hash ${HASH_URL}"
  download ${TMP_HASH} ${HASH_URL}
  HASH_EXPECTED=$(grep " boeingbot${SUFFIX}${EXT}" ${TMP_HASH})
  HASH_EXPECTED=${HASH_EXPECTED%%[[:blank:]]*}
}

# --- check hash against installed version ---
installed_hash_matches() {
  if [ -x ${BIN_DIR}/boeingbot ]; then
    HASH_INSTALLED=$(get_sha "${BIN_DIR}/boeingbot")
    HASH_INSTALLED=${HASH_INSTALLED%%[[:blank:]]*}
    if [ "${HASH_EXPECTED}" = "${HASH_INSTALLED}" ]; then
      return
    fi
  fi
  return 1
}

# --- download archive from github url ---
download_archive() {
  ARCHIVE_URL="${GITHUB_URL}/download/${VERSION_BOEINGBOT}/boeingbot${SUFFIX}${EXT}"
  info "Downloading archive ${ARCHIVE_URL}"
  download ${TMP_ARCHIVE} ${ARCHIVE_URL}
}

# --- verify downloaded archive hash ---
verify_archive() {
  info "Verifying binary download"
  HASH_BIN=$(get_sha $TMP_ARCHIVE)
  HASH_BIN=${HASH_BIN%%[[:blank:]]*}
  if [ "${HASH_EXPECTED}" != "${HASH_BIN}" ]; then
    fatal "Download sha256 does not match ${HASH_EXPECTED}, got ${HASH_BIN}"
  fi
}

expand_archive() {
  if [ "${EXT}" = ".zip" ]; then
    unzip ${TMP_ARCHIVE} -d ${TMP_DIR}
  else
    tar xzf ${TMP_ARCHIVE} -C ${TMP_DIR}
  fi

  TMP_BIN=${TMP_DIR}/boeingbot
}

# --- setup permissions and move binary to system directory ---
setup_binary() {
  chmod 755 ${TMP_BIN}
  info "Installing boeingbot to ${BIN_DIR}/boeingbot"
  $SUDO chown root ${TMP_BIN}
  $SUDO mv -f ${TMP_BIN} ${BIN_DIR}/boeingbot
}

# --- download and verify boeingbot ---
download_and_verify() {
  setup_verify_arch
  verify_downloader curl || verify_downloader wget || fatal 'Can not find curl or wget for downloading files'
  verify_sha sha256sum || verify_sha shasum || fatal 'Can not find sha256sum or shasum for verifying files'
  setup_tmp
  get_release_version
  download_hash

  if installed_hash_matches; then
    info 'Skipping binary downloaded, installed boeingbot matches hash'
    return
  fi

  download_archive
  verify_archive
  expand_archive
  setup_binary
}

# --- run the install process --
{
  setup_env "$@"
  download_and_verify
}
