import { t } from '../i18n/tr';
import type { PlanSnapshot } from '../types/snapshot';
import { Button, Kbd, Pane } from './primitives';

export function HelpPane({ onClose, notifications }: { onClose: () => void; notifications: PlanSnapshot['environment']['notifications'] }) {
  const rows: [string[], string][] = [
    [['j', 'k'], t('help.move')],
    [['h', 'l'], t('help.row')],
    [[t('key.enter')], t('help.primary')],
    [['t'], t('help.secondary')],
    [[t('key.space')], t('help.pause')],
    [['/'], t('help.search')],
    [['g', 's'], t('help.attention')],
    [['?'], t('help.list')],
    [[t('key.escape')], t('help.escape')],
  ];
  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label={t('help.title')} onClick={onClose}>
      <div onClick={(e) => e.stopPropagation()} className="overlay-body">
        <Pane title={t('help.title')}>
          <dl className="help">
            {rows.map(([keys, text]) => (
              <div key={text}><dt>{keys.map((k) => <Kbd key={k}>{k}</Kbd>)}</dt><dd>{text}</dd></div>
            ))}
          </dl>
          <p className="help-note dim">{t(`help.notifications.${notifications}`)}</p>
          <Button autoFocus onClick={onClose}>{t('help.close')}</Button>
        </Pane>
      </div>
    </div>
  );
}
