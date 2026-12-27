import type { ReactNode, RefObject } from 'react';
import { t } from '../i18n/tr';
import { planLook } from '../lib/plan';
import type { PlanSnapshot } from '../types/snapshot';
import { Dot } from './primitives';

export function TopBar({ snapshot, query, onSearch, searchRef, project, onSetup }: {
  snapshot: PlanSnapshot;
  query: string;
  onSearch: (query: string) => void;
  searchRef: RefObject<HTMLInputElement | null>;
  project: ReactNode;
  onSetup: () => void;
}) {
  const online = snapshot.collector.online;
  return (
    <header className="top">
      <span className="brand">{t('app.name')}</span>
      <span className="dim">/</span>
      {project}
      <input
        ref={searchRef}
        className="search"
        aria-label={t('top.searchLabel')}
        placeholder={t('top.search')}
        value={query}
        onChange={(e) => onSearch(e.target.value)}
      />
      <button type="button" className="top-link" title={t('setup.title')} onClick={onSetup}>
        <span className="dot" style={{ color: online ? 'var(--ok)' : 'var(--fail)' }} aria-hidden="true" />
        {t(online ? 'top.online' : 'top.offline')}
      </button>
    </header>
  );
}

export function PlanState({ snapshot }: { snapshot: PlanSnapshot }) {
  const { color, label } = planLook(snapshot.plan);
  return <Dot color={color}>{t(label)}</Dot>;
}
