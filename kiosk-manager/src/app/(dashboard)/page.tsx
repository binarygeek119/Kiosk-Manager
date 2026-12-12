'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Monitor, Container, Link2, CheckCircle2, AlertCircle, Loader2 } from 'lucide-react';

interface DashboardStats {
  displays: number;
  containers: number;
  urls: number;
  systemUpdates: number;
}

export default function HomePage() {
  const [stats, setStats] = useState<DashboardStats | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    async function fetchStats() {
      try {
        const response = await fetch('/api/dashboard');
        if (!response.ok) throw new Error('Failed to fetch dashboard data');
        const data = await response.json();
        setStats(data);
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Unknown error');
      } finally {
        setLoading(false);
      }
    }

    fetchStats();
  }, []);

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
          <h1 className="text-3xl font-bold text-white">Dashboard</h1>
          <p className="text-slate-400 mt-1">Overview of your kiosk system</p>
        </div>
        <Card className="bg-red-900/20 border-red-800">
          <CardContent className="pt-6">
            <p className="text-red-400">Error loading dashboard: {error}</p>
          </CardContent>
        </Card>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold text-white">Dashboard</h1>
        <p className="text-slate-400 mt-1">Overview of your kiosk system</p>
      </div>

      {/* Stats Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <Card className="bg-slate-800 border-slate-700">
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium text-slate-400">
              Connected Displays
            </CardTitle>
            <Monitor className="h-4 w-4 text-slate-400" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-white">{stats?.displays || 0}</div>
            <p className="text-xs text-slate-400">Active monitors</p>
          </CardContent>
        </Card>

        <Card className="bg-slate-800 border-slate-700">
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium text-slate-400">
              Docker Containers
            </CardTitle>
            <Container className="h-4 w-4 text-slate-400" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-white">{stats?.containers || 0}</div>
            <p className="text-xs text-slate-400">Running containers</p>
          </CardContent>
        </Card>

        <Card className="bg-slate-800 border-slate-700">
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium text-slate-400">
              Display URLs
            </CardTitle>
            <Link2 className="h-4 w-4 text-slate-400" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-white">{stats?.urls || 0}</div>
            <p className="text-xs text-slate-400">Configured URLs</p>
          </CardContent>
        </Card>

        <Card className="bg-slate-800 border-slate-700">
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
            <CardTitle className="text-sm font-medium text-slate-400">
              System Updates
            </CardTitle>
            {(stats?.systemUpdates || 0) === 0 ? (
              <CheckCircle2 className="h-4 w-4 text-green-500" />
            ) : (
              <AlertCircle className="h-4 w-4 text-yellow-500" />
            )}
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-white">{stats?.systemUpdates || 0}</div>
            <p className="text-xs text-slate-400">
              {(stats?.systemUpdates || 0) === 0 ? 'Up to date' : 'Updates available'}
            </p>
          </CardContent>
        </Card>
      </div>

      {/* Quick Actions */}
      <Card className="bg-slate-800 border-slate-700">
        <CardHeader>
          <CardTitle className="text-white">Quick Actions</CardTitle>
          <CardDescription>Common tasks and system operations</CardDescription>
        </CardHeader>
        <CardContent className="grid grid-cols-1 md:grid-cols-3 gap-4">
          <Link href="/screens">
            <Button variant="outline" className="w-full bg-slate-700 border-slate-600 text-white hover:bg-slate-600">
              Configure Screens
            </Button>
          </Link>
          <Link href="/docker">
            <Button variant="outline" className="w-full bg-slate-700 border-slate-600 text-white hover:bg-slate-600">
              Manage Docker Apps
            </Button>
          </Link>
          <Link href="/updates">
            <Button variant="outline" className="w-full bg-slate-700 border-slate-600 text-white hover:bg-slate-600">
              Check for Updates
            </Button>
          </Link>
        </CardContent>
      </Card>

      {/* System Status */}
      <Card className="bg-slate-800 border-slate-700">
        <CardHeader>
          <CardTitle className="text-white">System Status</CardTitle>
          <CardDescription>Current system information</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex items-center justify-between">
            <span className="text-slate-400">Version</span>
            <Badge variant="secondary" className="bg-slate-700 text-slate-300">v3.0.0</Badge>
          </div>
          <div className="flex items-center justify-between">
            <span className="text-slate-400">Status</span>
            <Badge variant="default" className="bg-green-600">Running</Badge>
          </div>
          <div className="flex items-center justify-between">
            <span className="text-slate-400">Uptime</span>
            <span className="text-white">Loading...</span>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
