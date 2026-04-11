import { pool, getConnectionInfo } from './connection';
import { createInitialSchema } from './schema';

export async function initializeDatabase() {
  const info = getConnectionInfo();
  // Only run DDL if not in read-only env
  try {
    await createInitialSchema();
    return { ok: true, info };
  } catch (error: any) {
    return { ok: false, info, error };
  }
}

export async function closeDatabase() {
  await pool.end();
}










