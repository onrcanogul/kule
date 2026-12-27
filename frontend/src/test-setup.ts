import { cleanup } from '@testing-library/react';
import { afterEach } from 'vitest';

afterEach(cleanup);

// jsdom has no layout and lacks these.
Element.prototype.scrollIntoView = () => {};
globalThis.CSS = { ...globalThis.CSS, escape: (s: string) => s };
