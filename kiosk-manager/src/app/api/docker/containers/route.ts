import { NextRequest, NextResponse } from 'next/server';
import { execFile } from 'child_process';
import { promisify } from 'util';

const execFileAsync = promisify(execFile);
const docker = process.env.DOCKER_BIN || '/snap/bin/docker';

async function runDocker(args: string[]) {
  try {
    return await execFileAsync(docker, args, { maxBuffer: 1024 * 1024 });
  } catch (error) {
    // Non-snap installations use /usr/bin/docker.
    if (docker !== 'docker') return execFileAsync('docker', args, { maxBuffer: 1024 * 1024 });
    throw error;
  }
}

export async function GET() {
  try {
    const { stdout } = await runDocker(['ps', '-a', '--format', '{{.ID}}\t{{.Names}}\t{{.Image}}\t{{.Status}}\t{{.Ports}}']);
    
    const containers = stdout.trim().split('\n').filter(line => line.trim()).map(line => {
      const [id, name, image, status, ports] = line.split('\t');
      const state = status.toLowerCase().includes('up') ? 'running' : 'stopped';
      
      return {
        id,
        name,
        image,
        status,
        state,
        ports: ports || ''
      };
    });

    return NextResponse.json({ containers });
  } catch (error) {
    console.error('Failed to fetch Docker containers:', error);
    return NextResponse.json(
      { error: 'Failed to fetch Docker containers' },
      { status: 500 }
    );
  }
}

export async function POST(request: NextRequest) {
  try {
    const { containerId, action } = await request.json();

    if (typeof containerId !== 'string' || !/^[a-zA-Z0-9_.-]+$/.test(containerId) || !action) {
      return NextResponse.json(
        { error: 'Container ID and action are required' },
        { status: 400 }
      );
    }

    const validActions = ['start', 'stop', 'restart', 'remove'];
    if (!validActions.includes(action)) {
      return NextResponse.json(
        { error: `Invalid action. Must be one of: ${validActions.join(', ')}` },
        { status: 400 }
      );
    }

    let args: string[];
    switch (action) {
      case 'start':
        args = ['start', containerId];
        break;
      case 'stop':
        args = ['stop', containerId];
        break;
      case 'restart':
        args = ['restart', containerId];
        break;
      case 'remove':
        args = ['rm', '-f', containerId];
        break;
    }

    await runDocker(args!);

    return NextResponse.json({
      success: true,
      message: `Container ${action}ed successfully`
    });
  } catch (error: any) {
    console.error('Failed to execute Docker action:', error);
    return NextResponse.json(
      { error: `${error?.stderr || error?.message || 'Failed to execute Docker action'}`.trim() },
      { status: 500 }
    );
  }
}
