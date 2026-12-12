#!/bin/bash
# Kiosk Manager Installation Script
# Installs the Next.js kiosk-manager application on Ubuntu/Debian systems

set -euo pipefail

# Configuration
INSTALL_DIR="/opt/kiosk-manager"
CONFIG_DIR="/etc/kiosk-manager"
DATA_DIR="/var/lib/kiosk-manager"
LOG_DIR="/var/log/kiosk-manager"
SERVICE_NAME="kiosk-manager"
GITHUB_REPO="https://github.com/binarygeek119/ubuntudisplayos"
NODE_VERSION="22"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

log() {
    echo -e "${GREEN}[$(date '+%Y-%m-%d %H:%M:%S')]${NC} $1"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1" >&2
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

# Check if running as root
check_root() {
    if [ "$EUID" -ne 0 ]; then
        error "This script must be run as root. Use 'sudo' or run as root user."
        exit 1
    fi
}

# Check OS compatibility
check_os() {
    if [ ! -f /etc/os-release ]; then
        error "Cannot detect OS. /etc/os-release not found."
        exit 1
    fi
    
    . /etc/os-release
    if [[ "$ID" != "ubuntu" && "$ID" != "debian" ]]; then
        warn "Unsupported OS: $ID. This script is designed for Ubuntu/Debian."
        read -p "Continue anyway? (y/N) " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            exit 1
        fi
    fi
    log "Detected OS: $ID $VERSION_ID"
}

# Optionally install Docker
install_docker() {
    if command -v docker &>/dev/null; then
        log "Docker already installed: $(docker --version)"
        return
    fi

    log "Installing Docker..."
    apt-get update -y
    apt-get install -y docker.io
    systemctl enable --now docker
    log "Docker installed: $(docker --version)"
}

# Install Node.js
install_nodejs() {
    if command -v node &>/dev/null; then
        NODE_VER=$(node --version)
        log "Node.js already installed: $NODE_VER"
        if [[ "$NODE_VER" == v2[2-9].* ]]; then
            log "Node.js version is compatible"
            return
        fi
    fi
    
    log "Installing Node.js v${NODE_VERSION}..."
    curl -fsSL "https://deb.nodesource.com/setup_${NODE_VERSION}.x" | bash -
    apt-get install -y nodejs
    log "Node.js installed: $(node --version)"
}

# Create directories
create_directories() {
    log "Creating directories..."
    mkdir -p "$INSTALL_DIR" "$CONFIG_DIR" "$DATA_DIR" "$LOG_DIR"
    chmod 755 "$INSTALL_DIR" "$CONFIG_DIR" "$DATA_DIR" "$LOG_DIR"
}

# Detect and migrate old system
migrate_old_system() {
    OLD_CONFIG="/home/kiosk/.config/kiosk.json"
    if [ ! -f "/usr/bin/kiosk-webui" ] && [ ! -f "$OLD_CONFIG" ]; then
        log "No old kiosk-webui system detected. Skipping migration."
        return
    fi
    
    log "Detected old kiosk-webui system. Starting migration..."
    
    # Backup old config
    if [ -f "$OLD_CONFIG" ]; then
        BACKUP_FILE="$CONFIG_DIR/kiosk.json.backup.$(date +%s)"
        cp "$OLD_CONFIG" "$BACKUP_FILE"
        log "Backed up old config to $BACKUP_FILE"
        
        # Migrate using Node.js
        if [ -f "$INSTALL_DIR/modules/legacy-migrator/migrate.js" ]; then
            log "Running migration script..."
            KIOSK_USER="${KIOSK_USER:-kiosk}" node "$INSTALL_DIR/modules/legacy-migrator/migrate.js"
        else
            warn "Migration script not found. Manual migration required."
        fi
    fi
    
    # Stop old service
    if systemctl is-active --quiet kiosk-webui 2>/dev/null; then
        log "Stopping old kiosk-webui service..."
        systemctl stop kiosk-webui
    fi
    
    # Disable old service
    if systemctl is-enabled --quiet kiosk-webui 2>/dev/null; then
        log "Disabling old kiosk-webui service..."
        systemctl disable kiosk-webui
    fi
    
    # Remove old binary
    if [ -f "/usr/bin/kiosk-webui" ]; then
        rm -f "/usr/bin/kiosk-webui"
        log "Removed old kiosk-webui binary"
    fi
    
    log "Migration complete"
}

# Install application files
install_app() {
    log "Installing application files to $INSTALL_DIR..."
    
    # Download from GitHub (or use local source if available)
    if [ -d "$INSTALL_DIR/.git" ]; then
        log "Updating existing installation..."
        cd "$INSTALL_DIR" && git pull
    else
        # For now, assume files are already in place or copy from local
        if [ -d "/home/binarygeek119/kiosk-manager" ]; then
            log "Copying from local project directory..."
            # Copy the complete source tree, including dot-files, but never
            # copy a developer's node_modules or stale Next build output.
            rsync -a --delete --exclude='.git' --exclude='node_modules' --exclude='.next' \
                /home/binarygeek119/kiosk-manager/ "$INSTALL_DIR/"
        else
            error "No source files found. Please clone the repository manually."
            exit 1
        fi
    fi
    
    # Install dependencies
    log "Installing npm dependencies..."
    cd "$INSTALL_DIR" && npm ci
    
    # Build application
    log "Building application..."
    cd "$INSTALL_DIR" && npm run build
    
    # Set permissions
    chown -R root:root "$INSTALL_DIR"
    chmod -R 755 "$INSTALL_DIR"
    
    log "Application installed to $INSTALL_DIR"
}

# Create systemd service
create_systemd_service() {
    log "Creating systemd service..."

    AFTER_UNITS="network.target"
    if command -v docker &>/dev/null; then
        AFTER_UNITS="network.target docker.service"
    fi

    cat > "/etc/systemd/system/${SERVICE_NAME}.service" <<EOF
[Unit]
Description=Kiosk Manager
After=${AFTER_UNITS}

[Service]
Type=simple
# Runs as root (no User= directive)
WorkingDirectory=$INSTALL_DIR
Environment=NODE_ENV=production
Environment=PORT=8780
Environment=DISPLAY=:0
Environment=XAUTHORITY=/var/run/lightdm/root/:0
Environment=KIOSK_USER=kiosk
Environment=KIOSK_WEBUI_CONF=/etc/kiosk-webui.env
ExecStart=/usr/bin/npm start
ExecStartPost=/usr/bin/node $INSTALL_DIR/electron/launch-configured.js
ExecStartPost=/usr/bin/node $INSTALL_DIR/electron/start-plugins.js
Restart=always
RestartSec=10

# Logging
StandardOutput=append:$LOG_DIR/stdout.log
StandardError=append:$LOG_DIR/stderr.log

[Install]
WantedBy=multi-user.target
EOF
    
    systemctl daemon-reload
    systemctl enable "$SERVICE_NAME"
    log "Systemd service created and enabled"
}

# Create kiosk config if not exists
create_kiosk_config() {
    KIOSK_USER="${KIOSK_USER:-kiosk}"
    KIOSK_HOME="/home/$KIOSK_USER"
    KIOSK_CONFIG="$KIOSK_HOME/.config/kiosk.json"
    
    if [ ! -f "$KIOSK_CONFIG" ]; then
        log "Creating default kiosk configuration..."
        mkdir -p "$(dirname "$KIOSK_CONFIG")"
        cat > "$KIOSK_CONFIG" <<EOF
{
  "output_list": "auto",
  "mode": "auto",
  "screen_width": "1440",
  "screen_height": "900",
  "chrome_bin": "/usr/bin/google-chrome-stable",
  "startup_delay_sec": "60",
  "displays": [
    {"url": "http://127.0.0.1:9877", "rotation": "normal", "mode": ""},
    {"url": "http://127.0.0.1:9876", "rotation": "normal", "mode": ""}
  ]
}
EOF
        chown "$KIOSK_USER:$KIOSK_USER" "$KIOSK_CONFIG"
        log "Default kiosk config created"
    else
        log "Existing kiosk config found at $KIOSK_CONFIG"
    fi
}

# Start service
start_service() {
    log "Starting kiosk-manager service..."
    # Restart is required on upgrades; `start` leaves an existing Next.js
    # process serving the previous build and causes stale chunk 400 errors.
    systemctl restart "$SERVICE_NAME"
    sleep 3
    if systemctl is-active --quiet "$SERVICE_NAME"; then
        log "Service started successfully"
        log "Kiosk Manager is available at http://localhost:8780"
    else
        error "Service failed to start. Check logs: journalctl -u $SERVICE_NAME"
        exit 1
    fi
}

# Main installation flow
main() {
    log "Starting Kiosk Manager installation..."

    check_root
    check_os

    # Walkthrough: optional Docker installation
    INSTALL_DOCKER="${INSTALL_DOCKER:-}"
    if [ -z "$INSTALL_DOCKER" ]; then
        echo
        read -r -p "Do you want to install Docker for container management? [y/N] " reply
        case "$reply" in
            [Yy]*) INSTALL_DOCKER=1 ;;
            *) INSTALL_DOCKER=0 ;;
        esac
    fi
    if [ "$INSTALL_DOCKER" = "1" ]; then
        install_docker
    else
        warn "Skipping Docker installation. Docker features will be unavailable."
    fi

    install_nodejs
    create_directories
    install_app
    migrate_old_system
    create_kiosk_config
    create_systemd_service
    start_service
    
    log "Installation completed successfully!"
    log "Access the web UI at: http://$(hostname -I | awk '{print $1}'):8780"
}

main "$@"
