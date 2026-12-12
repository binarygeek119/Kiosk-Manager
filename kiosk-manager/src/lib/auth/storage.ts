import bcrypt from 'bcryptjs';
import db from '../db/client';

export interface Credentials {
  username: string;
  passwordHash: string;
  createdAt: string;
}

export async function hashPassword(password: string): Promise<string> {
  const salt = await bcrypt.genSalt(10);
  return bcrypt.hash(password, salt);
}

export async function verifyPassword(
  password: string,
  hash: string
): Promise<boolean> {
  return bcrypt.compare(password, hash);
}

export async function saveCredentials(
  username: string,
  passwordHash: string
): Promise<void> {
  const stmt = db.prepare(`
    INSERT OR REPLACE INTO auth (username, password_hash, created_at)
    VALUES (?, ?, datetime('now'))
  `);
  stmt.run(username, passwordHash);
}

export async function loadCredentials(): Promise<Credentials | null> {
  const stmt = db.prepare('SELECT username, password_hash, created_at FROM auth LIMIT 1');
  const row = stmt.get() as any;
  if (!row) return null;
  return {
    username: row.username,
    passwordHash: row.password_hash,
    createdAt: row.created_at,
  };
}

export function isAuthConfigured(): boolean {
  const stmt = db.prepare('SELECT COUNT(*) as count FROM auth');
  const row = stmt.get() as any;
  return row.count > 0;
}

export async function verifyCredentials(
  username: string,
  password: string
): Promise<boolean> {
  const creds = await loadCredentials();
  if (!creds) return false;
  if (username !== creds.username) return false;
  return verifyPassword(password, creds.passwordHash);
}
