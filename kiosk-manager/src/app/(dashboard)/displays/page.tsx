'use client';

import { useEffect, useState } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Link2, Save, Loader2, RefreshCw, Trash2, Plus, Play, Square } from 'lucide-react';

interface Display {
  id: string;
  slot: number;
  url: string;
  mode: string;
}

interface Screen {
  slot: number;
  name: string;
  rotation?: string;
  positionSide?: string;
  positionIndex?: number;
}

export default function DisplaysPage() {
  const [displays, setDisplays] = useState<Display[]>([]);
  const [screens, setScreens] = useState<Screen[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);
  const [browserStatus, setBrowserStatus] = useState<Record<string, boolean>>({});

  useEffect(() => {
    fetchData();
  }, []);

  async function fetchData() {
    try {
      setLoading(true);
      const [displaysRes, screensRes] = await Promise.all([
        fetch('/api/displays'),
        fetch('/api/screens')
      ]);
      
      if (!displaysRes.ok || !screensRes.ok) throw new Error('Failed to fetch data');
      
      const displaysData = await displaysRes.json();
      const screensData = await screensRes.json();
      
       const usedDisplaySlots = new Set<number>();
       setDisplays((displaysData.displays || []).map((display: any, index: number) => {
         let slot = Number(display.slot || display.screen_slot);
         if (!slot || usedDisplaySlots.has(slot)) slot = index + 1;
         usedDisplaySlots.add(slot);
         return {
        ...display,
        id: String(display.id || `display-${index + 1}`),
        slot,
        url: display.url || '',
        mode: display.mode === 'screenstage' ? 'screenstage' : 'browser'
       }}));
      setScreens((screensData.screens || []).map((screen: any, index: number) => ({
         ...screen,
         slot: Number(screen.slot) || index + 1,
         name: screen.name || `Screen ${index + 1}`
       })));
       const browserResponse = await fetch('/api/browser/status');
       if (browserResponse.ok) {
         const statuses = (await browserResponse.json()).browsers || [];
         setBrowserStatus(Object.fromEntries(statuses.map((item: any) => [item.screen, item.running])));
       }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error');
    } finally {
      setLoading(false);
    }
  }

  async function launchBrowser(display: Display) {
    const screen = screens.find(item => item.slot === display.slot);
    const url = display.mode === 'screenstage' ? 'http://127.0.0.1:9890' : display.url.trim();
    if (!screen || !url) return setError('Select a screen and enter a URL first');
    const response = await fetch('/api/browser/launch', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ screen: screen.name, rotation: screen.rotation || 'normal', url }) });
    const data = await response.json();
    if (!response.ok) return setError(data.error || 'Failed to launch browser');
    setBrowserStatus(prev => ({ ...prev, [screen.name]: true })); setSuccess(`Browser launched on ${screen.name}`);
  }

  async function stopBrowser(display: Display) {
    const screen = screens.find(item => item.slot === display.slot);
    if (!screen) return;
    await fetch('/api/browser/stop', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ screen: screen.name }) });
    setBrowserStatus(prev => ({ ...prev, [screen.name]: false }));
  }

  async function handleSave() {
    try {
      setSaving(true);
      setError(null);
      setSuccess(null);
      
      const response = await fetch('/api/displays', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ displays })
      });
      
      if (!response.ok) throw new Error('Failed to save display configuration');
      
      setSuccess('Display configuration saved successfully');
      setTimeout(() => setSuccess(null), 3000);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save');
    } finally {
      setSaving(false);
    }
  }

  function updateDisplay(id: string, field: keyof Display, value: string | number) {
    setDisplays(prev => prev.map(display => 
      display.id === id ? { ...display, [field]: value } : display
    ));
  }

  function addDisplay() {
    const usedSlots = displays.map(d => d.slot);
    const availableSlot = screens.find(s => !usedSlots.includes(s.slot))?.slot || displays.length + 1;
    
    const newDisplay: Display = {
      id: `display-${Date.now()}`,
      slot: availableSlot,
      url: '',
      mode: 'browser'
    };
    setDisplays([...displays, newDisplay]);
  }

  function removeDisplay(id: string) {
    setDisplays(displays.filter(d => d.id !== id));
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
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold text-white">Displays</h1>
          <p className="text-slate-400 mt-1">Configure display URL assignments</p>
        </div>
        <Button onClick={fetchData} disabled={loading} variant="outline">
          <RefreshCw className="h-4 w-4 mr-2" />
          Refresh
        </Button>
      </div>

      {error && (
        <Card className="bg-red-900/20 border-red-800">
          <CardContent className="pt-6">
            <p className="text-red-400">{error}</p>
          </CardContent>
        </Card>
      )}

      {success && (
        <Card className="bg-green-900/20 border-green-800">
          <CardContent className="pt-6">
            <p className="text-green-400">{success}</p>
          </CardContent>
        </Card>
      )}

      <div className="space-y-4">
        {displays.map((display, index) => (
          <Card key={display.id} className="bg-slate-800 border-slate-700">
            <CardHeader>
              <CardTitle className="text-white flex items-center gap-2">
                <Link2 className="h-5 w-5" />
                Display {index + 1}
              </CardTitle>
              <CardDescription>Configure URL and mode for this display</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                <div className="space-y-2">
                  <Label htmlFor={`slot-${display.id}`}>Screen Slot</Label>
                  <Select
                    value={display.slot.toString()}
                    onValueChange={(value) => updateDisplay(display.id, 'slot', parseInt(value))}
                  >
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {screens.filter((screen) =>
                        screen.slot === display.slot || !displays.some(other => other.id !== display.id && other.slot === screen.slot)
                      ).map((screen) => (
                        <SelectItem key={screen.slot} value={screen.slot.toString()}>
                          Slot {screen.slot} - {screen.name}{screen.positionSide === 'center' ? ' (Center)' : screen.positionSide ? ` (${screen.positionSide} ${screen.positionIndex})` : ''}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>

                <div className="space-y-2">
                  <Label htmlFor={`mode-${display.id}`}>Mode</Label>
                    <Select
                      value={display.mode}
                      onValueChange={(value) => {
                        updateDisplay(display.id, 'mode', value);
                        if (value === 'screenstage') updateDisplay(display.id, 'url', 'http://127.0.0.1:9890');
                      }}
                  >
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="browser">Browser</SelectItem>
                      <SelectItem value="screenstage">ScreenStage</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
              </div>

              {display.mode === 'browser' && (
                <div className="space-y-2">
                  <Label htmlFor={`url-${display.id}`}>Browser URL</Label>
                  <Input
                    id={`url-${display.id}`}
                    value={display.url}
                    onChange={(e) => updateDisplay(display.id, 'url', e.target.value)}
                    placeholder="http://localhost:3000"
                  />
                </div>
              )}

              <div className="flex justify-end">
                <Button variant="outline" onClick={() => launchBrowser(display)} disabled={display.mode === 'browser' && !display.url.trim()}>
                  <Play className="h-4 w-4 mr-2" />
                  {browserStatus[screens.find(screen => screen.slot === display.slot)?.name || ''] ? 'Relaunch Browser' : 'Launch Browser'}
                </Button>
                {browserStatus[screens.find(screen => screen.slot === display.slot)?.name || ''] && (
                  <Button variant="outline" onClick={() => stopBrowser(display)}><Square className="h-4 w-4 mr-2" />Stop Browser</Button>
                )}
                <Button 
                  variant="destructive" 
                  onClick={() => removeDisplay(display.id)}
                >
                  <Trash2 className="h-4 w-4 mr-2" />
                  Remove Display
                </Button>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>

      <div className="flex gap-4">
        <Button onClick={addDisplay} variant="outline">
          <Plus className="h-4 w-4 mr-2" />
          Add Display
        </Button>
        <Button onClick={handleSave} disabled={saving}>
          {saving ? (
            <>
              <Loader2 className="h-4 w-4 mr-2 animate-spin" />
              Saving...
            </>
          ) : (
            <>
              <Save className="h-4 w-4 mr-2" />
              Save Configuration
            </>
          )}
        </Button>
      </div>
    </div>
  );
}
