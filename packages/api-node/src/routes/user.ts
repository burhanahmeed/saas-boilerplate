import type { FastifyInstance } from 'fastify';
import * as userHandler from '@/handlers/userHandler';

export default async function userRoutes(fastify: FastifyInstance): Promise<void> {
  // Get current user
  fastify.get('/me', async (request, reply) => {
    return userHandler.getMe(request, reply);
  });

  // Update current user
  fastify.patch('/me', async (request, reply) => {
    return userHandler.updateMe(request, reply);
  });

  // Get user by ID
  fastify.get('/:userId', async (request, reply) => {
    return userHandler.getUserById(request, reply);
  });
}
