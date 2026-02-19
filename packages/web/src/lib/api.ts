import api from './axios';
import type { User, Team, TeamMember } from '@/types';

// Note: Auth is handled by BetterAuth with Google OAuth

// User API
export const userApi = {
  getMe: async () => {
    const response = await api.get<{ user: User }>('/users/me');
    return response.data.user;
  },

  updateMe: async (data: { name?: string; image?: string }) => {
    const response = await api.patch<{ user: User }>('/users/me', data);
    return response.data.user;
  },

  getById: async (userId: string) => {
    const response = await api.get<{ user: User }>(`/users/${userId}`);
    return response.data.user;
  },
};

// Team API
export const teamApi = {
  list: async () => {
    const response = await api.get<{ teams: Team[] }>('/teams');
    return response.data.teams;
  },

  create: async (data: { name: string; slug: string }) => {
    const response = await api.post<{ team: Team }>('/teams', data);
    return response.data.team;
  },

  getById: async (teamId: string) => {
    const response = await api.get<{ team: Team }>(`/teams/${teamId}`);
    return response.data.team;
  },

  update: async (teamId: string, data: { name?: string; slug?: string }) => {
    const response = await api.patch<{ team: Team }>(`/teams/${teamId}`, data);
    return response.data.team;
  },

  delete: async (teamId: string) => {
    await api.delete(`/teams/${teamId}`);
  },

  switch: async (teamId: string) => {
    const response = await api.post<{ tokens: { accessToken: string }; currentTeam: { id: string; role: string } }>(
      '/teams/switch',
      { teamId }
    );
    return response.data;
  },

  listMembers: async (teamId: string) => {
    const response = await api.get<{ members: TeamMember[] }>(`/teams/${teamId}/members`);
    return response.data.members;
  },

  addMember: async (teamId: string, data: { email: string; role: string }) => {
    const response = await api.post<{ member: TeamMember }>(`/teams/${teamId}/members`, data);
    return response.data.member;
  },

  removeMember: async (teamId: string, memberId: string) => {
    await api.delete(`/teams/${teamId}/members/${memberId}`);
  },

  updateMemberRole: async (teamId: string, memberId: string, role: string) => {
    const response = await api.patch<{ member: TeamMember }>(
      `/teams/${teamId}/members/${memberId}`,
      { role }
    );
    return response.data.member;
  },
};
