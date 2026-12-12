export interface ModuleManifest {
  name: string;
  version: string;
  description: string;
  author?: string;
  dependencies?: Record<string, string>;
  permissions?: string[];
  routes?: Array<{
    path: string;
    component: string;
  }>;
  apiRoutes?: Array<{
    path: string;
    method: string;
  }>;
}

export interface Module {
  name: string;
  version: string;
  description: string;
  dependencies?: Record<string, string>;
  manifest: ModuleManifest;
  Component?: React.ComponentType<any>;
  routes?: any[];
  apiRoutes?: any[];
  onMount?: () => Promise<void> | void;
  onUnmount?: () => Promise<void> | void;
}

export class ModuleRegistry {
  private modules: Map<string, Module> = new Map();

  register(module: Module): void {
    this.modules.set(module.name, module);
  }

  get(name: string): Module | undefined {
    return this.modules.get(name);
  }

  getAll(): Module[] {
    return Array.from(this.modules.values());
  }

  async update(name: string, newModule: Module): Promise<void> {
    const oldModule = this.modules.get(name);
    if (oldModule?.onUnmount) {
      await oldModule.onUnmount();
    }
    
    this.modules.set(name, newModule);
    
    if (newModule.onMount) {
      await newModule.onMount();
    }
  }

  checkDependencies(module: Module): boolean {
    if (!module.dependencies) return true;
    
    for (const [depName, depVersion] of Object.entries(module.dependencies)) {
      const installed = this.modules.get(depName);
      if (!installed) return false;
      // Simple version check - could be enhanced
      if (installed.version !== depVersion) return false;
    }
    return true;
  }
}

export const moduleRegistry = new ModuleRegistry();
