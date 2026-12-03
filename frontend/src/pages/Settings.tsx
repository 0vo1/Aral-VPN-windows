import { useEffect, useState, type ReactNode } from 'react'
import { call } from '../bridge'
import { BoltIcon, DownloadIcon, FolderIcon, GlobeIcon, MoonIcon, SunIcon } from '../components/Icons'
import type { Translate } from '../i18n'
import type { ProxyMode, RoutingMode, Settings, State, Status, Theme } from '../types'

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
  const [widgetBusy, setWidgetBusy] = useState(false)

  useEffect(() => {
    setDraft(state.settings)
  }, [state.settings])

  useEffect(() => {
    if (!savedAt) return
    const timer = window.setTimeout(() => setSavedAt(false), 2200)
    return () => window.clearTimeout(timer)
  }, [savedAt])

  const patch = (changes: Partial<Settings>) => setDraft((current) => ({ ...current, ...changes }))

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

  const toggleWidget = async () => {
    const nextVisible = draft.widgetHidden
    setWidgetBusy(true)
    patch({ widgetHidden: !nextVisible })
    try {
      await call('SetMiniWidget', nextVisible)
      await onChanged()
    } catch (err) {
      onToast(String(err))
    } finally {
      setWidgetBusy(false)
    }
  }

  const openDataDir = async () => {
    try {
      await call('OpenDataDir')
    } catch (err) {
      onToast(String(err))
    }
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
                onClick={() => patch({ proxyMode: option.value })}
              >
                {option.label}
              </button>
            ))}
          </div>
        </Field>

        <Field label={t('routing')}>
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

      <section className="glass flex flex-col gap-4 px-4 py-4">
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

        <div className="flex items-center justify-between gap-3">
          <span className="text-[12.5px] text-cream/80">{t('autoConnect')}</span>
          <button
            type="button"
            className="switch"
            data-on={draft.autoConnect}
            onClick={() => patch({ autoConnect: !draft.autoConnect })}
            aria-pressed={draft.autoConnect}
          >
            <span />
          </button>
        </div>

        <div className="flex items-center justify-between gap-3">
          <span className="min-w-0">
            <span className="block text-[12.5px] text-cream/80">{t('widget')}</span>
            <span className="mt-0.5 block text-[10.5px] leading-5 text-sand/45">{t('widgetHint')}</span>
          </span>
          <button
            type="button"
            className="switch shrink-0"
            data-on={!draft.widgetHidden}
            onClick={() => void toggleWidget()}
            disabled={widgetBusy}
            aria-pressed={!draft.widgetHidden}
          >
            <span />
          </button>
        </div>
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
            1.1.0
          </span>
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
