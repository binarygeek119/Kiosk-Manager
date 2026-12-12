import { NextRequest, NextResponse } from 'next/server';
import db from '@/lib/db/client';
export async function GET() { return NextResponse.json({ repositories: db.prepare('SELECT id, name, url, enabled FROM plugin_repositories ORDER BY name').all() }); }
export async function DELETE(request: NextRequest) { const { id } = await request.json(); db.prepare('DELETE FROM plugin_repositories WHERE id = ?').run(Number(id)); return NextResponse.json({ success: true }); }
