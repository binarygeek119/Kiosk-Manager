import { NextResponse } from 'next/server';
import db from '@/lib/db/client';

export async function GET() {
  const repositories = db.prepare('SELECT id, name, url FROM plugin_repositories WHERE enabled = 1').all() as Array<{ id: number; name: string; url: string }>;
  const plugins: any[] = [];
  for (const repository of repositories) {
    try {
      const manifestUrl = repository.url.endsWith('.json') ? repository.url : `${repository.url.replace(/\/$/, '')}/manifest.json`;
      const response = await fetch(manifestUrl, { cache: 'no-store' });
      if (!response.ok) continue;
      const data = await response.json();
      for (const plugin of (data.plugins || [])) plugins.push({ ...plugin, repository: repository.name, repositoryUrl: repository.url });
    } catch (error) { console.error(`Failed to read plugin repository ${repository.url}:`, error); }
  }
  return NextResponse.json({ plugins, repositories });
}
