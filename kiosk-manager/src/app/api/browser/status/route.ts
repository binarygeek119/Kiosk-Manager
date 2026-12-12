import { NextResponse } from 'next/server';
import { readdir, readFile } from 'fs/promises';
import path from 'path';
const runtime = '/var/lib/kiosk-manager/browser';
export async function GET() { const files = await readdir(runtime).catch(() => [] as string[]); const browsers = []; for (const file of files.filter(name => name.endsWith('.pid'))) { const screen = file.slice(0, -4); const pid = Number((await readFile(path.join(runtime, file), 'utf8').catch(() => '0')).trim()); let running = false; try { if (pid) { process.kill(pid, 0); running = true; } } catch (_) {} browsers.push({ screen, pid, running, url: (await readFile(path.join(runtime, `${screen}.url`), 'utf8').catch(() => '')).trim() }); } return NextResponse.json({ browsers }); }
