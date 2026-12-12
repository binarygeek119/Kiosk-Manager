import { NextRequest, NextResponse } from 'next/server';
import { spawn } from 'child_process';
import { execFile } from 'child_process';
import { promisify } from 'util';
import { mkdir, readFile, writeFile } from 'fs/promises';
import path from 'path';
const runtime = '/var/lib/kiosk-manager/browser'; const launcher = '/opt/kiosk-manager/bin/kiosk-browser';
const execFileAsync = promisify(execFile);
const safe = (v: unknown) => typeof v === 'string' && v.length > 0 && v.length <= 120 && !/[\\/\0]/.test(v) ? v : null;
export async function POST(request: NextRequest) {
  try {
    const body = await request.json(); const id = safe(body.screen || body.screenId); let url = typeof body.url === 'string' ? body.url.trim() : '';
    const rotation = ['normal', 'left', 'right', 'inverted'].includes(body.rotation) ? body.rotation : 'normal';
    if (url && !/^[a-z][a-z0-9+.-]*:\/\//i.test(url)) url = `http://${url}`;
    if (!id || !/^https?:\/\//i.test(url)) return NextResponse.json({ error: 'A valid screen and http(s) URL are required' }, { status: 400 });
    const fileId = encodeURIComponent(id); await mkdir(runtime, { recursive: true, mode: 0o700 }); const oldPid = Number((await readFile(path.join(runtime, `${fileId}.pid`), 'utf8').catch(() => '0')).trim());
    if (oldPid) try { process.kill(oldPid, 'SIGTERM'); } catch (_) {}
    try { await execFileAsync('xrandr', ['--output', id, '--rotate', rotation], { env: { ...process.env, DISPLAY: process.env.DISPLAY || ':0', XAUTHORITY: process.env.XAUTHORITY || '/var/run/lightdm/root/:0' } }); }
    catch (error) { console.error(`Failed to rotate display ${id} to ${rotation}:`, error); }
    const child = spawn(launcher, [`--screen=${id}`, `--rotation=${rotation}`, `--url=${url}`], { detached: true, stdio: 'ignore', env: { ...process.env, DISPLAY: process.env.DISPLAY || ':0', ELECTRON_DISABLE_SANDBOX: '1' } }); child.unref();
    await writeFile(path.join(runtime, `${fileId}.pid`), String(child.pid), { mode: 0o600 }); await writeFile(path.join(runtime, `${fileId}.url`), url, { mode: 0o600 });
    return NextResponse.json({ success: true, screen: id, pid: child.pid, url });
  } catch (error) { console.error('Failed to launch kiosk browser:', error); return NextResponse.json({ error: 'Failed to launch kiosk browser' }, { status: 500 }); }
}
