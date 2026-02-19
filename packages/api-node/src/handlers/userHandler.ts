import type { FastifyRequest, FastifyReply } from 'fastify';
import { z } from 'zod';
import { NotFoundError, BadRequestError } from '@/middleware/errorHandler';
import { db } from '@/db';
import { users } from '@/db/schema';
import { eq } from 'drizzle-orm';

const updateMeSchema = z.object({
  name: z.string().min(1).optional(),
});

export async function getMe(
  request: FastifyRequest,
  reply: FastifyReply
): Promise<void> {
  if (!request.user) {
    throw new BadRequestError('Not authenticated');
  }

  const user = await db.query.users.findFirst({
    where: eq(users.id, request.user.userId),
  });

  if (!user) {
    throw new NotFoundError('User');
  }

  const { passwordHash, ...userWithoutPassword } = user;
  reply.send({ user: userWithoutPassword });
}

export async function updateMe(
  request: FastifyRequest,
  reply: FastifyReply
): Promise<void> {
  if (!request.user) {
    throw new BadRequestError('Not authenticated');
  }

  const body = updateMeSchema.parse(request.body);

  const updated = await db.update(users)
    .set({
      ...(body.name && { name: body.name }),
      updatedAt: new Date(),
    })
    .where(eq(users.id, request.user.userId))
    .returning();

  if (!updated[0]) {
    throw new NotFoundError('User');
  }

  const { passwordHash, ...userWithoutPassword } = updated[0];
  reply.send({ user: userWithoutPassword });
}

export async function getUserById(
  request: FastifyRequest,
  reply: FastifyReply
): Promise<void> {
  const { userId } = request.params as { userId: string };

  const user = await db.query.users.findFirst({
    where: eq(users.id, userId),
  });

  if (!user) {
    throw new NotFoundError('User');
  }

  const { passwordHash, email, ...publicUser } = user;
  reply.send({ user: publicUser });
}
