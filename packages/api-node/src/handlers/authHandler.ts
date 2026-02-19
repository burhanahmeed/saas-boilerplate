import type { FastifyRequest, FastifyReply } from 'fastify';
import { z } from 'zod';
import { BadRequestError, ConflictError, UnauthorizedError } from '@/middleware/errorHandler';
import { hashPassword, verifyPassword } from '@/lib/password';
import { generateAccessToken, generateRefreshToken } from '@/lib/jwt';
import { db } from '@/db';
import { users } from '@/db/schema';
import { eq } from 'drizzle-orm';
import { nanoid } from 'nanoid';

const registerSchema = z.object({
  email: z.string().email(),
  password: z.string().min(8),
  name: z.string().min(1).optional(),
});

const loginSchema = z.object({
  email: z.string().email(),
  password: z.string(),
});

const refreshSchema = z.object({
  refreshToken: z.string(),
});

export async function register(
  request: FastifyRequest,
  reply: FastifyReply,
  body: z.infer<typeof registerSchema>
): Promise<void> {
  const { email, password, name } = body;

  // Check if user already exists
  const existingUser = await db.query.users.findFirst({
    where: eq(users.email, email),
  });

  if (existingUser) {
    throw new ConflictError('User with this email already exists');
  }

  // Hash password
  const hashedPassword = await hashPassword(password);

  // Create user
  const userId = nanoid();
  const user = await db.insert(users).values({
    id: userId,
    email,
    passwordHash: hashedPassword,
    name: name || email.split('@')[0],
  }).returning();

  // Generate tokens
  const accessToken = await generateAccessToken({
    userId: user[0].id,
    email: user[0].email,
  });

  const refreshToken = await generateRefreshToken({
    userId: user[0].id,
    email: user[0].email,
  });

  // Return user and tokens (exclude password)
  const { passwordHash, ...userWithoutPassword } = user[0];

  reply.send({
    user: userWithoutPassword,
    tokens: {
      accessToken,
      refreshToken,
    },
  });
}

export async function login(
  request: FastifyRequest,
  reply: FastifyReply,
  body: z.infer<typeof loginSchema>
): Promise<void> {
  const { email, password } = body;

  // Find user
  const user = await db.query.users.findFirst({
    where: eq(users.email, email),
  });

  if (!user || !user.passwordHash) {
    throw new UnauthorizedError('Invalid credentials');
  }

  // Verify password
  const isValid = await verifyPassword(password, user.passwordHash);

  if (!isValid) {
    throw new UnauthorizedError('Invalid credentials');
  }

  // Generate tokens
  const accessToken = await generateAccessToken({
    userId: user.id,
    email: user.email,
  });

  const refreshToken = await generateRefreshToken({
    userId: user.id,
    email: user.email,
  });

  // Return user and tokens (exclude password)
  const { passwordHash, ...userWithoutPassword } = user;

  reply.send({
    user: userWithoutPassword,
    tokens: {
      accessToken,
      refreshToken,
    },
  });
}

export async function refresh(
  request: FastifyRequest,
  reply: FastifyReply,
  body: z.infer<typeof refreshSchema>
): Promise<void> {
  const { refreshToken } = body;

  // Verify refresh token
  const { verifyToken } = await import('@/lib/jwt');
  const payload = verifyToken(refreshToken);

  if (!payload || payload.type !== 'refresh') {
    throw new UnauthorizedError('Invalid refresh token');
  }

  // Find user
  const user = await db.query.users.findFirst({
    where: eq(users.id, payload.userId),
  });

  if (!user) {
    throw new UnauthorizedError('User not found');
  }

  // Generate new tokens
  const accessToken = await generateAccessToken({
    userId: user.id,
    email: user.email,
  });

  const newRefreshToken = await generateRefreshToken({
    userId: user.id,
    email: user.email,
  });

  reply.send({
    tokens: {
      accessToken,
      refreshToken: newRefreshToken,
    },
  });
}

export async function logout(
  request: FastifyRequest,
  reply: FastifyReply
): Promise<void> {
  // In a real app, you might want to blacklist the token
  // For now, just return success
  reply.send({ success: true });
}

export async function verify(
  request: FastifyRequest,
  reply: FastifyReply
): Promise<void> {
  if (!request.user) {
    throw new UnauthorizedError();
  }

  const user = await db.query.users.findFirst({
    where: eq(users.id, request.user.userId),
  });

  if (!user) {
    throw new UnauthorizedError('User not found');
  }

  const { passwordHash, ...userWithoutPassword } = user;
  reply.send({ user: userWithoutPassword });
}

export async function oauthCallback(
  request: FastifyRequest,
  reply: FastifyReply
): Promise<void> {
  // Handle OAuth callback from Google, etc.
  // This is a placeholder - implement based on your OAuth provider
  const { code, state } = request.query as { code?: string; state?: string };

  if (!code) {
    throw new BadRequestError('Missing authorization code');
  }

  // TODO: Exchange code for tokens, get user info, create/update user
  throw new BadRequestError('OAuth not fully implemented');
}
