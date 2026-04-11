import { pool, getConnectionInfo, query } from './connection';
import { initializeDatabase, closeDatabase } from './init';

async function main() {
  console.log('🔍 DB config:', getConnectionInfo());
  try {
    const client = await pool.connect();
    client.release();
    console.log('✅ connected');

    // smoke query
    const res = await query(`SELECT NOW() as now`);
    console.log('⏱️ now:', res.rows[0].now);

    // try init schema
    const init = await initializeDatabase();
    if (!init.ok) {
      console.warn('⚠️ init failed (likely read-only):', init.error?.message || init.error);
    } else {
      console.log('✅ schema ensured');
    }
  } catch (e: any) {
    console.error('❌ connection failed:', e.message);
  } finally {
    await closeDatabase();
  }
}

main();










