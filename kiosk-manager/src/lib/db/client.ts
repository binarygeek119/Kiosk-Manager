import Database from 'better-sqlite3';
import path from 'path';
import fs from 'fs';
import os from 'os';

// Use user's home directory for development, /var/lib/kiosk-manager for production (root)
const DB_PATH = process.getuid?.() === 0 
  ? '/var/lib/kiosk-manager/data.db'
  : path.join(os.homedir(), '.kiosk-manager', 'data.db');
const DB_DIR = path.dirname(DB_PATH);

let db: Database.Database | null = null;

function initializeDatabase(): Database.Database {
  if (db) return db;

  // Ensure database directory exists
  if (!fs.existsSync(DB_DIR)) {
    fs.mkdirSync(DB_DIR, { recursive: true, mode: 0o755 });
  }

  // Initialize database
  db = new Database(DB_PATH);

  // Enable WAL mode for better concurrent access
  db.pragma('journal_mode = WAL');

  // Initialize core tables
  db.exec(`
    CREATE TABLE IF NOT EXISTS auth (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      username TEXT UNIQUE NOT NULL,
      password_hash TEXT NOT NULL,
      created_at DATETIME DEFAULT CURRENT_TIMESTAMP
    );

    CREATE TABLE IF NOT EXISTS modules (
      name TEXT PRIMARY KEY,
      version TEXT NOT NULL,
      installed_at DATETIME DEFAULT CURRENT_TIMESTAMP,
      updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
    );

    CREATE TABLE IF NOT EXISTS module_metadata (
      module_name TEXT PRIMARY KEY,
      manifest_json TEXT NOT NULL,
      last_checked DATETIME DEFAULT CURRENT_TIMESTAMP,
      FOREIGN KEY (module_name) REFERENCES modules(name) ON DELETE CASCADE
    );

    CREATE TABLE IF NOT EXISTS screens (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      slot INTEGER NOT NULL DEFAULT 1,
      name TEXT NOT NULL,
      rotation TEXT NOT NULL DEFAULT 'normal',
      resolution TEXT NOT NULL DEFAULT 'auto',
      enabled INTEGER NOT NULL DEFAULT 1,
      position_side TEXT NOT NULL DEFAULT 'center',
      position_index INTEGER NOT NULL DEFAULT 0
    );

    CREATE TABLE IF NOT EXISTS displays (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      screen_slot INTEGER NOT NULL,
      url TEXT NOT NULL,
      mode TEXT NOT NULL DEFAULT 'auto',
      enabled INTEGER NOT NULL DEFAULT 1
    );

    CREATE TABLE IF NOT EXISTS compose_files (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      name TEXT NOT NULL,
      content TEXT NOT NULL,
      created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
      updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
      auto_start INTEGER NOT NULL DEFAULT 1
    );

    CREATE TABLE IF NOT EXISTS plugins (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      name TEXT UNIQUE NOT NULL,
      version TEXT NOT NULL,
      enabled INTEGER NOT NULL DEFAULT 1,
      repository TEXT,
      manifest_json TEXT NOT NULL,
      installed_at DATETIME DEFAULT CURRENT_TIMESTAMP,
      updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
    );

    CREATE TABLE IF NOT EXISTS plugin_repositories (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      name TEXT NOT NULL,
      url TEXT UNIQUE NOT NULL,
      enabled INTEGER NOT NULL DEFAULT 1,
      added_at DATETIME DEFAULT CURRENT_TIMESTAMP
    );
  `);

  db.prepare(`INSERT OR IGNORE INTO plugin_repositories (name, url) VALUES (?, ?)`)
    .run('Official', 'https://raw.githubusercontent.com/binarygeek119/Kiosk-Manager-Plugins/main/manifest.json');
  db.prepare(`UPDATE plugin_repositories SET url = ? WHERE name = 'Official' AND url = ?`)
    .run('https://raw.githubusercontent.com/binarygeek119/Kiosk-Manager-Plugins/main/manifest.json', 'https://github.com/binarygeek119/Kiosk-Manager-Plugins');

  const composeColumns = db.prepare('PRAGMA table_info(compose_files)').all() as Array<{ name: string }>;
  if (!composeColumns.some(column => column.name === 'auto_start')) {
    db.exec('ALTER TABLE compose_files ADD COLUMN auto_start INTEGER NOT NULL DEFAULT 1');
  }

  // Add position columns to databases created by older releases.
  const columns = db.prepare('PRAGMA table_info(screens)').all() as Array<{ name: string }>;
  if (!columns.some(column => column.name === 'position_side')) {
    db.exec("ALTER TABLE screens ADD COLUMN position_side TEXT NOT NULL DEFAULT 'center'");
  }
  if (!columns.some(column => column.name === 'position_index')) {
    db.exec('ALTER TABLE screens ADD COLUMN position_index INTEGER NOT NULL DEFAULT 0');
  }

  return db;
}

// Proxy that lazily initializes the database on first access
const dbProxy = new Proxy({} as Database.Database, {
  get(target, prop) {
    const database = initializeDatabase();
    const value = database[prop as keyof Database.Database];
    if (typeof value === 'function') {
      return value.bind(database);
    }
    return value;
  }
});

export default dbProxy;

// Helper function to run migrations for modules
export function runModuleMigration(moduleName: string, migrationSql: string) {
  try {
    const database = initializeDatabase();
    database.exec(migrationSql);
    console.log(`Migration completed for module: ${moduleName}`);
  } catch (error) {
    console.error(`Migration failed for module ${moduleName}:`, error);
    throw error;
  }
}
