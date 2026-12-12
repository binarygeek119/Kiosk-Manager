import { NextResponse } from 'next/server';
import db from '@/lib/db/client';

function toManifestUrl(url: string): string {
  const trimmed = url.trim().replace(/\/$/, '');
  // Support GitHub repository URLs by mapping them to the raw manifest.
  const githubRepoMatch = trimmed.match(/^https?:\/\/github\.com\/([^/]+)\/([^/]+)$/i);
  if (githubRepoMatch) {
    const [, owner, repo] = githubRepoMatch;
    return `https://raw.githubusercontent.com/${owner}/${repo}/main/manifest.json`;
  }
  if (trimmed.endsWith('.json')) return trimmed;
  return `${trimmed}/manifest.json`;
}

export async function GET() {
  const repositories = db.prepare('SELECT id, name, url FROM plugin_repositories WHERE enabled = 1').all() as Array<{ id: number; name: string; url: string }>;
  const plugins: any[] = [];
  for (const repository of repositories) {
    try {
      const manifestUrl = toManifestUrl(repository.url);
      const response = await fetch(manifestUrl, { cache: 'no-store' });
      if (!response.ok) continue;
      const data = await response.json();
      for (const plugin of (data.plugins || [])) plugins.push({ ...plugin, repository: repository.name, repositoryUrl: repository.url });
    } catch (error) { console.error(`Failed to read plugin repository ${repository.url}:`, error); }
  }
  return NextResponse.json({ plugins, repositories });
}
