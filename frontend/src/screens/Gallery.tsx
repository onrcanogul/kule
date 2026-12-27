import { useEffect, useMemo, useState } from 'react';
import { createFakeBackend } from '../backend.fake';
import { Button, Dot, Kbd, Marker, Pane, ProgressBar, Segments, StatusText, Stepper, Switch } from '../components/primitives';
import { t } from '../i18n/tr';
import type { StatusLike } from '../lib/status';
import { createStore } from '../store';
import { MainWindow } from './MainWindow';
import { MenuBarWindow } from './MenuBarWindow';
import { samples } from './samples';

const NOW = new Date('2026-12-27T11:04:00Z');

export const GALLERY_STATES: StatusLike[] = [
  { status: 'done', stale: false },
  { status: 'running', stale: false },
  { status: 'running', stale: true, lastEvent: { at: '2026-12-27T10:52:00Z', kind: 'tool_used', summary: '' } },
  { status: 'verifying', stale: false },
  { status: 'waiting', statusReason: 'permission', stale: false },
  { status: 'waiting', statusReason: 'turn_ended', stale: false },
  { status: 'review', stale: false },
  { status: 'failed', stale: false },
  { status: 'ready', stale: false },
  { status: 'ready', statusReason: 'launching', stale: false },
  { status: 'queued', stale: false },
  { status: 'blocked', stale: false },
];

// GalleryScreen shows one sample full size, at #/gallery/<name>/<selected task>
// or, for the menu bar window, #/gallery/menu/<name>.
export function GalleryScreen({ path }: { path: string }) {
  const menu = path.startsWith('menu/');
  const [name, select] = (menu ? path.slice('menu/'.length) : path).split('/');
  const snapshot = samples[name] ?? samples.main;
  const store = useMemo(() => createStore(createFakeBackend(snapshot)), [snapshot]);
  useEffect(() => {
    const off = store.connect();
    if (select) void Promise.resolve().then(() => setTimeout(() => store.select(select)));
    return off;
  }, [store, select]);
  const Screen = menu ? MenuBarWindow : MainWindow;
  return <Screen store={store} fixedNow={new Date(snapshot.generatedAt)} />;
}

export function Gallery() {
  const [on, setOn] = useState(true);
  const [n, setN] = useState(3);
  return (
    <main className="gallery">
      <Pane title={t('gallery.markers')}>
        <div className="gallery-row">
          {GALLERY_STATES.map((s, i) => (
            <span className="with-dot" key={i}><Marker task={s} /><StatusText task={s} now={NOW} /></span>
          ))}
        </div>
      </Pane>
      <Pane title={t('gallery.controls')} side="2/3">
        <div className="gallery-row">
          <Button variant="primary">primary</Button>
          <Button>plain</Button>
          <Button variant="outline">outline</Button>
          <Button variant="quiet">quiet</Button>
          <Button disabled>disabled</Button>
          <Kbd>j</Kbd>
          <Switch on={on} onChange={setOn}>switch</Switch>
          <Stepper value={n} min={1} max={8} onChange={setN} />
          <ProgressBar done={2} total={9} />
          <Segments done={[true, false, false]} />
          <Dot color="var(--ok)">dot</Dot>
        </div>
        <Button variant="primary" block hint="enter">block</Button>
      </Pane>
      <Pane title={t('gallery.screens')}>
        <div className="gallery-row">
          {Object.keys(samples).map((name) => <a key={name} className="accent" href={`#/gallery/${name}`}>{name}</a>)}
          {Object.keys(samples).map((name) => <a key={name} href={`#/gallery/menu/${name}`}>menu/{name}</a>)}
        </div>
      </Pane>
    </main>
  );
}
