import { apiClient } from '@/services/api';

export const getTeams = async () => {
  const res = await apiClient.get('/v2/user/teams');
  return res.data;
};

export const getTeamRole = async (teamId: string) => {
  const res = await apiClient.get(`/v2/user/teams/${teamId}/role`);
  return res.data;
};
