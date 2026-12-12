import { NextRequest, NextResponse } from 'next/server';
import db from '@/lib/db/client';
import fs from 'fs/promises';
import path from 'path';
import { PLUGIN_DIR, unloadPlugin } from '@/lib/plugins/manager';

export async function DELETE(_request: NextRequest, { params }: { params: Promise<{ name: string }> }) {
  const { name } = await params;
  if (!/^[a-zA-Z0-9_-]+$/.test(name)) return NextResponse.json({ error: 'Invalid plugin name' }, { status: 400 });
  await unloadPlugin(name).catch(() => undefined);
  await fs.rm(path.join(PLUGIN_DIR, name), { recursive: true, force: true });
  db.prepare('DELETE FROM plugins WHERE name = ?').run(name);
  return NextResponse.json({ success: true });
}

export async function PATCH(request: NextRequest, { params }: { params: Promise<{ name: string }> }) {
  const { name } = await params; const { enabled } = await request.json();
  db.prepare('UPDATE plugins SET enabled = ?, updated_at = CURRENT_TIMESTAMP WHERE name = ?').run(enabled ? 1 : 0, name);
  return NextResponse.json({ success: true });
}
