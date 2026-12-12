'use client';

import { useEffect, useState } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Container, Play, Square, RefreshCw, Loader2, Trash2, Upload } from 'lucide-react';

interface DockerContainer {
  id: string;
  name: string;
  image: string;
  status: string;
  state: string;
  ports: string;
}

interface ComposeFile { id: number; name: string; content?: string; updatedAt: string; autoStart: number; }

export default function DockerPage() {
  const [containers, setContainers] = useState<DockerContainer[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [actionLoading, setActionLoading] = useState<string | null>(null);
  const [compose, setCompose] = useState('');
  const [composeLoading, setComposeLoading] = useState(false);
  const [message, setMessage] = useState<string | null>(null);
  const [composeFiles, setComposeFiles] = useState<ComposeFile[]>([]);
  const [selectedFile, setSelectedFile] = useState<number | null>(null);
  const [composeName, setComposeName] = useState('');
  const [autoStart, setAutoStart] = useState(true);

  useEffect(() => {
    fetchContainers();
    fetchComposeFiles();
  }, []);

  async function fetchComposeFiles() {
    const response = await fetch('/api/docker/compose/files');
    if (response.ok) setComposeFiles((await response.json()).files || []);
  }

  async function selectComposeFile(id: number) {
    const response = await fetch(`/api/docker/compose/files/${id}`);
    if (!response.ok) return;
    const file = (await response.json()).file;
    setSelectedFile(file.id); setComposeName(file.name); setCompose(file.content); setAutoStart(file.autoStart !== 0);
  }

  function newComposeFile() {
    setSelectedFile(null); setComposeName(''); setCompose(''); setAutoStart(true); setError(null);
  }

  async function saveComposeFile() {
    if (!composeName.trim() || !compose.trim()) return setError('Enter a file name and Compose content');
    const url = selectedFile ? `/api/docker/compose/files/${selectedFile}` : '/api/docker/compose/files';
    const response = await fetch(url, {
      method: selectedFile ? 'PUT' : 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name: composeName, content: compose, autoStart })
    });
    const data = await response.json();
    if (!response.ok) return setError(data.error || 'Failed to save Compose file');
    if (!selectedFile) setSelectedFile(data.id);
    setMessage('Compose file saved'); await fetchComposeFiles();
  }

  async function deleteComposeFile() {
    if (!selectedFile || !confirm('Delete this saved Compose file?')) return;
    const response = await fetch(`/api/docker/compose/files/${selectedFile}`, { method: 'DELETE' });
    if (response.ok) { newComposeFile(); await fetchComposeFiles(); setMessage('Compose file deleted'); }
  }

  async function fetchContainers() {
    try {
      setLoading(true);
      const response = await fetch('/api/docker/containers');
      if (!response.ok) throw new Error('Failed to fetch containers');
      const data = await response.json();
      setContainers(data.containers || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error');
    } finally {
      setLoading(false);
    }
  }

  async function pullImage(containerId: string) {
    try {
      setActionLoading(`${containerId}:pull`);
      const response = await fetch('/api/docker/pull', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ containerId })
      });
      if (!response.ok) throw new Error('Failed to pull latest image');
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to pull latest image');
    } finally {
      setActionLoading(null);
    }
  }

  async function deployCompose() {
    if (!compose.trim()) return setError('Paste a Docker Compose file before deploying');
    try {
      setComposeLoading(true);
      setError(null);
      const response = await fetch('/api/docker/compose', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ compose, projectName: composeName || 'kiosk-compose', autoStart })
      });
      const data = await response.json();
      if (!response.ok) throw new Error(data.error || 'Failed to deploy Compose file');
      setMessage(data.message || 'Docker Compose services deployed');
      await fetchContainers();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to deploy Compose file');
    } finally {
      setComposeLoading(false);
    }
  }

  async function handleContainerAction(containerId: string, action: 'start' | 'stop' | 'restart' | 'remove') {
    try {
      setActionLoading(containerId);
      const response = await fetch('/api/docker/containers', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ containerId, action })
      });
      
      if (!response.ok) throw new Error(`Failed to ${action} container`);
      
      await fetchContainers();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to perform action');
    } finally {
      setActionLoading(null);
    }
  }

  function getStatusBadge(state: string) {
    const stateLower = state.toLowerCase();
    if (stateLower.includes('running')) {
      return <Badge className="bg-green-600">Running</Badge>;
    } else if (stateLower.includes('exited') || stateLower.includes('stopped')) {
      return <Badge className="bg-red-600">Stopped</Badge>;
    } else {
      return <Badge className="bg-yellow-600">{state}</Badge>;
    }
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
          <h1 className="text-3xl font-bold text-white">Docker Containers</h1>
          <p className="text-slate-400 mt-1">Manage Docker containers</p>
        </div>
        <Button onClick={fetchContainers} disabled={loading} variant="outline">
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

      {message && (
        <Card className="bg-green-900/20 border-green-800">
          <CardContent className="pt-6"><p className="text-green-400">{message}</p></CardContent>
        </Card>
      )}

      <Card className="bg-slate-800 border-slate-700">
        <CardHeader>
          <CardTitle className="text-white flex items-center gap-2"><Upload className="h-5 w-5" />Deploy Docker Compose</CardTitle>
          <CardDescription>Save multiple Compose files, then select and deploy them whenever needed.</CardDescription>
        </CardHeader>
        <CardContent className="space-y-3">
          <div className="flex flex-wrap gap-2">
            <select value={selectedFile ?? ''} onChange={(event) => event.target.value ? selectComposeFile(Number(event.target.value)) : newComposeFile()} className="flex-1 rounded-md border border-slate-600 bg-slate-950 px-3 py-2 text-sm text-white">
              <option value="">New Compose file</option>
              {composeFiles.map(file => <option key={file.id} value={file.id}>{file.name}</option>)}
            </select>
            <Button type="button" variant="outline" onClick={newComposeFile}>New</Button>
          </div>
          <input value={composeName} onChange={(event) => setComposeName(event.target.value)} placeholder="Compose file name (for example: screenstage)" className="w-full rounded-md border border-slate-600 bg-slate-950 px-3 py-2 text-sm text-white placeholder:text-slate-600" />
          <label className="flex items-center gap-3 text-sm text-slate-200">
            <input type="checkbox" checked={autoStart} onChange={(event) => setAutoStart(event.target.checked)} className="h-4 w-4 accent-blue-500" />
            Auto-start containers after system reboot
          </label>
          <textarea
            value={compose}
            onChange={(event) => setCompose(event.target.value)}
            placeholder={'services:\n  example:\n    image: nginx:latest\n    ports:\n      - "8080:80"'}
            spellCheck={false}
            aria-label="Docker Compose file"
            className="min-h-[260px] w-full rounded-md border border-slate-600 bg-slate-950 p-3 font-mono text-sm text-slate-100 placeholder:text-slate-600 focus:border-slate-400 focus:outline-none"
          />
          <div className="flex flex-wrap justify-end gap-2">
            <Button variant="outline" onClick={saveComposeFile} disabled={!composeName.trim() || !compose.trim()}>Save file</Button>
            {selectedFile && <Button variant="destructive" onClick={deleteComposeFile}>Delete file</Button>}
            <Button onClick={deployCompose} disabled={composeLoading || !compose.trim()}>
              {composeLoading ? <Loader2 className="h-4 w-4 mr-2 animate-spin" /> : <Upload className="h-4 w-4 mr-2" />}
              {composeLoading ? 'Deploying...' : 'Validate and Deploy'}
            </Button>
          </div>
        </CardContent>
      </Card>

      <div className="grid gap-4">
        {containers.length === 0 ? (
          <Card className="bg-slate-800 border-slate-700">
            <CardContent className="pt-6">
              <p className="text-slate-400 text-center">No Docker containers found</p>
            </CardContent>
          </Card>
        ) : (
          containers.map((container) => (
            <Card key={container.id} className="bg-slate-800 border-slate-700">
              <CardHeader>
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-3">
                    <Container className="h-6 w-6 text-slate-400" />
                    <div>
                      <CardTitle className="text-white">{container.name}</CardTitle>
                      <CardDescription className="text-sm">
                        {container.image}
                      </CardDescription>
                    </div>
                  </div>
                  {getStatusBadge(container.state)}
                </div>
              </CardHeader>
              <CardContent>
                <div className="space-y-3">
                  <div className="grid grid-cols-2 gap-4 text-sm">
                    <div>
                      <span className="text-slate-400">Status:</span>
                      <p className="text-white">{container.status}</p>
                    </div>
                    {container.ports && (
                      <div>
                        <span className="text-slate-400">Ports:</span>
                        <p className="text-white font-mono text-xs">{container.ports}</p>
                      </div>
                    )}
                  </div>
                  
                  <div className="flex gap-2 pt-2">
                    {container.state.toLowerCase().includes('running') ? (
                      <>
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() => handleContainerAction(container.id, 'stop')}
                          disabled={actionLoading === container.id}
                        >
                          <Square className="h-4 w-4 mr-1" />
                          Stop
                        </Button>
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() => handleContainerAction(container.id, 'restart')}
                          disabled={actionLoading === container.id}
                        >
                          <RefreshCw className="h-4 w-4 mr-1" />
                          Restart
                        </Button>
                      </>
                    ) : (
                      <Button
                        size="sm"
                        variant="outline"
                        onClick={() => handleContainerAction(container.id, 'start')}
                        disabled={actionLoading === container.id}
                      >
                        <Play className="h-4 w-4 mr-1" />
                        Start
                      </Button>
                    )}
                    <Button
                      size="sm"
                      variant="destructive"
                      onClick={() => {
                        if (confirm('Are you sure you want to remove this container?')) {
                          handleContainerAction(container.id, 'remove');
                        }
                      }}
                      disabled={actionLoading === container.id}
                    >
                      <Trash2 className="h-4 w-4 mr-1" />
                      Remove
                    </Button>
                    <Button
                      size="sm"
                      variant="outline"
                      onClick={() => pullImage(container.id)}
                      disabled={actionLoading !== null}
                    >
                      <RefreshCw className="h-4 w-4 mr-1" />
                      Pull latest image
                    </Button>
                  </div>
                </div>
              </CardContent>
            </Card>
          ))
        )}
      </div>
    </div>
  );
}
