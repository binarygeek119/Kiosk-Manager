import { NextRequest, NextResponse } from 'next/server';
import { execFile } from 'child_process';
import { promisify } from 'util';

const execFileAsync = promisify(execFile);
const docker = process.env.DOCKER_BIN || '/snap/bin/docker';

async function run(args: string[]) {
  try {
    return await execFileAsync(docker, args, { maxBuffer: 2 * 1024 * 1024 });
  } catch (error) {
    if (docker !== 'docker') return execFileAsync('docker', args, { maxBuffer: 2 * 1024 * 1024 });
    throw error;
  }
}

/** Pull the configured image for a container. The container is not removed or
 * recreated automatically: this makes the operation safe for containers with
 * bind mounts and custom networking. Restarting it uses the newly pulled image
 * on the next recreate/update performed by the deployment tooling. */
export async function POST(request: NextRequest) {
  try {
    const { containerId } = await request.json();
    if (typeof containerId !== 'string' || !/^[a-zA-Z0-9_.-]+$/.test(containerId)) {
      return NextResponse.json({ error: 'Invalid container ID' }, { status: 400 });
    }
    const { stdout: image } = await run(['inspect', '--format', '{{.Config.Image}}', containerId]);
    const imageName = image.trim();
    if (!imageName) return NextResponse.json({ error: 'Container image not found' }, { status: 404 });
    const result = await run(['pull', imageName]);
    return NextResponse.json({ success: true, image: imageName, output: result.stdout });
  } catch (error) {
    console.error('Failed to pull Docker image:', error);
    return NextResponse.json({ error: 'Failed to pull Docker image' }, { status: 500 });
  }
}
