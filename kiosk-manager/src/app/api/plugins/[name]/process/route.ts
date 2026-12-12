import { NextRequest, NextResponse } from 'next/server';
import { spawn } from 'child_process';
import { readFile, mkdir, unlink, writeFile } from 'fs/promises';
import path from 'path';
import { PLUGIN_DIR } from '@/lib/plugins/manager';
const state = '/var/lib/kiosk-manager/plugin-processes';
export async function POST(request: NextRequest, { params }: { params: Promise<{ name: string }> }) {
  const { name } = await params; const { action } = await request.json();
  if (!/^[a-zA-Z0-9_-]+$/.test(name) || !['start', 'stop', 'restart'].includes(action)) return NextResponse.json({ error: 'Invalid plugin or action' }, { status: 400 });
  const directory = path.join(PLUGIN_DIR, name); const manifest = JSON.parse(await readFile(path.join(directory, 'manifest.json'), 'utf8'));
  if (manifest.runtime !== 'process') return NextResponse.json({ error: 'Plugin is not a managed process' }, { status: 400 });
  await mkdir(state, { recursive: true, mode: 0o700 }); const pidFile = path.join(state, `${name}.pid`); const oldPid = Number((await readFile(pidFile, 'utf8').catch(() => '0')).trim());
  if (action !== 'start' || action === 'restart') { if (oldPid) try { process.kill(oldPid, 'SIGTERM'); } catch (_) {} await unlink(pidFile).catch(() => undefined); }
  if (action === 'stop') return NextResponse.json({ success: true, action });
  const child = spawn(process.execPath, [path.join(directory, manifest.entry || 'index.js')], { cwd: directory, detached: true, stdio: 'ignore', env: { ...process.env, PORT: String(manifest.port || 9890), NODE_ENV: 'production' } }); child.unref(); await writeFile(pidFile, String(child.pid), { mode: 0o600 });
  return NextResponse.json({ success: true, action, pid: child.pid });
}
