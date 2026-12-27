import { useLayoutEffect, useRef, useState } from 'react';
import { t } from '../i18n/tr';
import { attentionSentence } from '../lib/tasks';
import type { TaskView } from '../types/snapshot';

// Sentence says what a task waits for. A long permission request scrolls, and
// says so: what is out of sight would be allowed too.
export function Sentence({ task }: { task: TaskView }) {
  return <RequestText text={attentionSentence(task)} />;
}

export function RequestText({ text }: { text: string }) {
  const box = useRef<HTMLSpanElement>(null);
  const [more, setMore] = useState(false);
  useLayoutEffect(() => {
    const el = box.current;
    const measure = () => setMore(!!el && el.scrollHeight > el.clientHeight + 1);
    measure();
    window.addEventListener('resize', measure);
    return () => window.removeEventListener('resize', measure);
  }, [text]);
  return (
    <>
      <span className="line dim request" ref={box}>{text}</span>
      {more && <span className="line accent">{t('attention.more')}</span>}
    </>
  );
}
