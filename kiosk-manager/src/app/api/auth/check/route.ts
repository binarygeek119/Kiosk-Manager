import { NextResponse } from 'next/server';
import db from '@/lib/db/client';

export async function GET() {
  try {
    const stmt = db.prepare('SELECT COUNT(*) as count FROM auth');
    const result = stmt.get() as { count: number };
    return NextResponse.json({ isConfigured: result.count > 0 });
  } catch (error) {
    console.error('Auth check error:', error);
    return NextResponse.json(
      { error: 'Failed to check auth status' },
      { status: 500 }
    );
  }
}
