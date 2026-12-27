import { useEffect, useState } from 'react';
import { Gallery, GalleryScreen } from './screens/Gallery';

function useHash(): string {
  const [hash, setHash] = useState(window.location.hash);
  useEffect(() => {
    const update = () => setHash(window.location.hash);
    window.addEventListener('hashchange', update);
    return () => window.removeEventListener('hashchange', update);
  }, []);
  return hash;
}

export function App() {
  const hash = useHash();
  if (hash === '#/gallery') return <Gallery />;
  return <GalleryScreen path={hash.replace('#/gallery/', '')} />;
}
