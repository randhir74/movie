"use client";

import { useCallback, useEffect, useState } from "react";

const TICK_INTERVAL_MS = 1000;
const MS_PER_SECOND = 1000;

/**
 * Counts down from `initialSeconds` to zero. Tracks an end timestamp rather than
 * decrementing, so it stays accurate when the tab is throttled in the background.
 */
export function useCountdown(initialSeconds: number) {
  const [endsAt, setEndsAt] = useState(() => Date.now() + initialSeconds * MS_PER_SECOND);
  const [secondsRemaining, setSecondsRemaining] = useState(initialSeconds);

  useEffect(() => {
    const updateRemaining = () =>
      setSecondsRemaining(Math.max(0, Math.ceil((endsAt - Date.now()) / MS_PER_SECOND)));
    updateRemaining();
    const intervalId = setInterval(updateRemaining, TICK_INTERVAL_MS);
    return () => clearInterval(intervalId);
  }, [endsAt]);

  const restart = useCallback((seconds: number) => {
    setEndsAt(Date.now() + seconds * MS_PER_SECOND);
    setSecondsRemaining(seconds);
  }, []);

  return { secondsRemaining, isFinished: secondsRemaining === 0, restart };
}
