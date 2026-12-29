import { http } from '../../core/http';
import type { Mission, MissionDraft, MissionStatus } from './missions.types';

export const missionsService = {
  list: (status: MissionStatus, signal?: AbortSignal) => http.get<Mission[]>(`/missions/${status}`, signal),
  create: (draft: MissionDraft) => http.post<Mission>('/missions', draft),
  update: (id: number, draft: MissionDraft) => http.put<Mission>(`/missions/${id}`, draft),
};
