import { useEffect, useState, type FormEvent } from 'react';
import { t } from '../i18n';
import { findSession, proposals, toCarry } from '../lib/sessions';
import { visible } from '../lib/text';
import { clock, duration } from '../lib/time';
import type { Store } from '../store';
import type { Conversation, Manager, PlanSnapshot, Relay, UnmatchedSession } from '../types/snapshot';
import { Button, Pane, Switch } from './primitives';

const SHOWN = 4;
const CHAT = 'https://chatgpt.com/'; // without an address a new chat opens

// ManagerInbox lists the manager's messages that wait for the user: those to
// approve, and those a session cannot be reached with.
export function ManagerInbox({ snapshot, store }: { snapshot: PlanSnapshot; store: Store }) {
  const proposed = proposals(snapshot);
  const queued = snapshot.manager?.relays.filter((r) => r.kind === 'message' && r.status === 'queued') ?? [];
  return (
    <>
      {toCarry(snapshot) && <Carry manager={snapshot.manager!} store={store} />}
      {proposed.length > 0 && (
        <Pane title={<span className="accent">{t('manager.proposed')}</span>} aria-label={t('manager.proposed')}>
          <ul className="relays inbox">
            {proposed.map((r) => <Proposed key={r.id} relay={r} store={store} />)}
          </ul>
        </Pane>
      )}
      {queued.length > 0 && (
        <Pane title={t('manager.queued')} aria-label={t('manager.queued')}>
          <ul className="relays inbox">
            {queued.map((r) => <Queued key={r.id} relay={r} session={findSession(snapshot, r.session)} store={store} />)}
          </ul>
        </Pane>
      )}
    </>
  );
}

// Carry takes the user through the two steps a chat on chatgpt.com needs: the
// question goes there and its answer comes back.
function Carry({ manager, store }: { manager: Manager; store: Store }) {
  const [busy, run] = useBusy(store);
  const ask = async () => {
    await store.backend.copy(await store.backend.managerQuestion());
    await store.backend.openManagerChat();
  };
  const take = async () => store.backend.takeManagerAnswer(await store.backend.paste());
  return (
    <Pane title={<span className="accent">{t('manager.carry')}</span>} aria-label={t('manager.carry')}>
      <div className="trust">
        <p>{t(manager.copied ? 'manager.carryBack' : 'manager.carryThere')}</p>
        <div className="trust-buttons">
          <Button variant={manager.copied ? 'outline' : 'primary'} disabled={busy} onClick={() => run(ask())}>{t(manager.copied ? 'manager.copyAgain' : 'manager.copyQuestion')}</Button>
          {manager.copied && <Button variant="primary" disabled={busy} onClick={() => run(take())}>{t('manager.takeAnswer')}</Button>}
        </div>
      </div>
    </Pane>
  );
}

function Proposed({ relay, store }: { relay: Relay; store: Store }) {
  const [busy, run] = useBusy(store);
  return (
    <li>
      <span className="strong wrap">{t('manager.to', { name: relay.sessionName ?? '' })}</span>
      <p className="message">{visible(relay.text)}</p>
      <div className="trust-buttons">
        <Button variant="primary" disabled={busy} onClick={() => run(store.backend.answerRelay(relay.id, 'send'))}>{t('manager.send')}</Button>
        <Button variant="outline" disabled={busy} onClick={() => run(store.backend.answerRelay(relay.id, 'drop'))}>{t('manager.drop')}</Button>
      </div>
    </li>
  );
}

function Queued({ relay, session, store }: { relay: Relay; session?: UnmatchedSession; store: Store }) {
  const [busy, run] = useBusy(store);
  const reachable = session?.agent !== 'codex'; // only claude code can be woken up
  const working = reachable && session?.status !== 'idle';
  const pass = async () => {
    await store.backend.copy(relay.text);
    await store.backend.answerRelay(relay.id, 'taken');
    store.notify(t('manager.copied'));
  };
  return (
    <li>
      <span className="strong wrap">{t('manager.to', { name: relay.sessionName ?? '' })}</span>
      <p className="message">{visible(relay.text)}</p>
      <p className="dim">{t(!reachable ? 'manager.codexSession' : working ? 'manager.afterTurn' : 'manager.notListening')}</p>
      <div className="trust-buttons">
        {!working && reachable && relay.session && <Button variant="primary" disabled={busy} onClick={() => run(store.backend.openSession(relay.session!))}>{t('manager.open')}</Button>}
        {!working && <Button disabled={busy} onClick={() => run(pass())}>{t('manager.copy')}</Button>}
        <Button variant="outline" disabled={busy} onClick={() => run(store.backend.answerRelay(relay.id, 'drop'))}>{t('manager.drop')}</Button>
      </div>
    </li>
  );
}

