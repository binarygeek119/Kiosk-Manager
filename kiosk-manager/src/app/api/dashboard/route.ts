import { NextResponse } from 'next/server';
import { exec } from 'child_process';
import { promisify } from 'util';
import db from '@/lib/db/client';

const execAsync = promisify(exec);

export async function GET() {
  try {
    // Get connected displays
    const { stdout: displaysOutput } = await execAsync('xrandr --query | grep " connected" | wc -l');
    const displays = parseInt(displaysOutput.trim()) || 0;

    // Get running Docker containers
    let containers = 0;
    try {
      const { stdout: containersOutput } = await execAsync('docker ps --format "{{.Names}}" | wc -l');
      containers = parseInt(containersOutput.trim()) || 0;
    } catch (error) {
      console.log('Docker not available or not running');
    }

    // Get configured display URLs from database
    const urls = 0; // TODO: Implement database query for display URLs

    // Check for system updates
    let systemUpdates = 0;
    try {
      const { stdout: updatesOutput } = await execAsync('apt list --upgradable 2>/dev/null | wc -l');
      // Subtract 1 for the header line
      systemUpdates = Math.max(0, parseInt(updatesOutput.trim()) - 1) || 0;
    } catch (error) {
      console.log('Could not check for updates');
    }

    return NextResponse.json({
      displays,
      containers,
      urls,
      systemUpdates,
    });
  } catch (error) {
    console.error('Failed to fetch dashboard data:', error);
    return NextResponse.json(
      { error: 'Failed to fetch dashboard data' },
      { status: 500 }
    );
  }
}
