const { app, BrowserWindow, screen, globalShortcut, session } = require('electron');
const { execFile } = require('child_process');

const arg = (name, fallback = '') => {
  const prefix = `--${name}=`;
  const value = process.argv.find(item => item.startsWith(prefix));
  return value ? value.slice(prefix.length) : fallback;
};

const targetURL = arg('url', 'about:blank');
const slot = Number(arg('slot', '1')) || 1;
const rotation = arg('rotation', 'normal').toLowerCase();
const outputName = arg('output', '');
const killKey = process.env.KIOSK_KILL_KEY || 'C';
let win;
let reloadTimer;

function isCrashPage(url) {
  return !url || url.startsWith('chrome-error://') || url.startsWith('devtools://devtools/bundled/');
}

function applyRotation() {
  const degrees = { right: 90, left: -90, inverted: 180 }[rotation];
  if (!degrees) return;
  const bounds = win.getContentBounds();
  const quarterTurn = Math.abs(degrees) === 90;
  const scale = quarterTurn ? Math.min(bounds.width / bounds.height, bounds.height / bounds.width) : 1;
  const zoomMultiplier = Number(process.env.KIOSK_BROWSER_ZOOM || '2');
  win.webContents.setZoomFactor(quarterTurn ? (1 / scale) * zoomMultiplier : 1);
  // The rotation comes from the screen configuration, never from the
  // screen-position setting. This keeps browser content oriented correctly
  // when the compositor does not expose a rotated Electron display bounds.
  win.webContents.executeJavaScript(`(() => {
    const root = document.documentElement;
    const body = document.body;
    if (!root || !body) return;
    root.style.cssText += 'position:fixed!important;inset:0!important;overflow:hidden!important;';
    body.style.cssText += 'width:100%!important;height:100%!important;margin:0!important;overflow:hidden!important;';
    root.style.transformOrigin = 'center center';
    root.style.transform = 'rotate(${degrees}deg) scale(${scale})';
  })()`, true).catch(() => {});
}

function createWindow() {
  const displays = screen.getAllDisplays();
  const labeled = displays.find(display => outputName && display.label === outputName);
  const target = labeled || displays[Math.max(0, Math.min(slot - 1, displays.length - 1))] || displays[0];
  win = new BrowserWindow({
    x: target.bounds.x,
    y: target.bounds.y,
    width: target.bounds.width,
    height: target.bounds.height,
    kiosk: true,
    fullscreen: true,
    frame: false,
    autoHideMenuBar: true,
    resizable: false,
    movable: false,
    webPreferences: {
      contextIsolation: true,
      sandbox: true,
      spellcheck: false
    }
  });
  win.setKiosk(true);
  win.setFullScreen(true);
  win.webContents.setWindowOpenHandler(() => ({ action: 'deny' }));
  win.webContents.on('render-process-gone', () => scheduleReload(true));
  win.webContents.on('did-fail-load', (_event, errorCode) => {
    if (errorCode !== -3) scheduleReload(true);
  });
  win.webContents.on('did-navigate', (_event, url) => {
    if (isCrashPage(url)) scheduleReload(true);
  });
  win.webContents.on('did-finish-load', applyRotation);
  win.loadURL(targetURL).catch(() => scheduleReload(true));
}

function scheduleReload(relaunch) {
  clearTimeout(reloadTimer);
  reloadTimer = setTimeout(() => {
    if (!win || win.isDestroyed()) return;
    if (relaunch) {
      win.loadURL(targetURL).catch(() => scheduleReload(true));
    } else {
      win.webContents.reloadIgnoringCache();
    }
  }, 1500);
}

app.commandLine.appendSwitch('disable-session-crashed-bubble');
app.commandLine.appendSwitch('disable-infobars');
app.commandLine.appendSwitch('noerrdialogs');
if (process.getuid && process.getuid() === 0) app.commandLine.appendSwitch('no-sandbox');

app.whenReady().then(() => {
  session.defaultSession.setPermissionRequestHandler((_webContents, _permission, callback) => callback(false));
  globalShortcut.register(killKey, () => {
    execFile('pkill', ['-f', 'kiosk-browser'], () => {});
  });
  createWindow();
});

app.on('window-all-closed', () => app.quit());
app.on('will-quit', () => {
  clearTimeout(reloadTimer);
  globalShortcut.unregisterAll();
});
