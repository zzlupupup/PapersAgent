import { useEffect, useState } from 'react';
import type { HealthResponse } from '../types';

export type LoadState =
  | { status: 'loading' }
  | { status: 'ready'; data: HealthResponse }
  | { status: 'error'; message: string };

export function useHealth() {
  const [health, setHealth] = useState<LoadState>({ status: 'loading' });

  useEffect(() => {
    let cancelled = false;

    async function loadHealth() {
      try {
        const response = await fetch('/api/health');
        if (!response.ok) {
          throw new Error(`Request failed with status ${response.status}`);
        }

        const wrapped = await response.json();
        if (cancelled) return;

        // handle both wrapped and unwrapped responses
        const data = wrapped.data || wrapped;
        setHealth({ status: 'ready', data: data as HealthResponse });
      } catch (error) {
        if (!cancelled) {
          setHealth({
            status: 'error',
            message: error instanceof Error ? error.message : 'Unknown error',
          });
        }
      }
    }

    loadHealth();

    return () => {
      cancelled = true;
    };
  }, []);

  return health;
}
