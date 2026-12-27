import { useEffect, useState } from 'react';
import { t } from './i18n/tr';
import { Gallery } from './screens/Gallery';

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
  return <main>{t('app.name')}</main>;
}
