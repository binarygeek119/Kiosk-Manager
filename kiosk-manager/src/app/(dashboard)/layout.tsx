import Link from 'next/link';
import { Home, Monitor, Container, Link2, RefreshCw, Info, Settings, Store, Plug } from 'lucide-react';

const navigation = [
  { name: 'Home', href: '/', icon: Home },
  { name: 'Screens', href: '/screens', icon: Monitor },
  { name: 'Docker', href: '/docker', icon: Container },
  { name: 'Displays', href: '/displays', icon: Link2 },
  { name: 'Updates', href: '/updates', icon: RefreshCw },
  { name: 'Plugin Store', href: '/store', icon: Store },
  { name: 'Plugins', href: '/plugins', icon: Plug },
  { name: 'About', href: '/about', icon: Info },
  { name: 'System', href: '/system', icon: Settings },
];

export default function DashboardLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <div className="min-h-screen bg-slate-900">
      <div className="flex h-screen">
        {/* Sidebar */}
        <div className="w-64 bg-slate-800 border-r border-slate-700 flex flex-col">
          <div className="p-6">
            <h1 className="text-xl font-bold text-white">Kiosk Manager</h1>
            <p className="text-sm text-slate-400 mt-1">Ubuntu Display OS</p>
          </div>
          
          <nav className="flex-1 px-4 space-y-1">
            {navigation.map((item) => {
              const Icon = item.icon;
              return (
                <Link
                  key={item.name}
                  href={item.href}
                  className="flex items-center px-4 py-3 text-sm font-medium text-slate-300 rounded-lg hover:bg-slate-700 hover:text-white transition-colors"
                >
                  <Icon className="w-5 h-5 mr-3" />
                  {item.name}
                </Link>
              );
            })}
          </nav>

          <div className="p-4 border-t border-slate-700">
            <p className="text-xs text-slate-500">v3.0.0</p>
          </div>
        </div>

        {/* Main content */}
        <div className="flex-1 overflow-auto bg-slate-900">
          <div className="p-8">
            {children}
          </div>
        </div>
      </div>
    </div>
  );
}
