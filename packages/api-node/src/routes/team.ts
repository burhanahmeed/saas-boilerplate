import type { FastifyInstance } from 'fastify';
import { z } from 'zod';
import * as teamHandler from '@/handlers/teamHandler';

export default async function teamRoutes(fastify: FastifyInstance): Promise<void> {
  // List user's teams
  fastify.get('/', async (request, reply) => {
    return teamHandler.listTeams(request, reply);
  });

  // Create team
  fastify.post('/', async (request, reply) => {
    return teamHandler.createTeam(request, reply);
  });

  // Get team by ID
  fastify.get('/:teamId', async (request, reply) => {
    return teamHandler.getTeam(request, reply);
  });

  // Update team
  fastify.patch('/:teamId', async (request, reply) => {
    return teamHandler.updateTeam(request, reply);
  });

  // Delete team
  fastify.delete('/:teamId', async (request, reply) => {
    return teamHandler.deleteTeam(request, reply);
  });

  // List team members
  fastify.get('/:teamId/members', async (request, reply) => {
    return teamHandler.listMembers(request, reply);
  });

  // Add team member
  fastify.post('/:teamId/members', async (request, reply) => {
    return teamHandler.addMember(request, reply);
  });

  // Remove team member
  fastify.delete('/:teamId/members/:memberId', async (request, reply) => {
    return teamHandler.removeMember(request, reply);
  });

  // Update member role
  fastify.patch('/:teamId/members/:memberId', async (request, reply) => {
    return teamHandler.updateMemberRole(request, reply);
  });

  // Switch active team
  fastify.post('/switch', async (request, reply) => {
    return teamHandler.switchTeam(request, reply);
  });
}
