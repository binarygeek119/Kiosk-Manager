import { NextResponse } from 'next/server';
import { exec } from 'child_process';
import { promisify } from 'util';
import db from '@/lib/db/client';
import { WEBUI_VERSION } from '@/lib/constants';

const execAsync = promisify(exec);

interface UpdateInfo {
  name: string;
  current: string;
  latest: string;
  available: boolean;
}

export async function GET() {
  try {
    // Check for system updates
    let systemUpdates = 0;

    try {
      const { stdout: aptOutput } = await execAsync('apt list --upgradable 2>/dev/null | wc -l');
      systemUpdates = Math.max(0, parseInt(aptOutput.trim()) - 1);
    } catch (error) {
      console.error('Failed to check apt updates:', error);
    }

    // Check for Kiosk WebUI updates
    let kioskWebUI: UpdateInfo = {
      name: 'Kiosk Manager',
      current: WEBUI_VERSION,
      latest: WEBUI_VERSION,
      available: false,
    };

    try {
      // Fetch latest version from GitHub
      const response = await fetch(
        'https://raw.githubusercontent.com/binarygeek119/ubuntudisplayos/main/kiosk-webui.py',
        { next: { revalidate: 3600 } } // Cache for 1 hour
      );
      
      if (response.ok) {
        const content = await response.text();
        const versionMatch = content.match(/WEBUI_VERSION\s*=\s*["']([^"']+)["']/);
        if (versionMatch) {
          const latestVersion = versionMatch[1];
          kioskWebUI.latest = latestVersion;
          kioskWebUI.available = latestVersion !== WEBUI_VERSION;
        }
      }
    } catch (error) {
      console.error('Failed to check Kiosk WebUI updates:', error);
    }

    // Check for module updates
    const modules: UpdateInfo[] = [];
    
    try {
      const installedModules = db.prepare('SELECT name, version FROM modules').all() as any[];
      
      for (const mod of installedModules) {
        // TODO: Implement module version checking from GitHub Releases
        // For now, assume no updates available
        modules.push({
          name: mod.name,
          current: mod.version,
          latest: mod.version,
          available: false,
        });
      }
    } catch (error) {
      console.error('Failed to check module updates:', error);
    }

    const lastChecked = new Date().toISOString();

    return NextResponse.json({
      kioskWebUI,
      modules,
      systemUpdates,
      lastChecked,
    });
  } catch (error) {
    console.error('Failed to check updates:', error);
    return NextResponse.json(
      { error: 'Failed to check for updates' },
      { status: 500 }
    );
  }
}
