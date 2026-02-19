import type { FastifyRequest, FastifyReply } from 'fastify';
import { config } from './config';

export interface JWTPayload {
  userId: string;
  email: string;
  teamId?: string;
}

export interface TokenPair {
  accessToken: string;
  refreshToken: string;
}

export async function generateAccessToken(payload: JWTPayload): Promise<string> {
  const header = Buffer.from(
    JSON.stringify({ alg: 'HS256', typ: 'JWT' })
  ).toString('base64url');

  const now = Math.floor(Date.now() / 1000);
  const exp = now + 60 * 15; // 15 minutes

  const jwtPayload = {
    ...payload,
    iat: now,
    exp,
  };

  const payloadEncoded = Buffer.from(JSON.stringify(jwtPayload)).toString('base64url');
  const signature = await sign(`${header}.${payloadEncoded}`);

  return `${header}.${payloadEncoded}.${signature}`;
}

export async function generateRefreshToken(payload: JWTPayload): Promise<string> {
  const header = Buffer.from(
    JSON.stringify({ alg: 'HS256', typ: 'JWT' })
  ).toString('base64url');

  const now = Math.floor(Date.now() / 1000);
  const exp = now + 60 * 60 * 24 * 7; // 7 days

  const jwtPayload = {
    ...payload,
    iat: now,
    exp,
    type: 'refresh',
  };

  const payloadEncoded = Buffer.from(JSON.stringify(jwtPayload)).toString('base64url');
  const signature = await sign(`${header}.${payloadEncoded}`);

  return `${header}.${payloadEncoded}.${signature}`;
}

async function sign(data: string): Promise<string> {
  const crypto = require('crypto');
  const hmac = crypto.createHmac('sha256', config.JWT_SECRET);
  hmac.update(data);
  return hmac.digest('base64url');
}

export function verifyToken(token: string): JWTPayload | null {
  try {
    const parts = token.split('.');
    if (parts.length !== 3) return null;

    const [header, payload, signature] = parts;

    // Verify signature
    const crypto = require('crypto');
    const hmac = crypto.createHmac('sha256', config.JWT_SECRET);
    hmac.update(`${header}.${payload}`);
    const expectedSignature = hmac.digest('base64url');

    if (signature !== expectedSignature) return null;

    // Decode and validate payload
    const decoded = JSON.parse(Buffer.from(payload, 'base64url').toString());

    if (decoded.exp && decoded.exp < Math.floor(Date.now() / 1000)) {
      return null; // Token expired
    }

    return {
      userId: decoded.userId,
      email: decoded.email,
      teamId: decoded.teamId,
    };
  } catch {
    return null;
  }
}

export function extractTokenFromRequest(request: FastifyRequest): string | null {
  const authHeader = request.headers.authorization;
  if (!authHeader?.startsWith('Bearer ')) return null;
  return authHeader.slice(7);
}
