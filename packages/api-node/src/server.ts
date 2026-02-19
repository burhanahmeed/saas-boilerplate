import Fastify from 'fastify';
import cors from '@fastify/cors';
import jwt from '@fastify/jwt';
import rateLimit from '@fastify/rate-limit';
import { config } from './lib/config';
import { errorHandler } from './middleware/errorHandler';
import { authMiddleware } from './middleware/auth';
import healthRoutes from './routes/health';
import authRoutes from './routes/auth';
import userRoutes from './routes/user';
import teamRoutes from './routes/team';

const server = Fastify({
  logger: {
    level: config.NODE_ENV === 'production' ? 'info' : 'debug',
  },
});

// Register plugins
await server.register(cors, {
  origin: config.CORS_ORIGIN,
  credentials: true,
});

await server.register(jwt, {
  secret: config.JWT_SECRET,
});

await server.register(rateLimit, {
  max: config.RATE_LIMIT_MAX,
  timeWindow: config.RATE_LIMIT_TTL * 1000,
});

// Global error handler
server.setErrorHandler(errorHandler);

// Health check (no auth required)
await server.register(healthRoutes, { prefix: '/health' });

// API v1 routes
await server.register(async function (fastify) {
  // Auth routes (no auth required)
  await fastify.register(authRoutes, { prefix: '/auth' });

  // Protected routes (auth required)
  await fastify.register(async function (protectedFastify) {
    protectedFastify.addHook('onRequest', authMiddleware);

    await protectedFastify.register(userRoutes, { prefix: '/users' });
    await protectedFastify.register(teamRoutes, { prefix: '/teams' });
  });
}, { prefix: '/v1' });

// Start server
const start = async () => {
  try {
    const port = parseInt(config.PORT, 10);
    await server.listen({ port, host: '0.0.0.0' });
    console.log(`Server listening on port ${port}`);
  } catch (err) {
    server.log.error(err);
    process.exit(1);
  }
};

start();

export default server;
