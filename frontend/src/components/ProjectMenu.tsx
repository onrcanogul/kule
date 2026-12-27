import { useEffect, useRef, useState } from 'react';
import { t } from '../i18n/tr';
import type { Store } from '../store';
import type { PlanSnapshot } from '../types/snapshot';
import { Button } from './primitives';

// ProjectMenu is the project name in the top bar and the list behind it.
export function ProjectMenu({ snapshot, store }: { snapshot: PlanSnapshot; store: Store }) {
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const { project, projects } = snapshot;
  const { backend, run } = store;

  useEffect(() => {
    if (!open) return;
    root.current?.querySelector<HTMLElement>('.menu-list button')?.focus();
    const outside = (e: PointerEvent) => {
      if (!root.current?.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener('pointerdown', outside);
    return () => document.removeEventListener('pointerdown', outside);
  }, [open]);

  const close = () => {
    setOpen(false);
    trigger.current?.focus();
  };
  const pick = (work: () => Promise<void>) => {
    close();
    void run(work());
  };
  const onKeyDown = (e: React.KeyboardEvent) => {
    if (!open) return;
    e.stopPropagation(); // the window's shortcuts rest while the menu is open
    if (e.key === 'Escape') close();
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return;
    e.preventDefault();
    const items = [...root.current!.querySelectorAll<HTMLElement>('.menu-list button')];
    const at = items.indexOf(document.activeElement as HTMLElement);
    items[(at + (e.key === 'ArrowDown' ? 1 : -1) + items.length) % items.length].focus();
  };

  return (
    <div className="projects" ref={root} onKeyDown={onKeyDown}>
      <button type="button" ref={trigger} className="project-name" aria-expanded={open} aria-label={t('top.projects', { name: project.name })} onClick={() => setOpen(!open)}>
        {project.name || t('top.noProject')} <span className="dim" aria-hidden="true">{open ? '▴' : '▾'}</span>
      </button>
      {open && (
        <div className="menu-list">
          {projects.map((p) => (
            <button type="button" key={p.path} className="menu-item" title={p.path} aria-current={p.path === project.path} onClick={() => pick(() => backend.openProject(p.path))}>
              <span className="accent" aria-hidden="true">{p.path === project.path ? '›' : ' '}</span>
              <span className="cut">{p.name}<span className="line cut dim">{p.path}</span></span>
            </button>
          ))}
          <Button block onClick={() => pick(() => backend.addProject())}>{t('projects.add')}</Button>
          {project.path && (
            <>
              {snapshot.phases.length > 0 && <Button block variant="quiet" onClick={() => pick(() => backend.progress('ask'))}>{t('projects.reset')}</Button>}
              <Button block variant="quiet" onClick={() => pick(() => backend.removeProject(project.path))}>{t('projects.remove', { name: project.name })}</Button>
              <p className="menu-text dim">{t('projects.removeNote')}</p>
            </>
          )}
        </div>
      )}
    </div>
  );
}
