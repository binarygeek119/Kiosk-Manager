const fs = require('fs');
const path = require('path');
const { spawn } = require('child_process');

const root = '/var/lib/kiosk-manager/plugins';
const state = '/var/lib/kiosk-manager/plugin-processes';
fs.mkdirSync(state, { recursive: true, mode: 0o700 });
if (!fs.existsSync(root)) process.exit(0);

for (const name of fs.readdirSync(root)) {
  const directory = path.join(root, name);
  const manifestPath = path.join(directory, 'manifest.json');
  if (!fs.statSync(directory).isDirectory()) continue;
  try {
    const manifest = JSON.parse(fs.readFileSync(manifestPath, 'utf8'));
    if (manifest.runtime !== 'process' || manifest.enabled === false) continue;
    const entry = manifest.entry || 'index.js';
    const port = String(manifest.port || 9890);
    const pidPath = path.join(state, `${name}.pid`);
    try { const oldPid = Number(fs.readFileSync(pidPath, 'utf8')); if (oldPid) process.kill(oldPid, 'SIGTERM'); } catch (_) {}
    const child = spawn(process.execPath, [path.join(directory, entry)], {
      cwd: directory, detached: true, stdio: 'ignore',
      env: { ...process.env, PORT: port, SCREENSTAGE_PLUGIN_DATA: path.join(directory, 'config'), NODE_ENV: 'production' }
    });
    child.unref();
    fs.writeFileSync(pidPath, String(child.pid), { mode: 0o600 });
    console.log(`Started plugin ${name} on port ${port} (pid ${child.pid})`);
  } catch (error) { console.error(`Failed to start plugin ${name}:`, error); }
}