// ManagerPane connects the conversation that directs the sessions and shows
// what was said.
export function ManagerPane({ snapshot, store, now }: { snapshot: PlanSnapshot; store: Store; now: Date }) {
  const [choosing, setChoosing] = useState(false);
  const { manager } = snapshot;
  useEffect(() => { if (manager) setChoosing(false); }, [manager]);
  return (
    <Pane title={<span className="dim">{t('manager.title')}</span>} aria-label={t('manager.label')}>
      <div className="trust">
        {manager
          ? <Connected manager={manager} store={store} now={now} />
          : choosing
            ? <Chooser project={snapshot.project.path} store={store} now={now} onClose={() => setChoosing(false)} />
            : <><p className="pane-note">{t('manager.why')}</p><div className="trust-buttons"><Button onClick={() => setChoosing(true)}>{t('manager.connect')}</Button></div></>}
      </div>
    </Pane>
  );
}

// A chat on chatgpt.com, a new conversation or one of the user's own in Codex.
type Pick = 'web' | 'new' | Conversation;

function Chooser({ project, store, now, onClose }: { project: string; store: Store; now: Date; onClose: () => void }) {
  const [list, setList] = useState<Conversation[]>();
  const [picked, setPicked] = useState<Pick>('web');
  const [link, setLink] = useState('');
  const [brief, setBrief] = useState('');
  const [busy, run] = useBusy(store);
  useEffect(() => {
    let current = true;
    void store.run(store.backend.conversations()).then((found) => {
      // Those about this project come first; the rest stay newest first.
      if (current) setList([...(found ?? [])].sort((a, b) => Number(b.dir === project) - Number(a.dir === project)));
    });
    return () => { current = false; };
  }, [store, project]);
  const own = typeof picked === 'object' ? picked : undefined;
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void run(store.backend.connectManager(own?.id ?? '', own?.name ?? '', brief.trim(), picked === 'web' ? link.trim() || CHAT : ''));
  };
  return (
    <form className="block" onSubmit={submit}>
      <div role="radiogroup" aria-label={t('manager.choose')} className="conversations">
        <Choice checked={picked === 'web'} onPick={() => setPicked('web')} name={t('manager.web')} detail={t('manager.webDetail')} />
        <Choice checked={picked === 'new'} onPick={() => setPicked('new')} name={t('manager.new')} detail={t('manager.newDetail')} />
        {list?.map((c) => <Choice key={c.id} checked={own?.id === c.id} onPick={() => setPicked(c)} name={visible(c.name)} detail={`${clock(c.at, now)} · ${c.dir}`} />)}
      </div>
      {!list && <p className="pane-note" role="status">{t('manager.loading')}</p>}
      <p className="pane-note">{t(picked === 'web' ? 'manager.webNote' : picked === 'new' ? 'manager.newNote' : 'manager.ownNote')}</p>
      {picked === 'web' && (
        <>
          <label className="dim" htmlFor="manager-link">{t('manager.link')}</label>
          <input id="manager-link" className="note" type="text" value={link} placeholder="https://chatgpt.com/c/…" onChange={(e) => setLink(e.target.value)} />
        </>
      )}
      <label className="dim" htmlFor="manager-brief">{t('manager.briefOptional')}</label>
      <textarea id="manager-brief" className="draft-text" rows={4} value={brief} placeholder={t('manager.briefPlaceholder')} onChange={(e) => setBrief(e.target.value)} />
      <p className="pane-note">{t(picked === 'web' ? 'manager.privacyWeb' : 'manager.privacy')}</p>
      <div className="trust-buttons">
        <Button type="submit" variant="primary" disabled={busy}>{t('manager.start')}</Button>
        <Button variant="quiet" onClick={onClose}>{t('manager.cancel')}</Button>
      </div>
    </form>
  );
}

