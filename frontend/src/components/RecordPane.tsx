import { useState, type FormEvent } from 'react';
import { t } from '../i18n';
import { useBusy } from '../lib/busy';
import { visible } from '../lib/text';
import { clock, duration } from '../lib/time';
import type { Store } from '../store';
import type { Decision, PlanSnapshot } from '../types/snapshot';
import { Button, Pane } from './primitives';

const SHOWN = 4;

type Props = { snapshot: PlanSnapshot; store: Store; now: Date };

// WorkSheetPane connects the Excel file that says what is done and what is left.
export function WorkSheetPane({ snapshot: { workSheet: sheet, manager }, store, now }: Props) {
  const [busy, run] = useBusy(store);
  const use = (name: string) => run(store.backend.useWorkSheet(name));
  return (
    <Pane title={t('sheet.title')} aria-label={t('sheet.title')}>
      <div className="trust">
        {!sheet.name && (
          <>
            <p className="dim">{t('sheet.why')}</p>
            <div className="trust-buttons">
              {sheet.found.map((name) => <Button key={name} disabled={busy} onClick={() => use(name)}><span className="wrap">{t('sheet.use', { name })}</span></Button>)}
              <Button variant={sheet.found.length ? 'quiet' : 'plain'} disabled={busy} onClick={() => use('')}>{t('sheet.create')}</Button>
            </div>
          </>
        )}
        {sheet.name && (
          <>
            <div>
              <div className="strong wrap">{sheet.name}</div>
              {sheet.at && <p className="dim">{t('sheet.count', { open: sheet.open, closed: sheet.total - sheet.open, time: duration(sheet.at, now) })}</p>}
            </div>
            {sheet.error && <p className="fail wrap" role="alert">{sheet.error}</p>}
            <p className="pane-note">{t(sheet.own ? 'sheet.own' : 'sheet.theirs')}{!manager && ` ${t('sheet.noManager')}`}</p>
            <div className="trust-buttons">
              <Button disabled={busy} onClick={() => run(store.backend.openWorkSheet())}>{t('sheet.open')}</Button>
              <Button variant="quiet" disabled={busy} onClick={() => run(store.backend.dropWorkSheet())}>{t('sheet.drop')}</Button>
            </div>
          </>
        )}
      </div>
    </Pane>
  );
}

// DecisionsPane is the log of what was decided. A decision that no longer holds
// moves to the older ones, it is never lost.
export function DecisionsPane({ snapshot: { decisions }, store, now }: Props) {
  const [text, setText] = useState('');
  const [all, setAll] = useState(false);
  const [writing, setWriting] = useState(false);
  const [busy, run] = useBusy(store);
  const newest = [...decisions].reverse();
  const hold = newest.filter((d) => d.status === 'holds');
  const old = newest.filter((d) => d.status !== 'holds');
  const add = async (e: FormEvent) => {
    e.preventDefault();
    if (!text.trim()) return;
    await run(store.backend.addDecision(text.trim()).then(() => { setText(''); setWriting(false); }));
  };
  const copy = async () => store.backend.copy(await store.backend.decisionsFile());
  const list = (items: Decision[], label: string) => items.length > 0 && (
    <ul className="relays" aria-label={label}>
      {items.map((d) => <Line key={d.id} decision={d} busy={busy} now={now} onTakeBack={(back) => run(store.backend.takeBackDecision(d.id, back))} />)}
    </ul>
  );
  return (
    <Pane title={t('decisions.title')} side={decisions.length > 0 && t('decisions.count', { n: hold.length })} aria-label={t('decisions.title')}>
      <div className="trust">
        {hold.length === 0 && <p className="dim">{t('decisions.none')}</p>}
        {list(all ? hold : hold.slice(0, SHOWN), t('decisions.title'))}
        {all && old.length > 0 && <h3 className="dim">{t('decisions.old')}</h3>}
        {all && list(old, t('decisions.old'))}
        {!writing && (
          <div className="trust-buttons">
            {(hold.length > SHOWN || old.length > 0) && <Button variant="quiet" aria-expanded={all} onClick={() => setAll(!all)}>{t(all ? 'manager.hideAll' : 'manager.showAll')}</Button>}
            <Button variant="quiet" onClick={() => setWriting(true)}>{t('decisions.add')}</Button>
            {decisions.length > 0 && <Button variant="quiet" disabled={busy} onClick={() => run(copy())}>{t('decisions.copy')}</Button>}
          </div>
        )}
        {writing && <form className="block" onSubmit={add}>
          <label className="dim" htmlFor="decision-text">{t('decisions.add')}</label>
          <textarea id="decision-text" className="draft-text" autoFocus rows={2} value={text} placeholder={t('decisions.placeholder')} onChange={(e) => setText(e.target.value)} />
          <div className="trust-buttons">
            <Button type="submit" variant="outline" disabled={busy || !text.trim()}>{t('decisions.save')}</Button>
            <Button variant="quiet" onClick={() => setWriting(false)}>{t('manager.cancel')}</Button>
          </div>
        </form>}
      </div>
    </Pane>
  );
}

function Line({ decision: d, busy, now, onTakeBack }: { decision: Decision; busy: boolean; now: Date; onTakeBack: (back: boolean) => void }) {
  return (
    <li>
      <span className="dim">
        d{d.id} · {clock(d.at, now)} · {t(`decisions.by.${d.by}`)}
        {d.status === 'changed' && ` · ${t('decisions.changed', { id: `d${d.replacedBy}` })}`}
        {d.status === 'takenBack' && ` · ${t('decisions.takenBack')}`}
      </span>
      <p className={`message ${d.status === 'holds' ? '' : 'dim'}`}>{visible(d.text)}</p>
      {d.why && <p className="message dim">{t('decisions.why', { why: visible(d.why) })}</p>}
      {d.status !== 'changed' && (
        <div className="trust-buttons">
          <Button variant="quiet" disabled={busy} aria-label={`${t(d.status === 'holds' ? 'decisions.takeBack' : 'decisions.restore')} d${d.id}`} onClick={() => onTakeBack(d.status === 'holds')}>{t(d.status === 'holds' ? 'decisions.takeBack' : 'decisions.restore')}</Button>
        </div>
      )}
    </li>
  );
}
