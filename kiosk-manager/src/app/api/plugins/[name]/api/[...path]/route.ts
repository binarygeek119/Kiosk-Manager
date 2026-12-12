import { NextRequest, NextResponse } from 'next/server';
import fs from 'fs/promises';
import path from 'path';
import { PLUGIN_DIR } from '@/lib/plugins/manager';

export async function GET(_request: NextRequest, { params }: { params: Promise<{ name: string; path: string[] }> }) {
  const { name, path: segments } = await params;
  if (!/^[a-zA-Z0-9_-]+$/.test(name)) return NextResponse.json({ error: 'Invalid plugin name' }, { status: 400 });
  try {
    const manifest = JSON.parse(await fs.readFile(path.join(PLUGIN_DIR, name, 'manifest.json'), 'utf8'));
    const entry = manifest.entry || 'index.js';
    if (entry.includes('..') || entry.startsWith('/')) throw new Error('Invalid entry');
    const modulePath = path.join(PLUGIN_DIR, name, entry);
    delete require.cache[require.resolve(modulePath)];
    const plugin = require(modulePath);
    const operation = segments?.join('/') || 'info';
    if (typeof plugin.api === 'function') return NextResponse.json(await plugin.api(operation));
    if (typeof plugin.getInfo === 'function' && operation === 'info') return NextResponse.json(await plugin.getInfo());
    return NextResponse.json({ error: 'Plugin API operation not found' }, { status: 404 });
  } catch (error) {
    console.error(`Plugin API failed for ${name}:`, error);
    return NextResponse.json({ error: 'Plugin API unavailable' }, { status: 500 });
  }
}
