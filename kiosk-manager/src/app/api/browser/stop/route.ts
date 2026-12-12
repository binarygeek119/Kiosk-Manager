import { NextRequest, NextResponse } from 'next/server';
import { readFile, unlink } from 'fs/promises';
import path from 'path';
const runtime = '/var/lib/kiosk-manager/browser';
export async function POST(request: NextRequest) { const { screen } = await request.json(); if (typeof screen !== 'string' || !screen || /[\\/\0]/.test(screen)) return NextResponse.json({ error: 'Invalid screen' }, { status: 400 }); const file = path.join(runtime, `${encodeURIComponent(screen)}.pid`); const pid = Number((await readFile(file, 'utf8').catch(() => '0')).trim()); if (pid) try { process.kill(pid, 'SIGTERM'); } catch (_) {} await unlink(file).catch(() => undefined); return NextResponse.json({ success: true }); }
