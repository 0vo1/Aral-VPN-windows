import { useCallback, useEffect, useState } from 'react'
import { call } from '../bridge'
import { ChartIcon, DownloadIcon, RefreshIcon, TrashIcon, UploadIcon } from '../components/Icons'
import type { Translate } from '../i18n'
import { protocolLabels } from '../i18n'
import { formatBytes, formatDate, formatDuration } from '../lib/format'
import type { Analytics, State, Status } from '../types'

type Props = {
  t: Translate
  state: State
  status: Status
  onToast: (message: string) => void
}

export default function Stats({ t, state, status, onToast }: Props) {
  const [analytics, setAnalytics] = useState<Analytics | null>(null)
  const [loading, setLoading] = useState(false)
  const [confirming, setConfirming] = useState(false)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const data = await call<Analytics>('GetAnalytics')
      setAnalytics(data)
    } catch (err) {
      onToast(String(err))
    } finally {
      setLoading(false)
    }
  }, [onToast])

  useEffect(() => {
    void load()
  }, [load, status.connected, status.nodeId])

  useEffect(() => {
    if (!status.connected) return
    const timer = window.setInterval(() => void load(), 30_000)
    return () => window.clearInterval(timer)
  }, [load, status.connected])

  const clear = useCallback(async () => {
    try {
      await call('ClearHistory')
      await load()
      onToast(t('deleted'))
    } catch (err) {
      onToast(String(err))
    } finally {
      setConfirming(false)
    }
  }, [load, onToast, t])

  const live = analytics?.live
  const liveSeconds = live ? Math.max(0, Math.floor(Date.now() / 1000) - live.startedAt) : 0
  const history = analytics?.history ?? []

  return (
    <div className="mx-auto flex w-full flex-col gap-3 pt-1">
      <div className="flex items-end justify-between px-1">
        <div>
          <h1 className="text-[19px] font-semibold tracking-tight text-cream">{t('statsTitle')}</h1>
          <p className="mt-0.5 text-[11px] text-sand/55">{t('statsSubtitle')}</p>
        </div>
        <button type="button" className="btn btn-ghost" onClick={() => void load()} disabled={loading}>
          <RefreshIcon size={14} className={loading ? 'animate-spin' : undefined} />
          {t('refresh')}
        </button>
      </div>

      {live && (
        <section className="glass live-card">
          <div className="flex items-center justify-between gap-2">
            <span className="flex items-center gap-1.5 text-[10px] tracking-[0.1em] text-sand/50 uppercase">
              <span className="pulse-dot" aria-hidden />
              {t('liveSession')}
            </span>
            <span className="num text-[11px] tabular-nums text-sand/60">{formatDuration(liveSeconds)}</span>
          </div>
          <p className="mt-1 truncate text-[13px] text-cream/90">{status.nodeName || live.nodeName}</p>
          <div className="mt-2 flex items-center gap-4 text-[11.5px] text-sand/60">
            <span className="flex items-center gap-1">
              <DownloadIcon size={12} />
              <span className="num">{formatBytes(status.down)}</span>
            </span>
            <span className="flex items-center gap-1">
              <UploadIcon size={12} />
              <span className="num">{formatBytes(status.up)}</span>
            </span>
          </div>
        </section>
      )}

      <div className="stat-grid">
        {(
          [
            { label: t('today'), usage: analytics?.today },
            { label: t('thisMonth'), usage: analytics?.month },
            { label: t('allTime'), usage: analytics?.total },
          ] as const
        ).map((card) => (
          <div key={card.label} className="glass summary-card">
            <p className="text-[10px] tracking-[0.1em] text-sand/45 uppercase">{card.label}</p>
            <p className="mt-1.5 text-[15px] font-medium tabular-nums text-cream/90">
              <span className="num">{formatBytes(card.usage?.down ?? 0)}</span>
            </p>
            <p className="mt-0.5 text-[10.5px] tabular-nums text-sand/45">
              <span className="num">{formatBytes(card.usage?.up ?? 0)}</span>
            </p>
            <p className="mt-1.5 text-[10.5px] text-sand/40">
              <span className="num">{card.usage?.sessions ?? 0}</span> {t('sessionsWord')}
            </p>
          </div>
        ))}
      </div>

      <section className="glass stats-history">
        <div className="flex items-center justify-between gap-2">
          <span className="flex items-center gap-1.5 text-[11px] font-medium tracking-[0.1em] text-sand/70 uppercase">
            <ChartIcon size={13} />
            {t('historyTitle')}
          </span>
          {history.length > 0 &&
            (confirming ? (
              <button type="button" className="cfg-action danger" onClick={() => void clear()}>
                <TrashIcon size={13} />
                <span>{t('subDeleteConfirm')}</span>
              </button>
            ) : (
              <button type="button" className="cfg-action" onClick={() => setConfirming(true)}>
                <TrashIcon size={13} />
                <span>{t('clearHistory')}</span>
              </button>
            ))}
        </div>

        {history.length === 0 ? (
          <p className="py-6 text-center text-[11.5px] text-sand/50">{t('historyEmpty')}</p>
        ) : (
          <div className="history-list">
            {history.map((session) => (
              <div key={session.id} className="history-row">
                <span className="cfg-node-tag">{(protocolLabels[session.protocol] ?? session.protocol).slice(0, 4)}</span>
                <div className="min-w-0 flex-1">
                  <p className="truncate text-[12px] text-cream/85">{session.nodeName}</p>
                  <p className="mt-0.5 text-[10px] text-sand/40">
                    {formatDate(new Date(session.startedAt * 1000).toISOString(), state.settings.language)}
                    {' · '}
                    <span className="num">{formatDuration(Math.max(1, session.endedAt - session.startedAt))}</span>
                  </p>
                </div>
                <div className="shrink-0 text-end text-[10.5px] tabular-nums text-sand/55">
                  <p dir="ltr">↓ {formatBytes(session.down)}</p>
                  <p dir="ltr">↑ {formatBytes(session.up)}</p>
                </div>
              </div>
            ))}
          </div>
        )}
      </section>
    </div>
  )
}
