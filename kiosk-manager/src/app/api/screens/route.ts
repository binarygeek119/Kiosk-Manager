import { NextRequest, NextResponse } from 'next/server';
import db from '@/lib/db/client';
import { execFile } from 'child_process';
import { promisify } from 'util';

const execFileAsync = promisify(execFile);

export async function GET() {
  try {
    const screens = db.prepare(`
      SELECT id, slot, name, rotation, resolution, enabled, position_side AS positionSide, position_index AS positionIndex
      FROM screens
      ORDER BY slot ASC
    `).all();

    // Older configurations may have every row stored in slot 1. Return a
    // stable unique slot for the UI; the next save persists the correction.
    const used = new Set<number>();
    const normalized = (screens as Array<any>).map((screen, index) => {
      let slot = Number(screen.slot);
      if (!slot || used.has(slot)) slot = index + 1;
      while (used.has(slot)) slot += 1;
      used.add(slot);
      return { ...screen, slot };
    });
    return NextResponse.json({ screens: normalized });
  } catch (error) {
    console.error('Failed to fetch screens:', error);
    return NextResponse.json(
      { error: 'Failed to fetch screens' },
      { status: 500 }
    );
  }
}

export async function POST(request: NextRequest) {
  try {
    const body = await request.json();
    const { screens } = body;

    if (!Array.isArray(screens)) {
      return NextResponse.json(
        { error: 'Screens must be an array' },
        { status: 400 }
      );
    }

    // Clear existing screens
    db.prepare('DELETE FROM screens').run();

    // Insert new screens
    const insert = db.prepare(`
      INSERT INTO screens (slot, name, rotation, resolution, enabled, position_side, position_index)
      VALUES (?, ?, ?, ?, ?, ?, ?)
    `);

    for (const [index, screen] of screens.entries()) {
      const rotation = ['normal', 'left', 'right', 'inverted'].includes(screen.rotation) ? screen.rotation : 'normal';
      insert.run(
        Number(screen.slot) > 0 ? Number(screen.slot) : index + 1,
        screen.name || 'Unknown',
        rotation,
        screen.resolution || 'auto',
        screen.enabled !== undefined ? (screen.enabled ? 1 : 0) : 1,
        screen.positionSide === 'left' || screen.positionSide === 'right' ? screen.positionSide : 'center',
        screen.positionSide === 'center' ? 0 : Math.max(1, Number(screen.positionIndex) || 1)
      );
      // Apply rotation immediately to the physical X11 output. Failures are
      // logged but do not prevent saving the configuration.
      if (typeof screen.name === 'string' && /^[a-zA-Z0-9_.-]+$/.test(screen.name)) {
        try {
          await execFileAsync('xrandr', ['--output', screen.name, '--rotate', rotation], {
            env: { ...process.env, DISPLAY: process.env.DISPLAY || ':0', XAUTHORITY: process.env.XAUTHORITY || '/var/run/lightdm/root/:0' }
          });
        } catch (error) {
          console.error(`Failed to rotate ${screen.name} to ${rotation}:`, error);
        }
      }
    }

    return NextResponse.json({
      success: true,
      message: 'Screens saved successfully'
    });
  } catch (error) {
    console.error('Failed to save screens:', error);
    return NextResponse.json(
      { error: 'Failed to save screens' },
      { status: 500 }
    );
  }
}
