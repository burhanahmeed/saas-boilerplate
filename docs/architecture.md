# Architecture

## System Overview

The SaaS Boilerplate follows a microservices-inspired architecture with multiple backend implementations sharing a common PostgreSQL database.

```
                    ┌─────────────┐
                    │   Next.js   │
                    │    Web      │
                    └──────┬──────┘
                           │
              ┌────────────┴────────────┐
              │                         │
         ┌────▼────┐              ┌────▼────┐
         │  Node   │              │   Go    │
         │   API   │              │   API   │
         │(Fastify)│              │(Fiber)  │
         └────┬────┘              └────┬────┘
              │                         │
              └────────────┬────────────┘
                           │
                    ┌──────▼──────┐
                    │ PostgreSQL  │
                    └─────────────┘
                    ┌──────┬──────┐
                    │Redis │      │
                    └──────┘      │
```

## Components

### Frontend (Next.js)

- **Framework**: Next.js 14 with App Router
- **State Management**: Zustand for global state
- **Data Fetching**: TanStack Query (React Query)
- **Forms**: React Hook Form + Zod validation
- **Authentication**: BetterAuth
- **Styling**: TailwindCSS

### Node.js API (Fastify)

- **Framework**: Fastify 4
- **ORM**: Drizzle ORM
- **Validation**: Zod
- **Auth**: JWT (@fastify/jwt)

### Go API (Fiber)

- **Framework**: Fiber 2
- **Database**: plain SQL with database/sql
- **Validation**: Custom validators
- **Auth**: JWT (golang-jwt/jwt)

## Database Schema

### Tables

- **users**: User accounts
- **teams**: Organizations/workspaces
- **team_members**: Team membership with roles
- **sessions**: User sessions
- **subscriptions**: Billing subscriptions
- **invitations**: Team invitations
- **password_reset_tokens**: Password reset flow

### Relationships

```
users ──┬──> teams (owner)
        │
        └──> team_members ──> teams

team_members.role ∈ {owner, admin, member}
```

## Authentication Flow

1. User registers/logs in via `/v1/auth/register` or `/v1/auth/login`
2. Server validates credentials and generates JWT pair
3. Access token (15min) and refresh token (7 days) returned
4. Client includes access token in Authorization header
5. Server validates token on protected routes
6. Refresh token used to get new access token

## Team/Workspace Management

### Team Roles

- **Owner**: Full control, can delete team
- **Admin**: Manage members, update team settings
- **Member**: Read-only access to team settings

### Team Switching

1. User can be member of multiple teams
2. Current team stored in JWT claim
3. `/v1/teams/switch` endpoint changes active team
4. New access token issued with selected teamId

## API Design

### Response Format

Success:
```json
{
  "user": { "id": "...", "email": "..." },
  "tokens": { "accessToken": "...", "refreshToken": "..." }
}
```

Error:
```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "details": { ... }
  }
}
```

### Error Codes

- `BAD_REQUEST`: Invalid request
- `UNAUTHORIZED`: Not authenticated
- `FORBIDDEN`: Insufficient permissions
- `NOT_FOUND`: Resource not found
- `CONFLICT`: Resource already exists
- `VALIDATION_ERROR`: Request validation failed
- `RATE_LIMIT_EXCEEDED`: Too many requests
- `INTERNAL_ERROR`: Server error

## Security

### Implemented

- Password hashing with PBKDF2 (100,000 iterations)
- JWT with HS256
- Rate limiting (Redis-backed)
- CORS protection
- SQL injection prevention (parameterized queries)

### To Implement

- CSRF protection
- Content Security Policy headers
- Email verification flow
- 2FA support
- Audit logging

## Scalability Considerations

### Current Design

- Single PostgreSQL instance
- Single Redis instance
- Stateless API servers (horizontal scaling ready)

### Scaling Strategy

1. **Add load balancer** in front of API servers
2. **Add read replicas** for PostgreSQL
3. **Use Redis Cluster** for distributed caching
4. **Implement database sharding** for multi-tenant isolation
5. **Add message queue** for async operations
