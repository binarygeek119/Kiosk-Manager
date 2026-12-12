'use client';

import { useEffect, useState } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Monitor, Save, Loader2, RefreshCw, Trash2 } from 'lucide-react';

interface Screen {
  id: string;
  slot: number;
  name: string;
  resolution: string;
  rotation: string;
  positionSide: 'left' | 'center' | 'right';
  positionIndex: number;
}

interface DisplayOutput {
  name: string;
  connected: boolean;
  primary: boolean;
  resolution: string;
  available_resolutions: string[];
}

function defaultPosition(index: number, count: number): { positionSide: Screen['positionSide']; positionIndex: number } {
  // Odd display counts have a real center. Even counts intentionally do not:
  // two displays are Left 1 and Right 1, not Center and Right 1.
  const hasCenter = count % 2 === 1;
  const centerIndex = hasCenter ? Math.floor(count / 2) : -1;
  if (index === centerIndex) return { positionSide: 'center', positionIndex: 0 };
  if (index < (hasCenter ? centerIndex : count / 2)) {
    return { positionSide: 'left', positionIndex: (hasCenter ? centerIndex : count / 2) - index };
  }
  return { positionSide: 'right', positionIndex: index - (hasCenter ? centerIndex : count / 2) + (hasCenter ? 0 : 1) };
}

