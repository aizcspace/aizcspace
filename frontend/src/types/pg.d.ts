declare module 'pg' {
  export interface PoolConfig {
    user?: string;
    host?: string;
    database?: string;
    password?: string;
    port?: number;
    ssl?: boolean | object;
    max?: number;
    idleTimeoutMillis?: number;
    connectionTimeoutMillis?: number;
  }

  export class Pool {
    constructor(config?: PoolConfig);
    connect(): Promise<Client>;
    query(text: string, params?: any[]): Promise<QueryResult>;
    end(): Promise<void>;
  }

  export class Client {
    constructor(config?: PoolConfig);
    connect(): Promise<void>;
    query(text: string, params?: any[]): Promise<QueryResult>;
    release(): void;
    end(): Promise<void>;
  }

  export interface QueryResult {
    rows: any[];
    rowCount: number;
    command: string;
  }

  export const Pool: typeof Pool;
  export const Client: typeof Client;
}
