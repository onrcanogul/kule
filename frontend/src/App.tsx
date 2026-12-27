import { lazy, Suspense, useEffect, useState } from 'react';
import type { Backend } from './backend';
import { MainWindow } from './screens/MainWindow';
import { MenuBarWindow } from './screens/MenuBarWindow';
import { createStore } from './store';

const Gallery = lazy(() => import('./screens/Gallery').then((m) => ({ default: m.Gallery })));
const GalleryScreen = lazy(() => import('./screens/Gallery').then((m) => ({ default: m.GalleryScreen })));

function useHash(): string {
  const [hash, setHash] = useState(window.location.hash);
  useEffect(() => {
    const update = () => setHash(window.location.hash);
    window.addEventListener('hashchange', update);
    return () => window.removeEventListener('hashchange', update);
  }, []);
  return hash;
}

export function App({ backend }: { backend: Backend }) {
  const hash = useHash();
  if (hash.startsWith('#/gallery')) {
    const path = hash.slice('#/gallery'.length).replace(/^\//, '');
    return <Suspense>{path ? <GalleryScreen path={path} /> : <Gallery />}</Suspense>;
  }
  return <Live backend={backend} menu={hash === '#/menubar'} />;
}

function Live({ backend, menu }: { backend: Backend; menu: boolean }) {
  const [store] = useState(() => createStore(menu ? { ...backend, onSelect: () => () => {} } : backend));
  useEffect(() => store.connect(), [store]);
  return menu ? <MenuBarWindow store={store} /> : <MainWindow store={store} />;
}
