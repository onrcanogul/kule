import { t } from '../i18n/tr';
import type { Viewer } from '../store';
import { Button, Pane } from './primitives';

// Very long logs keep their end: that is where failures are.
const MAX_LINES = 5000;

export function ViewerPane({ viewer, onClose }: { viewer: Viewer; onClose: () => void }) {
  const all = viewer.text.replace(/\n$/, '').split('\n');
  const skipped = Math.max(0, all.length - MAX_LINES);
  const lines = all.slice(skipped);
  return (
    <Pane className="viewer" title={t(`viewer.${viewer.kind}`, { key: viewer.taskKey })}>
      {viewer.text.trim() === '' ? <p className="pane-note">{t('viewer.empty')}</p> : (
        <div className="viewer-text" tabIndex={0}>
          {lines.map((line, i) => (
            <div key={i} data-mark={viewer.kind === 'diff' ? lineMark(line) : undefined}>
              <span className="viewer-number" aria-hidden="true">{skipped + i + 1}</span>
              <span>{line || ' '}</span>
            </div>
          ))}
        </div>
      )}
      <Button block hint={t('key.escape')} onClick={onClose}>{t('viewer.close')}</Button>
    </Pane>
  );
}

export function lineMark(line: string): 'add' | 'del' | 'meta' | undefined {
  if (/^(\+\+\+|---|diff |index |@@|new file|deleted file|similarity|rename )/.test(line)) return 'meta';
  if (line.startsWith('+')) return 'add';
  if (line.startsWith('-')) return 'del';
  return undefined;
}
