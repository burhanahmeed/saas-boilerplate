import type { FastifyInstance } from 'fastify';
import { z } from 'zod';
import * as authHandler from '@/handlers/authHandler';

export default async function authRoutes(fastify: FastifyInstance): Promise<void> {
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

  // Register
  fastify.post('/register', async (request, reply) => {
    const body = registerSchema.parse(request.body);
    return authHandler.register(request, reply, body);
  });

  // Login
  fastify.post('/login', async (request, reply) => {
    const body = loginSchema.parse(request.body);
    return authHandler.login(request, reply, body);
  });

  // Refresh token
  fastify.post('/refresh', async (request, reply) => {
    const body = refreshSchema.parse(request.body);
    return authHandler.refresh(request, reply, body);
  });

  // Logout
  fastify.post('/logout', async (request, reply) => {
    return authHandler.logout(request, reply);
  });

  // Verify token
  fastify.get('/verify', async (request, reply) => {
    return authHandler.verify(request, reply);
  });

  // OAuth callback
  fastify.get('/oauth/callback', async (request, reply) => {
    return authHandler.oauthCallback(request, reply);
  });
}
