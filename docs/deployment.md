# Deployment Guide

## Prerequisites

- Production database (PostgreSQL 14+)
- Redis instance
- SSL certificate
- Domain name configured

## Environment Variables

### Required for Production

```bash
# Database
DATABASE_URL=postgresql://user:pass@host:5432/dbname?sslmode=require

# Redis
REDIS_URL=redis://host:6379

# JWT (generate strong secret)
JWT_SECRET=<your-random-64-character-secret>

# CORS
CORS_ORIGIN=https://yourdomain.com

# App URLs
NEXT_PUBLIC_APP_URL=https://yourdomain.com
NEXT_PUBLIC_API_URL=https://api.yourdomain.com
```

## Deployment Options

### Option 1: Docker Compose (Simple)

1. Update `docker-compose.yml` for production:

```yaml
services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: ${DB_NAME}
      POSTGRES_USER: ${DB_USER}
      POSTGRES_PASSWORD: ${DB_PASSWORD}
    volumes:
      - postgres_data:/var/lib/postgresql/data
    restart: always

  redis:
    image: redis:7-alpine
    command: redis-server --appendonly yes
    volumes:
      - redis_data:/data
    restart: always

  api-node:
    build: ./packages/api-node
    ports:
      - "3001:3001"
    environment:
      - DATABASE_URL=${DATABASE_URL}
      - REDIS_URL=${REDIS_URL}
      - JWT_SECRET=${JWT_SECRET}
    depends_on:
      - postgres
      - redis
    restart: always

  web:
    build: ./packages/web
    ports:
      - "3000:3000"
    environment:
      - NEXT_PUBLIC_API_URL=${API_URL}
    depends_on:
      - api-node
    restart: always
```

2. Deploy:

```bash
docker-compose up -d
```

### Option 2: Cloud Platforms

#### Vercel (Web Client)

1. Connect your GitHub repository
2. Configure build settings:
   - Framework Preset: Next.js
   - Build Command: `pnpm build`
   - Output Directory: `.next`
3. Add environment variables
4. Deploy

#### Railway/Render (APIs)

1. Connect repository
2. Select `packages/api-node` as root directory
3. Add environment variables
4. Deploy

#### AWS ECS

1. Build and push Docker images
2. Create ECS task definitions
3. Configure load balancer
4. Set up auto-scaling

### Option 3: Kubernetes

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api-node
spec:
  replicas: 3
  selector:
    matchLabels:
      app: api-node
  template:
    metadata:
      labels:
        app: api-node
    spec:
      containers:
      - name: api-node
        image: your-registry/api-node:latest
        ports:
        - containerPort: 3001
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: api-secrets
              key: database-url
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: api-secrets
              key: jwt-secret
```

## Database Setup

### Run Migrations

**Node.js API:**
```bash
pnpm --filter api-node db:migrate
```

**Go API:**
```bash
cd packages/api-go
make migrate-up
```

### Create Indexes

```sql
-- Performance indexes
CREATE INDEX CONCURRENTLY idx_users_email ON users(email);
CREATE INDEX CONCURRENTLY idx_team_members_team_user ON team_members(team_id, user_id);
CREATE INDEX CONCURRENTLY idx_sessions_expires ON sessions(expires_at);
```

## Monitoring

### Recommended Tools

- **Application Monitoring**: Sentry, Datadog
- **Logging**: Papertrail, Logtail
- **Uptime**: UptimeRobot, Pingdom
- **Performance**: New Relic, AppSignal

### Health Checks

Configure health check endpoints:

- `/health` - Overall status
- `/health/ready` - Readiness probe
- `/health/live` - Liveness probe

## Security Checklist

- [ ] Strong JWT_SECRET (64+ characters)
- [ ] SSL/TLS enabled
- [ ] Database connections use SSL
- [ ] Rate limiting configured
- [ ] CORS properly restricted
- [ ] Security headers set (CSP, HSTS)
- [ ] Dependencies scanned for vulnerabilities
- [ ] API secrets in environment variables (not code)
- [ ] Database backups automated
- [ ] Log aggregation configured
- [ ] Error tracking (Sentry) configured

## Performance Optimization

### Database

- Use connection pooling (PgBouncer)
- Enable query caching
- Set up read replicas
- Index frequently queried columns

### Caching

- Cache API responses (Redis)
- Cache static assets (CDN)
- Use HTTP caching headers

### Application

- Enable gzip compression
- Minify JavaScript/CSS
- Optimize images
- Use lazy loading

## Backup Strategy

### Database Backups

```bash
# Daily backups
0 2 * * * pg_dump -Fc $DATABASE_URL > /backups/db_$(date +\%Y\%m\%d).dump

# Keep last 30 days
find /backups -name "db_*.dump" -mtime +30 -delete
```

### Redis Backups

Redis persistence is enabled (AOF). Backup the AOF file regularly.

## Scaling

### Horizontal Scaling

- Add more API server instances behind load balancer
- Use sticky sessions if needed
- Share Redis across instances

### Database Scaling

- Read replicas for read-heavy workloads
- Connection pooling (PgBouncer)
- Consider sharding for very large datasets

## Troubleshooting

### Common Issues

**Database connection errors:**
- Check DATABASE_URL is correct
- Verify SSL mode
- Check firewall rules

**High memory usage:**
- Adjust Node.js heap size: `--max-old-space-size=2048`
- Check for memory leaks in code
- Monitor Redis memory usage

**Slow API responses:**
- Check database query performance
- Enable slow query logging
- Review N+1 query issues
- Add database indexes
