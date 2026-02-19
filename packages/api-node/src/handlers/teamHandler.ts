import type { FastifyRequest, FastifyReply } from 'fastify';
import { z } from 'zod';
import { NotFoundError, BadRequestError, ForbiddenError, ConflictError } from '@/middleware/errorHandler';
import { db } from '@/db';
import { users, teams, teamMembers, type TeamRole } from '@/db/schema';
import { eq, and, inArray } from 'drizzle-orm';
import { nanoid } from 'nanoid';

const createTeamSchema = z.object({
  name: z.string().min(1).max(100),
  slug: z.string().min(1).max(50).regex(/^[a-z0-9-]+$/),
});

const updateTeamSchema = z.object({
  name: z.string().min(1).max(100).optional(),
  slug: z.string().min(1).max(50).regex(/^[a-z0-9-]+$/).optional(),
});

const addMemberSchema = z.object({
  email: z.string().email(),
  role: z.enum(['member', 'admin', 'owner']),
});

const updateRoleSchema = z.object({
  role: z.enum(['member', 'admin']),
});

export async function listTeams(
  request: FastifyRequest,
  reply: FastifyReply
): Promise<void> {
  if (!request.user) {
    throw new BadRequestError('Not authenticated');
  }

  const userTeams = await db.query.teamMembers.findMany({
    where: eq(teamMembers.userId, request.user.userId),
    with: {
      team: true,
    },
  });

  reply.send({
    teams: userTeams.map(tm => ({
      ...tm.team,
      role: tm.role,
      joinedAt: tm.createdAt,
    })),
  });
}

export async function createTeam(
  request: FastifyRequest,
  reply: FastifyReply
): Promise<void> {
  if (!request.user) {
    throw new BadRequestError('Not authenticated');
  }

  const body = createTeamSchema.parse(request.body);

  // Check if slug is already taken
  const existing = await db.query.teams.findFirst({
    where: eq(teams.slug, body.slug),
  });

  if (existing) {
    throw new ConflictError('Team slug already exists');
  }

  const teamId = nanoid();

  // Create team and add user as owner
  await db.transaction(async (tx) => {
    await tx.insert(teams).values({
      id: teamId,
      name: body.name,
      slug: body.slug,
      ownerId: request.user!.userId,
    });

    await tx.insert(teamMembers).values({
      id: nanoid(),
      teamId,
      userId: request.user!.userId,
      role: 'owner',
    });
  });

  const team = await db.query.teams.findFirst({
    where: eq(teams.id, teamId),
  });

  reply.send({ team });
}

export async function getTeam(
  request: FastifyRequest,
  reply: FastifyReply
): Promise<void> {
  if (!request.user) {
    throw new BadRequestError('Not authenticated');
  }

  const { teamId } = request.params as { teamId: string };

  // Check if user is a member
  const membership = await db.query.teamMembers.findFirst({
    where: and(
      eq(teamMembers.teamId, teamId),
      eq(teamMembers.userId, request.user.userId)
    ),
  });

  if (!membership) {
    throw new NotFoundError('Team');
  }

  const team = await db.query.teams.findFirst({
    where: eq(teams.id, teamId),
  });

  if (!team) {
    throw new NotFoundError('Team');
  }

  reply.send({ team: { ...team, role: membership.role } });
}

export async function updateTeam(
  request: FastifyRequest,
  reply: FastifyReply
): Promise<void> {
  if (!request.user) {
    throw new BadRequestError('Not authenticated');
  }

  const { teamId } = request.params as { teamId: string };
  const body = updateTeamSchema.parse(request.body);

  // Check if user is owner or admin
  const membership = await db.query.teamMembers.findFirst({
    where: and(
      eq(teamMembers.teamId, teamId),
      eq(teamMembers.userId, request.user.userId)
    ),
  });

  if (!membership || (membership.role !== 'owner' && membership.role !== 'admin')) {
    throw new ForbiddenError('Only owners and admins can update teams');
  }

  const updated = await db.update(teams)
    .set({
      ...body,
      updatedAt: new Date(),
    })
    .where(eq(teams.id, teamId))
    .returning();

  if (!updated[0]) {
    throw new NotFoundError('Team');
  }

  reply.send({ team: updated[0] });
}

export async function deleteTeam(
  request: FastifyRequest,
  reply: FastifyReply
): Promise<void> {
  if (!request.user) {
    throw new BadRequestError('Not authenticated');
  }

  const { teamId } = request.params as { teamId: string };

  // Check if user is owner
  const team = await db.query.teams.findFirst({
    where: eq(teams.id, teamId),
  });

  if (!team) {
    throw new NotFoundError('Team');
  }

  if (team.ownerId !== request.user.userId) {
    throw new ForbiddenError('Only owners can delete teams');
  }

  // Delete team (cascade should handle members)
  await db.delete(teams).where(eq(teams.id, teamId));

  reply.send({ success: true });
}

