import type { ReactNode } from 'react';
import { t } from '../i18n';
import { agentLabel } from '../lib/status';
import { viewOf, type Store, type UiState } from '../store';
import type { AgentName, PlanSnapshot } from '../types/snapshot';
import { Button } from './primitives';

// Strips are one-line warnings under the top bar about things that keep the
// open plan from working, or sessions from being followed.
export function Strips({ snapshot, store, ui }: { snapshot: PlanSnapshot; store: Store; ui: UiState }) {
  const { collector, environment, agents } = snapshot;
  const plan = viewOf(ui) === 'plan';
  const names: AgentName[] = plan ? agents.map((x) => x.name) : snapshot.project.path ? ['claude'] : [];
  const setup = <Button variant="outline" onClick={() => store.toggleSetup(true)}>{t('strip.details')}</Button>;
  return (
    <>
      {!collector.online && (
        <Strip text={collector.error || t('top.offline')}>
          <Button variant="primary" onClick={() => store.run(store.backend.tryNextPort())}>{t('strip.nextPort')}</Button>
        </Strip>
      )}
      {environment.notifications === 'denied' && (
        <Strip text={t('strip.notifications')}>
          <Button variant="primary" onClick={() => store.run(store.backend.openNotificationSettings())}>{t('strip.openSettings')}</Button>
        </Strip>
      )}
      {names.map((name) => {
        const hook = environment.hooks[name];
        if (!hook || hook === 'ok') return null;
        const agent = agentLabel(name);
        return hook === 'missing' ? (
          <Strip key={name} text={t('strip.missing', { agent })}>
            <Button variant="primary" disabled={ui.connecting === name} onClick={() => store.connectAgent(name)}>{t('setup.connect')}</Button>
          </Strip>
        ) : <Strip key={name} text={t('strip.waiting', { agent })}>{setup}</Strip>;
      })}
      {plan && !environment.tmux && agents.length > 0 && <Strip text={t('strip.tmux')}>{setup}</Strip>}
    </>
  );
}

function Strip({ text, children }: { text: string; children: ReactNode }) {
  return <div className="strip" role="status"><span className="wrap">{text}</span>{children}</div>;
}
