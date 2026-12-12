'use client';

import { useEffect, useState } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Separator } from '@/components/ui/separator';
import { RefreshCw, Download, CheckCircle2, AlertCircle, Loader2 } from 'lucide-react';

interface UpdateInfo {
  name: string;
  current: string;
  latest: string;
  available: boolean;
}

interface UpdatesState {
  kioskWebUI: UpdateInfo;
  modules: UpdateInfo[];
  systemUpdates: number;
  lastChecked: string;
}

export default function UpdatesPage() {
  const [updates, setUpdates] = useState<UpdatesState | null>(null);
  const [loading, setLoading] = useState(true);
  const [updating, setUpdating] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetchUpdates();
  }, []);

  async function fetchUpdates() {
    try {
      setLoading(true);
      const response = await fetch('/api/updates/check');
      if (!response.ok) throw new Error('Failed to check for updates');
      const data = await response.json();
      setUpdates(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error');
    } finally {
      setLoading(false);
    }
  }

  async function handleUpdate(type: string) {
    try {
      setUpdating(type);
      const response = await fetch('/api/updates/install', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ type }),
      });
      
      if (!response.ok) throw new Error('Failed to install update');
      
      // Refresh updates list after installation
      await fetchUpdates();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error');
    } finally {
      setUpdating(null);
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-96">
        <Loader2 className="h-8 w-8 animate-spin text-slate-400" />
      </div>
    );
  }

  if (error) {
    return (
      <div className="space-y-6">
        <div>
          <h1 className="text-3xl font-bold text-white">Updates</h1>
          <p className="text-slate-400 mt-1">Manage system and module updates</p>
        </div>
        <Card className="bg-red-900/20 border-red-800">
          <CardContent className="pt-6">
            <p className="text-red-400">Error: {error}</p>
            <Button onClick={fetchUpdates} className="mt-4">
              Retry
            </Button>
          </CardContent>
        </Card>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold text-white">Updates</h1>
          <p className="text-slate-400 mt-1">
            Manage system and module updates
            {updates?.lastChecked && (
              <span className="ml-2 text-sm">
                (Last checked: {new Date(updates.lastChecked).toLocaleString()})
              </span>
            )}
          </p>
        </div>
        <Button onClick={fetchUpdates} disabled={loading}>
          <RefreshCw className="h-4 w-4 mr-2" />
          Check for Updates
        </Button>
      </div>

      {/* System Updates */}
      <Card className="bg-slate-800 border-slate-700">
        <CardHeader>
          <CardTitle className="text-white flex items-center gap-2">
            System Updates
            {(updates?.systemUpdates || 0) > 0 ? (
              <AlertCircle className="h-5 w-5 text-yellow-500" />
            ) : (
              <CheckCircle2 className="h-5 w-5 text-green-500" />
            )}
          </CardTitle>
          <CardDescription>Ubuntu package updates</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-white font-medium">Ubuntu Packages</p>
              <p className="text-sm text-slate-400">
                {updates?.systemUpdates || 0} updates available
              </p>
            </div>
            <Badge variant={(updates?.systemUpdates || 0) > 0 ? 'destructive' : 'default'}>
              {(updates?.systemUpdates || 0) > 0 ? 'Update Available' : 'Up to Date'}
            </Badge>
          </div>
          {((updates?.systemUpdates || 0)) > 0 && (
            <Button
              onClick={() => handleUpdate('system')}
              disabled={updating === 'system'}
              className="w-full"
            >
              {updating === 'system' ? (
                <>
                  <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                  Installing...
                </>
              ) : (
                <>
                  <Download className="h-4 w-4 mr-2" />
                  Install System Updates
                </>
              )}
            </Button>
          )}
        </CardContent>
      </Card>

      {/* Kiosk WebUI Update */}
      {updates?.kioskWebUI && (
        <Card className="bg-slate-800 border-slate-700">
          <CardHeader>
            <CardTitle className="text-white flex items-center gap-2">
              Kiosk Manager
              {updates.kioskWebUI.available ? (
                <AlertCircle className="h-5 w-5 text-yellow-500" />
              ) : (
                <CheckCircle2 className="h-5 w-5 text-green-500" />
              )}
            </CardTitle>
            <CardDescription>Web UI for kiosk management</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-white font-medium">Current Version</p>
                <p className="text-sm text-slate-400">{updates.kioskWebUI.current}</p>
              </div>
              <div>
                <p className="text-white font-medium">Latest Version</p>
                <p className="text-sm text-slate-400">{updates.kioskWebUI.latest}</p>
              </div>
            </div>
            {updates.kioskWebUI.available && (
              <Button
                onClick={() => handleUpdate('kiosk-webui')}
                disabled={updating === 'kiosk-webui'}
                className="w-full"
              >
                {updating === 'kiosk-webui' ? (
                  <>
                    <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                    Updating...
                  </>
                ) : (
                  <>
                    <Download className="h-4 w-4 mr-2" />
                    Update Kiosk Manager
                  </>
                )}
              </Button>
            )}
          </CardContent>
        </Card>
      )}

      {/* Module Updates */}
      {updates?.modules && updates.modules.length > 0 && (
        <Card className="bg-slate-800 border-slate-700">
          <CardHeader>
            <CardTitle className="text-white">Module Updates</CardTitle>
            <CardDescription>Independently updatable modules with hot-reload</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            {updates.modules.map((module) => (
              <div key={module.name} className="space-y-3">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-white font-medium">{module.name}</p>
                    <p className="text-sm text-slate-400">
                      {module.current} → {module.latest}
                    </p>
                  </div>
                  <Badge variant={module.available ? 'destructive' : 'default'}>
                    {module.available ? 'Update Available' : 'Up to Date'}
                  </Badge>
                </div>
                {module.available && (
                  <Button
                    onClick={() => handleUpdate(`module:${module.name}`)}
                    disabled={updating === `module:${module.name}`}
                    size="sm"
                  >
                    {updating === `module:${module.name}` ? (
                      <>
                        <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                        Updating...
                      </>
                    ) : (
                      <>
                        <Download className="h-4 w-4 mr-2" />
                        Update Module
                      </>
                    )}
                  </Button>
                )}
                <Separator className="bg-slate-700" />
              </div>
            ))}
          </CardContent>
        </Card>
      )}
    </div>
  );
}
