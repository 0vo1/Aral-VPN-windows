import { useCallback, useEffect, useState } from 'react'
import type { Page } from '../components/BottomNav'
import { AlertIcon, BoltIcon, ChevronIcon, DownloadIcon, GlobeIcon, LockIcon, PowerIcon, UploadIcon } from '../components/Icons'
import { TrafficChart } from '../components/TrafficChart'
import type { Translate } from '../i18n'
import { protocolLabels } from '../i18n'
import { formatBytes, formatDuration, formatSpeed } from '../lib/format'
import type { Node, State, Status } from '../types'

type Props = {
  t: Translate
  state: State
  status: Status
  busy: boolean
  installing: boolean
  coreMessage: string
  onConnect: (id?: string) => void
  onDisconnect: () => void
  onNavigate: (page: Page) => void
  onInstallCore: () => void
}

export default function Home({
  t,
  state,
  status,
  busy,
  installing,
  coreMessage,
  onConnect,
  onDisconnect,
  onNavigate,
  onInstallCore,
}: Props) {
  const [burst, setBurst] = useState(0)
  const [selected, setSelected] = useState<Node | null>(null)
  const [samples, setSamples] = useState<{ down: number; up: number }[]>([])

  useEffect(() => {
    if (!status.connected) {
      setSamples([])
      return
    }
    setSamples((current) => [...current.slice(-39), { down: status.downSpeed, up: status.upSpeed }])
  }, [status])

  useEffect(() => {
    const id = status.connected ? status.nodeId : state.settings.lastNodeId
    const all = [...state.manualNodes, ...state.subscriptions.flatMap((sub) => sub.nodes)]
    setSelected(all.find((node) => node.id === id) ?? null)
  }, [state, status.connected, status.nodeId])

  const elapsed = status.startedAt > 0 ? Math.max(0, Math.floor(Date.now() / 1000) - status.startedAt) : 0
  const label = busy ? t('statusConnecting') : status.connected ? t('disconnect') : t('connect')

  const toggle = useCallback(() => {
    setBurst((value) => value + 1)
    if (status.connected) onDisconnect()
    else onConnect()
  }, [status.connected, onConnect, onDisconnect])

  return (
    <div className="mx-auto flex min-h-full w-full flex-col gap-3 pt-1">
      <div className="flex items-center justify-between gap-2 px-1">
        <div className="min-w-0">
          <h1 className="truncate text-[19px] font-semibold tracking-tight text-cream">{t('appName')}</h1>
          <p className="mt-0.5 truncate text-[11px] text-sand/55">{t('appTagline')}</p>
        </div>
        <div className="flex shrink-0 items-center gap-1.5">
          {status.scope === 'apps' && (
            <span className="chip gap-1" data-state={status.connected ? 'on' : 'off'} title={t('proxyScopeApps')}>
              <GlobeIcon size={11} />
              <span className="tabular-nums">{status.appCount}</span>
            </span>
          )}
          {status.killSwitch && (
            <span className="chip gap-1" data-state={status.killSwitchArmed ? 'on' : 'off'} title={t('killSwitch')}>
              <LockIcon size={11} />
              {t('killSwitch')}
            </span>
          )}
          <span className="chip gap-1.5" data-state={status.connected ? 'on' : 'off'}>
            <span className={status.connected ? 'pulse-dot' : 'h-1.5 w-1.5 rounded-full bg-sand/40'} aria-hidden />
            {status.connected ? t('statusConnected') : t('statusDisconnected')}
          </span>
        </div>
      </div>

      {status.error && (
        <div className="glass-soft flex items-start gap-2.5 px-3.5 py-2.5 text-[11.5px] leading-6 text-[#e0a48f]">
          <AlertIcon size={15} className="mt-0.5 shrink-0" />
          <p className="min-w-0 break-words">{status.error}</p>
        </div>
      )}

      {!status.coreReady && (
        <div className="glass flex items-center gap-3 px-4 py-3">
          <AlertIcon size={16} className="shrink-0 text-sand" />
          <div className="min-w-0 flex-1">
            <p className="text-[12px] font-medium text-cream">{t('coreMissingTitle')}</p>
            <p className="mt-0.5 text-[11px] leading-5 text-sand/55">{coreMessage || t('coreMissingBody')}</p>
          </div>
          <button type="button" className="btn btn-primary shrink-0" onClick={onInstallCore} disabled={installing}>
            <DownloadIcon size={14} />
            {installing ? t('installing') : t('installCore')}
          </button>
        </div>
      )}

      <section className="dial-stage">
        <button
          type="button"
          className="dial"
          data-on={status.connected}
          data-busy={busy}
          onClick={toggle}
          disabled={busy}
          aria-label={label}
        >
          <span className="dial-aura" aria-hidden />
          <span className="dial-ring" aria-hidden />
          <span className="dial-inner">
            <span className="dial-icon">
              <PowerIcon size={34} strokeWidth={1.4} />
            </span>
            <span className="dial-label">{label}</span>
            <span className="dial-sub">
              {status.connected
                ? `${status.mode === 'tun' ? 'TUN' : t('proxyModeSystem')} · ${formatDuration(elapsed)}`
                : t('ready')}
            </span>
          </span>
          {burst > 0 && <span key={burst} className="dial-burst" aria-hidden />}
        </button>
      </section>

      <button type="button" className="glass selected-row" onClick={() => onNavigate('configs')}>
        <span className="selected-icon">
          <BoltIcon size={16} />
        </span>
        <span className="min-w-0 flex-1 text-start">
          <span className="block text-[9.5px] tracking-[0.12em] text-sand/45 uppercase">{t('currentConfig')}</span>
          <span className="mt-0.5 block truncate text-[12.5px] text-cream/90">
            {status.connected ? status.nodeName : selected ? selected.name : t('noServer')}
          </span>
          {(status.connected || selected) && (
            <span className="host-text mt-0.5 block truncate text-[10px] text-sand/40">
              {status.connected
                ? `${status.server}:${status.port}`
                : `${protocolLabels[selected?.protocol ?? ''] ?? selected?.protocol} · ${selected?.server}:${selected?.port}`}
            </span>
          )}
        </span>
        <ChevronIcon size={17} className="row-chevron" />
      </button>

      <div className="glass traffic-card" data-live={status.connected}>
        <div className="traffic-head">
          <span className="text-[10px] tracking-[0.1em] text-sand/45 uppercase">{t('download')} / {t('upload')}</span>
          <span className="traffic-live" data-on={status.connected}>
            <span className={status.connected ? 'pulse-dot' : 'h-1.5 w-1.5 rounded-full bg-sand/30'} aria-hidden />
            {status.connected ? (
              <span className="num">{`${formatSpeed(status.downSpeed)} · ${formatSpeed(status.upSpeed)}`}</span>
            ) : (
              t('ready')
            )}
          </span>
        </div>
        <TrafficChart samples={samples} />
      </div>

      <div className="glass stats">
        <div className="stat">
          <span className="stat-label">
            <DownloadIcon size={12} />
            {t('download')}
          </span>
          <span className="stat-value num">{formatSpeed(status.downSpeed)}</span>
          <span className="stat-total">
            {t('total')} <span className="num">{formatBytes(status.down)}</span>
          </span>
        </div>
        <span className="stat-divider" aria-hidden />
        <div className="stat">
          <span className="stat-label">
            <UploadIcon size={12} />
            {t('upload')}
          </span>
          <span className="stat-value num">{formatSpeed(status.upSpeed)}</span>
          <span className="stat-total">
            {t('total')} <span className="num">{formatBytes(status.up)}</span>
          </span>
        </div>
      </div>
    </div>
  )
}
