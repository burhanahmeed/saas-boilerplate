# API Documentation

## Base URLs

- **Node.js API**: `http://localhost:3001`
- **Go API**: `http://localhost:3002`

All endpoints are prefixed with `/v1`.

## Authentication

Most endpoints require authentication via JWT token in the Authorization header:

```
Authorization: Bearer <access_token>
```

## Endpoints

### Health Check

#### GET /health

Check service health status.

**Response:**
```json
{
  "status": "ok",
  "timestamp": "2024-01-01T00:00:00Z",
  "uptime": "3600s",
  "services": {
    "database": "connected",
    "redis": "connected"
  }
}
```

### Authentication

#### POST /v1/auth/register

Register a new user.

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "password123",
  "name": "John Doe" // optional
}
```

**Response (201):**
```json
{
  "user": {
    "id": "usr_xxx",
    "email": "user@example.com",
    "name": "John Doe",
    "emailVerified": false,
    "createdAt": "2024-01-01T00:00:00Z"
  },
  "tokens": {
    "accessToken": "eyJhbG...",
    "refreshToken": "eyJhbG..."
  }
}
```

#### POST /v1/auth/login

Login with email and password.

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response (200):**
```json
{
  "user": { ... },
  "tokens": {
    "accessToken": "...",
    "refreshToken": "..."
  }
}
```

#### POST /v1/auth/refresh

Refresh access token using refresh token.

**Request Body:**
```json
{
  "refreshToken": "eyJhbG..."
}
```

**Response (200):**
```json
{
  "tokens": {
    "accessToken": "eyJhbG...",
    "refreshToken": "eyJhbG..."
  }
}
```

#### POST /v1/auth/logout

Logout current session.

**Response (200):**
```json
{
  "success": true
}
```

#### GET /v1/auth/verify

Verify current authentication token.

**Headers:** `Authorization: Bearer <token>`

**Response (200):**
```json
{
  "user": {
    "id": "usr_xxx",
    "email": "user@example.com",
    "name": "John Doe"
  }
}
```

### Users

#### GET /v1/users/me

Get current user profile.

**Headers:** `Authorization: Bearer <token>`

**Response (200):**
```json
{
  "user": {
    "id": "usr_xxx",
    "email": "user@example.com",
    "name": "John Doe",
    "image": "https://...",
    "emailVerified": true,
    "createdAt": "2024-01-01T00:00:00Z"
  }
}
```

#### PATCH /v1/users/me

Update current user profile.

**Headers:** `Authorization: Bearer <token>`

**Request Body:**
```json
{
  "name": "John Smith"
}
```

**Response (200):**
```json
{
  "user": { ... }
}
```

#### GET /v1/users/:userId

Get a user by ID.

**Headers:** `Authorization: Bearer <token>`

**Response (200):**
```json
{
  "user": {
    "id": "usr_xxx",
    "name": "John Doe",
    "image": "https://..."
  }
}
```

### Teams

#### GET /v1/teams

List all teams the user is a member of.

**Headers:** `Authorization: Bearer <token>`

**Response (200):**
```json
{
  "teams": [
    {
      "id": "tm_xxx",
      "name": "Acme Inc",
      "slug": "acme-inc",
      "logo": "https://...",
      "role": "owner",
      "createdAt": "2024-01-01T00:00:00Z"
    }
  ]
}
```

#### POST /v1/teams

Create a new team.

**Headers:** `Authorization: Bearer <token>`

**Request Body:**
```json
{
  "name": "Acme Inc",
  "slug": "acme-inc"
}
```

**Response (201):**
```json
{
  "team": {
    "id": "tm_xxx",
    "name": "Acme Inc",
    "slug": "acme-inc",
    "ownerId": "usr_xxx",
    "createdAt": "2024-01-01T00:00:00Z"
  }
}
```

#### GET /v1/teams/:teamId

Get team details.

**Headers:** `Authorization: Bearer <token>`

**Response (200):**
```json
{
  "team": {
    "id": "tm_xxx",
    "name": "Acme Inc",
    "slug": "acme-inc",
    "role": "admin"
  }
}
```

#### PATCH /v1/teams/:teamId

Update team details.

**Headers:** `Authorization: Bearer <token>`

**Request Body:**
```json
{
  "name": "Acme Corporation"
}
```

**Response (200):**
```json
{
  "team": { ... }
}
```

#### DELETE /v1/teams/:teamId

Delete a team. Only team owners can delete teams.

**Headers:** `Authorization: Bearer <token>`

**Response (200):**
```json
{
  "success": true
}
```

#### POST /v1/teams/switch

Switch the active team for the user's session.

**Headers:** `Authorization: Bearer <token>`

**Request Body:**
```json
{
  "teamId": "tm_xxx"
}
```

**Response (200):**
```json
{
  "tokens": {
    "accessToken": "eyJhbG..." // contains new teamId claim
  },
  "currentTeam": {
    "id": "tm_xxx",
    "role": "member"
  }
}
```

### Team Members

#### GET /v1/teams/:teamId/members

List all members of a team.

**Headers:** `Authorization: Bearer <token>`

**Response (200):**
```json
{
  "members": [
    {
      "id": "mb_xxx",
      "role": "owner",
      "joinedAt": "2024-01-01T00:00:00Z",
      "user": {
        "id": "usr_xxx",
        "name": "John Doe",
        "email": "john@example.com",
        "image": "https://..."
      }
    }
  ]
}
```

#### POST /v1/teams/:teamId/members

Add a new member to the team.

**Headers:** `Authorization: Bearer <token>`

**Request Body:**
```json
{
  "email": "newuser@example.com",
  "role": "member"
}
```

**Response (201):**
```json
{
  "member": {
    "id": "mb_xxx",
    "role": "member",
    "user": {
      "id": "usr_yyy",
      "email": "newuser@example.com",
      "name": "New User"
    }
  }
}
```

#### DELETE /v1/teams/:teamId/members/:memberId

Remove a member from the team.

**Headers:** `Authorization: Bearer <token>`

**Response (200):**
```json
{
  "success": true
}
```

#### PATCH /v1/teams/:teamId/members/:memberId

Update a member's role.

**Headers:** `Authorization: Bearer <token>`

**Request Body:**
```json
{
  "role": "admin"
}
```

**Response (200):**
```json
{
  "member": {
    "id": "mb_xxx",
    "role": "admin"
  }
}
```

## Error Responses

All error responses follow this format:

```json
{
  "error": {
    "code": "ERROR_CODE",
    "message": "Human readable error message",
    "details": { } // Optional
  }
}
```

### Error Codes

| Code | Status | Description |
|------|--------|-------------|
| `BAD_REQUEST` | 400 | Invalid request |
| `UNAUTHORIZED` | 401 | Authentication required |
| `FORBIDDEN` | 403 | Insufficient permissions |
| `NOT_FOUND` | 404 | Resource not found |
| `CONFLICT` | 409 | Resource conflict |
| `VALIDATION_ERROR` | 422 | Request validation failed |
| `RATE_LIMIT_EXCEEDED` | 429 | Too many requests |
| `INTERNAL_ERROR` | 500 | Server error |
