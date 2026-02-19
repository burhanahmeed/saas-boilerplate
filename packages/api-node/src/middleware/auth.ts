import type { FastifyRequest, FastifyReply } from 'fastify';
import { verifyToken, extractTokenFromRequest, type JWTPayload } from '@/lib/jwt';
import { UnauthorizedError } from './errorHandler';

declare module 'fastify' {
  interface FastifyRequest {
    user?: JWTPayload;
  }
}

export async function authMiddleware(request: FastifyRequest, reply: FastifyReply): Promise<void> {
  const token = extractTokenFromRequest(request);

  if (!token) {
    throw new UnauthorizedError('No token provided');
  }

  const payload = verifyToken(token);

  if (!payload) {
    throw new UnauthorizedError('Invalid or expired token');
  }

  request.user = payload;
}

export function requireTeamMembership(request: FastifyRequest, _reply: FastifyReply): void {
  if (!request.user?.teamId) {
    throw new UnauthorizedError('Team membership required');
  }
}
