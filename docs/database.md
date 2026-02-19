# Database Documentation

## Overview

The SaaS Boilerplate uses PostgreSQL as the primary database with the following features:

- **Multi-tenancy**: Team/workspace data isolation
- **User management**: Authentication and profile data
- **Session management**: JWT-based sessions
- **Billing support**: Subscription tracking
- **Team invitations**: Member invitation flow

## Schema

### Users Table

```sql
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    name TEXT,
    password_hash TEXT,
    image TEXT,
    email_verified BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

**Fields:**
- `id`: Unique user identifier (UUID)
- `email`: User email (unique, indexed)
- `name`: Display name
- `password_hash`: PBKDF2 hashed password
- `image`: Profile image URL
- `email_verified`: Email verification status
- `created_at`: Account creation timestamp
- `updated_at`: Last update timestamp

### Teams Table

```sql
CREATE TABLE teams (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    owner_id TEXT REFERENCES users(id) ON DELETE CASCADE,
    logo TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

**Fields:**
- `id`: Unique team identifier (UUID)
- `name`: Team display name
- `slug`: URL-friendly team identifier (unique)
- `owner_id`: Reference to owner user
- `logo`: Team logo URL
- `created_at`: Team creation timestamp
- `updated_at`: Last update timestamp

### Team Members Table

```sql
CREATE TABLE team_members (
    id TEXT PRIMARY KEY,
    team_id TEXT REFERENCES teams(id) ON DELETE CASCADE NOT NULL,
    user_id TEXT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    role team_role DEFAULT 'member' NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(team_id, user_id)
);
```

**Fields:**
- `id`: Unique membership identifier (UUID)
- `team_id`: Reference to team
- `user_id`: Reference to user
- `role`: Member role (`owner`, `admin`, `member`)
- `created_at`: Membership start timestamp

**Roles:**
- `owner`: Full control, can delete team
- `admin`: Can manage members and update team
- `member`: Read-only access

### Sessions Table

```sql
CREATE TABLE sessions (
    id TEXT PRIMARY KEY,
    user_id TEXT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    token TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);
```

**Fields:**
- `id`: Unique session identifier (UUID)
- `user_id`: Reference to user
- `token`: JWT refresh token
- `expires_at`: Token expiration time
- `created_at`: Session creation timestamp

### Subscriptions Table

```sql
CREATE TABLE subscriptions (
    id TEXT PRIMARY KEY,
    team_id TEXT REFERENCES teams(id) ON DELETE CASCADE NOT NULL,
    status subscription_status DEFAULT 'trialing' NOT NULL,
    tier subscription_tier DEFAULT 'free' NOT NULL,
    stripe_subscription_id TEXT UNIQUE,
    stripe_customer_id TEXT UNIQUE,
    current_period_start TIMESTAMP,
    current_period_end TIMESTAMP,
    cancel_at_period_end BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

**Fields:**
- `id`: Unique subscription identifier (UUID)
- `team_id`: Reference to team
- `status`: Subscription status (`active`, `canceled`, `past_due`, `trialing`)
- `tier`: Plan tier (`free`, `pro`, `enterprise`)
- `stripe_subscription_id`: Stripe subscription reference
- `stripe_customer_id`: Stripe customer reference
- `current_period_start`: Current billing period start
- `current_period_end`: Current billing period end
- `cancel_at_period_end`: Whether to cancel at period end

### Invitations Table

```sql
CREATE TABLE invitations (
    id TEXT PRIMARY KEY,
    team_id TEXT REFERENCES teams(id) ON DELETE CASCADE NOT NULL,
    email TEXT NOT NULL,
    role team_role DEFAULT 'member' NOT NULL,
    token TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);
```

**Fields:**
- `id`: Unique invitation identifier (UUID)
- `team_id`: Reference to team
- `email`: Invitee email address
- `role`: Role to assign upon acceptance
- `token`: Invitation token
- `expires_at`: Invitation expiration time
- `created_at`: Invitation creation timestamp

### Password Reset Tokens Table

```sql
CREATE TABLE password_reset_tokens (
    id TEXT PRIMARY KEY,
    user_id TEXT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    token TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);
```

## Indexes

```sql
-- Performance indexes
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_team_members_team_id ON team_members(team_id);
CREATE INDEX idx_team_members_user_id ON team_members(user_id);
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_token ON sessions(token);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);
CREATE INDEX idx_subscriptions_team_id ON subscriptions(team_id);
CREATE INDEX idx_invitations_team_id ON invitations(team_id);
```

## Enum Types

```sql
-- Team roles
CREATE TYPE team_role AS ENUM ('owner', 'admin', 'member');

