import { moduleRegistry, Module, ModuleManifest } from './registry';
import db from '../db/client';
import path from 'path';
import fs from 'fs';

const MODULES_DIR = '/opt/kiosk-manager/modules';

export async function loadInstalledModules(): Promise<void> {
  // Ensure modules directory exists
  if (!fs.existsSync(MODULES_DIR)) {
    fs.mkdirSync(MODULES_DIR, { recursive: true });
  }

  // Get installed modules from database
  const stmt = db.prepare('SELECT name, version FROM modules');
  const installed = stmt.all() as Array<{ name: string; version: string }>;

  for (const { name, version } of installed) {
    try {
      const modulePath = path.join(MODULES_DIR, name);
      const manifestPath = path.join(modulePath, 'manifest.json');
      
      if (!fs.existsSync(manifestPath)) {
        console.warn(`Module ${name} manifest not found`);
        continue;
      }

      // Load manifest
      const manifest: ModuleManifest = JSON.parse(
        fs.readFileSync(manifestPath, 'utf-8')
      );

      // Check if module has a component
      let Component = undefined;
      const indexPath = path.join(modulePath, 'index.js');
      if (fs.existsSync(indexPath)) {
        const module = await import(indexPath);
        Component = module.default || module.Component;
      }

      const module: Module = {
        name: manifest.name,
        version: manifest.version,
        description: manifest.description,
        dependencies: manifest.dependencies,
        manifest,
        Component,
      };

      // Check dependencies before registering
      if (!moduleRegistry.checkDependencies(module)) {
        console.warn(`Module ${name} has unmet dependencies`);
        continue;
      }

      moduleRegistry.register(module);
      console.log(`Loaded module: ${name}@${version}`);
    } catch (error) {
      console.error(`Failed to load module ${name}:`, error);
    }
  }
}

export async function hotReloadModule(name: string): Promise<boolean> {
  try {
    const modulePath = path.join(MODULES_DIR, name);
    const manifestPath = path.join(modulePath, 'manifest.json');
    
    if (!fs.existsSync(manifestPath)) {
      throw new Error(`Module ${name} not found`);
    }

    // Clear module cache
    const indexPath = path.join(modulePath, 'index.js');
    delete require.cache[require.resolve(indexPath)];

    // Load new version
    const manifest: ModuleManifest = JSON.parse(
      fs.readFileSync(manifestPath, 'utf-8')
    );

    let Component = undefined;
    if (fs.existsSync(indexPath)) {
      const module = await import(indexPath);
      Component = module.default || module.Component;
    }

    const newModule: Module = {
      name: manifest.name,
      version: manifest.version,
      description: manifest.description,
      dependencies: manifest.dependencies,
      manifest,
      Component,
    };

    // Update registry
    await moduleRegistry.update(name, newModule);
    
    // Update database
    const stmt = db.prepare(
      'UPDATE modules SET version = ?, updated_at = datetime("now") WHERE name = ?'
    );
    stmt.run(manifest.version, name);

    console.log(`Hot reloaded module: ${name}@${manifest.version}`);
    return true;
  } catch (error) {
    console.error(`Failed to hot reload module ${name}:`, error);
    return false;
  }
}

// Initialize modules on startup
export async function initializeModules(): Promise<void> {
  await loadInstalledModules();
  console.log(`Loaded ${moduleRegistry.getAll().length} modules`);
}
