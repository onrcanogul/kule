import { useEffect, useRef, useState, type ReactNode } from 'react';
import { t, type TextKey } from '../i18n';
import { allTasks } from '../lib/tasks';
import { visible } from '../lib/text';
import { duration } from '../lib/time';
import type { Store } from '../store';
import type { DraftTask, PlanDraft, PlanSnapshot } from '../types/snapshot';
import { Button, Pane } from './primitives';

// DraftPane takes a request in the user's own words and shows the tasks the
// agent made of it. Nothing is written or started before the user agrees.
export function DraftPane({ snapshot, store, now }: { snapshot: PlanSnapshot; store: Store; now: Date }) {
  const { draft } = snapshot;
  return (
    <Pane title={<span className="accent">{t(draft?.status === 'ready' ? 'draft.readyTitle' : 'draft.title')}</span>} aria-label={t('draft.title')}>
      <div className="trust">
        {draft?.status === 'working' && <Working draft={draft} store={store} now={now} />}
        {draft?.status === 'ready' && <Proposal key={draft.id} draft={draft} snapshot={snapshot} store={store} />}
        {(!draft || draft.status === 'failed') && (
          <>
            <p className="dim">{t('draft.text')}</p>
            {draft?.error && <p className="fail wrap" role="alert">{t('draft.failed', { error: draft.error })}</p>}
            <Ask key={draft?.id} store={store} text={draft?.request} label="draft.request" placeholder="draft.placeholder" send={draft ? 'draft.again' : 'draft.send'} primary>
              <Button variant="quiet" onClick={() => store.closeDraft()}>{t('draft.cancel')}</Button>
            </Ask>
          </>
        )}
      </div>
    </Pane>
  );
}

function Working({ draft, store, now }: { draft: PlanDraft; store: Store; now: Date }) {
  return (
    <>
      <p className="draft-request">{draft.request}</p>
      <p role="status">{t('draft.working', { time: duration(draft.startedAt, now) })}</p>
      <div className="trust-buttons"><Button variant="outline" onClick={() => store.closeDraft()}>{t('draft.stop')}</Button></div>
    </>
  );
}

function Proposal({ draft, snapshot, store }: { draft: PlanDraft; snapshot: PlanSnapshot; store: Store }) {
  const [busy, setBusy] = useState(false);
  const accept = async (start: boolean) => {
    setBusy(true);
    await store.run(store.backend.acceptDraft(draft.id, start));
    setBusy(false);
  };
  const running = snapshot.plan.runState === 'running';
  // The plan asks something of its own, which has to be answered before it can start.
  const held = !!snapshot.plan.changed || !!snapshot.plan.pendingCommands;
  const others = running || held ? [] : allTasks(snapshot).filter((x) => x.status === 'ready').map((x) => x.key);
  return (
    <>
      <p className="draft-request">{draft.request}</p>
      {draft.error && <p className="fail wrap" role="alert">{t('draft.changeFailed', { error: draft.error })}</p>}
      {draft.phases.map((p) => (
        <section className="block" key={p.key}>
          <h3 className="dim">{t('detail.phase', { key: p.key, name: p.name })}</h3>
          <ol className="draft-tasks">
            {p.tasks.map((x, i) => <Task key={x.key} task={x} after={x.needs.length > 0 ? x.needs : i > 0 ? [p.tasks[i - 1].key] : []} />)}
          </ol>
        </section>
      ))}
      <p className="pane-note">{t('draft.note')}{others.length > 0 && ` ${t('draft.others', { keys: others.join(', ') })}`}{held && ` ${t('draft.held')}`}</p>
      <div className="trust-buttons">
        {!held && <Button variant="primary" disabled={busy} onClick={() => accept(true)}>{t('draft.start')}</Button>}
        {(held || !running) && <Button variant={held ? 'primary' : 'plain'} disabled={busy} onClick={() => accept(false)}>{t('draft.add')}</Button>}
        <Button variant="quiet" disabled={busy} onClick={() => store.closeDraft()}>{t('draft.cancel')}</Button>
      </div>
      <Ask store={store} label="draft.change" placeholder="draft.changePlaceholder" send="draft.changeSend" />
    </>
  );
}

function Task({ task, after }: { task: DraftTask; after: string[] }) {
  const [open, setOpen] = useState(false);
  return (
    <li>
      <div className="draft-task">
        <span className="strong">{task.key}</span>
        <span className="wrap">{visible(task.title)}</span>
        <span className="line dim">{after.length > 0 ? t('draft.after', { keys: after.join(', ') }) : t('draft.first')}</span>
        <Button variant="quiet" aria-expanded={open} aria-label={`${task.key}: ${t(open ? 'draft.hide' : 'draft.show')}`} onClick={() => setOpen(!open)}>{t(open ? 'draft.hide' : 'draft.show')}</Button>
      </div>
      {open && <p className="message">{visible(task.prompt)}</p>}
      {task.verifyCmd
        ? <div className="command"><span className="dim">$ </span>{visible(task.verifyCmd)}</div>
        : <p className="line dim">{t('draft.noVerify')}</p>}
    </li>
  );
}

function Ask({ store, text: initial = '', label, placeholder, send, primary = false, children }: {
  store: Store;
  text?: string;
  label: TextKey;
  placeholder: TextKey;
  send: TextKey;
  primary?: boolean;
  children?: ReactNode;
}) {
  const [text, setText] = useState(initial);
  const [busy, setBusy] = useState(false);
  const area = useRef<HTMLTextAreaElement>(null);
  useEffect(() => { if (primary) area.current?.focus(); }, [primary]);
  const submit = async () => {
    if (busy || !text.trim()) return;
    setBusy(true);
    await store.run(store.backend.draftPlan(text.trim()));
    setBusy(false);
  };
  return (
    <form className="block" onSubmit={(e) => { e.preventDefault(); void submit(); }}>
      <label className="dim" htmlFor="draft-text">{t(label)}</label>
      <textarea
        id="draft-text"
        ref={area}
        className="draft-text"
        rows={primary ? 6 : 2}
        value={text}
        placeholder={t(placeholder)}
        onChange={(e) => setText(e.target.value)}
        onKeyDown={(e) => { if (e.key === 'Enter' && e.metaKey) { e.preventDefault(); void submit(); } }}
      />
      <div className="trust-buttons">
        <Button type="submit" variant={primary ? 'primary' : 'outline'} hint="⌘↵" disabled={busy || !text.trim()}>{t(send)}</Button>
        {children}
      </div>
    </form>
  );
}
