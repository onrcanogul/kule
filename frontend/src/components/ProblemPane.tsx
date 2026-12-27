import { t } from '../i18n';
import type { Store } from '../store';
import type { PlanSnapshot, Problem } from '../types/snapshot';
import { Button, Pane } from './primitives';

export function ProblemPane({ snapshot, problem, store }: { snapshot: PlanSnapshot; problem: Problem; store: Store }) {
  const { backend, run } = store;
  const { path } = snapshot.project;
  const button = {
    no_project: { label: 'problem.addProject', act: () => backend.addProject() },
    project_missing: { label: 'problem.removeProject', act: () => backend.removeProject(path) },
    plan_missing: { label: 'draft.new', act: async () => store.openDraft() },
    plan_invalid: { label: 'problem.openFile', act: () => backend.editPlan() },
  } as const;
  const { label, act } = button[problem.kind];
  return (
    <Pane className="problem" title={t(`problem.${problem.kind}.title`)}>
      {problem.errors.length > 0 && (
        <ul className="errors">
          {problem.errors.map((e, i) => (
            <li key={i}>{e.line > 0 && <span className="fail">{e.file}:{e.line} </span>}{e.message}</li>
          ))}
        </ul>
      )}
      <p className="dim">{t(`problem.${problem.kind}.text`, { path })}</p>
      <div className="trust-buttons">
        <Button variant="primary" onClick={() => run(act())}>{t(label)}</Button>
        {problem.kind === 'plan_missing' && <Button onClick={() => run(backend.createPlan())}>{t('problem.createPlan')}</Button>}
        {problem.kind === 'no_project' && <Button onClick={() => store.toggleSetup(true)}>{t('problem.setup')}</Button>}
      </div>
    </Pane>
  );
}
