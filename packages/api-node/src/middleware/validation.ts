import type { FastifyRequest, FastifyReply } from 'fastify';
import { z } from 'zod';
import { ValidationError } from './errorHandler';

export function validateBody<T extends z.ZodType>(schema: T) {
  return async (request: FastifyRequest, _reply: FastifyReply): Promise<void> => {
    try {
      const result = schema.safeParse(request.body);

      if (!result.success) {
        throw new ValidationError(result.error.format());
      }

      request.body = result.data;
    } catch (error) {
      if (error instanceof ValidationError) {
        throw error;
      }
      throw new ValidationError('Body validation failed');
    }
  };
}

export function validateParams<T extends z.ZodType>(schema: T) {
  return async (request: FastifyRequest, _reply: FastifyReply): Promise<void> => {
    try {
      const result = schema.safeParse(request.params);

      if (!result.success) {
        throw new ValidationError(result.error.format());
      }

      request.params = result.data;
    } catch (error) {
      if (error instanceof ValidationError) {
        throw error;
      }
      throw new ValidationError('Params validation failed');
    }
  };
}

export function validateQuery<T extends z.ZodType>(schema: T) {
  return async (request: FastifyRequest, _reply: FastifyReply): Promise<void> => {
    try {
      const result = schema.safeParse(request.query);

      if (!result.success) {
        throw new ValidationError(result.error.format());
      }

      request.query = result.data;
    } catch (error) {
      if (error instanceof ValidationError) {
        throw error;
      }
      throw new ValidationError('Query validation failed');
    }
  };
}
