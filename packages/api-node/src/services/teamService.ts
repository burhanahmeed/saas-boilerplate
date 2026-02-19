import { db } from '@/db';
import { teams, teamMembers, users } from '@/db/schema';
import { eq, and, inArray } from 'drizzle-orm';
import { nanoid } from 'nanoid';
import type { TeamRole } from '@/db/schema';

export interface CreateTeamInput {
  name: string;
  slug: string;
  ownerId: string;
}

export interface UpdateTeamInput {
  name?: string;
  slug?: string;
  logo?: string;
}

export interface AddMemberInput {
  teamId: string;
  userId: string;
  role: TeamRole;
}

export class TeamService {
  async create(input: CreateTeamInput) {
    const teamId = nanoid();

    const [team] = await db.insert(teams).values({
      id: teamId,
      name: input.name,
      slug: input.slug,
      ownerId: input.ownerId,
    }).returning();

    // Add owner as member
    await db.insert(teamMembers).values({
      id: nanoid(),
      teamId,
      userId: input.ownerId,
      role: 'owner',
    });

    return team;
  }

  async findById(id: string) {
    const team = await db.query.teams.findFirst({
      where: eq(teams.id, id),
    });

    return team;
  }

  async findBySlug(slug: string) {
    const team = await db.query.teams.findFirst({
      where: eq(teams.slug, slug),
    });

    return team;
  }

  async update(id: string, input: UpdateTeamInput) {
    const [team] = await db.update(teams)
      .set({
        ...input,
        updatedAt: new Date(),
      })
      .where(eq(teams.id, id))
      .returning();

    return team;
  }

  async delete(id: string) {
    await db.delete(teams).where(eq(teams.id, id));
  }

  async getMembers(teamId: string) {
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

    return members.map(m => ({
      id: m.id,
      role: m.role,
      joinedAt: m.createdAt,
      user: m.user,
    }));
  }

  async addMember(input: AddMemberInput) {
    const [member] = await db.insert(teamMembers).values({
      id: nanoid(),
      teamId: input.teamId,
      userId: input.userId,
      role: input.role,
    }).returning();

    return member;
  }

  async removeMember(memberId: string) {
    await db.delete(teamMembers).where(eq(teamMembers.id, memberId));
  }

  async updateMemberRole(memberId: string, role: TeamRole) {
    const [member] = await db.update(teamMembers)
      .set({ role })
      .where(eq(teamMembers.id, memberId))
      .returning();

    return member;
  }

  async getMemberByTeamAndUser(teamId: string, userId: string) {
    const member = await db.query.teamMembers.findFirst({
      where: and(
        eq(teamMembers.teamId, teamId),
        eq(teamMembers.userId, userId)
      ),
    });

    return member;
  }

  async getUserTeams(userId: string) {
    const memberships = await db.query.teamMembers.findMany({
      where: eq(teamMembers.userId, userId),
      with: {
        team: true,
      },
    });

    return memberships.map(m => ({
      ...m.team,
      role: m.role,
      joinedAt: m.createdAt,
    }));
  }

  async isSlugAvailable(slug: string, excludeId?: string) {
    const existing = await db.query.teams.findFirst({
      where: excludeId
        ? and(eq(teams.slug, slug), eq(teams.id, excludeId))
        : eq(teams.slug, slug),
    });

    return !existing;
  }
}

export const teamService = new TeamService();
