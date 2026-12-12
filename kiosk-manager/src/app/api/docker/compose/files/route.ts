import { NextRequest, NextResponse } from 'next/server';
import db from '@/lib/db/client';

export async function GET() {
  const files = db.prepare('SELECT id, name, created_at AS createdAt, updated_at AS updatedAt, auto_start AS autoStart FROM compose_files ORDER BY name COLLATE NOCASE').all();
  return NextResponse.json({ files });
}

export async function POST(request: NextRequest) {
  try {
    const body = await request.json();
    const name = typeof body.name === 'string' ? body.name.trim() : '';
    const content = typeof body.content === 'string' ? body.content.trim() : '';
    const autoStart = body.autoStart === false ? 0 : 1;
    if (!name || !content) return NextResponse.json({ error: 'Name and Compose content are required' }, { status: 400 });
    if (name.length > 120) return NextResponse.json({ error: 'Name is limited to 120 characters' }, { status: 400 });
    if (content.length > 512 * 1024) return NextResponse.json({ error: 'Compose file is limited to 512 KB' }, { status: 413 });
    const result = db.prepare('INSERT INTO compose_files (name, content, auto_start) VALUES (?, ?, ?)').run(name, content, autoStart);
    return NextResponse.json({ success: true, id: result.lastInsertRowid });
  } catch (error) {
    console.error('Failed to save Compose file:', error);
    return NextResponse.json({ error: 'Failed to save Compose file' }, { status: 500 });
  }
}
