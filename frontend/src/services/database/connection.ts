import { Pool } from 'pg';
import type { PoolConfig, QueryResult } from 'pg';

// Database configuration sourced from env, with safe defaults per user's cluster
const DB_HOST = import.meta.env.VITE_DB_HOST || '10.54.1.57';
const DB_PORT = Number(import.meta.env.VITE_DB_PORT || 5432);
const DB_NAME = import.meta.env.VITE_DB_NAME || 'aizcspace';
const DB_USER = import.meta.env.VITE_DB_USER || 'postgres';
const DB_PASSWORD = import.meta.env.VITE_DB_PASSWORD || 'ujSBAaZSoV';

// SSL explicitly disabled per environment constraints
const DB_SSL = false;

const poolConfig: PoolConfig = {
  host: DB_HOST,
  port: DB_PORT,
  database: DB_NAME,
  user: DB_USER,
  password: DB_PASSWORD,
  ssl: DB_SSL ? { rejectUnauthorized: false } : false,
  max: Number(import.meta.env.VITE_DB_POOL_MAX || 10),
  idleTimeoutMillis: Number(import.meta.env.VITE_DB_POOL_IDLE || 30000),
  connectionTimeoutMillis: Number(import.meta.env.VITE_DB_POOL_CONNECT_TIMEOUT || 10000),
};

export const pool = new Pool(poolConfig);

export async function getClient() {
  return pool.connect();
}

export async function query(text: string, params?: any[]): Promise<QueryResult> {
  const client = await pool.connect();
  try {
    const result = await client.query(text, params);
    return result;
  } finally {
    client.release();
  }
}

export function getConnectionInfo() {
  return {
    host: DB_HOST,
    port: DB_PORT,
    database: DB_NAME,
    user: DB_USER,
    ssl: DB_SSL,
  };
}


