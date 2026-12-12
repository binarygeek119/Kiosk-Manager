import { NextRequest, NextResponse } from 'next/server';
import { exec } from 'child_process';
import { promisify } from 'util';

const execAsync = promisify(exec);

interface DisplayOutput {
  name: string;
  connected: boolean;
  primary: boolean;
  resolution: string;
  available_resolutions: string[];
}

export async function GET() {
  try {
    // Get connected outputs with their geometries
    const { stdout } = await execAsync('xrandr --query');
    
    const outputs: DisplayOutput[] = [];
    const lines = stdout.split('\n');
    let currentOutput: DisplayOutput | null = null;
    
    for (const line of lines) {
      // Check for connected output
      const outputMatch = line.match(/^(\S+)\s+connected\s+(primary\s+)?(\d+x\d+\+\d+\+\d+)?/);
      if (outputMatch) {
        currentOutput = {
          name: outputMatch[1],
          connected: true,
          primary: !!outputMatch[2],
          resolution: outputMatch[3] || 'auto',
          available_resolutions: [] as string[]
        };
        outputs.push(currentOutput);
      } else if (currentOutput && /^\s+(\d+x\d+)/.test(line)) {
        const resMatch = line.match(/^\s+(\d+x\d+)/);
        if (resMatch) {
          const res = resMatch[1];
          if (!currentOutput.available_resolutions.includes(res)) {
            currentOutput.available_resolutions.push(res);
          }
        }
      } else if (!line.startsWith(' ') && !line.startsWith('\t')) {
        // Reset currentOutput when we hit a non-connected line
        currentOutput = null;
      }
    }
    
    return NextResponse.json({ outputs });
  } catch (error) {
    console.error('Failed to fetch outputs:', error);
    return NextResponse.json(
      { error: 'Failed to fetch outputs' },
      { status: 500 }
    );
  }
}
