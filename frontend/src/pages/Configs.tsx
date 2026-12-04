import { useCallback, useMemo, useState } from 'react'
import { call } from '../bridge'
import { AlertIcon, BoltIcon, CheckIcon, ChevronIcon, GaugeIcon, LayersIcon, PlusIcon, RefreshIcon, StarIcon, TrashIcon } from '../components/Icons'
import type { Translate } from '../i18n'
import { protocolLabels } from '../i18n'
import { formatDate, latencyTone } from '../lib/format'
import type { Node, State, Status } from '../types'

type Props = {
  t: Translate
  state: State
  status: Status
  onConnect: (id?: string) => void
  onDisconnect: () => void
  onChanged: () => Promise<void>
  onToast: (message: string) => void
}

type Sheet = 'closed' | 'menu' | 'sub' | 'config'

export default function Configs({ t, state, status, onConnect, onDisconnect, onChanged, onToast }: Props) {
  const [expanded, setExpanded] = useState<Record<string, boolean>>({})
  const [pings, setPings] = useState<Record<string, Record<string, number>>>({})
  const [busy, setBusy] = useState<Record<string, 'update' | 'ping' | undefined>>({})
  const [confirming, setConfirming] = useState<string | null>(null)
  const [sheet, setSheet] = useState<Sheet>('closed')
  const [name, setName] = useState('')
  const [url, setUrl] = useState('')
  const [links, setLinks] = useState('')
  const [saving, setSaving] = useState(false)

  const subscriptions = useMemo(() => {
    const list = [...state.subscriptions]
    list.sort((a, b) => {
      if (Boolean(a.public) !== Boolean(b.public)) return a.public ? -1 : 1
      return a.name.localeCompare(b.name, 'fa', { numeric: true })
    })
    return list
  }, [state.subscriptions])

  const toggle = (id: string) => setExpanded((current) => ({ ...current, [id]: !current[id] }))

  const updateSub = useCallback(
    async (id: string) => {
      setBusy((current) => ({ ...current, [id]: 'update' }))
      try {
        const count = await call<number>('RefreshSubscription', id)
        await onChanged()
        onToast(`${t('updated')} · ${count} ${t('subCount')}`)
      } catch (err) {
        onToast(String(err))
        await onChanged()
      } finally {
        setBusy((current) => ({ ...current, [id]: undefined }))
      }
    },
    [onChanged, onToast, t],
  )

  const pingSub = useCallback(
    async (id: string) => {
      setBusy((current) => ({ ...current, [id]: 'ping' }))
      try {
        const result = await call<Record<string, number>>('PingSubscription', id)
        setPings((current) => ({ ...current, [id]: result }))
        setExpanded((current) => ({ ...current, [id]: true }))
      } catch (err) {
        onToast(String(err))
      } finally {
        setBusy((current) => ({ ...current, [id]: undefined }))
      }
    },
    [onToast],
  )

  const pingManual = useCallback(async () => {
    setBusy((current) => ({ ...current, manual: 'ping' }))
    try {
      const result = await call<Record<string, number>>('PingAll')
      const ids = new Set(state.manualNodes.map((node) => node.id))
      const filtered: Record<string, number> = {}
      for (const [id, delay] of Object.entries(result)) {
        if (ids.has(id)) filtered[id] = delay
      }
      setPings((current) => ({ ...current, manual: filtered }))
      setExpanded((current) => ({ ...current, manual: true }))
    } catch (err) {
      onToast(String(err))
    } finally {
      setBusy((current) => ({ ...current, manual: undefined }))
    }
  }, [state.manualNodes, onToast])

  const connectBest = useCallback(async () => {
    setBusy((current) => ({ ...current, best: 'ping' }))
    try {
      const node = await call<Node>('ConnectBest')
      await onChanged()
      onToast(`${t('statusConnected')} · ${node.name}`)
    } catch (err) {
      onToast(String(err))
    } finally {
      setBusy((current) => ({ ...current, best: undefined }))
    }
  }, [onChanged, onToast, t])

  const toggleFavorite = useCallback(
    async (id: string, favorite: boolean) => {
      try {
        await call('SetFavorite', id, favorite)
        await onChanged()
      } catch (err) {
        onToast(String(err))
      }
    },
    [onChanged, onToast],
  )

  const removeSub = useCallback(
    async (id: string) => {
      try {
        await call('RemoveSubscription', id)
        await onChanged()
        onToast(t('deleted'))
      } catch (err) {
        onToast(String(err))
      } finally {
        setConfirming(null)
      }
    },
    [onChanged, onToast, t],
  )

  const removeNode = useCallback(
    async (id: string) => {
      try {
        await call('RemoveNode', id)
        await onChanged()
      } catch (err) {
        onToast(String(err))
      }
    },
    [onChanged, onToast],
  )

  const addSub = useCallback(async () => {
    if (!url.trim()) return
    setSaving(true)
    try {
      await call('AddSubscription', name.trim(), url.trim())
      setName('')
      setUrl('')
      setSheet('closed')
      await onChanged()
      onToast(t('added'))
    } catch (err) {
      onToast(String(err))
    } finally {
      setSaving(false)
    }
  }, [name, url, onChanged, onToast, t])

  const addLinks = useCallback(async () => {
    if (!links.trim()) return
    setSaving(true)
    try {
      const added = await call<number>('AddLinks', links)
      setLinks('')
      setSheet('closed')
      await onChanged()
      onToast(`${t('added')} · ${added}`)
    } catch (err) {
      onToast(String(err))
    } finally {
      setSaving(false)
    }
  }, [links, onChanged, onToast, t])

  const health = state.health ?? {}
  const favorites = useMemo(() => new Set(state.favorites ?? []), [state.favorites])
  const lastTested = useMemo(() => {
    const stamps = Object.values(health)
      .map((entry) => entry.checkedAt)
      .filter((value) => value > 0)
    if (stamps.length === 0) return ''
    const latest = new Date(Math.max(...stamps) * 1000).toISOString()
    return `${t('lastTested')} · ${formatDate(latest, state.settings.language)}`
  }, [health, state.settings.language, t])

  const renderNodes = (key: string, nodes: Node[]) => {
    const delays = pings[key] ?? {}
    const delayOf = (id: string) =>
      Object.prototype.hasOwnProperty.call(delays, id) ? delays[id] : health[id]?.delay ?? -1
    const tested = (id: string) => Object.prototype.hasOwnProperty.call(delays, id) || Boolean(health[id])

    const sorted = [...nodes].sort((a, b) => {
      const favA = favorites.has(a.id) ? 0 : 1
      const favB = favorites.has(b.id) ? 0 : 1
      if (favA !== favB) return favA - favB
      const delayA = delayOf(a.id)
      const delayB = delayOf(b.id)
      const reachableA = delayA > 0 ? 0 : 1
      const reachableB = delayB > 0 ? 0 : 1
      if (reachableA !== reachableB) return reachableA - reachableB
      if (delayA > 0 && delayB > 0 && delayA !== delayB) return delayA - delayB
      return a.name.localeCompare(b.name, 'fa', { numeric: true })
    })
    if (sorted.length === 0) {
      return <p className="cfg-empty">{t('emptySubs')}</p>
    }
    return (
      <div className="cfg-nodes">
        {sorted.map((node) => {
          const active = status.connected && status.nodeId === node.id
          const hasPing = tested(node.id)
          const delay = delayOf(node.id)
          const dead = hasPing && delay <= 0
          const favorite = favorites.has(node.id)
          return (
            <div key={node.id} className="cfg-node" data-active={active} data-dead={dead}>
              <button
                type="button"
                className="node-fav"
                data-on={favorite}
                onClick={() => void toggleFavorite(node.id, !favorite)}
                aria-label={t('favorite')}
                aria-pressed={favorite}
              >
                <StarIcon size={13} filled={favorite} />
              </button>
              <button
                type="button"
                className="cfg-node-main"
                onClick={() => (active ? onDisconnect() : onConnect(node.id))}
              >
                <span className="cfg-node-tag">{(protocolLabels[node.protocol] ?? node.protocol).slice(0, 4)}</span>
                <span className="min-w-0 flex-1">
                  <span className="cfg-node-name">
                    {node.name}
                    {active && <CheckIcon size={12} className="text-sand" />}
                  </span>
                  <span className="cfg-node-host host-text">
                    {node.server}:{node.port}
                  </span>
                </span>
                <span className={`cfg-node-delay ${hasPing ? latencyTone(delay) : 'text-sand/35'}`}>
                  {hasPing ? (dead ? t('noResponse') : `${delay} ${t('ms')}`) : '—'}
                </span>
                {dead && <span className="dead-mark" aria-hidden />}
              </button>
              {!node.subscriptionId && (
                <button type="button" className="node-del" onClick={() => void removeNode(node.id)} aria-label={t('deleteNode')}>
                  <TrashIcon size={13} />
                </button>
              )}
            </div>
          )
        })}
      </div>
    )
  }

  return (
    <div className="mx-auto flex w-full flex-col gap-3 pt-1">
      <div className="flex items-end justify-between px-1">
        <div>
          <h1 className="text-[19px] font-semibold tracking-tight text-cream">{t('configsTitle')}</h1>
          <p className="mt-0.5 text-[11px] text-sand/55">{t('configsSubtitle')}</p>
        </div>
        <span className="chip">{state.subscriptions.reduce((sum, sub) => sum + sub.nodes.length, 0) + state.manualNodes.length}</span>
      </div>

      <div className="glass auto-strip">
        <span className="auto-icon">
          <BoltIcon size={16} />
        </span>
        <div className="min-w-0 flex-1">
          <p className="text-[12.5px] text-cream/90">{t('autoBest')}</p>
          <p className="mt-0.5 truncate text-[10.5px] text-sand/45">{lastTested || t('autoBestHint')}</p>
        </div>
        <button type="button" className="btn btn-primary" onClick={() => void connectBest()} disabled={busy.best === 'ping'}>
          {busy.best === 'ping' ? t('pinging') : t('connect')}
        </button>
      </div>

      {subscriptions.map((sub) => {
        const isBusy = busy[sub.id]
        const open = Boolean(expanded[sub.id])
        return (
          <section key={sub.id} className="glass cfg-card" data-open={open}>
            <div className="flex items-start gap-2.5">
              <span className="cfg-icon">
                <LayersIcon size={16} />
              </span>
              <div className="min-w-0 flex-1">
                <div className="flex items-center gap-2">
                  <p className="truncate text-[13px] font-medium text-cream/90">{sub.name}</p>
                  {sub.public && <span className="chip chip-accent">{t('publicBadge')}</span>}
                </div>
                <p className="mt-0.5 truncate text-[10.5px] text-sand/45">
                  {sub.nodes.length} {t('subCount')} · {t('subUpdatedAt')} {formatDate(sub.updatedAt, state.settings.language)}
                </p>
              </div>
            </div>

            {sub.error && (
              <p className="mt-2 flex items-start gap-1.5 text-[11px] leading-5 text-[#e0a48f]">
                <AlertIcon size={13} className="mt-0.5 shrink-0" />
                <span className="min-w-0 break-words">{sub.error}</span>
              </p>
            )}

            <div className="cfg-actions">
              <button type="button" className="cfg-action" onClick={() => void updateSub(sub.id)} disabled={isBusy === 'update'}>
                <RefreshIcon size={15} className={isBusy === 'update' ? 'animate-spin' : undefined} />
                <span>{t('subRefresh')}</span>
              </button>
              <button type="button" className="cfg-action" onClick={() => void pingSub(sub.id)} disabled={isBusy === 'ping'}>
                <GaugeIcon size={15} className={isBusy === 'ping' ? 'animate-pulse-soft' : undefined} />
                <span>{t('subPing')}</span>
              </button>
              {sub.public ? (
                <span className="cfg-action" data-disabled="true">
                  <TrashIcon size={15} />
                  <span>{t('subDelete')}</span>
                </span>
              ) : confirming === sub.id ? (
                <button type="button" className="cfg-action danger" onClick={() => void removeSub(sub.id)}>
                  <TrashIcon size={15} />
                  <span>{t('subDeleteConfirm')}</span>
                </button>
              ) : (
                <button type="button" className="cfg-action" onClick={() => setConfirming(sub.id)}>
                  <TrashIcon size={15} />
                  <span>{t('subDelete')}</span>
                </button>
              )}
              <button type="button" className="cfg-action" data-open={open} onClick={() => toggle(sub.id)}>
                <ChevronIcon size={15} className="cfg-chevron" />
                <span>{t('subConfigs')}</span>
              </button>
            </div>

            <div className="cfg-panel" data-open={open}>
              <div className="cfg-panel-inner">{open && renderNodes(sub.id, sub.nodes)}</div>
            </div>
          </section>
        )
      })}

      {state.manualNodes.length > 0 && (
        <section className="glass cfg-card" data-open={Boolean(expanded.manual)}>
          <div className="flex items-start gap-2.5">
            <span className="cfg-icon">
              <PlusIcon size={16} />
            </span>
            <div className="min-w-0 flex-1">
              <p className="truncate text-[13px] font-medium text-cream/90">{t('manualTitle')}</p>
              <p className="mt-0.5 text-[10.5px] text-sand/45">
                {state.manualNodes.length} {t('subCount')}
              </p>
            </div>
          </div>
          <div className="cfg-actions">
            <button type="button" className="cfg-action" onClick={() => void pingManual()} disabled={busy.manual === 'ping'}>
              <GaugeIcon size={15} className={busy.manual === 'ping' ? 'animate-pulse-soft' : undefined} />
              <span>{t('subPing')}</span>
            </button>
            <button type="button" className="cfg-action" data-open={Boolean(expanded.manual)} onClick={() => toggle('manual')}>
              <ChevronIcon size={15} className="cfg-chevron" />
              <span>{t('subConfigs')}</span>
            </button>
          </div>
          <div className="cfg-panel" data-open={Boolean(expanded.manual)}>
            <div className="cfg-panel-inner">{expanded.manual && renderNodes('manual', state.manualNodes)}</div>
          </div>
        </section>
      )}

      {subscriptions.length === 0 && state.manualNodes.length === 0 && (
        <div className="glass flex flex-col items-center gap-2 px-5 py-10 text-center">
          <LayersIcon size={24} className="text-sand/40" />
          <p className="text-[12px] leading-6 text-sand/60">{t('emptyConfigs')}</p>
        </div>
      )}

      <button type="button" className="add-tile" onClick={() => setSheet('menu')}>
        <PlusIcon size={17} />
        <span>{t('addAction')}</span>
      </button>

      {sheet !== 'closed' && (
        <div className="sheet-overlay" onClick={() => setSheet('closed')}>
          <div className="sheet" onClick={(event) => event.stopPropagation()}>
            <div className="sheet-grip" aria-hidden />
            {sheet === 'menu' && (
              <>
                <h2 className="sheet-title">{t('addSheetTitle')}</h2>
                <button type="button" className="sheet-option" onClick={() => setSheet('sub')}>
                  <span className="sheet-option-icon">
                    <LayersIcon size={17} />
                  </span>
                  <span>
                    <span className="block text-[13px] text-cream/90">{t('addSub')}</span>
                    <span className="block text-[10.5px] text-sand/45">{t('addSubHint')}</span>
                  </span>
                </button>
                <button type="button" className="sheet-option" onClick={() => setSheet('config')}>
                  <span className="sheet-option-icon">
                    <PlusIcon size={17} />
                  </span>
                  <span>
                    <span className="block text-[13px] text-cream/90">{t('addConfig')}</span>
                    <span className="block text-[10.5px] text-sand/45">{t('addConfigHint')}</span>
                  </span>
                </button>
              </>
            )}
            {sheet === 'sub' && (
              <>
                <h2 className="sheet-title">{t('addSub')}</h2>
                <input className="input" placeholder={t('subName')} value={name} onChange={(event) => setName(event.target.value)} />
                <input
                  className="input"
                  dir="ltr"
                  placeholder={t('subUrl')}
                  value={url}
                  onChange={(event) => setUrl(event.target.value)}
                  onKeyDown={(event) => {
                    if (event.key === 'Enter') void addSub()
                  }}
                />
                <div className="flex gap-2">
                  <button type="button" className="btn btn-ghost flex-1" onClick={() => setSheet('menu')}>
                    {t('cancel')}
                  </button>
                  <button type="button" className="btn btn-primary flex-1" onClick={() => void addSub()} disabled={saving || !url.trim()}>
                    {t('subAdd')}
                  </button>
                </div>
              </>
            )}
            {sheet === 'config' && (
              <>
                <h2 className="sheet-title">{t('addConfig')}</h2>
                <textarea
                  className="input"
                  rows={5}
                  dir="ltr"
                  placeholder="vless://…"
                  value={links}
                  onChange={(event) => setLinks(event.target.value)}
                />
                <div className="flex gap-2">
                  <button type="button" className="btn btn-ghost flex-1" onClick={() => setSheet('menu')}>
                    {t('cancel')}
                  </button>
                  <button type="button" className="btn btn-primary flex-1" onClick={() => void addLinks()} disabled={saving || !links.trim()}>
                    {t('add')}
                  </button>
                </div>
              </>
            )}
          </div>
        </div>
      )}
    </div>
  )
}
