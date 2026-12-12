import { NextRequest, NextResponse } from 'next/server';
import { execFile } from 'child_process';
import { promisify } from 'util';
import fs from 'fs/promises';
import path from 'path';
import crypto from 'crypto';

const execFileAsync = promisify(execFile);
const docker = process.env.DOCKER_BIN || '/snap/bin/docker';

async function runDocker(args: string[]) {
  try {
    return await execFileAsync(docker, args, { maxBuffer: 4 * 1024 * 1024 });
  } catch (error) {
    if (docker !== 'docker') return execFileAsync('docker', args, { maxBuffer: 4 * 1024 * 1024 });
    throw error;
  }
}

export async function POST(request: NextRequest) {
  try {
    const body = await request.json();
    const compose = typeof body.compose === 'string' ? body.compose.trim() : '';
    const projectName = typeof body.projectName === 'string'
      ? body.projectName.toLowerCase().replace(/[^a-z0-9_-]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 50)
      : '';
    const autoStart = body.autoStart !== false;
    if (!compose) return NextResponse.json({ error: 'Compose file content is required' }, { status: 400 });
    if (compose.length > 512 * 1024) return NextResponse.json({ error: 'Compose file is limited to 512 KB' }, { status: 413 });

    // Keep the file outside /tmp. Detached Compose services may still refer
    // to the project file after `up -d` returns (especially with the snap
    // Docker wrapper), so deleting it immediately causes a file-not-found
    // error during startup.
    // Docker is installed as a confined Snap on the target system. Its
    // compose command can read /home, but cannot read /tmp or /var/lib.
    const directory = process.env.COMPOSE_RUNTIME_DIR || '/home/kiosk-manager-compose';
    await fs.mkdir(directory, { recursive: true, mode: 0o700 });
    const composePath = path.join(directory, `compose-${crypto.randomUUID()}.yml`);
    await fs.writeFile(composePath, `${compose}\n`, { mode: 0o600 });
    const projectArgs = projectName ? ['-p', projectName] : [];
    await runDocker(['compose', ...projectArgs, '-f', composePath, 'config', '--quiet']);
    const result = await runDocker(['compose', ...projectArgs, '-f', composePath, 'up', '-d']);
    const { stdout: ids } = await runDocker(['compose', ...projectArgs, '-f', composePath, 'ps', '-q']);
    const containerIds = ids.split(/\s+/).filter(Boolean);
    if (containerIds.length) {
      await runDocker(['update', `--restart=${autoStart ? 'unless-stopped' : 'no'}`, ...containerIds]);
    }

    return NextResponse.json({ success: true, message: 'Docker Compose services started successfully', output: `${result.stdout}${result.stderr}`.trim() });
  } catch (error: any) {
    const output = `${error?.stdout || ''}${error?.stderr || ''}`.trim();
    console.error('Failed to deploy Docker Compose file:', error);
    return NextResponse.json({ error: output || 'Failed to validate or deploy Docker Compose file' }, { status: 500 });
  }
}
