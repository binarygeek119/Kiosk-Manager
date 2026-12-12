import { NextResponse } from 'next/server';
import db from '@/lib/db/client';

export async function GET() {
  try {
    const stmt = db.prepare('SELECT COUNT(*) as count FROM auth');
    const row = stmt.get() as any;
    return NextResponse.json({ 
      authConfigured: row.count > 0,
      authCount: row.count,
      message: row.count > 0 ? 'Auth is configured' : 'Auth is not configured'
    });
  } catch (error) {
    return NextResponse.json({ error: String(error) }, { status: 500 });
  }
}

export async function DELETE() {
  try {
    db.prepare('DELETE FROM auth').run();
    return NextResponse.json({ success: true, message: 'Auth cleared successfully' });
  } catch (error) {
    return NextResponse.json({ error: String(error) }, { status: 500 });
  }
}
