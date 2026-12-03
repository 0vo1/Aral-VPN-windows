import { useCallback, useEffect, useMemo, useState } from 'react'
import { call, onEvent } from './bridge'
import { createTranslator } from './i18n'
import type { State, Status } from './types'
import { emptyStatus } from './types'
import { Sidebar, type Page } from './components/Sidebar'
import { TitleBar } from './components/TitleBar'
import Dashboard from './pages/Dashboard'
import Servers from './pages/Servers'
import SubscriptionsPage from './pages/Subscriptions'
import SettingsPage from './pages/Settings'

export default function App() {
  const [state, setState] = useState<State | null>(null)
  const [status, setStatus] = useState<Status>(emptyStatus)
  const [page, setPage] = useState<Page>('home')
  const [busy, setBusy] = useState(false)
  const [installing, setInstalling] = useState(false)
  const [coreMessage, setCoreMessage] = useState('')
  const [toast, setToast] = useState<{ id: number; text: string } | null>(null)

  const language = state?.settings.language ?? 'fa'
  const t = useMemo(() => createTranslator(language), [language])

  const refresh = useCallback(async () => {
    try {
      const [nextState, nextStatus] = await Promise.all([
        call<State>('GetState'),
        call<Status>('GetStatus'),
      ])
      setState(nextState)
      setStatus(nextStatus)
    } catch (err) {
      setToast({ id: Date.now(), text: String(err) })
    }
  }, [])

  useEffect(() => {
    void refresh()
  }, [refresh])

  useEffect(() => onEvent('status', (payload) => setStatus(payload as Status)), [])

  useEffect(
    () =>
      onEvent('core-progress', (payload) => {
        setCoreMessage(String(payload))
      }),
    [],
  )

  useEffect(() => {
    document.documentElement.dir = language === 'fa' ? 'rtl' : 'ltr'
    document.documentElement.lang = language
  }, [language])

  useEffect(() => {
    if (!toast) return
    const timer = window.setTimeout(() => setToast(null), 5200)
    return () => window.clearTimeout(timer)
  }, [toast])

  const showToast = useCallback((text: string) => {
    setToast({ id: Date.now(), text })
  }, [])

  const connect = useCallback(
    async (id?: string) => {
      const target = id || state?.settings.lastNodeId || status.nodeId
      if (!target) {
        setPage('servers')
        return
      }
      setBusy(true)
      try {
        await call('Connect', target)
        await refresh()
      } catch (err) {
        showToast(String(err))
        await refresh()
      } finally {
        setBusy(false)
      }
    },
    [state, status.nodeId, refresh, showToast],
  )

  const disconnect = useCallback(async () => {
    setBusy(true)
    try {
      await call('Disconnect')
      await refresh()
    } catch (err) {
      showToast(String(err))
    } finally {
      setBusy(false)
    }
  }, [refresh, showToast])

  const installCore = useCallback(async () => {
    setInstalling(true)
    setCoreMessage('')
    try {
      await call('InstallCore')
      await refresh()
      showToast(t('installed'))
    } catch (err) {
      showToast(String(err))
    } finally {
      setInstalling(false)
      setCoreMessage('')
    }
  }, [refresh, showToast, t])

  if (!state) {
    return (
      <div className="h-screen w-screen">
        <div className="app-bg" />
        <div className="flex h-full items-center justify-center text-sm text-sand/50">…</div>
      </div>
    )
  }

  return (
    <div className="h-screen w-screen overflow-hidden">
      <div className="app-bg" />
      <div className="flex h-full flex-col">
        <TitleBar />
        <div className="flex min-h-0 flex-1">
          <Sidebar page={page} onNavigate={setPage} connected={status.connected} t={t} />
          <main className="fade-in min-w-0 flex-1 overflow-y-auto px-2 pb-8 pe-6 pt-1" key={page}>
            {page === 'home' && (
              <Dashboard
                t={t}
                state={state}
                status={status}
                busy={busy}
                installing={installing}
                coreMessage={coreMessage}
                onConnect={connect}
                onDisconnect={disconnect}
                onNavigate={setPage}
                onInstallCore={installCore}
              />
            )}
            {page === 'servers' && (
              <Servers
                t={t}
                state={state}
                status={status}
                onConnect={connect}
                onDisconnect={disconnect}
                onChanged={refresh}
                onNavigate={setPage}
                onError={showToast}
              />
            )}
            {page === 'subscriptions' && (
              <SubscriptionsPage
                t={t}
                state={state}
                onChanged={refresh}
                onError={showToast}
                onNavigate={setPage}
              />
            )}
            {page === 'settings' && (
              <SettingsPage
                t={t}
                state={state}
                status={status}
                installing={installing}
                coreMessage={coreMessage}
                onChanged={refresh}
                onInstallCore={installCore}
                onError={showToast}
              />
            )}
          </main>
        </div>
      </div>

      {toast && (
        <div className="pointer-events-none fixed inset-x-0 bottom-6 flex justify-center px-6">
          <div className="glass pointer-events-auto max-w-lg px-4 py-3 text-[12.5px] leading-6 text-cream/90 shadow-xl">
            {toast.text}
          </div>
        </div>
      )}
    </div>
  )
}
