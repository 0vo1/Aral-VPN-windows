import { useMemo, type ReactNode } from 'react'
import type { Page } from '../components/Sidebar'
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

export default function Dashboard({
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
  const nodes = useMemo<Node[]>(
    () => [...state.manualNodes, ...state.subscriptions.flatMap((s) => s.nodes)],
    [state],
  )
  const selected = useMemo(() => {
    const id = status.connected ? status.nodeId : state.settings.lastNodeId
    return nodes.find((node) => node.id === id) ?? null
  }, [nodes, status.connected, status.nodeId, state.settings.lastNodeId])

  const elapsed = status.startedAt > 0 ? Math.max(0, Math.floor(Date.now() / 1000) - status.startedAt) : 0
  const modeLabel = status.mode === 'tun' ? t('proxyModeTun') : t('proxyModeSystem')

  return (
    <div className="mx-auto flex w-full max-w-[760px] flex-col gap-5 pt-2">
      <div className="flex items-end justify-between">
        <div>
          <h1 className="text-[22px] font-semibold tracking-tight text-cream">{t('appName')}</h1>
          <p className="mt-1 text-[12px] text-sand/50">{t('appTagline')}</p>
        </div>
        <div className="chip gap-2">
          <span className={status.connected ? 'pulse-dot' : 'h-1.5 w-1.5 rounded-full bg-sand/40'} aria-hidden />
          {status.connected ? t('statusConnected') : t('statusDisconnected')}
        </div>
      </div>

      {status.error && (
        <div className="glass-soft flex items-start gap-3 px-4 py-3 text-[12.5px] leading-6 text-[#e6b9a8]">
          <AlertIcon size={17} className="mt-0.5 shrink-0" />
          <p>{status.error}</p>
        </div>
      )}

      {!status.coreReady && (
        <div className="glass flex flex-wrap items-center gap-4 px-5 py-4">
          <div className="flex min-w-0 flex-1 items-start gap-3">
            <AlertIcon size={18} className="mt-0.5 shrink-0 text-sand" />
            <div className="min-w-0">
              <p className="text-[13px] font-medium text-cream">{t('coreMissingTitle')}</p>
              <p className="mt-1 text-[12px] leading-6 text-sand/55">{t('coreMissingBody')}</p>
              {coreMessage && <p className="mt-1 text-[11.5px] text-sand/70">{coreMessage}</p>}
            </div>
          </div>
          <button type="button" className="btn btn-primary" onClick={onInstallCore} disabled={installing}>
            <DownloadIcon size={16} />
            {installing ? t('installing') : t('installCore')}
          </button>
        </div>
      )}

      <section className="glass flex flex-col items-center px-6 py-8">
        <button
          type="button"
          className="dial"
          data-on={status.connected}
          disabled={busy}
          onClick={() => (status.connected ? onDisconnect() : onConnect())}
          aria-label={status.connected ? t('disconnect') : t('connect')}
        >
          <span className="dial-halo" aria-hidden />
          <span className="dial-ring" aria-hidden />
          <span className="dial-core">
            <PowerIcon size={34} strokeWidth={1.5} />
            <span className="text-[11px] font-medium tracking-[0.08em] uppercase">
              {busy ? t('statusConnecting') : status.connected ? t('disconnect') : t('connect')}
            </span>
          </span>
        </button>

        <div className="mt-7 text-center">
          <p className="text-[15px] font-medium text-cream">
            {status.connected
              ? status.nodeName
              : selected
                ? selected.name
                : t('ready')}
          </p>
          <p className="mt-1.5 text-[11.5px] text-sand/45">
            {status.connected
              ? `${modeLabel} · ${formatDuration(elapsed)}`
              : selected
                ? `${protocolLabels[selected.protocol] ?? selected.protocol} · ${selected.server}:${selected.port}`
                : t('noServer')}
          </p>
        </div>
      </section>

      <div className="grid grid-cols-2 gap-4">
        <StatCard
          icon={<DownloadIcon size={16} />}
          label={t('download')}
          speed={formatSpeed(status.downSpeed)}
          total={`${t('total')} ${formatBytes(status.down)}`}
        />
        <StatCard
          icon={<UploadIcon size={16} />}
          label={t('upload')}
          speed={formatSpeed(status.upSpeed)}
          total={`${t('total')} ${formatBytes(status.up)}`}
        />
      </div>

      <section className="glass flex items-center gap-4 px-5 py-4">
        <div className="grid h-10 w-10 shrink-0 place-items-center rounded-xl border border-sand/20 bg-sand/10 text-sand">
          <BoltIcon size={18} />
        </div>
        <div className="min-w-0 flex-1">
          <p className="text-[10.5px] tracking-[0.12em] text-sand/45 uppercase">{t('currentServer')}</p>
          <p className="mt-1 truncate text-[13px] text-cream/90">{selected ? selected.name : t('noServer')}</p>
          {selected && (
            <p dir="ltr" className="mt-0.5 truncate text-[11px] text-sand/40">
              {selected.server}:{selected.port}
            </p>
          )}
        </div>
        {selected && (
          <span className="chip shrink-0">{protocolLabels[selected.protocol] ?? selected.protocol}</span>
        )}
        <button type="button" className="btn btn-ghost shrink-0" onClick={() => onNavigate('servers')}>
          {t('changeServer')}
        </button>
      </section>
    </div>
  )
}

function StatCard({
  icon,
  label,
  speed,
  total,
}: {
  icon: ReactNode
  label: string
  speed: string
  total: string
}) {
  return (
    <div className="glass flex items-center gap-3.5 px-5 py-4">
      <div className="grid h-9 w-9 shrink-0 place-items-center rounded-lg border border-sand/15 bg-sand/8 text-sand/85">
        {icon}
      </div>
      <div className="min-w-0">
        <p className="text-[10.5px] tracking-[0.1em] text-sand/45 uppercase">{label}</p>
        <p className="mt-1 text-[15px] font-medium text-cream">{speed}</p>
        <p className="text-[10.5px] text-sand/35">{total}</p>
      </div>
    </div>
  )
}