function Choice({ checked, onPick, name, detail }: { checked: boolean; onPick: () => void; name: string; detail?: string }) {
  return (
    <button type="button" role="radio" aria-checked={checked} className="choice" onClick={onPick}>
      <span className="choice-mark" aria-hidden="true" />
      <span className="choice-line"><span className="cut">{name}</span>{detail && <span className="cut dim">{detail}</span>}</span>
    </button>
  );
}

function Connected({ manager, store, now }: { manager: Manager; store: Store; now: Date }) {
  const [text, setText] = useState('');
  const [all, setAll] = useState(false);
  const [busy, run] = useBusy(store);
  // Messages that are not out yet have a pane of their own.
  const log = manager.relays.filter((r) => r.status !== 'proposed' && r.status !== 'replaced' && !(r.kind === 'message' && r.status === 'queued')).reverse();
  const tell = async (e: FormEvent) => {
    e.preventDefault();
    if (!text.trim()) return;
    await run(store.backend.tellManager(text.trim()).then(() => setText('')));
  };
  return (
    <>
      <div>
        <div className="strong wrap">{visible(manager.name || t(manager.web ? 'manager.webName' : 'manager.unnamed'))}</div>
        {!manager.error && <p className="dim" role="status">{manager.askedAt ? t('manager.asking', { time: duration(manager.askedAt, now) }) : t(manager.web && manager.unasked > 0 ? 'manager.toAsk' : 'manager.idle')}</p>}
      </div>
      {manager.error && (
        <>
          <p className="fail wrap" role="alert">{t('manager.failed', { error: manager.error })}</p>
          <div className="trust-buttons"><Button disabled={busy} onClick={() => run(store.backend.tellManager(''))}>{t('manager.retry')}</Button></div>
        </>
      )}
      {!manager.listening && (
        <>
          <p className="accent">{t('manager.deaf')}</p>
          <div className="trust-buttons"><Button variant="primary" onClick={() => store.connectAgent('claude')}>{t('manager.reconnect')}</Button></div>
        </>
      )}
      <div>
        <Switch on={manager.auto} disabled={busy} onChange={(on) => run(store.backend.setManagerAuto(on))}>{t('manager.auto')}</Switch>
        <p className="pane-note">{t(manager.auto ? 'manager.auto.on' : 'manager.auto.off')}</p>
      </div>
      {log.length > 0 && (
        <ul className="relays" aria-label={t('manager.log')}>
          {(all ? log : log.slice(0, SHOWN)).map((r) => (
            <li key={r.id}>
              <span className="dim">{clock(r.at, now)} · {t(`manager.from.${r.kind}`, { name: r.sessionName ?? '' })}{r.kind === 'message' && ` · ${t(`manager.was.${r.status as 'done'}`)}`}</span>
              <p className={all ? 'message' : 'cut'} title={all ? undefined : r.text}>{visible(r.text)}</p>
            </li>
          ))}
        </ul>
      )}
      {log.length > 0 && <Button variant="quiet" aria-expanded={all} onClick={() => setAll(!all)}>{t(all ? 'manager.hideAll' : 'manager.showAll')}</Button>}
      <form className="block" onSubmit={tell}>
        <label className="dim" htmlFor="manager-text">{t('manager.tell')}</label>
        <textarea id="manager-text" className="draft-text" rows={2} value={text} placeholder={t('manager.tellPlaceholder')} onChange={(e) => setText(e.target.value)} />
        <div className="trust-buttons">
          <Button type="submit" variant="outline" disabled={busy || !text.trim()}>{t('manager.tellSend')}</Button>
          <Button variant="quiet" disabled={busy} onClick={() => run(store.backend.disconnectManager())}>{t('manager.disconnect')}</Button>
        </div>
      </form>
    </>
  );
}

// useBusy runs one thing at a time and shows its error in the status bar.
function useBusy(store: Store): [boolean, (work: Promise<unknown>) => Promise<void>] {
  const [busy, setBusy] = useState(false);
  return [busy, async (work) => {
    setBusy(true);
    await store.run(work);
    setBusy(false);
  }];
}
