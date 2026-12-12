const { app, BrowserWindow, screen, powerSaveBlocker, globalShortcut, session } = require('electron');
const { execFileSync } = require('child_process');
app.commandLine.appendSwitch('no-sandbox');
const args = process.argv.slice(1);
const value = (name, fallback = '') => { const item = args.find(arg => arg.startsWith(`--${name}=`)); return item ? item.slice(name.length + 3) : fallback; };
const url = value('url', 'about:blank');
const screenName = value('screen', '');
const rotation = value('rotation', 'normal');
let windowRef; let retryTimer;
function displayFor(name) {
  const displays = screen.getAllDisplays(); const index = Number(name);
  if (Number.isInteger(index) && displays[index]) return displays[index];
  if (!name) return screen.getPrimaryDisplay();
  try { const names = execFileSync('xrandr', ['--query'], { encoding: 'utf8' }).split('\n').filter(line => / connected /.test(line)).map(line => line.trim().split(/\s+/)[0]); const found = names.indexOf(name); if (found >= 0 && displays[found]) return displays[found]; } catch (_) {}
  return displays[0] || screen.getPrimaryDisplay();
}
function retryLoad() { clearTimeout(retryTimer); retryTimer = setTimeout(() => windowRef && windowRef.loadURL(url), 2000); }
function createWindow() {
  if (screenName && ['normal', 'left', 'right', 'inverted'].includes(rotation)) {
    try { execFileSync('xrandr', ['--output', screenName, '--rotate', rotation], { stdio: 'ignore' }); } catch (_) {}
  }
  const display = displayFor(screenName);
  windowRef = new BrowserWindow({ x: display.bounds.x, y: display.bounds.y, width: display.bounds.width, height: display.bounds.height, fullscreen: true, kiosk: true, frame: false, resizable: false, movable: false, alwaysOnTop: true, autoHideMenuBar: true, backgroundColor: '#000000', show: false, webPreferences: { contextIsolation: true, nodeIntegration: false, sandbox: true } });
  windowRef.setMenu(null); windowRef.webContents.setWindowOpenHandler(() => ({ action: 'deny' }));
  windowRef.webContents.on('did-fail-load', retryLoad); windowRef.webContents.on('render-process-gone', retryLoad); windowRef.webContents.on('crashed', retryLoad);
  windowRef.webContents.on('dom-ready', () => { windowRef.webContents.insertCSS('*{cursor:none!important}*::-webkit-scrollbar{display:none!important}'); windowRef.show(); });
  windowRef.loadURL(url);
}
app.commandLine.appendSwitch('disable-features', 'Translate,AutofillServerCommunication'); app.commandLine.appendSwitch('disable-pinch');
app.whenReady().then(() => { powerSaveBlocker.start('prevent-display-sleep'); session.defaultSession.setPermissionRequestHandler((_w, _p, callback) => callback(false)); globalShortcut.register('c', () => app.quit()); createWindow(); });
app.on('window-all-closed', () => app.quit());
