import { Section } from '../../shared/components/map-list';
import { Modal } from '../../shared/components/modal';
import type { JsonEntries, Mission } from './missions.types';
import { toLines } from './missions.helpers';

function EntryList({ title, entries }: { title: string; entries: JsonEntries }) {
  const lines = toLines(entries);
  return (
    <Section title={title}>
      {lines.length ? (
        <ul>
          {lines.map((line) => (
            <li key={line}>{line}</li>
          ))}
        </ul>
      ) : (
        <p>None</p>
      )}
    </Section>
  );
}

interface MissionModalProps {
  mission: Mission;
  /** Present only for admins. */
  onEdit?: () => void;
  onClose: () => void;
}

export function MissionModal({ mission, onEdit, onClose }: MissionModalProps) {
  return (
    <Modal onClose={onClose}>
      <h2 id="modal-title">{mission.name}</h2>

      <Section title="Description">
        <p>{mission.description || 'None'}</p>
      </Section>
      <div class="modal-cols">
        <Section title="Player count">
          <p>
            {mission.min_players} to {mission.max_players}
          </p>
        </Section>
        <Section title="Recommended level">
          <p>{mission.rec_level}</p>
        </Section>
      </div>
      <EntryList title="Tags" entries={mission.tags} />
      <EntryList title="Rewards" entries={mission.rewards} />
      <EntryList title="Prerequisites" entries={mission.pre_requisites} />
      <div class="modal-cols">
        <Section title="Started">
          <p>{mission.started_date ?? 'Not started'}</p>
        </Section>
        <Section title="Completed">
          <p>{mission.completed_date ?? 'Not completed'}</p>
        </Section>
      </div>

      {onEdit && (
        <div class="form-actions">
          <button class="primary-button" onClick={onEdit}>
            Edit mission
          </button>
        </div>
      )}
    </Modal>
  );
}
