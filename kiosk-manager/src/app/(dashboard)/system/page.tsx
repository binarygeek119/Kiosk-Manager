'use client';

import { useEffect, useState } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Separator } from '@/components/ui/separator';
import { 
  Info, 
  Power, 
  RotateCcw, 
  HardDrive, 
  Cpu, 
  MemoryStick, 
  Loader2,
  AlertTriangle
} from 'lucide-react';

interface SystemInfo {
  hostname: string;
  platform: string;
  architecture: string;
  uptime: string;
  cpuCount: number;
  memory: {
    total: number;
    used: number;
    free: number;
    percentage: number;
  };
  disk: {
    total: number;
    used: number;
    free: number;
    percentage: number;
  };
}

export default function SystemPage() {
  const [systemInfo, setSystemInfo] = useState<SystemInfo | null>(null);
  const [loading, setLoading] = useState(true);
  const [actionLoading, setActionLoading] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetchSystemInfo();
  }, []);

  async function fetchSystemInfo() {
    try {
      setLoading(true);
      const response = await fetch('/api/system/info');
      if (!response.ok) throw new Error('Failed to fetch system info');
      const data = await response.json();
      setSystemInfo(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error');
    } finally {
      setLoading(false);
    }
  }

  async function handleSystemAction(action: 'restart' | 'shutdown') {
    if (!confirm(`Are you sure you want to ${action} the system?`)) {
      return;
    }

    try {
      setActionLoading(action);
      const response = await fetch('/api/system/power', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ action })
      });

      if (!response.ok) throw new Error(`Failed to ${action} system`);
    } catch (err) {
      setError(err instanceof Error ? err.message : `Failed to ${action} system`);
    } finally {
      setActionLoading(null);
    }
  }

  function formatBytes(bytes: number): string {
    const gb = bytes / (1024 * 1024 * 1024);
    return `${gb.toFixed(2)} GB`;
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-96">
        <Loader2 className="h-8 w-8 animate-spin text-slate-400" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold text-white">System</h1>
        <p className="text-slate-400 mt-1">System information and controls</p>
      </div>

      {error && (
        <Card className="bg-red-900/20 border-red-800">
          <CardContent className="pt-6">
            <p className="text-red-400">{error}</p>
          </CardContent>
        </Card>
      )}

      {systemInfo && (
        <>
          <Card className="bg-slate-800 border-slate-700">
            <CardHeader>
              <div className="flex items-center gap-3">
                <Info className="h-6 w-6 text-slate-400" />
                <div>
                  <CardTitle className="text-white">System Information</CardTitle>
                  <CardDescription>Hardware and OS details</CardDescription>
                </div>
              </div>
            </CardHeader>
            <CardContent>
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <p className="text-slate-400 text-sm">Hostname</p>
                  <p className="text-white font-medium">{systemInfo.hostname}</p>
                </div>
                <div>
                  <p className="text-slate-400 text-sm">Platform</p>
                  <p className="text-white font-medium">{systemInfo.platform}</p>
                </div>
                <div>
                  <p className="text-slate-400 text-sm">Architecture</p>
                  <p className="text-white font-medium">{systemInfo.architecture}</p>
                </div>
                <div>
                  <p className="text-slate-400 text-sm">Uptime</p>
                  <p className="text-white font-medium">{systemInfo.uptime}</p>
                </div>
              </div>
            </CardContent>
          </Card>

          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <Card className="bg-slate-800 border-slate-700">
              <CardHeader>
                <div className="flex items-center gap-2">
                  <Cpu className="h-5 w-5 text-slate-400" />
                  <CardTitle className="text-white text-lg">CPU</CardTitle>
                </div>
              </CardHeader>
              <CardContent>
                <p className="text-3xl font-bold text-white">{systemInfo.cpuCount}</p>
                <p className="text-slate-400 text-sm">Cores</p>
              </CardContent>
            </Card>

            <Card className="bg-slate-800 border-slate-700">
              <CardHeader>
                <div className="flex items-center gap-2">
                  <MemoryStick className="h-5 w-5 text-slate-400" />
                  <CardTitle className="text-white text-lg">Memory</CardTitle>
                </div>
              </CardHeader>
              <CardContent>
                <p className="text-3xl font-bold text-white">{systemInfo.memory.percentage}%</p>
                <p className="text-slate-400 text-sm">
                  {formatBytes(systemInfo.memory.used)} / {formatBytes(systemInfo.memory.total)}
                </p>
                <div className="mt-2 h-2 bg-slate-700 rounded-full overflow-hidden">
                  <div 
                    className="h-full bg-blue-500 transition-all"
                    style={{ width: `${systemInfo.memory.percentage}%` }}
                  />
                </div>
              </CardContent>
            </Card>

            <Card className="bg-slate-800 border-slate-700">
              <CardHeader>
                <div className="flex items-center gap-2">
                  <HardDrive className="h-5 w-5 text-slate-400" />
                  <CardTitle className="text-white text-lg">Disk</CardTitle>
                </div>
              </CardHeader>
              <CardContent>
                <p className="text-3xl font-bold text-white">{systemInfo.disk.percentage}%</p>
                <p className="text-slate-400 text-sm">
                  {formatBytes(systemInfo.disk.used)} / {formatBytes(systemInfo.disk.total)}
                </p>
                <div className="mt-2 h-2 bg-slate-700 rounded-full overflow-hidden">
                  <div 
                    className={`h-full transition-all ${
                      systemInfo.disk.percentage > 90 ? 'bg-red-500' :
                      systemInfo.disk.percentage > 70 ? 'bg-yellow-500' :
                      'bg-green-500'
                    }`}
                    style={{ width: `${systemInfo.disk.percentage}%` }}
                  />
                </div>
              </CardContent>
            </Card>
          </div>

          <Card className="bg-slate-800 border-slate-700">
            <CardHeader>
              <div className="flex items-center gap-3">
                <Power className="h-6 w-6 text-slate-400" />
                <div>
                  <CardTitle className="text-white">Power Controls</CardTitle>
                  <CardDescription>System power management</CardDescription>
                </div>
              </div>
            </CardHeader>
            <CardContent>
              <div className="flex gap-4">
                <Button
                  onClick={() => handleSystemAction('restart')}
                  disabled={actionLoading !== null}
                  variant="outline"
                  className="flex-1"
                >
                  {actionLoading === 'restart' ? (
                    <>
                      <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                      Restarting...
                    </>
                  ) : (
                    <>
                      <RotateCcw className="h-4 w-4 mr-2" />
                      Restart System
                    </>
                  )}
                </Button>
                <Button
                  onClick={() => handleSystemAction('shutdown')}
                  disabled={actionLoading !== null}
                  variant="destructive"
                  className="flex-1"
                >
                  {actionLoading === 'shutdown' ? (
                    <>
                      <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                      Shutting Down...
                    </>
                  ) : (
                    <>
                      <Power className="h-4 w-4 mr-2" />
                      Shutdown System
                    </>
                  )}
                </Button>
              </div>
              <div className="mt-4 p-4 bg-yellow-900/20 border border-yellow-800 rounded-lg">
                <div className="flex items-start gap-2">
                  <AlertTriangle className="h-5 w-5 text-yellow-500 mt-0.5" />
                  <div>
                    <p className="text-yellow-200 text-sm font-medium">Warning</p>
                    <p className="text-yellow-300/80 text-sm mt-1">
                      Restarting or shutting down the system will disconnect all active displays
                      and stop all running containers. Make sure to save any work before proceeding.
                    </p>
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>
        </>
      )}
    </div>
  );
}
