#!/bin/bash
set -euo pipefail

SERVICE_NAME="kiosk-manager"
INSTALL_DIR="/opt/kiosk-manager"
DATA_DIR="/var/lib/kiosk-manager"
LOG_DIR="/var/log/kiosk-manager"

if [ "$(id -u)" -ne 0 ]; then
  echo "Run as root: sudo $0" >&2
  exit 1
fi

REMOVE_DATA=0
if [ -t 0 ]; then
  read -r -p "Remove data directory too? [y/N] " reply
  case "$reply" in [Yy]*) REMOVE_DATA=1 ;; esac
elif [ -r /dev/tty ]; then
  read -r -p "Remove data directory too? [y/N] " reply </dev/tty
  case "$reply" in [Yy]*) REMOVE_DATA=1 ;; esac
fi

systemctl stop "$SERVICE_NAME" 2>/dev/null || true
systemctl disable "$SERVICE_NAME" 2>/dev/null || true
rm -f "/etc/systemd/system/${SERVICE_NAME}.service"
systemctl daemon-reload

rm -rf "$INSTALL_DIR" "$LOG_DIR"
if [ "$REMOVE_DATA" = "1" ]; then
  rm -rf "$DATA_DIR"
fi

echo "Uninstall complete."