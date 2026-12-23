'use client';

import { useEffect, useState } from 'react';

/**
 * Tracks the prefers-reduced-motion media query after mount, so SSR output
 * stays deterministic while live preference changes are still respected.
 */
export function useReducedMotionSetting() {
  const [reduced, setReduced] = useState(false);

  useEffect(() => {
    const query = window.matchMedia('(prefers-reduced-motion: reduce)');
    const sync = () => setReduced(query.matches);
    sync();
    query.addEventListener('change', sync);
    return () => query.removeEventListener('change', sync);
  }, []);

  return reduced;
}
