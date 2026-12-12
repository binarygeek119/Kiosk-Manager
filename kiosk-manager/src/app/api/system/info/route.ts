import { NextResponse } from 'next/server';
import os from 'os';
import { exec } from 'child_process';
import { promisify } from 'util';

const execAsync = promisify(exec);

export async function GET() {
  try {
    // Get uptime
    const { stdout: uptimeStdout } = await execAsync('uptime -p');
    const uptime = uptimeStdout.trim().replace('up ', '');

    // Get disk usage
    const { stdout: diskStdout } = await execAsync('df -B1 / | tail -1');
    const diskParts = diskStdout.trim().split(/\s+/);
    const diskTotal = parseInt(diskParts[1]);
    const diskUsed = parseInt(diskParts[2]);
    const diskFree = parseInt(diskParts[3]);
    const diskPercentage = Math.round((diskUsed / diskTotal) * 100);

    // Get memory info
    const totalMem = os.totalmem();
    const freeMem = os.freemem();
    const usedMem = totalMem - freeMem;
    const memPercentage = Math.round((usedMem / totalMem) * 100);

    const systemInfo = {
      hostname: os.hostname(),
      platform: `${os.type()} ${os.release()}`,
      architecture: os.arch(),
      uptime: uptime,
      cpuCount: os.cpus().length,
      memory: {
        total: totalMem,
        used: usedMem,
        free: freeMem,
        percentage: memPercentage,
      },
      disk: {
        total: diskTotal,
        used: diskUsed,
        free: diskFree,
        percentage: diskPercentage,
      },
    };

    return NextResponse.json(systemInfo);
  } catch (error) {
    console.error('Failed to fetch system info:', error);
    return NextResponse.json(
      { error: 'Failed to fetch system information' },
      { status: 500 }
    );
  }
}
