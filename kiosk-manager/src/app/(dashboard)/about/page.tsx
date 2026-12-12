'use client';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Separator } from '@/components/ui/separator';
import { Info, ExternalLink, Heart } from 'lucide-react';

export default function AboutPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold text-white">About</h1>
        <p className="text-slate-400 mt-1">Kiosk Manager information and documentation</p>
      </div>

      <Card className="bg-slate-800 border-slate-700">
        <CardHeader>
          <div className="flex items-center gap-3">
            <Info className="h-6 w-6 text-slate-400" />
            <div>
              <CardTitle className="text-white">Kiosk Manager</CardTitle>
              <CardDescription>Ubuntu Display OS Management System</CardDescription>
            </div>
          </div>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex items-center justify-between">
            <span className="text-slate-400">Version</span>
            <Badge variant="secondary" className="bg-slate-700 text-slate-300">v3.0.0</Badge>
          </div>
          <Separator className="bg-slate-700" />
          <div className="space-y-2">
            <p className="text-slate-300">
              Kiosk Manager is a modern, modular management system for Ubuntu-based display kiosks.
              It provides a web-based interface for managing screens, Docker containers, display URLs,
              and system updates.
            </p>
          </div>
        </CardContent>
      </Card>

      <Card className="bg-slate-800 border-slate-700">
        <CardHeader>
          <CardTitle className="text-white flex items-center gap-2">
            <ExternalLink className="h-5 w-5" />
            Open Source
          </CardTitle>
        </CardHeader>
        <CardContent>
          <p className="text-slate-300 mb-4">
            Kiosk Manager is open source and available on GitHub. Contributions, bug reports,
            and feature requests are welcome!
          </p>
          <a
            href="https://github.com/binarygeek119/ubuntudisplayos"
            target="_blank"
            rel="noopener noreferrer"
            className="inline-flex items-center gap-2 text-blue-400 hover:text-blue-300 transition-colors"
          >
            <ExternalLink className="h-4 w-4" />
            View on GitHub
          </a>
        </CardContent>
      </Card>

      <Card className="bg-slate-800 border-slate-700">
        <CardHeader>
          <CardTitle className="text-white">Features</CardTitle>
        </CardHeader>
        <CardContent>
          <ul className="space-y-2 text-slate-300">
            <li className="flex items-start gap-2">
              <span className="text-green-400 mt-1">✓</span>
              <span>Multi-display management with rotation and resolution control</span>
            </li>
            <li className="flex items-start gap-2">
              <span className="text-green-400 mt-1">✓</span>
              <span>Docker container management with start/stop/restart controls</span>
            </li>
            <li className="flex items-start gap-2">
              <span className="text-green-400 mt-1">✓</span>
              <span>Display URL assignment to specific screens</span>
            </li>
            <li className="flex items-start gap-2">
              <span className="text-green-400 mt-1">✓</span>
              <span>Modular architecture with hot-reload capability</span>
            </li>
            <li className="flex items-start gap-2">
              <span className="text-green-400 mt-1">✓</span>
              <span>System and application update management</span>
            </li>
            <li className="flex items-start gap-2">
              <span className="text-green-400 mt-1">✓</span>
              <span>Basic authentication with first-time setup wizard</span>
            </li>
            <li className="flex items-start gap-2">
              <span className="text-green-400 mt-1">✓</span>
              <span>System information and power controls</span>
            </li>
          </ul>
        </CardContent>
      </Card>

      <Card className="bg-slate-800 border-slate-700">
        <CardHeader>
          <CardTitle className="text-white">Technology Stack</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-2 gap-4 text-sm">
            <div>
              <p className="text-slate-400 mb-1">Frontend</p>
              <p className="text-slate-300">Next.js 14, React 18, TypeScript</p>
            </div>
            <div>
              <p className="text-slate-400 mb-1">Styling</p>
              <p className="text-slate-300">Tailwind CSS, shadcn/ui</p>
            </div>
            <div>
              <p className="text-slate-400 mb-1">Database</p>
              <p className="text-slate-300">SQLite (better-sqlite3)</p>
            </div>
            <div>
              <p className="text-slate-400 mb-1">Authentication</p>
              <p className="text-slate-300">Basic Auth, bcryptjs</p>
            </div>
            <div>
              <p className="text-slate-400 mb-1">Runtime</p>
              <p className="text-slate-300">Node.js 22</p>
            </div>
            <div>
              <p className="text-slate-400 mb-1">Platform</p>
              <p className="text-slate-300">Ubuntu Linux</p>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card className="bg-slate-800 border-slate-700">
        <CardHeader>
          <CardTitle className="text-white flex items-center gap-2">
            <Heart className="h-5 w-5 text-red-400" />
            Acknowledgments
          </CardTitle>
        </CardHeader>
        <CardContent>
          <p className="text-slate-300">
            Built with modern web technologies and designed for reliability in kiosk environments.
            Special thanks to the open source community for the amazing tools and libraries that
            make this project possible.
          </p>
        </CardContent>
      </Card>
    </div>
  );
}
