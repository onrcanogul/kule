import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { App } from './App';
import { wailsBackend } from './backend.wails';
import './styles/tokens.css';
import './styles/base.css';
import './styles/main.css';
import './styles/menu.css';

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App backend={wailsBackend} />
  </StrictMode>,
);