export default function ScreensPage() {
  const [screens, setScreens] = useState<Screen[]>([]);
  const [outputs, setOutputs] = useState<DisplayOutput[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);
  const [refreshing, setRefreshing] = useState(false);

  useEffect(() => {
    fetchData();
  }, []);

  async function fetchData() {
    try {
      setLoading(true);
      const [screensRes, outputsRes] = await Promise.all([
        fetch('/api/screens'),
        fetch('/api/outputs')
      ]);
      
      if (!screensRes.ok || !outputsRes.ok) throw new Error('Failed to fetch data');
      
      const screensData = await screensRes.json();
      const outputsData = await outputsRes.json();
      
      const screenCount = Math.max(outputsData.outputs?.length || 0, screensData.screens?.length || 0);
      const processedScreens = (screensData.screens || []).map((s: any, index: number) => {
        const legacyPosition = typeof s.position === 'string' ? s.position.toLowerCase() : '';
        const legacyMatch = legacyPosition.match(/^(left|right)\s+(\d+)/);
        const fallback = defaultPosition(index, screenCount || 1);
        const positionSide = s.positionSide || (legacyPosition === 'center' ? 'center' : legacyMatch?.[1]) || fallback.positionSide;
        const positionIndex = positionSide === 'center' ? 0 : Number(s.positionIndex || legacyMatch?.[2] || fallback.positionIndex);
        return {
        id: s.id || `screen-${Date.now()}-${Math.random()}`,
          slot: Number(s.slot) || index + 1,
          name: s.name || s.monitor || 'auto',
          resolution: s.resolution || 'auto',
          rotation: s.rotation || 'normal',
          positionSide,
          positionIndex: Math.max(positionSide === 'center' ? 0 : 1, positionIndex)
        };
      });
      
      setScreens(processedScreens);
      setOutputs(outputsData.outputs || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error');
    } finally {
      setLoading(false);
    }
  }

  async function handleRefresh() {
    setRefreshing(true);
    await fetchData();
    setRefreshing(false);
  }

  async function handleSave() {
    try {
      setSaving(true);
      setError(null);
      setSuccess(null);
      
      // Convert to API format
      const screensToSave = screens.map((s, index) => ({
        id: s.id,
        slot: index + 1,
        name: s.name,
        monitor: s.name,
        rotation: s.rotation,
        resolution: s.resolution,
        position: s.positionSide === 'center' ? 'center' : `${s.positionSide} ${s.positionIndex}`,
        positionSide: s.positionSide,
        positionIndex: s.positionIndex
      }));
      
      const response = await fetch('/api/screens', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ screens: screensToSave })
      });
      
      if (!response.ok) throw new Error('Failed to save screen configuration');
      
      setSuccess('Screen configuration saved successfully');
      setTimeout(() => setSuccess(null), 3000);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save');
    } finally {
      setSaving(false);
    }
  }

  function updateScreen(id: string, field: keyof Screen, value: string | number) {
    setScreens(prev => prev.map(screen => 
      screen.id === id ? { ...screen, [field]: value } : screen
    ));
  }

  function addScreen() {
    // Find the next available display that's not already assigned
    const usedNames = screens.map(s => s.name);
    const availableOutput = outputs.find(o => !usedNames.includes(o.name));
    
    const newScreen: Screen = {
      id: `screen-${Date.now()}`,
      slot: screens.length + 1,
      name: availableOutput?.name || `Screen ${screens.length + 1}`,
      resolution: availableOutput?.available_resolutions?.[0] || 'auto',
      rotation: 'normal',
      ...defaultPosition(screens.length, Math.max(outputs.length, screens.length + 1))
    };
    setScreens([...screens, newScreen]);
  }

  function removeScreen(id: string) {
    setScreens(screens.filter(s => s.id !== id));
  }

  const positionOptions = (count: number) => {
    const options: Array<{ value: string; label: string }> = [];
    for (let index = 1; index <= Math.ceil(count / 2); index++) {
      options.push({ value: `left:${index}`, label: `Left ${index}` });
    }
    if (count % 2 === 1) options.push({ value: 'center:0', label: 'Center' });
    for (let index = 1; index <= Math.ceil(count / 2); index++) {
      options.push({ value: `right:${index}`, label: `Right ${index}` });
    }
    return options;
  };

  const displayCount = Math.max(outputs.length, screens.length, 1);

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
          <h1 className="text-3xl font-bold text-white">Screens</h1>
          <p className="text-slate-400 mt-1">Configure physical displays</p>
        </div>
        <Button onClick={handleRefresh} disabled={refreshing} variant="outline">
          <RefreshCw className={`h-4 w-4 mr-2 ${refreshing ? 'animate-spin' : ''}`} />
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

      {/* Connected Displays Info */}
      {outputs.length > 0 && (
        <Card className="bg-slate-800 border-slate-700">
          <CardHeader>
            <CardTitle className="text-white flex items-center gap-2">
              <Monitor className="h-5 w-5" />
              Detected Displays ({outputs.length})
            </CardTitle>
            <CardDescription>Connected display devices found by xrandr</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
              {outputs.map((output) => (
                <div key={output.name} className="p-3 bg-slate-900 rounded-lg border border-slate-600">
                  <div className="font-medium text-white">{output.name}</div>
                  <div className="text-sm text-slate-400">
                    {output.resolution} {output.primary && '(Primary)'}
                  </div>
                  <div className="text-xs text-slate-500">
                    {output.available_resolutions?.length || 0} resolutions available
                  </div>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      )}

      <div className="space-y-4">
        {screens.map((screen, index) => (
          <Card key={screen.id} className="bg-slate-800 border-slate-700">
            <CardHeader>
              <CardTitle className="text-white flex items-center gap-2">
                <Monitor className="h-5 w-5" />
                Screen {index + 1}
              </CardTitle>
              <CardDescription>Configure display settings</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div className="space-y-2">
                  <Label htmlFor={`name-${screen.id}`}>Display Name</Label>
                  <Select
                    value={screen.name}
                    onValueChange={(value) => updateScreen(screen.id, 'name', value)}
                  >
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {outputs.map((output) => (
                        <SelectItem key={output.name} value={output.name}>
                          {output.name} {output.connected ? '(Connected)' : '(Disconnected)'}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>

                <div className="space-y-2">
                  <Label htmlFor={`resolution-${screen.id}`}>Resolution</Label>
                  <Select
                    value={screen.resolution}
                    onValueChange={(value) => updateScreen(screen.id, 'resolution', value)}
                  >
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {outputs.find(o => o.name === screen.name)?.available_resolutions?.map((res) => (
                        <SelectItem key={res} value={res}>
                          {res}
                        </SelectItem>
                      ))}
                      {(!outputs.find(o => o.name === screen.name)?.available_resolutions?.length) && (
                        <SelectItem value="auto">Auto</SelectItem>
                      )}
                    </SelectContent>
                  </Select>
                </div>

                <div className="space-y-2">
                  <Label htmlFor={`rotation-${screen.id}`}>Rotation</Label>
                  <Select
                    value={screen.rotation}
                    onValueChange={(value) => updateScreen(screen.id, 'rotation', value)}
                  >
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="normal">Normal</SelectItem>
                      <SelectItem value="left">Left (90°)</SelectItem>
                      <SelectItem value="right">Right (270°)</SelectItem>
                      <SelectItem value="inverted">Inverted (180°)</SelectItem>
                    </SelectContent>
                  </Select>
                </div>

                {/* Position Control */}
                <div className="space-y-2">
                  <Label>Position</Label>
                  <div className="flex gap-2">
                    <Select
                      value={`${screen.positionSide}:${screen.positionIndex}`}
                      onValueChange={(value) => {
                        const [positionSide, rawIndex] = value.split(':');
                        setScreens(prev => prev.map(item => item.id === screen.id
                          ? { ...item, positionSide: positionSide as Screen['positionSide'], positionIndex: Number(rawIndex) }
                          : item));
                      }}
                    >
                      <SelectTrigger className="w-44">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        {positionOptions(displayCount).map(option => (
                          <SelectItem key={option.value} value={option.value}>{option.label}</SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    
                  </div>
                  <p className="text-xs text-slate-500">
                    {screen.positionSide === 'center' ? 'Center screen' : `${screen.positionSide === 'left' ? 'Left' : 'Right'} ${screen.positionIndex} from center`}
                  </p>
                </div>
              </div>

              <div className="flex justify-end">
                <Button 
                  variant="destructive" 
                  onClick={() => removeScreen(screen.id)}
                >
                  <Trash2 className="h-4 w-4 mr-2" />
                  Remove Screen
                </Button>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>

      <div className="flex gap-4">
        <Button onClick={addScreen} variant="outline">
          <Monitor className="h-4 w-4 mr-2" />
          Add Screen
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
