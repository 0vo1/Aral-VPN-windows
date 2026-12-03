import { useCallback, useEffect, useState, type ReactNode } from 'react'
import type { Page } from '../components/BottomNav'
import { AlertIcon, BoltIcon, DownloadIcon, PowerIcon, UploadIcon } from '../components/Icons'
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
    <div className="mx-auto flex w-full flex-col gap-3.5 pt-1">
      <div className="flex items-center justify-between px-1">
        <div>
          <h1 className="text-[19px] font-semibold tracking-tight text-cream">{t('appName')}</h1>
          <p className="mt-0.5 text-[11px] text-sand/55">{t('appTagline')}</p>
        </div>
        <span className="chip gap-1.5" data-state={status.connected ? 'on' : 'off'}>
          <span className={status.connected ? 'pulse-dot' : 'h-1.5 w-1.5 rounded-full bg-sand/40'} aria-hidden />
          {status.connected ? t('statusConnected') : t('statusDisconnected')}
        </span>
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
              <PowerIcon size={38} strokeWidth={1.4} />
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
          <span className="block text-[10px] tracking-[0.14em] text-sand/45 uppercase">{t('currentConfig')}</span>
          <span className="mt-0.5 block truncate text-[12.5px] text-cream/90">
            {status.connected ? status.nodeName : selected ? selected.name : t('noServer')}
          </span>
          {(status.connected || selected) && (
            <span dir="ltr" className="mt-0.5 block truncate text-[10.5px] text-sand/40">
              {status.connected
                ? `${status.server}:${status.port}`
                : `${protocolLabels[selected?.protocol ?? ''] ?? selected?.protocol} · ${selected?.server}:${selected?.port}`}
            </span>
          )}
        </span>
        <span className="chip shrink-0">{t('changeConfig')}</span>
      </button>

      <div className="grid grid-cols-2 gap-3">
        <StatCard icon={<DownloadIcon size={15} />} label={t('download')} speed={formatSpeed(status.downSpeed)} total={`${t('total')} ${formatBytes(status.down)}`} />
        <StatCard icon={<UploadIcon size={15} />} label={t('upload')} speed={formatSpeed(status.upSpeed)} total={`${t('total')} ${formatBytes(status.up)}`} />
      </div>
    </div>
  )
}

function StatCard({ icon, label, speed, total }: { icon: ReactNode; label: string; speed: string; total: string }) {
  return (
    <div className="glass flex items-center gap-3 px-3.5 py-3">
      <div className="grid h-8 w-8 shrink-0 place-items-center rounded-lg border border-sand/15 bg-sand/8 text-sand/85">
        {icon}
      </div>
      <div className="min-w-0">
        <p className="text-[10px] tracking-[0.1em] text-sand/45 uppercase">{label}</p>
        <p className="mt-0.5 truncate text-[13px] font-medium text-cream tabular-nums">{speed}</p>
        <p className="truncate text-[10px] text-sand/35">{total}</p>
      </div>
    </div>
  )
}
