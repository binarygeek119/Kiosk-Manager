import { NextRequest, NextResponse } from 'next/server';
import fs from 'fs/promises';
import path from 'path';
import { PLUGIN_DIR } from '@/lib/plugins/manager';

async function proxy(request: NextRequest, { params }: { params: Promise<{ name: string; path: string[] }> }) {
  const { name, path: segments } = await params;
  if (!/^[a-zA-Z0-9_-]+$/.test(name)) return NextResponse.json({ error: 'Invalid plugin name' }, { status: 400 });
  try {
    const manifest = JSON.parse(await fs.readFile(path.join(PLUGIN_DIR, name, 'manifest.json'), 'utf8'));
    const port = Number(manifest.port);
    if (!port || port < 1 || port > 65535) return NextResponse.json({ error: 'Plugin process has no valid port' }, { status: 503 });
    const suffix = (segments || []).join('/');
    const target = new URL(`http://127.0.0.1:${port}/${suffix}`);
    target.search = request.nextUrl.search;
    const headers = new Headers(request.headers); headers.delete('host');
    const response = await fetch(target, { method: request.method, headers, body: ['GET', 'HEAD'].includes(request.method) ? undefined : await request.arrayBuffer(), redirect: 'manual' });
    const output = new Headers(response.headers); output.delete('content-encoding'); output.delete('content-length');
    const location = output.get('location');
    if (location?.startsWith('/')) output.set('location', `/api/plugins/${name}/proxy${location}`);
    if (output.get('content-type')?.includes('text/html')) {
      let html = await response.text();
      const prefix = `/api/plugins/${name}/proxy`;
      html = html.replace(/(href|src|action)="\/(?!\/)/g, `$1="${prefix}/`);
      html = html.replace(/(href|src|action)='\/(?!\/)/g, `$1='${prefix}/`);
      return new NextResponse(html, { status: response.status, headers: output });
    }
    return new NextResponse(response.body, { status: response.status, headers: output });
  } catch (error) { console.error(`Plugin proxy failed for ${name}:`, error); return NextResponse.json({ error: `Plugin process unavailable: ${error instanceof Error ? error.message : String(error)}` }, { status: 502 }); }
}
export const GET = proxy; export const POST = proxy; export const PUT = proxy; export const PATCH = proxy; export const DELETE = proxy; export const HEAD = proxy;
