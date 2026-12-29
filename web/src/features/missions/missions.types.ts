export type MissionStatus = 'open' | 'in-progress' | 'completed';

/** Display order of the tabs. */
export const MISSION_STATUSES: { key: MissionStatus; label: string }[] = [
  { key: 'open', label: 'Open' },
  { key: 'in-progress', label: 'In progress' },
  { key: 'completed', label: 'Completed' },
];

/** A JSON column: a list, or {label: value}. */
export type JsonEntries = unknown[] | Record<string, unknown>;

export interface Mission {
  id: number;
  name: string;
  summary: string;
  description: string;
  status: MissionStatus;
  min_players: number;
  max_players: number;
  rec_level: number;
  tags: JsonEntries;
  rewards: JsonEntries;
  pre_requisites: JsonEntries;
  started_date: string | null; // YYYY-MM-DD
  completed_date: string | null;
}

export type MissionDraft = Omit<Mission, 'id'>;
