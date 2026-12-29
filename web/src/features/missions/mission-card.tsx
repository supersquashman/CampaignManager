import type { Mission } from './missions.types';
import { statusLabel, toLines } from './missions.helpers';

export function MissionCard({ mission, onOpen }: { mission: Mission; onOpen: () => void }) {
  const tags = toLines(mission.tags);

  return (
    <button class="card" onClick={onOpen} aria-haspopup="dialog">
      <h3>{mission.name}</h3>
      <p class="card-meta">{statusLabel(mission.status)}</p>
      {mission.summary && <p class="card-summary">{mission.summary}</p>}
      {!!tags.length && (
        <p class="card-pref">
          {tags.map((tag) => (
            <span key={tag}>{tag}</span>
          ))}
        </p>
      )}
      <span class="card-more">View full mission →</span>
    </button>
  );
}
