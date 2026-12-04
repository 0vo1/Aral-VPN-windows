import { useCallback, useEffect, useMemo, useState } from 'react'
import { call, onEvent } from './bridge'
import { createTranslator } from './i18n'
import type { State, Status, Theme } from './types'
import { emptyStatus } from './types'
import { BottomNav, type Page } from './components/BottomNav'
import { TitleBar } from './components/TitleBar'
import Home from './pages/Home'
import Configs from './pages/Configs'
import Logs from './pages/Logs'
import SettingsPage from './pages/Settings'
import Stats from './pages/Stats'

export default function App() {
  const [state, setState] = useState<State | null>(null)
  const [status, setStatus] = useState<Status>(emptyStatus)
  const [page, setPage] = useState<Page>('home')
  const [busy, setBusy] = useState(false)
  const [installing, setInstalling] = useState(false)
  const [coreMessage, setCoreMessage] = useState('')
  const [toast, setToast] = useState<{ id: number; text: string } | null>(null)

  const language = state?.settings.language ?? 'fa'
  const theme: Theme = state?.settings.theme ?? 'dark'
  const t = useMemo(() => createTranslator(language), [language])

  const refresh = useCallback(async () => {
    try {
      const [nextState, nextStatus] = await Promise.all([call<State>('GetState'), call<Status>('GetStatus')])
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
      onEvent('notice', (payload) => {
        setToast({ id: Date.now(), text: String(payload) })
      }),
    [],
  )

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
    document.documentElement.dataset.theme = theme
  }, [theme])

  useEffect(() => {
    if (!toast) return
    const timer = window.setTimeout(() => setToast(null), 4200)
    return () => window.clearTimeout(timer)
  }, [toast])

  const showToast = useCallback((text: string) => {
    setToast({ id: Date.now(), text })
  }, [])

  const connect = useCallback(
    async (id?: string) => {
      const target = id || state?.settings.lastNodeId || status.nodeId
      if (!target) {
        if (state?.settings.autoSelect) {
          setBusy(true)
          try {
            await call('ConnectBest')
            await refresh()
          } catch (err) {
            showToast(String(err))
            await refresh()
          } finally {
            setBusy(false)
          }
          return
        }
        setPage('configs')
        showToast(t('emptyConfigs'))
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
    [state, status.nodeId, refresh, showToast, t],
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

  const changeTheme = useCallback(
    async (next: Theme) => {
      if (!state) return
      setState({ ...state, settings: { ...state.settings, theme: next } })
      try {
        await call('SetTheme', next)
        await refresh()
      } catch (err) {
        showToast(String(err))
      }
    },
    [state, refresh, showToast],
  )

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
        <TitleBar theme={theme} appName={t('appName')} onToggleTheme={() => void changeTheme(theme === 'dark' ? 'light' : 'dark')} />
        <main className="fade-in min-h-0 flex-1 overflow-y-auto px-4 pb-28 pt-1" key={page}>
          {page === 'home' && (
            <Home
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
          {page === 'configs' && (
            <Configs
              t={t}
              state={state}
              status={status}
              onConnect={connect}
              onDisconnect={disconnect}
              onChanged={refresh}
              onToast={showToast}
            />
          )}
          {page === 'stats' && <Stats t={t} state={state} status={status} onToast={showToast} />}
          {page === 'logs' && <Logs t={t} />}
          {page === 'settings' && (
            <SettingsPage
              t={t}
              state={state}
              status={status}
              installing={installing}
              coreMessage={coreMessage}
              onChanged={refresh}
              onInstallCore={installCore}
              onTheme={changeTheme}
              onToast={showToast}
            />
          )}
        </main>
        <BottomNav page={page} onNavigate={setPage} connected={status.connected} t={t} />
      </div>

      {toast && (
        <div className="pointer-events-none fixed inset-x-0 bottom-24 z-30 flex justify-center px-6">
          <div className="glass pointer-events-auto max-w-[340px] px-4 py-2.5 text-center text-[12px] leading-6 text-cream/90 shadow-xl">
            {toast.text}
          </div>
        </div>
      )}
    </div>
  )
}
