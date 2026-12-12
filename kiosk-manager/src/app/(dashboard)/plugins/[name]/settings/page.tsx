'use client';
import { use } from 'react';
import Link from 'next/link';
import { Button } from '@/components/ui/button';
export default function PluginSettingsPage({ params }: { params: Promise<{ name: string }> }) {
  const { name } = use(params);
  return <div className="space-y-4"><div className="flex items-center justify-between"><div><h1 className="text-3xl font-bold text-white">{name} Settings</h1><p className="text-slate-400">Plugin settings</p></div><Link href={`/plugins/${name}`}><Button variant="outline">Back to Plugin</Button></Link></div><div className="overflow-hidden rounded-lg border border-slate-700 bg-white"><iframe title={`${name} settings`} src={`/api/plugins/${encodeURIComponent(name)}/proxy/settings`} className="h-[calc(100vh-180px)] min-h-[650px] w-full border-0" /></div></div>;
}
