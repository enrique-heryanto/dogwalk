import { useEffect, useState } from 'react'

// The current time (ms), re-rendering every intervalMs. For countdowns and
// anything that should drop out once a deadline passes.
export function useNow(intervalMs = 30_000) {
  const [now, setNow] = useState(() => Date.now())

  useEffect(() => {
    const id = setInterval(() => setNow(Date.now()), intervalMs)
    return () => clearInterval(id)
  }, [intervalMs])

  return now
}
