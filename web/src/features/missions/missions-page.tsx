import { useState } from 'preact/hooks';
import { useFetch } from '../../core/use-fetch';
import { Tabs } from '../../shared/components/tabs';
import { EntityList } from '../../shared/components/entity-list';
import { missionsService } from './missions.service';

// const TABS = [
//   { key: 'open', label: 'Open' },
//   { key: 'completed', label: 'Completed' },
// ];

// export function MissionsPage() {
//   const [status, setStatus] = useState<MissionStatus>('open');
//   const state = useFetch((s) => missionsService.list(status, s), [status]);

//   return (
//     <section>
//       <h2>Missions</h2>
//       <Tabs tabs={TABS} active={status} onChange={(k) => setStatus(k as MissionStatus)} />
//       <EntityList state={state} empty={`No ${status} missions yet.`} />
//     </section>
//   );
// }
import { useAuth } from '../../core/auth';
import { MISSION_STATUSES, type Mission, type MissionStatus } from './missions.types';
import { statusLabel } from './missions.helpers';
import { MissionCard } from './mission-card';
import { MissionModal } from './mission-modal';
import { MissionForm } from './mission-form';

export function MissionsPage() {
  const isAdmin = Boolean(useAuth().currentUser?.is_admin);
  const [status, setStatus] = useState<MissionStatus>('open');
  const [selected, setSelected] = useState<Mission | null>(null);
  const [editing, setEditing] = useState<Mission | 'new' | null>(null);
  const [reloadCount, setReloadCount] = useState(0);
  const { data, error, loading } = useFetch((signal) => missionsService.list(status, signal), [status, reloadCount]);

  function handleSaved(saved: Mission) {
    setEditing(null);
    setStatus(saved.status); // jump to the tab the mission now lives in
    setReloadCount((current) => current + 1);
  }

  function startEditing(mission: Mission) {
    setSelected(null);
    setEditing(mission);
  }

  return (
    <section>
      <h2>Missions</h2>
      <div class="toolbar">
        <Tabs tabs={MISSION_STATUSES} active={status} onChange={(key) => setStatus(key as MissionStatus)} />
        {isAdmin && (
          <button class="primary-button" onClick={() => setEditing('new')}>
            + Add mission
          </button>
        )}
      </div>

      {loading && <p class="note">Loading…</p>}
      {error && <p class="note is-error">Couldn’t load missions ({error}).</p>}
      {data && !data.length && <p class="note">No {statusLabel(status).toLowerCase()} missions yet.</p>}

      {!!data?.length && (
        <ul class="card-grid">
          {data.map((mission) => (
            <li key={mission.id}>
              <MissionCard mission={mission} onOpen={() => setSelected(mission)} />
            </li>
          ))}
        </ul>
      )}

      {selected && (
        <MissionModal
          mission={selected}
          onEdit={isAdmin ? () => startEditing(selected) : undefined}
          onClose={() => setSelected(null)}
        />
      )}
      {editing && (
        <MissionForm
          mission={editing === 'new' ? undefined : editing}
          initialStatus={status}
          onSaved={handleSaved}
          onClose={() => setEditing(null)}
        />
      )}
    </section>
  );
}
