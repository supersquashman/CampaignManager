import { MISSION_STATUSES, type JsonEntries, type MissionStatus } from './missions.types';

export const statusLabel = (status: MissionStatus) =>
  MISSION_STATUSES.find((option) => option.key === status)?.label ?? status;

const show = (value: unknown) => (typeof value === 'string' ? value : JSON.stringify(value));

function parse(text: string): unknown {
  try {
    return JSON.parse(text); // keeps numbers and nested values intact
  } catch {
    return text;
  }
}

/** ["a", "b"] -> ["a", "b"]; {gold: 50} -> ["gold: 50"] */
export function toLines(entries: JsonEntries): string[] {
  return Array.isArray(entries)
    ? entries.map(show)
    : Object.entries(entries).map(([label, value]) => `${label}: ${show(value)}`);
}

/** Reverse of toLines for the edit form; keeps the shape (list or object) the column already had. */
export function fromText(text: string, original: JsonEntries): JsonEntries {
  if (text === toLines(original).join('\n')) return original;
  const lines = text.split('\n').map((line) => line.trim()).filter(Boolean);
  if (Array.isArray(original)) return lines.map(parse);
  return Object.fromEntries(
    lines.map((line) => {
      const [label, ...rest] = line.split(':');
      return [label.trim(), parse(rest.join(':').trim())];
    }),
  );
}
