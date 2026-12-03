import { useCallback, useState } from 'react'
import { call } from '../bridge'
import type { Page } from '../components/Sidebar'
import { LayersIcon, PlusIcon, RefreshIcon, TrashIcon } from '../components/Icons'
import type { Translate } from '../i18n'
import { formatDate } from '../lib/format'
import type { State } from '../types'

type Props = {
  t: Translate
  state: State
  onChanged: () => Promise<void>
  onError: (message: string) => void
  onNavigate: (page: Page) => void
}

export default function SubscriptionsPage({ t, state, onChanged, onError, onNavigate }: Props) {
  const [name, setName] = useState('')
  const [url, setUrl] = useState('')
  const [busy, setBusy] = useState(false)
  const [refreshing, setRefreshing] = useState<string | null>(null)

  const add = useCallback(async () => {
    if (!url.trim()) return
    setBusy(true)
    try {
      await call('AddSubscription', name.trim(), url.trim())
      setName('')
      setUrl('')
      await onChanged()
    } catch (err) {
      onError(String(err))
    } finally {
      setBusy(false)
    }
  }, [name, url, onChanged, onError])

  const refreshOne = useCallback(
    async (id: string) => {
      setRefreshing(id)
      try {
        await call('RefreshSubscription', id)
        await onChanged()
      } catch (err) {
        onError(String(err))
        await onChanged()
      } finally {
        setRefreshing(null)
      }
    },
    [onChanged, onError],
  )

  const remove = useCallback(
    async (id: string) => {
      try {
        await call('RemoveSubscription', id)
        await onChanged()
      } catch (err) {
        onError(String(err))
      }
    },
    [onChanged, onError],
  )

  return (
    <div className="mx-auto flex w-full max-w-[780px] flex-col gap-5 pt-2">
      <div>
        <h1 className="text-[22px] font-semibold tracking-tight text-cream">{t('subsTitle')}</h1>
        <p className="mt-1 text-[12px] text-sand/50">{t('subsSubtitle')}</p>
      </div>

      <section className="glass flex flex-col gap-3 p-5">
        <div className="grid gap-3 sm:grid-cols-2">
          <input
            className="input"
            placeholder={t('subName')}
            value={name}
            onChange={(event) => setName(event.target.value)}
          />
          <input
            className="input"
            dir="ltr"
            placeholder={t('subUrl')}
            value={url}
            onChange={(event) => setUrl(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === 'Enter') void add()
            }}
          />
        </div>
        <div className="flex justify-end">
          <button type="button" className="btn btn-primary" onClick={add} disabled={busy || !url.trim()}>
            <PlusIcon size={15} />
            {t('subAdd')}
          </button>
        </div>
      </section>

      {state.subscriptions.length === 0 ? (
        <div className="glass flex flex-col items-center gap-3 px-6 py-14 text-center">
          <LayersIcon size={26} className="text-sand/40" />
          <p className="text-[12.5px] text-sand/55">{t('emptySubs')}</p>
          <button type="button" className="btn" onClick={() => onNavigate('servers')}>
            {t('navServers')}
          </button>
        </div>
      ) : (
        <div className="flex flex-col gap-3">
          {state.subscriptions.map((sub) => (
            <div key={sub.id} className="glass flex flex-col gap-3 px-5 py-4">
              <div className="flex items-start gap-3">
                <div className="grid h-9 w-9 shrink-0 place-items-center rounded-lg border border-sand/15 bg-sand/8 text-sand">
                  <LayersIcon size={16} />
                </div>
                <div className="min-w-0 flex-1">
                  <p className="truncate text-[13px] text-cream/90">{sub.name}</p>
                  <p dir="ltr" className="mt-0.5 truncate text-[11px] text-sand/40">
                    {sub.url}
                  </p>
                </div>
                <span className="chip shrink-0">
                  {sub.nodes.length} {t('subNodes')}
                </span>
              </div>

              {sub.error && <p className="text-[11.5px] leading-6 text-[#e6b9a8]">{sub.error}</p>}

              <div className="flex items-center justify-between gap-2">
                <p className="text-[11px] text-sand/35">
                  {t('subUpdated')}: {formatDate(sub.updatedAt, state.settings.language)}
                </p>
                <div className="flex items-center gap-1">
                  <button
                    type="button"
                    className="btn btn-ghost"
                    onClick={() => void refreshOne(sub.id)}
                    disabled={refreshing === sub.id}
                  >
                    <RefreshIcon size={14} className={refreshing === sub.id ? 'animate-spin' : undefined} />
                    {t('subRefresh')}
                  </button>
                  <button type="button" className="btn btn-ghost btn-danger" onClick={() => void remove(sub.id)}>
                    <TrashIcon size={14} />
                    {t('subDelete')}
                  </button>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
