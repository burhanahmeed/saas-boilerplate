# SaaS Boilerplate

A generic B2B SaaS boilerplate monorepo that serves as a template for future SaaS projects.

## Packages

- `packages/api-node` - Fastify API server
- `packages/api-go` - Go Fiber API server
- `packages/web` - Next.js web client
- `packages/ui` - Shared React components
- `packages/tsconfig` - Shared TypeScript configs
- `packages/config` - Shared tooling configs

## Quick Start

See the main [README.md](../README.md) for quick start instructions.

## Documentation

- [Architecture](./architecture.md) - System architecture overview
- [API](./api.md) - API endpoint documentation
- [Database](./database.md) - Database schema and migrations
- [Deployment](./deployment.md) - Deployment guide

## Development

```bash
# Install dependencies
pnpm install

# Start infrastructure
docker-compose up -d

# Start Node.js API
pnpm --filter api-node dev

# Start Go API
cd packages/api-go && make run

# Start web client
pnpm --filter web dev
```

## License

MIT