export async function listMembers(
  request: FastifyRequest,
  reply: FastifyReply
): Promise<void> {
  if (!request.user) {
    throw new BadRequestError('Not authenticated');
  }

  const { teamId } = request.params as { teamId: string };

  // Check if user is a member
  const membership = await db.query.teamMembers.findFirst({
    where: and(
      eq(teamMembers.teamId, teamId),
      eq(teamMembers.userId, request.user.userId)
    ),
  });

  if (!membership) {
    throw new NotFoundError('Team');
  }

  const members = await db.query.teamMembers.findMany({
    where: eq(teamMembers.teamId, teamId),
    with: {
      user: {
        columns: {
          id: true,
          name: true,
          email: true,
          image: true,
        },
      },
    },
  });

  reply.send({
    members: members.map(m => ({
      id: m.id,
      role: m.role,
      joinedAt: m.createdAt,
      user: m.user,
    })),
  });
}

export async function addMember(
  request: FastifyRequest,
  reply: FastifyReply
): Promise<void> {
  if (!request.user) {
    throw new BadRequestError('Not authenticated');
  }

  const { teamId } = request.params as { teamId: string };
  const body = addMemberSchema.parse(request.body);

  // Check if user is owner or admin
  const membership = await db.query.teamMembers.findFirst({
    where: and(
      eq(teamMembers.teamId, teamId),
      eq(teamMembers.userId, request.user.userId)
    ),
  });

  if (!membership || (membership.role !== 'owner' && membership.role !== 'admin')) {
    throw new ForbiddenError('Only owners and admins can add members');
  }

  // Find user to add
  const userToAdd = await db.query.users.findFirst({
    where: eq(users.email, body.email),
  });

  if (!userToAdd) {
    throw new NotFoundError('User');
  }

  // Check if already a member
  const existingMember = await db.query.teamMembers.findFirst({
    where: and(
      eq(teamMembers.teamId, teamId),
      eq(teamMembers.userId, userToAdd.id)
    ),
  });

  if (existingMember) {
    throw new ConflictError('User is already a member');
  }

  // Add member
  const newMember = await db.insert(teamMembers).values({
    id: nanoid(),
    teamId,
    userId: userToAdd.id,
    role: body.role,
  }).returning();

  reply.send({
    member: {
      id: newMember[0].id,
      role: newMember[0].role,
      user: {
        id: userToAdd.id,
        name: userToAdd.name,
        email: userToAdd.email,
        image: userToAdd.image,
      },
    },
  });
}

export async function removeMember(
  request: FastifyRequest,
  reply: FastifyReply
): Promise<void> {
  if (!request.user) {
    throw new BadRequestError('Not authenticated');
  }

  const { teamId, memberId } = request.params as { teamId: string; memberId: string };

  // Check if user is owner or admin (or removing themselves)
  const membership = await db.query.teamMembers.findFirst({
    where: and(
      eq(teamMembers.teamId, teamId),
      eq(teamMembers.userId, request.user.userId)
    ),
  });

  const memberToRemove = await db.query.teamMembers.findFirst({
    where: eq(teamMembers.id, memberId),
  });

  if (!memberToRemove) {
    throw new NotFoundError('Member');
  }

  const isSelf = memberToRemove.userId === request.user.userId;
  const canRemove = membership && (
    isSelf ||
    membership.role === 'owner' ||
    (membership.role === 'admin' && memberToRemove.role !== 'owner')
  );

  if (!canRemove) {
    throw new ForbiddenError('You cannot remove this member');
  }

  await db.delete(teamMembers).where(eq(teamMembers.id, memberId));

  reply.send({ success: true });
}

export async function updateMemberRole(
  request: FastifyRequest,
  reply: FastifyReply
): Promise<void> {
  if (!request.user) {
    throw new BadRequestError('Not authenticated');
  }

  const { teamId, memberId } = request.params as { teamId: string; memberId: string };
  const body = updateRoleSchema.parse(request.body);

  // Check if user is owner
  const membership = await db.query.teamMembers.findFirst({
    where: and(
      eq(teamMembers.teamId, teamId),
      eq(teamMembers.userId, request.user.userId)
    ),
  });

  if (!membership || membership.role !== 'owner') {
    throw new ForbiddenError('Only owners can update roles');
  }

  // Cannot change owner role
  const memberToUpdate = await db.query.teamMembers.findFirst({
    where: eq(teamMembers.id, memberId),
  });

  if (!memberToUpdate) {
    throw new NotFoundError('Member');
  }

  if (memberToUpdate.role === 'owner') {
    throw new BadRequestError('Cannot change owner role');
  }

  const updated = await db.update(teamMembers)
    .set({ role: body.role })
    .where(eq(teamMembers.id, memberId))
    .returning();

  reply.send({ member: updated[0] });
}

export async function switchTeam(
  request: FastifyRequest,
  reply: FastifyReply
): Promise<void> {
  if (!request.user) {
    throw new BadRequestError('Not authenticated');
  }

  const { teamId } = request.body as { teamId: string };

  // Verify user is a member
  const membership = await db.query.teamMembers.findFirst({
    where: and(
      eq(teamMembers.teamId, teamId),
      eq(teamMembers.userId, request.user.userId)
    ),
  });

  if (!membership) {
    throw new NotFoundError('Team');
  }

  // Generate new token with teamId
  const { generateAccessToken } = await import('@/lib/jwt');
  const accessToken = await generateAccessToken({
    userId: request.user.userId,
    email: request.user.email,
    teamId,
  });

  reply.send({
    tokens: { accessToken },
    currentTeam: { id: teamId, role: membership.role },
  });
}
