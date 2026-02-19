import { db } from '@/db';
import { users, teamMembers } from '@/db/schema';
import { eq, and } from 'drizzle-orm';
import { hashPassword } from '@/lib/password';
import { nanoid } from 'nanoid';

export interface CreateUserInput {
  id?: string;
  email: string;
  password?: string;
  name?: string;
  emailVerified?: boolean;
}

export interface UpdateUserInput {
  name?: string;
  emailVerified?: boolean;
  image?: string;
}

export class UserService {
  async create(input: CreateUserInput) {
    const userId = input.id || nanoid();

    const userData = {
      id: userId,
      email: input.email,
      name: input.name || input.email.split('@')[0],
      emailVerified: input.emailVerified ?? false,
      ...(input.password && { passwordHash: await hashPassword(input.password) }),
    };

    const [user] = await db.insert(users).values(userData).returning();

    const { passwordHash, ...userWithoutPassword } = user;
    return userWithoutPassword;
  }

  async findById(id: string) {
    const user = await db.query.users.findFirst({
      where: eq(users.id, id),
    });

    if (!user) return null;

    const { passwordHash, ...userWithoutPassword } = user;
    return userWithoutPassword;
  }

  async findByEmail(email: string) {
    const user = await db.query.users.findFirst({
      where: eq(users.email, email),
    });

    if (!user) return null;

    return user;
  }

  async update(id: string, input: UpdateUserInput) {
    const [user] = await db.update(users)
      .set({
        ...input,
        updatedAt: new Date(),
      })
      .where(eq(users.id, id))
      .returning();

    if (!user) return null;

    const { passwordHash, ...userWithoutPassword } = user;
    return userWithoutPassword;
  }

  async delete(id: string) {
    await db.delete(users).where(eq(users.id, id));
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

  async isMemberOfTeam(userId: string, teamId: string) {
    const membership = await db.query.teamMembers.findFirst({
      where: and(
        eq(teamMembers.userId, userId),
        eq(teamMembers.teamId, teamId)
      ),
    });

    return membership ? { role: membership.role } : null;
  }
}

export const userService = new UserService();
