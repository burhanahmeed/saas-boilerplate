import { drizzle } from 'drizzle-orm/postgres-js';
import postgres from 'postgres';

const connectionString = process.env.DATABASE_URL || 'postgresql://saas_user:saas_pass@localhost:5432/saas_db?schema=public';

const client = postgres(connectionString);

export const db = drizzle(client, {
  schema: import('./schema').default,
});
