import { NextRequest, NextResponse } from 'next/server';
import { execFile } from 'child_process';
import { promisify } from 'util';
import fs from 'fs/promises';
import path from 'path';
import db from '@/lib/db/client';
import { PLUGIN_DIR, reloadPlugin } from '@/lib/plugins/manager';
const execFileAsync = promisify(execFile);

export async function POST(request: NextRequest) {
  let temporary = '';
  try {
    const body = await request.json(); const name = typeof body.name === 'string' ? body.name.trim() : ''; const downloadUrl = typeof body.downloadUrl === 'string' ? body.downloadUrl : ''; const repository = typeof body.repository === 'string' ? body.repository : '';
    if (!/^[a-zA-Z0-9_-]+$/.test(name) || !/^https?:\/\//i.test(downloadUrl)) return NextResponse.json({ error: 'Plugin name and download URL are required' }, { status: 400 });
    const response = await fetch(downloadUrl); if (!response.ok) throw new Error(`Download failed (${response.status})`);
    temporary = `/tmp/kiosk-plugin-${Date.now()}.tar.gz`; await fs.writeFile(temporary, Buffer.from(await response.arrayBuffer()));
    const target = path.join(PLUGIN_DIR, name); await fs.rm(target, { recursive: true, force: true }); await fs.mkdir(target, { recursive: true, mode: 0o750 });
    await execFileAsync('tar', ['-xzf', temporary, '-C', target, '--strip-components=1']);
    const manifest = JSON.parse(await fs.readFile(path.join(target, 'manifest.json'), 'utf8'));
    if (manifest.name !== name || !manifest.version) throw new Error('Plugin manifest name/version is invalid');
    if (manifest.dependencies) await execFileAsync('npm', ['install', '--omit=dev'], { cwd: target, timeout: 600000 });
    db.prepare(`INSERT INTO plugins (name, version, repository, manifest_json) VALUES (?, ?, ?, ?) ON CONFLICT(name) DO UPDATE SET version=excluded.version, repository=excluded.repository, manifest_json=excluded.manifest_json, enabled=1, updated_at=CURRENT_TIMESTAMP`).run(name, manifest.version, repository, JSON.stringify(manifest));
    await reloadPlugin(name);
    return NextResponse.json({ success: true, plugin: manifest });
  } catch (error: any) { return NextResponse.json({ error: error?.stderr || error?.message || 'Plugin installation failed' }, { status: 500 }); }
  finally { if (temporary) await fs.rm(temporary, { force: true }).catch(() => undefined); }
}
