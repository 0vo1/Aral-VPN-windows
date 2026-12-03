import { useCallback, useMemo, useState } from 'react'
import { call } from '../bridge'
import type { Page } from '../components/Sidebar'
import { CheckIcon, LayersIcon, PlusIcon, RefreshIcon, SearchIcon, TrashIcon } from '../components/Icons'
import type { Translate } from '../i18n'
import { protocolLabels } from '../i18n'
import { latencyTone } from '../lib/format'
import type { Node, State, Status } from '../types'

type ServerEntry = Node & { subscriptionName?: string }

type Props = {
  t: Translate
  state: State
  status: Status
  onConnect: (id?: string) => void
  onDisconnect: () => void
  onChanged: () => Promise<void>
  onNavigate: (page: Page) => void
  onError: (message: string) => void
}

export default function Servers({
  t,
  state,
  status,
  onConnect,
  onDisconnect,
  onChanged,
  onNavigate,
  onError,
}: Props) {
  const [query, setQuery] = useState('')
  const [filter, setFilter] = useState('all')
  const [pings, setPings] = useState<Record<string, number>>({})
  const [testing, setTesting] = useState(false)
  const [adding, setAdding] = useState(false)
  const [linkText, setLinkText] = useState('')
  const [saving, setSaving] = useState(false)

  const servers = useMemo<ServerEntry[]>(() => {
    const manual = state.manualNodes.map((node) => ({ ...node }))
    const fromSubs = state.subscriptions.flatMap((sub) =>
      sub.nodes.map((node) => ({ ...node, subscriptionName: sub.name })),
    )
    return [...manual, ...fromSubs]
  }, [state])

  const protocols = useMemo(() => {
    const set = new Set(servers.map((node) => node.protocol))
    return ['all', ...Array.from(set)]
  }, [servers])

  const visible = useMemo(() => {
    const needle = query.trim().toLowerCase()
    return servers.filter((node) => {
      if (filter !== 'all' && node.protocol !== filter) return false
      if (!needle) return true
      return (
        node.name.toLowerCase().includes(needle) ||
        node.server.toLowerCase().includes(needle) ||
        node.protocol.toLowerCase().includes(needle)
      )
    })
  }, [servers, query, filter])

  const testAll = useCallback(async () => {
    setTesting(true)
    try {
      const result = await call<Record<string, number>>('PingAll')
      setPings(result)
    } catch (err) {
      onError(String(err))
    } finally {
      setTesting(false)
    }
  }, [onError])

  const pingOne = useCallback(
    async (id: string) => {
      try {
        const delay = await call<number>('PingNode', id)
        setPings((current) => ({ ...current, [id]: delay }))
      } catch {
        setPings((current) => ({ ...current, [id]: 0 }))
      }
    },
    [],
  )

  const submitLinks = useCallback(async () => {
    if (!linkText.trim()) return
    setSaving(true)
    try {
      await call<number>('AddLinks', linkText)
      setLinkText('')
      setAdding(false)
      await onChanged()
    } catch (err) {
      onError(String(err))
    } finally {
      setSaving(false)
    }
  }, [linkText, onChanged, onError])

  const removeNode = useCallback(
    async (id: string) => {
      try {
        await call('RemoveNode', id)
        await onChanged()
      } catch (err) {
        onError(String(err))
      }
    },
    [onChanged, onError],
  )

  return (
    <div className="mx-auto flex w-full max-w-[780px] flex-col gap-5 pt-2">
      <div className="flex items-end justify-between gap-3">
        <div>
          <h1 className="text-[22px] font-semibold tracking-tight text-cream">{t('serversTitle')}</h1>
          <p className="mt-1 text-[12px] text-sand/50">{t('serversSubtitle')}</p>
        </div>
        <div className="flex items-center gap-2">
          <button type="button" className="btn" onClick={testAll} disabled={testing || servers.length === 0}>
            <RefreshIcon size={15} className={testing ? 'animate-spin' : undefined} />
            {testing ? t('testing') : t('testAll')}
          </button>
          <button type="button" className="btn btn-primary" onClick={() => setAdding((v) => !v)}>
            <PlusIcon size={15} />
            {t('addLink')}
          </button>
        </div>
      </div>

      {adding && (
        <div className="glass flex flex-col gap-3 p-4">
          <p className="text-[11.5px] leading-6 text-sand/55">{t('addLinkHint')}</p>
          <textarea
            className="input"
            rows={4}
            placeholder="vless://…"
            value={linkText}
            onChange={(event) => setLinkText(event.target.value)}
          />
          <div className="flex justify-end gap-2">
            <button type="button" className="btn btn-ghost" onClick={() => setAdding(false)}>
              {t('cancel')}
            </button>
            <button
              type="button"
              className="btn btn-primary"
              onClick={submitLinks}
              disabled={saving || !linkText.trim()}
            >
              {t('add')}
            </button>
          </div>
        </div>
      )}

      <div className="flex flex-wrap items-center gap-2">
        <div className="relative min-w-[220px] flex-1">
          <SearchIcon size={15} className="pointer-events-none absolute inset-y-0 start-3 my-auto text-sand/40" />
          <input
            className="input ps-9"
            placeholder={t('search')}
            value={query}
            onChange={(event) => setQuery(event.target.value)}
          />
        </div>
        <div className="flex flex-wrap gap-1.5">
          {protocols.map((protocol) => (
            <button
              key={protocol}
              type="button"
              onClick={() => setFilter(protocol)}
              className="chip"
              style={
                filter === protocol
                  ? { background: 'rgba(201,179,155,0.24)', color: '#FAF6F0', borderColor: 'rgba(201,179,155,0.45)' }
                  : undefined
              }
            >
              {protocol === 'all' ? t('all') : protocolLabels[protocol] ?? protocol}
            </button>
          ))}
        </div>
      </div>

      {visible.length === 0 ? (
        <div className="glass flex flex-col items-center gap-3 px-6 py-14 text-center">
          <LayersIcon size={26} className="text-sand/40" />
          <p className="max-w-sm text-[12.5px] leading-6 text-sand/55">{t('emptyServers')}</p>
          <button type="button" className="btn" onClick={() => onNavigate('subscriptions')}>
            {t('emptyServersCta')}
          </button>
        </div>
      ) : (
        <div className="flex flex-col gap-1.5">
          {visible.map((node) => {
            const active = status.connected && status.nodeId === node.id
            const delay = pings[node.id] ?? 0
            return (
              <div
                key={node.id}
                role="button"
                tabIndex={0}
                className="row-item group"
                data-active={active}
                onClick={() => (active ? onDisconnect() : onConnect(node.id))}
                onKeyDown={(event) => {
                  if (event.key === 'Enter' || event.key === ' ') {
                    event.preventDefault()
                    if (active) onDisconnect()
                    else onConnect(node.id)
                  }
                }}
              >
                <div className="grid h-9 w-9 shrink-0 place-items-center rounded-lg border border-sand/15 bg-sand/8 text-[10px] font-semibold tracking-wide text-sand">
                  {(protocolLabels[node.protocol] ?? node.protocol).slice(0, 3).toUpperCase()}
                </div>

                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-2">
                    <p className="truncate text-[13px] text-cream/90">{node.name}</p>
                    {active && <CheckIcon size={14} className="shrink-0 text-sand" />}
                  </div>
                  <p dir="ltr" className="mt-0.5 truncate text-[11px] text-sand/40">
                    {node.server}:{node.port}
                    {node.subscriptionName ? ` · ${node.subscriptionName}` : ''}
                  </p>
                </div>

                <span className={`min-w-[52px] text-end text-[11.5px] tabular-nums ${latencyTone(delay)}`}>
                  {delay > 0 ? `${delay} ${t('ms')}` : '—'}
                </span>

                <button
                  type="button"
                  className="btn btn-ghost opacity-0 transition-opacity group-hover:opacity-100 focus-visible:opacity-100"
                  onClick={(event) => {
                    event.stopPropagation()
                    void pingOne(node.id)
                  }}
                  aria-label={t('latency')}
                >
                  <RefreshIcon size={14} />
                </button>

                {!node.subscriptionId && (
                  <button
                    type="button"
                    className="btn btn-ghost btn-danger opacity-0 transition-opacity group-hover:opacity-100 focus-visible:opacity-100"
                    onClick={(event) => {
                      event.stopPropagation()
                      void removeNode(node.id)
                    }}
                    aria-label={t('deleteNode')}
                  >
                    <TrashIcon size={14} />
                  </button>
                )}
              </div>
            )
          })}
        </div>
      )}
    </div>
  )
}
