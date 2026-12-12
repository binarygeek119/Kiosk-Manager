'use client';
import { use, useState } from 'react';
import Link from 'next/link';
import { Button } from '@/components/ui/button';
export default function PluginPage({ params }: { params: Promise<{ name: string }> }) {
  const { name } = use(params);
  const [settingsOpen, setSettingsOpen] = useState(false);
  return <div className="space-y-4"><div className="flex items-center justify-between"><div><h1 className="text-3xl font-bold text-white">{name}</h1><p className="text-slate-400">Plugin interface</p></div><div className="flex gap-2">{name === 'screenstage-2' && <Button onClick={() => setSettingsOpen(true)}>Open ScreenStage Settings</Button>}<Link href="/plugins"><Button variant="outline">Back to Plugins</Button></Link></div></div><div className="overflow-hidden rounded-lg border border-slate-700 bg-white"><iframe title={`${name} plugin`} src={`/api/plugins/${encodeURIComponent(name)}/ui`} className="h-[calc(100vh-220px)] min-h-[500px] w-full border-0" /></div>{settingsOpen && <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4"><div className="flex h-[95vh] w-full max-w-[1500px] flex-col overflow-hidden rounded-lg border border-slate-600 bg-slate-900 shadow-2xl"><div className="flex items-center justify-between border-b border-slate-700 px-4 py-3"><h2 className="font-semibold text-white">ScreenStage Settings</h2><Button variant="outline" onClick={() => setSettingsOpen(false)}>Close Settings</Button></div><iframe title="ScreenStage Settings" src={`/api/plugins/${encodeURIComponent(name)}/proxy/settings`} className="min-h-0 flex-1 border-0 bg-white" /></div></div>}</div>;
}
