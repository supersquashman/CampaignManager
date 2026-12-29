import { http } from '../../core/http';

export type UserSummary = { id: number; handle: string; display_name: string };

export const usersService = {
  list: (signal?: AbortSignal) => http.get<UserSummary[]>('/users', signal),
};
