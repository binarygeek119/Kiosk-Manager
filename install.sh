#!/bin/bash
# Kiosk Manager (Go) installation script
set -euo pipefail

INSTALL_DIR="/opt/kiosk-manager"
DATA_DIR="/var/lib/kiosk-manager"
LOG_DIR="/var/log/kiosk-manager"
SERVICE_NAME="kiosk-manager"
GITHUB_REPO="binarygeek119/Kiosk-Manager"
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64) ARCH="amd64" ;;
  aarch64) ARCH="arm64" ;;
esac

check_root() { [ "$(id -u)" -eq 0 ] || { echo "Run as root"; exit 1; }; }
check_root

# Detect package manager
if command -v apt-get >/dev/null 2>&1; then
  PKG=apt
elif command -v dnf >/dev/null 2>&1; then
  PKG=dnf
else
  echo "Unsupported OS"; exit 1
fi

install_deps() {
  if [ "$PKG" = "apt" ]; then
    apt-get update -y
    apt-get install -y --no-install-recommends curl ca-certificates
    apt-get install -y --no-install-recommends x11-xserver-utils 2>/dev/null || true
    apt-get install -y --no-install-recommends wlr-randr 2>/dev/null || true
    apt-get install -y --no-install-recommends kscreen 2>/dev/null || true
  else
    dnf install -y curl ca-certificates
    dnf install -y xrandr 2>/dev/null || true
    dnf install -y wlr-randr 2>/dev/null || true
    dnf install -y kscreen 2>/dev/null || true
  fi
}

install_deps

# Stop an existing instance before replacing its executable. Writing directly
# over a running Linux binary can fail with ETXTBSY (curl error 23).
systemctl stop "$SERVICE_NAME" 2>/dev/null || true

mkdir -p "$INSTALL_DIR" "$DATA_DIR" "$LOG_DIR"
chmod 755 "$INSTALL_DIR" "$DATA_DIR" "$LOG_DIR"

# Download latest binary
TAG="${KIOSK_VERSION:-latest}"
if [ "$TAG" = "latest" ]; then
  URL="https://github.com/$GITHUB_REPO/releases/latest/download/kiosk-manager-linux-$ARCH"
else
  URL="https://github.com/$GITHUB_REPO/releases/download/$TAG/kiosk-manager-linux-$ARCH"
fi

APP_TMP="$(mktemp)"
curl -fsSL -o "$APP_TMP" "$URL"
chmod 755 "$APP_TMP"
mv -f "$APP_TMP" "$INSTALL_DIR/kiosk-manager"
rm -f "$APP_TMP"
chmod 755 "$INSTALL_DIR/kiosk-manager"

# Download the bundled Electron/Chromium kiosk browser runtime.
if [ "${KIOSK_BROWSER_SKIP_DOWNLOAD:-0}" != "1" ]; then
  BROWSER_URL="https://github.com/$GITHUB_REPO/releases/latest/download/kiosk-browser-linux-$ARCH.tar.gz"
  BROWSER_TMP="$(mktemp)"
  if ! curl -fsSL -o "$BROWSER_TMP" "$BROWSER_URL"; then
    rm -f "$BROWSER_TMP"
    echo "Unable to download the bundled kiosk browser runtime." >&2
    echo "Set KIOSK_BROWSER_SKIP_DOWNLOAD=1 to install server-only mode." >&2
    exit 1
  fi
  rm -rf "$INSTALL_DIR/browser"
  mkdir -p "$INSTALL_DIR/browser"
  tar -xzf "$BROWSER_TMP" -C "$INSTALL_DIR/browser"
  rm -f "$BROWSER_TMP"
  if [ -x "$INSTALL_DIR/browser/kiosk-browser" ]; then
    :
  elif [ -x "$INSTALL_DIR/browser/Kiosk Manager Browser" ]; then
    mv "$INSTALL_DIR/browser/Kiosk Manager Browser" "$INSTALL_DIR/browser/kiosk-browser"
  else
    echo "Bundled browser archive did not contain kiosk-browser." >&2
    exit 1
  fi
  chmod 755 "$INSTALL_DIR/browser/kiosk-browser"
fi

# Fedora SELinux labels files downloaded into /tmp as temporary content.
# Restore the executable labels after moving them under /opt.
if command -v restorecon >/dev/null 2>&1; then
  restorecon -RF "$INSTALL_DIR" >/dev/null 2>&1 || true
fi

# systemd service
cat > "/etc/systemd/system/${SERVICE_NAME}.service" <<EOF
[Unit]
Description=Kiosk Manager
After=network.target

[Service]
Type=simple
WorkingDirectory=$INSTALL_DIR
Environment=KIOSK_DB_PATH=$DATA_DIR/data.db
Environment=DISPLAY=:0
Environment=KIOSK_XAUTHORITY=/home/kiosk/.Xauthority
Environment=KIOSK_BROWSER_SOFTWARE_ROTATION=1
ExecStart=$INSTALL_DIR/kiosk-manager
Restart=always
RestartSec=5
StandardOutput=append:$LOG_DIR/stdout.log
StandardError=append:$LOG_DIR/stderr.log

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable "$SERVICE_NAME"
if ! systemctl restart "$SERVICE_NAME"; then
  echo "Service failed to start. Recent logs:" >&2
  journalctl -u "$SERVICE_NAME" -n 50 --no-pager >&2 || true
  exit 1
fi
sleep 2
if ! systemctl is-active --quiet "$SERVICE_NAME"; then
  echo "Service is not running. Recent logs:" >&2
  journalctl -u "$SERVICE_NAME" -n 50 --no-pager >&2 || true
  exit 1
fi

echo "Kiosk Manager installed. Access http://$(hostname -I | awk '{print $1}'):8780"
