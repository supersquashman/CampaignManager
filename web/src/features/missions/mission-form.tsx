import { useState } from 'preact/hooks';
import { ApiError } from '../../core/http';
import { Field } from '../../shared/components/field';
import { Modal } from '../../shared/components/modal';
import { missionsService } from './missions.service';
import { MISSION_STATUSES, type Mission, type MissionStatus } from './missions.types';
import { fromText, toLines } from './missions.helpers';

interface MissionFormProps {
  /** Present when editing an existing mission; absent when adding. */
  mission?: Mission;
  initialStatus: MissionStatus;
  onSaved: (saved: Mission) => void;
  onClose: () => void;
}

export function MissionForm({ mission, initialStatus, onSaved, onClose }: MissionFormProps) {
  const [values, setValues] = useState({
    name: mission?.name ?? '',
    summary: mission?.summary ?? '',
    description: mission?.description ?? '',
    status: (mission?.status ?? initialStatus) as string,
    min_players: String(mission?.min_players ?? 1),
    max_players: String(mission?.max_players ?? 4),
    rec_level: String(mission?.rec_level ?? 1),
    tags: toLines(mission?.tags ?? []).join('\n'),
    rewards: toLines(mission?.rewards ?? []).join('\n'),
    pre_requisites: toLines(mission?.pre_requisites ?? []).join('\n'),
    started_date: mission?.started_date ?? '',
    completed_date: mission?.completed_date ?? '',
  });
  const [problems, setProblems] = useState<Record<string, string>>({});
  const [failure, setFailure] = useState('');
  const [saving, setSaving] = useState(false);

  const bind = (field: keyof typeof values) => ({
    value: values[field],
    onInput: (event: Event) => setValues({ ...values, [field]: (event.target as HTMLInputElement).value }),
  });

  async function submit(event: Event) {
    event.preventDefault();
    setSaving(true);
    setProblems({});
    setFailure('');
    try {
      const draft = {
        name: values.name,
        summary: values.summary,
        description: values.description,
        status: values.status as MissionStatus,
        min_players: Number(values.min_players),
        max_players: Number(values.max_players),
        rec_level: Number(values.rec_level),
        tags: fromText(values.tags, mission?.tags ?? []),
        rewards: fromText(values.rewards, mission?.rewards ?? []),
        pre_requisites: fromText(values.pre_requisites, mission?.pre_requisites ?? []),
        started_date: values.started_date || null,
        completed_date: values.completed_date || null,
      };
      onSaved(await (mission ? missionsService.update(mission.id, draft) : missionsService.create(draft)));
    } catch (caught) {
      if (caught instanceof ApiError && Object.keys(caught.fields).length) setProblems(caught.fields);
      else setFailure(caught instanceof Error ? caught.message : 'Could not save the mission.');
    } finally {
      setSaving(false);
    }
  }

  return (
    <Modal onClose={onClose}>
      <h2 id="modal-title">{mission ? 'Edit mission' : 'Add mission'}</h2>
      <form class="form-grid" onSubmit={submit}>
        <div class="form-two">
          <Field label="Name" required error={problems.name}>
            <input required {...bind('name')} />
          </Field>
          <Field label="Status" required error={problems.status}>
            <select required {...bind('status')}>
              {MISSION_STATUSES.map((option) => (
                <option key={option.key} value={option.key}>
                  {option.label}
                </option>
              ))}
            </select>
          </Field>
        </div>
        <Field label="Summary">
          <input {...bind('summary')} />
        </Field>
        <Field label="Description">
          <textarea rows={4} {...bind('description')} />
        </Field>
        <div class="form-two">
          <Field label="Minimum players" required error={problems.min_players}>
            <input type="number" min={1} required {...bind('min_players')} />
          </Field>
          <Field label="Maximum players" required error={problems.max_players}>
            <input type="number" min={1} required {...bind('max_players')} />
          </Field>
        </div>
        <Field label="Recommended level" required error={problems.rec_level}>
          <input type="number" min={1} required {...bind('rec_level')} />
        </Field>
        <Field label="Tags (one per line)">
          <textarea rows={3} {...bind('tags')} />
        </Field>
        <Field label="Rewards (one per line)">
          <textarea rows={3} {...bind('rewards')} />
        </Field>
        <Field label="Prerequisites (one per line)">
          <textarea rows={3} {...bind('pre_requisites')} />
        </Field>
        <div class="form-two">
          <Field label="Started" error={problems.started_date}>
            <input type="date" {...bind('started_date')} />
          </Field>
          <Field label="Completed" error={problems.completed_date}>
            <input type="date" {...bind('completed_date')} />
          </Field>
        </div>

        {failure && <p class="field-error">{failure}</p>}
        <div class="form-actions">
          <button type="button" class="secondary-button" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" class="primary-button" disabled={saving}>
            {saving ? 'Saving…' : 'Save mission'}
          </button>
        </div>
      </form>
    </Modal>
  );
}
