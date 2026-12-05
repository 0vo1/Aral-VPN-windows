import { useEffect, useState, type ReactNode } from 'react'
import { call } from '../bridge'
import {
  BoltIcon,
  CheckIcon,
  CloseIcon,
  CopyIcon,
  DownloadFolderIcon,
  DownloadIcon,
  FolderIcon,
  GlobeIcon,
  GaugeIcon,
  LockIcon,
  MoonIcon,
  RefreshIcon,
  SunIcon,
} from '../components/Icons'
import type { Translate } from '../i18n'
import type { AppInfo, Diagnostics, ProxyMode, ProxyScope, RoutingMode, Settings, State, Status, Theme, UpdateInfo } from '../types'

type Props = {
  t: Translate
  state: State
  status: Status
  installing: boolean
  coreMessage: string
  onChanged: () => Promise<void>
  onInstallCore: () => void
  onTheme: (theme: Theme) => Promise<void>
  onToast: (message: string) => void
}

export default function SettingsPage({
  t,
  state,
  status,
  installing,
  coreMessage,
  onChanged,
  onInstallCore,
  onTheme,
  onToast,
}: Props) {
  const [draft, setDraft] = useState<Settings>(state.settings)
  const [saving, setSaving] = useState(false)
  const [savedAt, setSavedAt] = useState(false)
  const [diagnostics, setDiagnostics] = useState<Diagnostics | null>(null)
  const [diagnosing, setDiagnosing] = useState(false)
  const [update, setUpdate] = useState<UpdateInfo | null>(null)
  const [checkingUpdate, setCheckingUpdate] = useState(false)
  const [running, setRunning] = useState<AppInfo[]>([])
  const [loadingApps, setLoadingApps] = useState(false)

  useEffect(() => {
    setDraft(state.settings)
  }, [state.settings])

  useEffect(() => {
    if (!savedAt) return
    const timer = window.setTimeout(() => setSavedAt(false), 2200)
    return () => window.clearTimeout(timer)
  }, [savedAt])

  const patch = (changes: Partial<Settings>) => setDraft((current) => ({ ...current, ...changes }))

  // Reading the open programs is only useful once the user asked for it.
  useEffect(() => {
    if (draft.proxyScope !== 'apps' || running.length > 0) return
    let cancelled = false
    setLoadingApps(true)
    void call<AppInfo[]>('RunningApps')
      .then((list) => {
        if (!cancelled) setRunning(list)
      })
      .catch(() => {})
      .finally(() => {
        // The list arriving re-runs the effect, so this flag must always be
        // cleared even when the request was superseded.
        setLoadingApps(false)
      })
    return () => {
      cancelled = true
    }
  }, [draft.proxyScope, running.length])

  const setScope = (scope: ProxyScope) => {
    // Only the full tunnel can tell programs apart, so picking apps switches
    // the connection mode with it instead of leaving a setting that cannot work.
    if (scope === 'apps') {
      patch({ proxyScope: scope, proxyMode: 'tun', routingMode: 'rule' })
      return
    }
    patch({ proxyScope: scope })
  }

  const addApp = (raw: string) => {
    const name = raw.trim()
    if (!name) return
    setDraft((current) =>
      current.proxyApps.some((item) => item.toLowerCase() === name.toLowerCase())
        ? current
        : { ...current, proxyApps: [...current.proxyApps, name] },
    )
  }

  const removeApp = (name: string) =>
    setDraft((current) => ({ ...current, proxyApps: current.proxyApps.filter((item) => item !== name) }))

  const pickApps = async () => {
    try {
      const picked = await call<AppInfo[]>('PickApps')
      picked.forEach((app) => addApp(app.name))
    } catch (err) {
      onToast(String(err))
    }
  }

  const save = async () => {
    setSaving(true)
    try {
      await call('SaveSettings', draft)
      await onChanged()
      setSavedAt(true)
    } catch (err) {
      onToast(String(err))
    } finally {
      setSaving(false)
    }
  }

  const openDataDir = async () => {
    try {
      await call('OpenDataDir')
    } catch (err) {
      onToast(String(err))
    }
  }

  const restartElevated = async () => {
    try {
      await call('RestartElevated')
    } catch (err) {
      onToast(String(err))
    }
  }

  const runDiagnostics = async () => {
    setDiagnosing(true)
    try {
      const result = await call<Diagnostics>('RunDiagnostics')
      setDiagnostics(result)
    } catch (err) {
      onToast(String(err))
    } finally {
      setDiagnosing(false)
    }
  }

  const copyReport = async () => {
    if (!diagnostics) return
    try {
      await copyText(diagnostics.report)
      onToast(t('copied'))
    } catch (err) {
      onToast(String(err))
    }
  }

  const saveReport = async () => {
    try {
      await call<string>('SaveDiagnostics')
      onToast(t('savedReport'))
    } catch (err) {
      onToast(String(err))
    }
  }

  const checkUpdates = async () => {
    setCheckingUpdate(true)
    try {
      const info = await call<UpdateInfo>('CheckForUpdates')
      setUpdate(info)
      onToast(info.available ? `${t('updateAvailable')} · ${info.latest}` : t('upToDate'))
    } catch (err) {
      setUpdate(null)
      onToast(String(err))
    } finally {
      setCheckingUpdate(false)
    }
  }

  const diagLabels: Record<string, string> = {
    internet: t('diagInternet'),
    dns: t('diagDns'),
    server: t('diagServer'),
    core: t('diagCore'),
    mode: t('diagMode'),
    killswitch: t('diagKillswitch'),
    permissions: t('diagPermissions'),
  }

  return (
    <div className="mx-auto flex w-full flex-col gap-3 pt-1">
      <div className="px-1">
        <h1 className="text-[19px] font-semibold tracking-tight text-cream">{t('settingsTitle')}</h1>
        <p className="mt-0.5 text-[11px] text-sand/55">{t('settingsSubtitle')}</p>
      </div>

      <section className="glass flex flex-col gap-4 px-4 py-4">
        <SectionTitle title={t('sectionConnection')} icon={<BoltIcon size={14} />} />

        <Field label={t('proxyMode')} hint={draft.proxyMode === 'tun' ? t('proxyModeTunHint') : undefined}>
          <div className="segmented">
            {(
              [
                { value: 'system', label: t('proxyModeSystem') },
                { value: 'tun', label: t('proxyModeTun') },
              ] as { value: ProxyMode; label: string }[]
            ).map((option) => (
              <button
                key={option.value}
                type="button"
                data-active={draft.proxyMode === option.value}
                onClick={() =>
                  option.value === 'system'
                    ? patch({ proxyMode: 'system', proxyScope: 'all' })
                    : patch({ proxyMode: 'tun' })
                }
              >
                {option.label}
              </button>
            ))}
          </div>
        </Field>

        <Field label={t('routing')} hint={draft.proxyScope === 'apps' ? t('appsRoutingNote') : undefined}>
          <div className="segmented">
            {(
              [
                { value: 'rule', label: t('routingRule') },
                { value: 'global', label: t('routingGlobal') },
                { value: 'direct', label: t('routingDirect') },
              ] as { value: RoutingMode; label: string }[]
            ).map((option) => (
              <button
                key={option.value}
                type="button"
                data-active={draft.routingMode === option.value}
                disabled={draft.proxyScope === 'apps'}
                onClick={() => patch({ routingMode: option.value })}
              >
                {option.label}
              </button>
            ))}
          </div>
        </Field>

        <Field label={t('localPort')}>
          <input
            type="number"
            min={1024}
            max={65535}
            className="input max-w-[110px] tabular-nums"
            dir="ltr"
            value={draft.mixedPort}
            onChange={(event) => patch({ mixedPort: Number(event.target.value) || 0 })}
          />
        </Field>
      </section>

      <section className="glass flex flex-col gap-3 px-4 py-4">
        <SectionTitle title={t('sectionScope')} icon={<GlobeIcon size={14} />} />

        <Field label={t('proxyScope')} hint={draft.proxyScope === 'apps' ? t('proxyScopeAppsHint') : t('proxyScopeAllHint')}>
          <div className="segmented">
            <button type="button" data-active={draft.proxyScope === 'all'} onClick={() => setScope('all')}>
              {t('proxyScopeAll')}
            </button>
            <button type="button" data-active={draft.proxyScope === 'apps'} onClick={() => setScope('apps')}>
              {t('proxyScopeApps')}
            </button>
          </div>
        </Field>

        {draft.proxyScope === 'apps' && (
          <div className="flex flex-col gap-2">
            <div className="flex items-center justify-between gap-2">
              <span className="text-[11px] text-sand/55">{t('appsSelected')}</span>
              <span className="text-[10.5px] tabular-nums text-sand/40">
                {draft.proxyApps.length} {t('appsUnit')}
              </span>
            </div>

            <div className="app-list">
              {draft.proxyApps.length === 0 && <p className="app-empty">{t('appsEmpty')}</p>}
              {draft.proxyApps.map((name) => (
                <div key={name} className="app-row">
                  <span className="app-dot" aria-hidden />
                  <span dir="ltr" className="min-w-0 flex-1 truncate text-[11.5px] text-cream/80">
                    {name}
                  </span>
                  <button type="button" className="app-drop" onClick={() => removeApp(name)} aria-label={t('appsRemove')}>
                    <CloseIcon size={12} />
                  </button>
                </div>
              ))}
            </div>

            <div className="flex flex-col gap-2">
              <select
                className="input"
                value=""
                onChange={(event) => addApp(event.target.value)}
                disabled={loadingApps || running.length === 0}
              >
                <option value="">{loadingApps ? t('appsLoading') : t('appsAddRunning')}</option>
                {running
                  .filter((app) => !draft.proxyApps.some((item) => item.toLowerCase() === app.name.toLowerCase()))
                  .map((app) => (
                    <option key={app.name} value={app.name}>
                      {app.name}
                    </option>
                  ))}
              </select>
              <button type="button" className="btn w-full justify-center" onClick={() => void pickApps()}>
                <FolderIcon size={13} />
                {t('appsPick')}
              </button>
            </div>

            {running.length === 0 && !loadingApps && <p className="text-[10.5px] text-sand/40">{t('appsRunningEmpty')}</p>}
            {!status.isAdmin && <p className="text-[10.5px] text-[#db9a83]">{t('appsNeedAdmin')}</p>}
          </div>
        )}
      </section>

      <section className="glass flex flex-col gap-3 px-4 py-4">
        <SectionTitle title={t('sectionSafety')} icon={<LockIcon size={14} />} />
        <ToggleRow label={t('killSwitch')} checked={draft.killSwitch} onChange={(value) => patch({ killSwitch: value })} />
        <p className="text-[10.5px] leading-5 text-sand/45">{t('killSwitchHint')}</p>
        {draft.proxyScope === 'apps' && <p className="text-[10.5px] leading-5 text-sand/45">{t('killSwitchAppsHint')}</p>}
        <div className="flex items-center justify-between gap-2 rounded-xl bg-[var(--surface-soft)] px-3 py-2">
          <span className="flex items-center gap-1 text-[11px] text-cream/70">
            {status.killSwitchArmed && <CheckIcon size={12} />}
            {status.killSwitchArmed ? t('killSwitchArmed') : t('killSwitchOff')}
          </span>
          {!status.isAdmin && <span className="text-[10.5px] text-sand/50">{t('killSwitchNeedsAdmin')}</span>}
        </div>
        {!status.isAdmin && (
          <button type="button" className="btn" onClick={() => void restartElevated()}>
            <LockIcon size={13} />
            {t('restartElevated')}
          </button>
        )}
      </section>

      <section className="glass flex flex-col gap-3 px-4 py-4">
        <SectionTitle title={t('sectionBackground')} icon={<DownloadIcon size={14} />} />
        <ToggleRow label={t('autoStart')} checked={draft.autoStart} onChange={(value) => patch({ autoStart: value })} />
        <ToggleRow label={t('startMinimized')} checked={draft.startMinimized} onChange={(value) => patch({ startMinimized: value })} />
        <ToggleRow label={t('closeToTray')} checked={draft.closeToTray} onChange={(value) => patch({ closeToTray: value })} />
        <ToggleRow label={t('minimizeToTray')} checked={draft.minimizeToTray} onChange={(value) => patch({ minimizeToTray: value })} />
        <p className="text-[10.5px] leading-5 text-sand/45">{t('trayHint')}</p>
      </section>

      <section className="glass flex flex-col gap-3 px-4 py-4">
        <SectionTitle title={t('autoBest')} icon={<GaugeIcon size={14} />} />
        <ToggleRow label={t('autoSelect')} checked={draft.autoSelect} onChange={(value) => patch({ autoSelect: value })} />
        <p className="text-[10.5px] leading-5 text-sand/45">{t('autoSelectHint')}</p>
      </section>

      <section className="glass flex flex-col gap-3 px-4 py-4">
        <SectionTitle title={t('sectionGeneral')} icon={<GlobeIcon size={14} />} />

        <Field label={t('theme')}>
          <div className="segmented">
            <button type="button" data-active={state.settings.theme === 'dark'} onClick={() => void onTheme('dark')}>
              <MoonIcon size={13} /> {t('themeDark')}
            </button>
            <button type="button" data-active={state.settings.theme === 'light'} onClick={() => void onTheme('light')}>
              <SunIcon size={13} /> {t('themeLight')}
            </button>
          </div>
        </Field>

        <Field label={t('language')}>
          <div className="segmented">
            <button type="button" data-active={draft.language === 'fa'} onClick={() => patch({ language: 'fa' })}>
              فارسی
            </button>
            <button type="button" data-active={draft.language === 'en'} onClick={() => patch({ language: 'en' })}>
              English
            </button>
          </div>
        </Field>

        <ToggleRow label={t('autoConnect')} checked={draft.autoConnect} onChange={(value) => patch({ autoConnect: value })} />
      </section>

      <section className="glass flex flex-col gap-3 px-4 py-4">
        <SectionTitle title={t('sectionNotifications')} icon={<BoltIcon size={14} />} />
        <ToggleRow label={t('notifyConnect')} checked={draft.notifyConnect} onChange={(value) => patch({ notifyConnect: value })} />
        <ToggleRow label={t('notifyDisconnect')} checked={draft.notifyDisconnect} onChange={(value) => patch({ notifyDisconnect: value })} />
        <ToggleRow label={t('notifyError')} checked={draft.notifyError} onChange={(value) => patch({ notifyError: value })} />
        <ToggleRow label={t('notifySubscription')} checked={draft.notifySubscription} onChange={(value) => patch({ notifySubscription: value })} />
        <ToggleRow label={t('notifyUpdate')} checked={draft.notifyUpdate} onChange={(value) => patch({ notifyUpdate: value })} />
      </section>

      <section className="glass flex flex-col gap-3 px-4 py-4">
        <SectionTitle title={t('sectionDiagnostics')} icon={<GaugeIcon size={14} />} />
        <p className="text-[10.5px] leading-5 text-sand/45">{t('diagnosticsHint')}</p>
        <div className="flex flex-wrap items-center gap-2">
          <button type="button" className="btn" onClick={() => void runDiagnostics()} disabled={diagnosing}>
            <RefreshIcon size={13} className={diagnosing ? 'animate-spin' : undefined} />
            {diagnosing ? t('diagnosticsRunning') : t('runDiagnostics')}
          </button>
          {diagnostics && (
            <>
              <button type="button" className="btn" onClick={() => void copyReport()}>
                <CopyIcon size={13} />
                {t('copyReport')}
              </button>
              <button type="button" className="btn" onClick={() => void saveReport()}>
                <DownloadFolderIcon size={13} />
                {t('saveReport')}
              </button>
            </>
          )}
        </div>
        {diagnostics && (
          <div className="diag-list">
            {diagnostics.checks.map((check) => (
              <div key={check.key} className="diag-row" data-ok={check.ok}>
                <span className="diag-mark">{check.ok ? <CheckIcon size={12} /> : '!'}</span>
                <span className="min-w-0 flex-1">
                  <span className="block text-[11.5px] text-cream/80">{diagLabels[check.key] ?? check.key}</span>
                  <span dir="ltr" className="block truncate text-[10px] text-sand/45">
                    {check.detail}
                  </span>
                </span>
                <span className="shrink-0 text-[10px] tabular-nums text-sand/35">{check.duration} ms</span>
              </div>
            ))}
          </div>
        )}
      </section>

      <section className="glass flex flex-col gap-3 px-4 py-4">
        <SectionTitle title={t('sectionCore')} icon={<DownloadIcon size={14} />} />
        <div className="flex flex-col gap-1">
          <span className="text-[10.5px] tracking-wide text-sand/45">{t('corePath')}</span>
          <p dir="ltr" className="truncate text-[11px] text-cream/70">
            {status.coreReady ? status.corePath : t('coreNotInstalled')}
          </p>
          {coreMessage && <p className="text-[10.5px] text-sand/60">{coreMessage}</p>}
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <button type="button" className="btn" onClick={onInstallCore} disabled={installing}>
            <DownloadIcon size={14} />
            {installing ? t('installing') : t('subRefresh')}
          </button>
          <button type="button" className="btn" onClick={() => void openDataDir()}>
            <FolderIcon size={14} />
            {t('openDataDir')}
          </button>
        </div>
      </section>

      <section className="glass flex flex-col gap-3 px-4 py-4">
        <SectionTitle title={t('sectionAbout')} icon={<GlobeIcon size={14} />} />
        <div className="flex items-center justify-between text-[11.5px] text-cream/75">
          <span>{t('version')}</span>
          <span className="tabular-nums text-sand/60" dir="ltr">
            {update?.current || '1.3.0'}
          </span>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <button type="button" className="btn" onClick={() => void checkUpdates()} disabled={checkingUpdate}>
            <RefreshIcon size={13} className={checkingUpdate ? 'animate-spin' : undefined} />
            {checkingUpdate ? t('updateChecking') : t('updateCheck')}
          </button>
          {update && (
            <span className={`text-[10.5px] ${update.available ? 'text-[#a8c8a0]' : 'text-sand/50'}`}>
              {update.available ? `v${update.latest}` : t('upToDate')}
            </span>
          )}
        </div>
        <div className="flex flex-wrap gap-1.5">
          {['VLESS', 'VMess', 'Trojan', 'SS', 'Hysteria2', 'AnyTLS', 'SOCKS5', 'WireGuard', 'TUIC'].map((item) => (
            <span key={item} className="chip">
              {item}
            </span>
          ))}
        </div>
      </section>

      <div className="flex items-center justify-end gap-3 px-1 pb-2">
        {savedAt && <span className="text-[11px] text-sand/60">{t('saved')}</span>}
        <button type="button" className="btn btn-primary min-w-[100px]" onClick={() => void save()} disabled={saving}>
          {t('save')}
        </button>
      </div>
    </div>
  )
}

