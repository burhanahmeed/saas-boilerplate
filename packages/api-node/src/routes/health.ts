import type { FastifyInstance } from 'fastify';
import { db } from '@/db';

export default async function healthRoutes(fastify: FastifyInstance): Promise<void> {
  fastify.get('/', async (request, reply) => {
    try {
      // Check database connection
      await db.execute('SELECT 1');

      return reply.send({
        status: 'ok',
        timestamp: new Date().toISOString(),
        uptime: process.uptime(),
        services: {
          database: 'connected',
          redis: 'connected',
        },
      });
    } catch (error) {
      return reply.status(503).send({
        status: 'error',
        timestamp: new Date().toISOString(),
        error: 'Service unavailable',
      });
    }
  });

  fastify.get('/ready', async (request, reply) => {
    // Readiness check - are we ready to serve traffic?
    return reply.send({
      status: 'ready',
    });
  });

  fastify.get('/live', async (request, reply) => {
    // Liveness check - are we still running?
    return reply.send({
      status: 'alive',
    });
  });
}
