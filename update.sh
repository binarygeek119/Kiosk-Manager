#!/bin/bash
# Kiosk Manager Update Script
# Updates the kiosk-manager application and its modules

set -euo pipefail

# Configuration
INSTALL_DIR="/opt/kiosk-manager"
CONFIG_DIR="/etc/kiosk-manager"
DATA_DIR="/var/lib/kiosk-manager"
LOG_DIR="/var/log/kiosk-manager"
SERVICE_NAME="kiosk-manager"
GITHUB_REPO="https://github.com/binarygeek119/ubuntudisplayos"
GITHUB_API="https://api.github.com/repos/binarygeek119/ubuntudisplayos"
VERSION_FILE="$INSTALL_DIR/package.json"
BACKUP_DIR="/tmp/kiosk-manager-backup-$(date +%s)"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

log() {
    echo -e "${GREEN}[$(date '+%Y-%m-%d %H:%M:%S')]${NC} $1"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1" >&2
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

# Check if running as root
check_root() {
    if [ "$EUID" -ne 0 ]; then
        error "This script must be run as root. Use 'sudo' or run as root user."
        exit 1
    fi
}

# Get current installed version
get_current_version() {
    if [ -f "$VERSION_FILE" ]; then
        grep -o '"version": "[^"]*"' "$VERSION_FILE" | cut -d'"' -f4
    else
        echo "unknown"
    fi
}

# Check for available updates
check_updates() {
    log "Checking for updates..."
    
    CURRENT_VERSION=$(get_current_version)
    info "Current version: $CURRENT_VERSION"
    
    # Fetch latest release from GitHub
    LATEST_RELEASE=$(curl -s "$GITHUB_API/releases/latest" 2>/dev/null || echo "{}")
    LATEST_VERSION=$(echo "$LATEST_RELEASE" | grep -o '"tag_name": "[^"]*"' | cut -d'"' -f4)
    
    if [ -z "$LATEST_VERSION" ]; then
        warn "Could not fetch latest version from GitHub. Checking main branch..."
        LATEST_VERSION=$(curl -s "$GITHUB_API/commits/main" 2>/dev/null | grep -o '"sha": "[^"]*"' | head -1 | cut -d'"' -f4 | cut -c1-7)
        if [ -z "$LATEST_VERSION" ]; then
            warn "Could not connect to GitHub. Proceeding with local update."
            return 0
        fi
    fi
    
    info "Latest version: $LATEST_VERSION"
    
    if [ "$CURRENT_VERSION" == "$LATEST_VERSION" ]; then
        log "Already up to date!"
        return 1
    else
        log "Update available: $CURRENT_VERSION → $LATEST_VERSION"
        return 0
    fi
}

# Backup current installation
backup_current() {
    log "Backing up current installation to $BACKUP_DIR..."
    mkdir -p "$BACKUP_DIR"
    cp -r "$INSTALL_DIR" "$BACKUP_DIR/"
    if [ -f "$CONFIG_DIR/kiosk.json" ]; then
        cp "$CONFIG_DIR/kiosk.json" "$BACKUP_DIR/"
    fi
    log "Backup complete"
}

# Download and apply update
apply_update() {
    log "Applying update..."
    
    # Download latest release
    LATEST_RELEASE_URL="$GITHUB_API/releases/latest"
    DOWNLOAD_URL=$(curl -s "$LATEST_RELEASE_URL" 2>/dev/null | grep -o '"browser_download_url": "[^"]*\.tar\.gz"' | cut -d'"' -f4)
    
    if [ -z "$DOWNLOAD_URL" ]; then
        # Fallback: clone from main branch
        warn "No release asset found. Cloning from main branch..."
        TEMP_DIR=$(mktemp -d)
        git clone "$GITHUB_REPO" "$TEMP_DIR/kiosk-manager" 2>&1 | tail -3
        SOURCE_DIR="$TEMP_DIR/kiosk-manager"
    else
        log "Downloading update from: $DOWNLOAD_URL"
        TEMP_DIR=$(mktemp -d)
        curl -L "$DOWNLOAD_URL" -o "$TEMP_DIR/update.tar.gz"
        tar -xzf "$TEMP_DIR/update.tar.gz" -C "$TEMP_DIR"
        SOURCE_DIR="$TEMP_DIR"
    fi
    
    if [ ! -d "$SOURCE_DIR" ]; then
        error "Update source not found"
        exit 1
    fi
    
    # Stop service
    log "Stopping kiosk-manager service..."
    systemctl stop "$SERVICE_NAME" || true
    
    # Copy new files (preserve config and data)
    log "Copying updated files..."
    rsync -av --delete --exclude='.git' --exclude='node_modules' --exclude='.next' \
        --exclude='data' --exclude='config' \
        "$SOURCE_DIR/" "$INSTALL_DIR/"
    
    # Update dependencies
    log "Updating npm dependencies..."
    cd "$INSTALL_DIR" && npm ci
    
    # Rebuild application
    log "Rebuilding application..."
    cd "$INSTALL_DIR" && npm run build
    
    # Cleanup
    rm -rf "$TEMP_DIR"
    
    log "Update applied successfully"
}

# Restart service
restart_service() {
    log "Restarting kiosk-manager service..."
    systemctl restart "$SERVICE_NAME"
    sleep 3
    
    if systemctl is-active --quiet "$SERVICE_NAME"; then
        log "Service restarted successfully"
    else
        error "Service failed to restart. Check logs: journalctl -u $SERVICE_NAME"
        warn "Attempting rollback..."
        rollback
        exit 1
    fi
}

# Rollback to previous version
rollback() {
    if [ -d "$BACKUP_DIR" ]; then
        warn "Rolling back to previous version..."
        systemctl stop "$SERVICE_NAME" || true
        rm -rf "$INSTALL_DIR"
        cp -r "$BACKUP_DIR/kiosk-manager" "$INSTALL_DIR"
        if [ -f "$BACKUP_DIR/kiosk.json" ]; then
            cp "$BACKUP_DIR/kiosk.json" "$CONFIG_DIR/"
        fi
        systemctl start "$SERVICE_NAME"
        warn "Rollback complete"
    else
        error "No backup found. Manual recovery required."
    fi
}

# Update individual module
update_module() {
    MODULE_NAME="$1"
    MODULE_VERSION="$2"
    
    log "Updating module: $MODULE_NAME to $MODULE_VERSION"
    
    # Download module from GitHub Releases
    MODULE_URL="https://github.com/binarygeek119/ubuntudisplayos/releases/download/module-$MODULE_NAME-v$MODULE_VERSION/$MODULE_NAME.tar.gz"
    TEMP_DIR=$(mktemp -d)
    
    log "Downloading module from: $MODULE_URL"
    if curl -L "$MODULE_URL" -o "$TEMP_DIR/$MODULE_NAME.tar.gz" 2>/dev/null; then
        # Extract module
        mkdir -p "$INSTALL_DIR/modules/$MODULE_NAME"
        tar -xzf "$TEMP_DIR/$MODULE_NAME.tar.gz" -C "$INSTALL_DIR/modules/$MODULE_NAME"
        
        # Trigger hot reload via API
        curl -X POST "http://localhost:8780/api/modules/$MODULE_NAME/reload" 2>/dev/null || true
        
        log "Module $MODULE_NAME updated to $MODULE_VERSION"
    else
        warn "Could not download module. Check if the release exists."
    fi
    
    rm -rf "$TEMP_DIR"
}

# Check module updates
check_module_updates() {
    log "Checking module updates..."
    
    # Fetch module list from GitHub
    MODULES=$(curl -s "$GITHUB_API/releases" 2>/dev/null | grep -o '"name": "module-[^"]*"' | sed 's/"name": "module-//' | sed 's/"$//')
    
    if [ -z "$MODULES" ]; then
        warn "No modules found or could not fetch from GitHub"
        return
    fi
    
    for module in $MODULES; do
        info "Module available: $module"
    done
}

# Main update flow
main() {
    check_root
    
    case "${1:-}" in
        --check)
            check_updates
            check_module_updates
            ;;
        --module)
            if [ -z "${2:-}" ] || [ -z "${3:-}" ]; then
                error "Usage: $0 --module <name> <version>"
                exit 1
            fi
            update_module "$2" "$3"
            ;;
        --rollback)
            rollback
            ;;
        --modules)
            check_module_updates
            ;;
        --help|-h)
            echo "Kiosk Manager Update Script"
            echo ""
            echo "Usage: $0 [options]"
            echo ""
            echo "Options:"
            echo "  --check          Check for available updates (core + modules)"
            echo "  --update         Apply available updates"
            echo "  --module NAME VER Update specific module to version"
            echo "  --modules        List available modules"
            echo "  --rollback       Rollback to previous version"
            echo "  --help           Show this help message"
            echo ""
            echo "Examples:"
            echo "  $0 --check                    # Check for updates"
            echo "  $0 --update                   # Update core + all modules"
            echo "  $0 --module docker-manager 2.0.0  # Update specific module"
            echo "  $0 --rollback                 # Rollback last update"
            ;;
        *)
            # Default: check and apply updates
            if check_updates; then
                read -p "Apply update? (y/N) " -n 1 -r
                echo
                if [[ $REPLY =~ ^[Yy]$ ]]; then
                    backup_current
                    apply_update
                    restart_service
                    log "Update completed! Current version: $(get_current_version)"
                else
                    log "Update cancelled"
                fi
            fi
            ;;
    esac
}

main "$@"
