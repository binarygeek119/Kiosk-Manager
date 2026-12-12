# Kiosk Manager

**Kiosk Manager** is a web-based management interface for **Ubuntu Display OS** multi-display kiosk systems. It provides a modern dashboard for configuring displays, managing Docker containers, installing plugins, and controlling the system.

Repository: [github.com/binarygeek119/Kiosk-Manager](https://github.com/binarygeek119/Kiosk-Manager)

Plugins repository: [github.com/binarygeek119/Kiosk-Manager-Plugins](https://github.com/binarygeek119/Kiosk-Manager-Plugins)

**Discord:** https://discord.gg/AEhVjqX4Af — community and kiosk discussion.

> Built purely with AI assistance.

## Features

### Display Management
- **Multi-display detection** via xrandr
- **Screen configuration** with resolution selection, rotation, and positioning
- **Position-based layout** (Center, Left 1, Left 2, Right 1, Right 2, etc.)
- **Display assignment** - assign URLs and applications to each screen
- **Browser management** - launch Electron-based kiosk browsers per display
- **Auto-start browsers** on system boot

### Docker Management
- **Container overview** with status, ports, and images
- **Container controls** - start, stop, restart, remove
- **Image updates** - pull latest images per container
- **Docker Compose support** - deploy custom compose files
- **Multi-file management** - save and manage multiple compose files
- **Auto-start configuration** - set restart policies

### Plugin System
- **Plugin Store** - browse and install plugins from repositories
- **Custom repositories** - add your own plugin sources
- **Plugin management** - enable/disable, update, uninstall
- **Native plugins** - run as separate processes
- **Plugin-provided UI and API** - plugins can add their own pages and endpoints
- **Hot reload** - plugins load/unload without app restart
- **Plugin databases** - each plugin gets its own SQLite database
- **ScreenStage 2** - Native media poster display plugin (Jellyfin integration)

### System Controls
- **System information** display
- **Power controls** - restart, shutdown
- **Update management** - Ubuntu packages, Kiosk Manager, plugins
- **Dark theme** throughout the interface

## Requirements

- Ubuntu 24.04.4 LTS or Fedora Server/Desktop with root/sudo
- At least one physical display
- Network access for installation

## One-Line Install

Copy and paste this command to install Kiosk Manager automatically:

```bash
curl -fsSL https://github.com/binarygeek119/Kiosk-Manager/raw/refs/heads/main/install.sh | sudo bash
```

Uninstall:

```bash
curl -fsSL https://github.com/binarygeek119/Kiosk-Manager/raw/refs/heads/main/uninstall-kiosk.sh | sudo bash
```

The installer includes a bundled Electron/Chromium kiosk browser, so Google Chrome or Chromium does not need to be installed separately. The browser runtime is downloaded for the host architecture and launched only for screens added on the **Screens** page. To install server-only mode without the browser runtime, set `KIOSK_BROWSER_SKIP_DOWNLOAD=1` before running the installer.

## Quick Install

On the Ubuntu machine:

```bash
git clone https://github.com/binarygeek119/Kiosk-Manager.git
cd Kiosk-Manager
chmod +x install.sh
sudo ./install.sh
```

The installer will:
1. Install minimal dependencies (xrandr, curl)
2. Download the Kiosk Manager Go binary
3. Create required directories
4. Set up systemd service for auto-start

After installation, access the web UI at:

```text
http://your-server-ip:8780
```

## Configuration

### First Run
1. Navigate to the web UI
2. Complete the initial setup (create admin credentials)
3. Log in with your credentials
4. Configure your displays, Docker, and plugins

### Display Configuration
1. Go to **Screens** page
2. Detect connected displays
3. Set resolution, rotation, and position for each screen
4. Go to **Displays** page
5. Assign URLs or applications to each screen
6. Launch browsers or configure ScreenStage

### Docker Configuration
1. Go to **Docker** page
2. View running containers
3. Use **Deploy Docker Compose** to add new services
4. Save multiple compose files for reuse
5. Set auto-start policies

### Plugin Configuration
1. Go to **Plugin Store** to browse available plugins
2. Add custom repositories if needed
3. Install plugins with one click
4. Go to **Plugins** to manage installed plugins
5. Access plugin settings and UI

## ScreenStage 2 Plugin

**ScreenStage 2** is a native plugin for displaying media posters from Jellyfin:

- **Auto-rotating posters** through your Jellyfin library
- **Separate libraries** for movies and 3D movies
- **Playback status** with progress bar (start/current/end times)
- **Movie metadata** (actors, studio, rating, tagline)
- **Kiosk mode** fullscreen display
- **Synced content** across all screens (no duplicates)
- **Offline capability** - syncs posters and metadata locally

### Setup ScreenStage 2
1. Install from Plugin Store or manually
2. Go to **Plugins** → **ScreenStage 2** → **Settings**
3. Configure Jellyfin server URL, API key, and user
4. Select movie and 3D movie libraries
5. Click **Sync Posters and Metadata**
6. Assign screens in **Displays** page (Mode: ScreenStage)

## Web UI Pages

| Page | Description |
|------|-------------|
| **Home** | Dashboard overview |
| **Screens** | Configure physical displays |
| **Docker** | Manage containers and compose files |
| **Displays** | Assign content to screens |
| **Plugins** | Manage installed plugins |
| **Store** | Browse and install plugins |
| **Updates** | Check and install updates |
| **System** | System information and controls |
| **About** | System information |

## API Endpoints

### Core
- `GET /api/auth/check` - Check if auth is configured
- `POST /api/auth/login` - Login
- `POST /api/auth/setup` - Initial setup
- `GET /api/auth/session` - Validate session

### Displays & Screens
- `GET /api/screens` - List configured screens
- `POST /api/screens` - Save screen configuration
- `GET /api/outputs` - Detect connected displays
- `GET /api/displays` - List display assignments
- `POST /api/displays` - Save display assignments

### Docker
- `GET /api/docker/containers` - List containers
- `POST /api/docker/containers` - Container actions
- `POST /api/docker/pull` - Pull latest image
- `POST /api/docker/compose` - Deploy compose file
- `GET /api/docker/compose/files` - List saved compose files

### Browser
- `POST /api/browser/launch` - Launch kiosk browser
- `POST /api/browser/stop` - Stop browser
- `GET /api/browser/status` - Browser status

### Plugins
- `GET /api/plugins` - List installed plugins
- `POST /api/plugins` - Add repository
- `DELETE /api/plugins/:name` - Uninstall plugin
- `GET /api/store` - Browse available plugins
- `POST /api/store/install` - Install plugin

### Updates
- `GET /api/updates/check` - Check for updates
- `POST /api/updates/install` - Install updates

## Directory Structure

```
/opt/kiosk-manager/          # Application installation
/var/lib/kiosk-manager/     # Data and databases
  ├── data.db               # Main database
  ├── plugins/              # Plugin storage
  └── browser/              # Browser runtime files
/etc/kiosk-manager/         # Configuration files
/var/log/kiosk-manager/     # Application logs
```

## Troubleshooting

### Display not detected
- Ensure `DISPLAY=:0` and `XAUTHORITY=/var/run/lightdm/root/:0` are set
- Check xrandr: `sudo env DISPLAY=:0 XAUTHORITY=/var/run/lightdm/root/:0 xrandr --query`

### Docker permission denied
- The app runs as root, so Docker should work
- Check: `sudo /snap/bin/docker ps`

### Browser not launching
- Check service logs: `sudo journalctl -u kiosk-manager -f`
- Verify Electron is installed: `ls /opt/kiosk-manager/node_modules/.bin/electron`

### Plugin not loading
- Check plugin directory: `ls /var/lib/kiosk-manager/plugins/`
- View plugin logs in journalctl
- Verify manifest.json is valid

## Support

- **Discord:** https://discord.gg/AEhVjqX4Af
- **GitHub Issues:** https://github.com/binarygeek119/Kiosk-Manager/issues

## License

MIT License - see LICENSE file for details
