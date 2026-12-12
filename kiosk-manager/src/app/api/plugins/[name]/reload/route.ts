import { NextRequest, NextResponse } from 'next/server';
import { reloadPlugin } from '@/lib/plugins/manager';
export async function POST(_request: NextRequest, { params }: { params: Promise<{ name: string }> }) {
  try { const { name } = await params; await reloadPlugin(name); return NextResponse.json({ success: true, message: `${name} reloaded` }); }
  catch { return NextResponse.json({ error: 'Plugin reload failed' }, { status: 500 }); }
}
