import { NextRequest, NextResponse } from 'next/server';
import db from '@/lib/db/client';

function idOf(params: { id: string }) {
  const id = Number(params.id);
  return Number.isInteger(id) && id > 0 ? id : null;
}

export async function GET(_request: NextRequest, { params }: { params: Promise<{ id: string }> }) {
  const id = idOf(await params);
  if (!id) return NextResponse.json({ error: 'Invalid file ID' }, { status: 400 });
  const file = db.prepare('SELECT id, name, content, created_at AS createdAt, updated_at AS updatedAt, auto_start AS autoStart FROM compose_files WHERE id = ?').get(id);
  return file ? NextResponse.json({ file }) : NextResponse.json({ error: 'Compose file not found' }, { status: 404 });
}

export async function PUT(request: NextRequest, { params }: { params: Promise<{ id: string }> }) {
  const id = idOf(await params);
  if (!id) return NextResponse.json({ error: 'Invalid file ID' }, { status: 400 });
  const body = await request.json();
  const name = typeof body.name === 'string' ? body.name.trim() : '';
  const content = typeof body.content === 'string' ? body.content.trim() : '';
  const autoStart = body.autoStart === false ? 0 : 1;
  if (!name || !content) return NextResponse.json({ error: 'Name and Compose content are required' }, { status: 400 });
  const result = db.prepare('UPDATE compose_files SET name = ?, content = ?, auto_start = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?').run(name, content, autoStart, id);
  return result.changes ? NextResponse.json({ success: true }) : NextResponse.json({ error: 'Compose file not found' }, { status: 404 });
}

export async function DELETE(_request: NextRequest, { params }: { params: Promise<{ id: string }> }) {
  const id = idOf(await params);
  if (!id) return NextResponse.json({ error: 'Invalid file ID' }, { status: 400 });
  const result = db.prepare('DELETE FROM compose_files WHERE id = ?').run(id);
  return result.changes ? NextResponse.json({ success: true }) : NextResponse.json({ error: 'Compose file not found' }, { status: 404 });
}
