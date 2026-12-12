'use client';
import Link from 'next/link';
import { Button } from '@/components/ui/button';
export default function ScreenStageSettingsPage() {
  return <div className="space-y-4"><div className="flex items-center justify-between"><div><h1 className="text-3xl font-bold text-white">ScreenStage Settings</h1><p className="text-slate-400">Native ScreenStage configuration</p></div><Link href="/plugins/screenstage-2"><Button variant="outline">Back to Plugin</Button></Link></div><div className="overflow-hidden rounded-lg border border-slate-700 bg-white"><iframe title="ScreenStage Settings" src="/api/plugins/screenstage-2/proxy/settings" className="h-[calc(100vh-180px)] min-h-[650px] w-full border-0" /></div></div>;
}
