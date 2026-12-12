const { spawn } = require('child_process');
const Database = require('better-sqlite3');
const fs = require('fs');
const path = require('path');

const db = new Database('/var/lib/kiosk-manager/data.db', { readonly: true });
const launcher = '/opt/kiosk-manager/bin/kiosk-browser';
const runtime = '/var/lib/kiosk-manager/browser';
fs.mkdirSync(runtime, { recursive: true, mode: 0o700 });

// Give LightDM/X11 a moment to finish creating the physical outputs at boot.
setTimeout(() => {
  const rows = db.prepare(`
    SELECT s.name AS screen, s.rotation, d.url
    FROM displays d JOIN screens s ON s.slot = d.screen_slot
    WHERE d.enabled = 1 AND s.enabled = 1 AND ((d.mode = 'browser' AND trim(d.url) <> '') OR d.mode = 'screenstage')
    ORDER BY s.slot
  `).all();
  for (const row of rows) {
    const fileId = encodeURIComponent(row.screen);
    const pidFile = path.join(runtime, `${fileId}.pid`);
    try { const oldPid = Number(fs.readFileSync(pidFile, 'utf8')); if (oldPid) process.kill(oldPid, 'SIGTERM'); } catch (_) {}
    const targetUrl = row.url || 'http://127.0.0.1:9890';
    const child = spawn(launcher, [`--screen=${row.screen}`, `--rotation=${row.rotation || 'normal'}`, `--url=${/^https?:\/\//i.test(targetUrl) ? targetUrl : `http://${targetUrl}`}`], {
      detached: true, stdio: 'ignore', env: { ...process.env, DISPLAY: process.env.DISPLAY || ':0', XAUTHORITY: process.env.XAUTHORITY || '/var/run/lightdm/root/:0', ELECTRON_DISABLE_SANDBOX: '1' }
    });
    child.unref();
    fs.writeFileSync(pidFile, String(child.pid), { mode: 0o600 });
  }
  db.close();
}, 5000);
