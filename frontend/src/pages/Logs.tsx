import { useCallback, useEffect, useRef, useState } from 'react'
import { call } from '../bridge'
import { RefreshIcon, TerminalIcon } from '../components/Icons'
import type { Translate } from '../i18n'

export default function Logs({ t }: { t: Translate }) {
  const [logs, setLogs] = useState<string[]>([])
  const [loading, setLoading] = useState(false)
  const bottom = useRef<HTMLDivElement | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const lines = await call<string[]>('GetLogs')
      setLogs(Array.isArray(lines) ? lines : [])
    } catch {
      setLogs([])
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void load()
    const timer = window.setInterval(() => void load(), 2500)
    return () => window.clearInterval(timer)
  }, [load])

  useEffect(() => {
    bottom.current?.scrollIntoView({ block: 'end' })
  }, [logs])

  return (
    <div className="mx-auto flex min-h-full w-full flex-col gap-3 pt-1">
      <div className="flex items-end justify-between px-1">
        <div>
          <h1 className="text-[19px] font-semibold tracking-tight text-cream">{t('logsTitle')}</h1>
          <p className="mt-0.5 text-[11px] text-sand/55">{t('logsSubtitle')}</p>
        </div>
        <button type="button" className="btn btn-ghost" onClick={() => void load()} disabled={loading}>
          <RefreshIcon size={14} className={loading ? 'animate-spin' : undefined} />
          {t('refresh')}
        </button>
      </div>

      <div className="glass log-box">
        {logs.length === 0 ? (
          <div className="flex flex-col items-center gap-2 py-10 text-center">
            <TerminalIcon size={22} className="text-sand/40" />
            <p className="text-[12px] text-sand/55">{t('logsEmpty')}</p>
          </div>
        ) : (
          logs.map((line, index) => (
            <p key={`${index}-${line.slice(0, 12)}`} dir="ltr" className="log-line">
              {line}
            </p>
          ))
        )}
        <div ref={bottom} />
      </div>
    </div>
  )
}