async function copyText(text: string): Promise<void> {
  if (navigator.clipboard?.writeText) {
    await navigator.clipboard.writeText(text)
    return
  }
  const area = document.createElement('textarea')
  area.value = text
  area.style.position = 'fixed'
  area.style.opacity = '0'
  document.body.appendChild(area)
  area.select()
  document.execCommand('copy')
  document.body.removeChild(area)
}

function SectionTitle({ title, icon }: { title: string; icon: ReactNode }) {
  return (
    <div className="flex items-center gap-2 text-sand/80">
      {icon}
      <h2 className="text-[11px] font-medium tracking-[0.12em] uppercase">{title}</h2>
    </div>
  )
}

function Field({ label, hint, children }: { label: string; hint?: string; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-2">
      <span className="text-[12.5px] text-cream/80">{label}</span>
      {children}
      {hint && <p className="text-[10.5px] leading-5 text-sand/45">{hint}</p>}
    </div>
  )
}

function ToggleRow({ label, checked, onChange }: { label: string; checked: boolean; onChange: (value: boolean) => void }) {
  return (
    <div className="flex items-center justify-between gap-3">
      <span className="text-[12.5px] text-cream/80">{label}</span>
      <button
        type="button"
        className="switch"
        data-on={checked}
        onClick={() => onChange(!checked)}
        aria-pressed={checked}
        role="switch"
      >
        <span />
      </button>
    </div>
  )
}
