import fs from 'fs/promises';
import path from 'path';
import Database from 'better-sqlite3';
import db from '@/lib/db/client';

export const PLUGIN_DIR = process.getuid?.() === 0 ? '/var/lib/kiosk-manager/plugins' : path.join(process.cwd(), '.plugins');
const loaded = new Map<string, any>();

export async function pluginDatabase(name: string) {
  if (!/^[a-zA-Z0-9_-]+$/.test(name)) throw new Error('Invalid plugin name');
  const directory = path.join(PLUGIN_DIR, name);
  await fs.mkdir(directory, { recursive: true, mode: 0o750 });
  return new Database(path.join(directory, 'data.db'));
}

export function installedPlugins() {
  return db.prepare('SELECT id, name, version, enabled, repository, manifest_json AS manifest, installed_at AS installedAt, updated_at AS updatedAt FROM plugins ORDER BY name').all();
}

export async function reloadPlugin(name: string) {
  if (!/^[a-zA-Z0-9_-]+$/.test(name)) throw new Error('Invalid plugin name');
  const manifestPath = path.join(PLUGIN_DIR, name, 'manifest.json');
  const manifest = JSON.parse(await fs.readFile(manifestPath, 'utf8'));
  const previous = loaded.get(name);
  if (previous?.onUnload) await previous.onUnload();
  const entry = path.join(PLUGIN_DIR, name, manifest.entry || 'index.js');
  delete require.cache[require.resolve(entry)];
  const plugin = require(entry);
  if (plugin.onLoad) await plugin.onLoad({ name, manifest, dataDirectory: path.join(PLUGIN_DIR, name) });
  loaded.set(name, plugin);
  return true;
}

export async function unloadPlugin(name: string) {
  const plugin = loaded.get(name);
  if (plugin?.onUnload) await plugin.onUnload();
  loaded.delete(name);
}
