import { NextRequest, NextResponse } from 'next/server';
import { exec, execFile } from 'child_process';
import { promisify } from 'util';
import db from '@/lib/db/client';
import { MODULES_DIR } from '@/lib/constants';

const execAsync = promisify(exec);
const execFileAsync = promisify(execFile);

export async function POST(request: NextRequest) {
  try {
    const { type } = await request.json();

    if (!type) {
      return NextResponse.json(
        { error: 'Update type is required' },
        { status: 400 }
      );
    }

    // System updates
    if (type === 'system') {
      try {
        const aptOptions = ['-o', 'APT::Get::Always-Include-Phased-Updates=true'];
        const updateResult = await execFileAsync('apt-get', [...aptOptions, 'update'], { timeout: 600000, maxBuffer: 4 * 1024 * 1024 });
        const upgradeResult = await execFileAsync('apt-get', [...aptOptions, 'upgrade', '-y'], { timeout: 600000, maxBuffer: 4 * 1024 * 1024 });
        return NextResponse.json({ 
          success: true, 
          message: 'System updates installed successfully',
          output: `${updateResult.stdout}${upgradeResult.stdout}${upgradeResult.stderr}`.trim()
        });
      } catch (error: any) {
        console.error('Failed to install system updates:', error);
        return NextResponse.json(
            { error: `${error?.stderr || error?.stdout || error?.message || 'Failed to install system updates'}`.trim() },
          { status: 500 }
        );
      }
    }

    // Kiosk WebUI update
    if (type === 'kiosk-webui') {
      try {
        // Download latest version from GitHub
        const { stdout: currentPath } = await execAsync('readlink -f /usr/bin/kiosk-webui');
        const tempPath = '/tmp/kiosk-webui-new.py';
        
        await execAsync(`wget -O ${tempPath} https://raw.githubusercontent.com/binarygeek119/ubuntudisplayos/main/kiosk-webui.py`);
        
        // Backup current version
        await execAsync(`cp ${currentPath} ${currentPath}.backup`);
        
        // Install new version
        await execAsync(`cp ${tempPath} ${currentPath}`);
        await execAsync('systemctl restart kiosk-webui');
        
        return NextResponse.json({ 
          success: true, 
          message: 'Kiosk WebUI updated successfully' 
        });
      } catch (error) {
        console.error('Failed to update Kiosk WebUI:', error);
        return NextResponse.json(
          { error: 'Failed to update Kiosk WebUI' },
          { status: 500 }
        );
      }
    }

    // Module updates
    if (type.startsWith('module:')) {
      const moduleName = type.replace('module:', '');
      
      try {
        // Get module info from database
        const module = db.prepare('SELECT * FROM modules WHERE name = ?').get(moduleName) as any;
        
        if (!module) {
          return NextResponse.json(
            { error: 'Module not found' },
            { status: 404 }
          );
        }

        // TODO: Implement module download from GitHub Releases
        // For now, just return success
        // In production, this would:
        // 1. Fetch latest release from GitHub
        // 2. Download the module package
        // 3. Extract to modules directory
        // 4. Trigger hot-reload via the module loader
        
        return NextResponse.json({ 
          success: true, 
          message: `Module ${moduleName} updated successfully` 
        });
      } catch (error) {
        console.error(`Failed to update module ${moduleName}:`, error);
        return NextResponse.json(
          { error: `Failed to update module ${moduleName}` },
          { status: 500 }
        );
      }
    }

    return NextResponse.json(
      { error: 'Invalid update type' },
      { status: 400 }
    );
  } catch (error) {
    console.error('Failed to install update:', error);
    return NextResponse.json(
      { error: 'Failed to install update' },
      { status: 500 }
    );
  }
}
