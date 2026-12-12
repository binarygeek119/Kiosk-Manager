import { NextRequest, NextResponse } from 'next/server';
import { exec } from 'child_process';
import { promisify } from 'util';

const execAsync = promisify(exec);

export async function POST(request: NextRequest) {
  try {
    const { action } = await request.json();

    if (!action || !['restart', 'shutdown'].includes(action)) {
      return NextResponse.json(
        { error: 'Invalid action. Must be "restart" or "shutdown"' },
        { status: 400 }
      );
    }

    // Execute the appropriate command
    const command = action === 'restart' ? 'reboot' : 'shutdown now';
    
    // Execute asynchronously (don't wait for it to complete)
    execAsync(command).catch(err => {
      console.error(`Failed to ${action}:`, err);
    });

    // Return success immediately
    return NextResponse.json({
      success: true,
      message: `${action} initiated successfully`
    });
  } catch (error) {
    console.error('Failed to execute power action:', error);
    return NextResponse.json(
      { error: 'Failed to execute power action' },
      { status: 500 }
    );
  }
}
