type Sample = { down: number; up: number }

type Props = {
  samples: Sample[]
  height?: number
}

/**
 * A small live chart drawn from the real per-second speeds reported by the
 * core. Nothing is smoothed or invented: every point is one status tick.
 */
export function TrafficChart({ samples, height = 46 }: Props) {
  const width = 100
  const peak = Math.max(1, ...samples.map((sample) => Math.max(sample.down, sample.up)))
  const step = samples.length > 1 ? width / (samples.length - 1) : width

  // Keep a one-pixel gutter so a flat zero line is still visible.
  const toPath = (pick: (sample: Sample) => number) => {
    const points = samples.map((sample, index) => {
      const x = index * step
      const y = 1 + (1 - Math.min(pick(sample), peak) / peak) * (height - 2)
      return `${x.toFixed(2)},${y.toFixed(2)}`
    })
    return points.length === 0 ? '' : `M${points.join(' L')}`
  }

  const downLine = toPath((sample) => sample.down)
  const downArea = downLine ? `${downLine} L${width},${height - 1} L0,${height - 1} Z` : ''
  const upLine = toPath((sample) => sample.up)

  return (
    <div className="traffic" aria-hidden>
      {samples.length < 2 ? (
        <div className="traffic-empty" />
      ) : (
        <svg className="traffic-chart" viewBox={`0 0 ${width} ${height}`} preserveAspectRatio="none">
          {downArea && <path d={downArea} className="traffic-area" />}
          {downLine && <path d={downLine} className="traffic-line" />}
          {upLine && <path d={upLine} className="traffic-line traffic-line-up" />}
        </svg>
      )}
    </div>
  )
}
