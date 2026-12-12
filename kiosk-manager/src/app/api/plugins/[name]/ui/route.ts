import { NextRequest, NextResponse } from 'next/server';
import fs from 'fs/promises';
import path from 'path';
import { PLUGIN_DIR } from '@/lib/plugins/manager';

export async function GET(request: NextRequest, { params }: { params: Promise<{ name: string }> }) {
  const { name } = await params;
  if (!/^[a-zA-Z0-9_-]+$/.test(name)) return new NextResponse('Invalid plugin name', { status: 400 });
  try {
    const manifest = JSON.parse(await fs.readFile(path.join(PLUGIN_DIR, name, 'manifest.json'), 'utf8'));
    if (manifest.runtime === 'process') return NextResponse.redirect(new URL(`/api/plugins/${name}/proxy/`, request.url));
    const entry = typeof manifest.ui?.entry === 'string' ? manifest.ui.entry : 'ui/index.html';
    if (entry.includes('..') || entry.startsWith('/')) return new NextResponse('Invalid plugin UI path', { status: 400 });
    const file = path.join(PLUGIN_DIR, name, entry);
    const content = await fs.readFile(file);
    const extension = path.extname(file).toLowerCase();
    const type = extension === '.html' ? 'text/html' : extension === '.css' ? 'text/css' : 'text/plain';
    return new NextResponse(content, { headers: { 'Content-Type': `${type}; charset=utf-8`, 'Cache-Control': 'no-store' } });
  } catch { return new NextResponse('Plugin UI not found', { status: 404 }); }
}
