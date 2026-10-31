import { useLayoutEffect, useRef, useState } from 'react'

// One wave of the hand-drawn squiggle spans 22px; consecutive waves alternate
// their control point so the line wobbles instead of repeating identically.
const WAVE = 22

function squigglePath(waves: number) {
  let d = 'M3 7c8-6 14 4 22 0'
  for (let i = 1; i < waves; i++) d += i % 2 ? 's14-6 22 0' : 's14 4 22 0'
  return d
}

type HighlightProps = {
  children: string
  // The background the heading sits on: on dark backgrounds the word turns
  // apricot instead of primary. The squiggle is apricot either way.
  tone?: 'light' | 'dark'
}

// The one colored word in a heading, with the apricot squiggle underneath.
// The squiggle is sized to the word as rendered, so it fits whatever copy and
// font size it's given.
export function Highlight({ children, tone = 'light' }: HighlightProps) {
  const ref = useRef<HTMLSpanElement>(null)
  const [width, setWidth] = useState(0)

  useLayoutEffect(() => {
    const el = ref.current!
    setWidth(el.offsetWidth)
    // Re-measure once the web font loads and whenever the word reflows.
    const observer = new ResizeObserver(() => setWidth(el.offsetWidth))
    observer.observe(el)
    return () => observer.disconnect()
  }, [])

  const waves = Math.max(2, Math.round((width + 2) / WAVE))
  const svgWidth = waves * WAVE + 6

  return (
    <span
      ref={ref}
      className={`relative inline-block ${tone === 'dark' ? 'text-apricot' : 'text-primary'}`}
    >
      {children}
      {width > 0 && (
        <svg
          width={svgWidth}
          height="12"
          viewBox={`0 0 ${svgWidth} 12`}
          fill="none"
          strokeWidth="3.5"
          strokeLinecap="round"
          aria-hidden="true"
          className="absolute -bottom-2 -left-1 stroke-apricot"
        >
          <path d={squigglePath(waves)} />
        </svg>
      )}
    </span>
  )
}