-- Subscription status
CREATE TYPE subscription_status AS ENUM ('active', 'canceled', 'past_due', 'trialing');

-- Subscription tiers
CREATE TYPE subscription_tier AS ENUM ('free', 'pro', 'enterprise');
```

## Relationships

### Entity Relationship Diagram

```
users (1) ----< (N) teams
       |              |
       |              | (1)
       |              |
       |         team_members (N)
       |              |
       |           (N)
       |
       |----< (N) sessions
       |
       |----< (N) password_reset_tokens

teams (1) ----< (N) subscriptions
teams (1) ----< (N) invitations
```

## Migration Management

### Node.js API (Drizzle)

```bash
# Generate migration from schema changes
pnpm --filter api-node db:generate

# Run migrations
pnpm --filter api-node db:migrate

# Push schema (dev only, no migration file)
pnpm --filter api-node db:push

# Open Drizzle Studio (GUI)
pnpm --filter api-node db:studio
```

Migration files are stored in `packages/api-node/drizzle/migrations/`.

### Go API

```bash
cd packages/api-go

# Run migrations up
make migrate-up

# Run migrations down
make migrate-down

# Create new migration
make migration-create
```

Migration files are stored in `packages/api-go/migrations/`.

## Database Connection Strings

### Development

```
postgresql://saas_user:saas_pass@localhost:5432/saas_db?schema=public
```

### Production (with SSL)

```
postgresql://user:password@host:5432/database?sslmode=require
```

### Connection Pool Settings

**Node.js (postgres.js):**
```javascript
const client = postgres(url, {
  max: 25,              // Maximum connections
  idle_timeout: 20,     // Idle timeout
  connect_timeout: 10,  // Connection timeout
});
```

**Go (database/sql):**
```go
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
db.SetConnMaxLifetime(5 * time.Minute)
```

## Backup and Restore

### Backup

```bash
# Full backup
pg_dump -Fc $DATABASE_URL > backup.dump

# Schema only
pg_dump -s $DATABASE_URL > schema.sql

# Data only
pg_dump -a $DATABASE_URL > data.sql
```

### Restore

```bash
# From custom format
pg_restore -d $DATABASE_URL backup.dump

# From SQL
psql $DATABASE_URL < schema.sql
```

## Performance Tips

1. **Use prepared statements** - Both Drizzle and database/sql use these by default
2. **Select only needed columns** - Avoid `SELECT *`
3. **Use joins efficiently** - Consider N+1 query issues
4. **Batch operations** - Use transactions for multiple inserts
5. **Monitor slow queries** - Enable `log_min_duration_statement`

## Troubleshooting

### Connection Issues

```bash
# Test connection
psql $DATABASE_URL -c "SELECT 1"

# Check active connections
psql $DATABASE_URL -c "SELECT count(*) FROM pg_stat_activity;"
```

### Performance Issues

```bash
# Check slow queries
SELECT query, mean_exec_time, calls
FROM pg_stat_statements
ORDER BY mean_exec_time DESC
LIMIT 10;

# Check table sizes
SELECT
  schemaname,
  tablename,
  pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) AS size
FROM pg_tables
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;
```
