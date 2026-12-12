import { NextRequest, NextResponse } from 'next/server';
import db from '@/lib/db/client';

export async function GET() {
  try {
    const displays = db.prepare(`
      SELECT id, screen_slot AS slot, url, mode, enabled
      FROM displays
      ORDER BY screen_slot ASC
    `).all();

    return NextResponse.json({ displays });
  } catch (error) {
    console.error('Failed to fetch displays:', error);
    return NextResponse.json(
      { error: 'Failed to fetch displays' },
      { status: 500 }
    );
  }
}

export async function POST(request: NextRequest) {
  try {
    const body = await request.json();
    const { displays } = body;

    if (!Array.isArray(displays)) {
      return NextResponse.json(
        { error: 'Displays must be an array' },
        { status: 400 }
      );
    }

    // Clear existing displays
    db.prepare('DELETE FROM displays').run();

    // Insert new displays
    const insert = db.prepare(`
      INSERT INTO displays (screen_slot, url, mode, enabled)
      VALUES (?, ?, ?, ?)
    `);

    for (const display of displays) {
      insert.run(
        Number(display.slot || display.screen_slot) > 0 ? Number(display.slot || display.screen_slot) : 1,
        display.url || '',
        display.mode === 'screenstage' ? 'screenstage' : 'browser',
        display.enabled !== undefined ? (display.enabled ? 1 : 0) : 1
      );
    }

    return NextResponse.json({
      success: true,
      message: 'Displays saved successfully'
    });
  } catch (error) {
    console.error('Failed to save displays:', error);
    return NextResponse.json(
      { error: 'Failed to save displays' },
      { status: 500 }
    );
  }
}
