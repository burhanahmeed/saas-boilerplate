import { drizzle } from 'drizzle-orm/postgres-js';
import postgres from 'postgres';
import * as schema from './schema';
import { config } from '@/lib/config';

const connectionString = config.DATABASE_URL;

// Client for queries
const queryClient = postgres(connectionString, { max: 1 });

export const db = drizzle(queryClient, { schema });

// Client for migrations (connection pool)
export const migrationClient = postgres(connectionString, { max: 1 });

export * from './schema';
