import type { ReactNode } from 'react';
import { t } from '../i18n/tr';
import { agentLabel } from '../lib/status';
import type { Store, UiState } from '../store';
import { AGENT_NAMES, type PlanSnapshot } from '../types/snapshot';
import { Button, Dot, Pane } from './primitives';

const LOOK = {
  ok: 'var(--ok)',
  waiting: 'var(--accent)',
  missing: 'var(--fail)',
  optional: 'var(--dim)',
} as const;

// SetupPane lists what kule needs from this computer, one step under the
// other, and connects or disconnects the agents.
export function SetupPane({ snapshot, store, ui }: { snapshot: PlanSnapshot; store: Store; ui: UiState }) {
  const { collector, environment: env, project } = snapshot;
  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label={t('setup.title')} onClick={() => store.toggleSetup(false)}>
      <div onClick={(e) => e.stopPropagation()} className="overlay-body">
        <Pane title={t('setup.title')}>
          <ol className="setup">
            <Step look={collector.online ? 'ok' : 'missing'} name={t('setup.listener')} state={t(collector.online ? 'setup.listening' : 'setup.closed', { port: collector.port })}>
              {!collector.online && (
                <>
                  <p>{collector.error}</p>
                  <Button onClick={() => store.run(store.backend.tryNextPort())}>{t('strip.nextPort')}</Button>
                </>
              )}
            </Step>
            {AGENT_NAMES.map((agent) => {
              const hook = env.hooks[agent];
              const change = ui.hookChanges[agent];
              const busy = ui.connecting === agent;
              // Claude Code's hooks go into the project's own settings.
              const homeless = agent === 'claude' && hook === 'missing' && !project.path;
              return (
                <Step key={agent} look={hook} name={agentLabel(agent)} state={t(`setup.hook.${hook}`)}>
                  {hook === 'missing' && <p>{t(`setup.why.${agent}`)}</p>}
                  {hook === 'waiting' && <p>{t(`setup.next.${agent}`)}</p>}
                  {change && (
                    <p className="wrap">
                      {t(change.changed ? 'setup.changed' : 'setup.unchanged', { path: change.path })}
                      {change.backup && <span className="line">{t('setup.backup', { path: change.backup })}</span>}
                    </p>
                  )}
                  {homeless
                    ? <><p className="accent">{t('setup.projectFirst')}</p><Button variant="primary" onClick={() => store.run(store.backend.addProject())}>{t('projects.add')}</Button></>
                    : hook === 'missing'
                    ? <Button variant="primary" disabled={busy} onClick={() => store.connectAgent(agent)}>{t('setup.connect')}</Button>
                    : <Button disabled={busy} onClick={() => store.disconnectAgent(agent)}>{t('setup.disconnect')}</Button>}
                </Step>
              );
            })}
            <Step look={env.tmux ? 'ok' : 'missing'} name="tmux" state={t(env.tmux ? 'setup.found' : 'setup.notFound')}>
              {!env.tmux && <><p>{t('setup.tmuxWhy')}</p><div className="command"><span className="dim">$ </span>brew install tmux</div></>}
            </Step>
            <Step look={env.kulectlInPath ? 'ok' : 'optional'} name="kulectl" state={t(env.kulectlInPath ? 'setup.found' : 'setup.optional')}>
              {ui.kulectlLink && <p className="wrap">{t(ui.kulectlLink.onPath ? 'setup.linked' : 'setup.linkedOffPath', { path: ui.kulectlLink.path })}</p>}
              {!env.kulectlInPath && !ui.kulectlLink && <><p>{t('setup.kulectlWhy')}</p><Button onClick={() => store.linkKulectl()}>{t('setup.link')}</Button></>}
            </Step>
          </ol>
          {ui.error && <p className="help-note fail" role="alert">{ui.error}</p>}
          <Button autoFocus onClick={() => store.toggleSetup(false)}>{t('help.close')}</Button>
        </Pane>
      </div>
    </div>
  );
}

function Step({ look, name, state, children }: { look: keyof typeof LOOK; name: string; state: string; children?: ReactNode }) {
  return (
    <li>
      <div className="setup-head"><span className="strong">{name}</span><Dot color={LOOK[look]}>{state}</Dot></div>
      {children && <div className="setup-body dim">{children}</div>}
    </li>
  );
}
