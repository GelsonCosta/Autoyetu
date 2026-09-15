"use client";

import { useEffect, useState } from "react";

/**
 * Milliseconds since a start stamp, refreshed while it matters.
 *
 * Local to whichever component shows a running counter, on purpose: a shared ticking atom would
 * re-render every subscriber four times a second, and on a canvas that is a lot of subscribers.
 */
export function useElapsed(startedAt: number | undefined, intervalMs = 250): number | undefined {
  const [elapsed, setElapsed] = useState<number | undefined>(() =>
    startedAt ? Date.now() - startedAt : undefined,
  );

  useEffect(() => {
    if (!startedAt) {
      setElapsed(undefined);
      return;
    }
    setElapsed(Date.now() - startedAt);
    const timer = setInterval(() => setElapsed(Date.now() - startedAt), intervalMs);
    return () => clearInterval(timer);
  }, [startedAt, intervalMs]);

  return elapsed;
}
