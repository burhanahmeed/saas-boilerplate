# SaaS Boilerplate

A generic B2B SaaS boilerplate monorepo that serves as a template for future SaaS projects.

## Features

- **Monorepo setup** using Turborepo and pnpm workspaces
- **Multi-backend**: Node.js (Fastify) and Go (Fiber) API servers
- **Frontend**: Next.js 14 with App Router, TailwindCSS, React Query
- **Authentication**: JWT-based auth with BetterAuth integration
- **Multi-tenancy**: Team/workspace management with role-based access
- **Database**: PostgreSQL with Drizzle ORM (Node.js) and plain SQL (Go)
- **Caching**: Redis for session management and rate limiting
- **UI Components**: Shared React components library (shadcn/ui style)

## Project Structure

```
saas-boilerplate/
├── apps/                      # Application packages (future use)
├── packages/
│   ├── api-node/             # Fastify API server
│   ├── api-go/               # Fiber API server
│   ├── web/                  # Next.js web client
│   ├── ui/                   # Shared React components
│   ├── tsconfig/             # Shared TypeScript configs
│   └── config/               # Shared tooling configs
├── docker-compose.yml        # Local development infrastructure
├── turbo.json               # Turborepo configuration
├── package.json             # Root workspace config
└── pnpm-workspace.yaml      # pnpm workspace config
```

## Quick Start

### Prerequisites

- Node.js 18+
- pnpm 8+
- Go 1.21+ (for Go API)
- Docker and Docker Compose

### 1. Clone and Install

```bash
# Clone the repository
git clone <your-repo-url>
cd saas-boilerplate

# Install dependencies
pnpm install
```

### 2. Start Infrastructure

```bash
# Start PostgreSQL and Redis
docker-compose up -d

# Optionally start database tools (Adminer, Redis Commander)
docker-compose --profile tools up -d
```

### 3. Configure Environment

```bash
# Copy environment template
cp .env.example .env

# Edit with your configuration
# Required: JWT_SECRET, DATABASE_URL, REDIS_URL
```

### 4. Run Services

```bash
# Start Node.js API (port 3001)
pnpm --filter api-node dev

# Start Go API (port 3002) - in a separate terminal
cd packages/api-go && make run

# Start Next.js web client (port 3000) - in a separate terminal
pnpm --filter web dev
```

### 5. Access the Application

- **Web**: http://localhost:3000
- **Node API**: http://localhost:3001
- **Go API**: http://localhost:3002
- **Health Checks**:
  - Node API: http://localhost:3001/health
  - Go API: http://localhost:3002/health
- **Database Tools** (if enabled):
  - Adminer: http://localhost:8080
  - Redis Commander: http://localhost:8081

## Development

### Running Tests

```bash
# Run all tests
pnpm test

# Run tests for specific package
pnpm --filter api-node test
```

### Database Migrations

**Node.js API (Drizzle)**:

```bash
# Generate migrations
pnpm --filter api-node db:generate

# Run migrations
pnpm --filter api-node db:migrate

# Push schema changes (dev only)
pnpm --filter api-node db:push

# Open Drizzle Studio
pnpm --filter api-node db:studio
```

**Go API**:

```bash
cd packages/api-go

# Run migrations up
make migrate-up

# Run migrations down
make migrate-down

# Create new migration
make migration-create
```

### Building

```bash
# Build all packages
pnpm build

# Build specific package
pnpm --filter web build
```

## API Documentation

### Authentication Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/v1/auth/register` | Register new user |
| POST | `/v1/auth/login` | Login user |
| POST | `/v1/auth/refresh` | Refresh access token |
| POST | `/v1/auth/logout` | Logout user |
| GET | `/v1/auth/verify` | Verify token |

### User Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/v1/users/me` | Get current user |
| PATCH | `/v1/users/me` | Update current user |
| GET | `/v1/users/:userId` | Get user by ID |

### Team Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/v1/teams` | List user teams |
| POST | `/v1/teams` | Create team |
| GET | `/v1/teams/:teamId` | Get team details |
| PATCH | `/v1/teams/:teamId` | Update team |
| DELETE | `/v1/teams/:teamId` | Delete team |
| POST | `/v1/teams/switch` | Switch active team |
| GET | `/v1/teams/:teamId/members` | List team members |
| POST | `/v1/teams/:teamId/members` | Add team member |
| DELETE | `/v1/teams/:teamId/members/:memberId` | Remove member |
| PATCH | `/v1/teams/:teamId/members/:memberId` | Update member role |

See [docs/api.md](./docs/api.md) for detailed API documentation.

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DATABASE_URL` | PostgreSQL connection string | - |
| `REDIS_URL` | Redis connection string | `redis://localhost:6379` |
| `JWT_SECRET` | JWT signing secret | - |
| `API_NODE_PORT` | Node API port | `3001` |
| `API_GO_PORT` | Go API port | `3002` |
| `CORS_ORIGIN` | CORS allowed origins | `http://localhost:3000` |

See [.env.example](./.env.example) for all available variables.

## Deployment

### Production Checklist

- [ ] Set strong `JWT_SECRET`
- [ ] Configure production database
- [ ] Enable SSL for database connections
- [ ] Set up monitoring and logging
- [ ] Configure rate limiting
- [ ] Set up backup strategy
- [ ] Configure CDN for static assets

See [docs/deployment.md](./docs/deployment.md) for deployment guides.

## License

MIT

## Contributing

Contributions are welcome! Please read our contributing guidelines before submitting PRs.
