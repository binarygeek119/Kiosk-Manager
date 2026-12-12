import { NextRequest, NextResponse } from 'next/server';
import db from '@/lib/db/client';
import { installedPlugins } from '@/lib/plugins/manager';

export async function GET() { return NextResponse.json({ plugins: installedPlugins() }); }

export async function POST(request: NextRequest) {
  const body = await request.json();
  const name = typeof body.name === 'string' ? body.name.trim() : '';
  const url = typeof body.url === 'string' ? body.url.trim() : '';
  if (!name || !/^https?:\/\//i.test(url)) return NextResponse.json({ error: 'Name and repository URL are required' }, { status: 400 });
  try { db.prepare('INSERT INTO plugin_repositories (name, url) VALUES (?, ?)').run(name, url); return NextResponse.json({ success: true }); }
  catch { return NextResponse.json({ error: 'Repository already exists or is invalid' }, { status: 409 }); }
}
