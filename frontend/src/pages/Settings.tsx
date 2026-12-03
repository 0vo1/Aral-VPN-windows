import { useEffect, useState, type ReactNode } from 'react'
import { call } from '../bridge'
import { BoltIcon, DownloadIcon, FolderIcon, GlobeIcon } from '../components/Icons'
import type { Translate } from '../i18n'
import type { ProxyMode, RoutingMode, Settings, State, Status } from '../types'

type Props = {
  t: Translate
  state: State
  status: Status
  installing: boolean
  coreMessage: string
  onChanged: () => Promise<void>
  onInstallCore: () => void
  onError: (message: string) => void
}

export default function SettingsPage({
  t,
  state,
  status,
  installing,
  coreMessage,
  onChanged,
  onInstallCore,
  onError,
}: Props) {
  const [draft, setDraft] = useState<Settings>(state.settings)
  const [saving, setSaving] = useState(false)
  const [savedAt, setSavedAt] = useState(false)

  useEffect(() => {
    setDraft(state.settings)
  }, [state.settings])

  useEffect(() => {
    if (!savedAt) return
    const timer = window.setTimeout(() => setSavedAt(false), 2400)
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
      onError(String(err))
    } finally {
      setSaving(false)
    }
  }

  const openDataDir = async () => {
    try {
      await call('OpenDataDir')
    } catch (err) {
      onError(String(err))
    }
  }

  return (
    <div className="mx-auto flex w-full max-w-[780px] flex-col gap-5 pt-2">
      <div>
        <h1 className="text-[22px] font-semibold tracking-tight text-cream">{t('settingsTitle')}</h1>
        <p className="mt-1 text-[12px] text-sand/50">{t('settingsSubtitle')}</p>
      </div>

      <section className="glass flex flex-col gap-5 p-5">
        <SectionTitle title={t('sectionConnection')} icon={<BoltIcon size={15} />} />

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
            className="input max-w-[140px] tabular-nums"
            dir="ltr"
            value={draft.mixedPort}
            onChange={(event) => patch({ mixedPort: Number(event.target.value) || 0 })}
          />
        </Field>
      </section>

      <section className="glass flex flex-col gap-5 p-5">
        <SectionTitle title={t('sectionGeneral')} icon={<GlobeIcon size={15} />} />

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

        <div className="flex items-center justify-between gap-4">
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
      </section>

      <section className="glass flex flex-col gap-4 p-5">
        <SectionTitle title={t('sectionCore')} icon={<DownloadIcon size={15} />} />
        <div className="flex flex-col gap-1">
          <span className="text-[11px] tracking-wide text-sand/45">{t('corePath')}</span>
          <p dir="ltr" className="truncate text-[11.5px] text-cream/70">
            {status.coreReady ? status.corePath : t('coreNotInstalled')}
          </p>
          {coreMessage && <p className="mt-1 text-[11px] text-sand/60">{coreMessage}</p>}
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <button type="button" className="btn" onClick={onInstallCore} disabled={installing}>
            <DownloadIcon size={15} />
            {installing ? t('installing') : status.coreReady ? t('subRefresh') : t('installCore')}
          </button>
          <button type="button" className="btn" onClick={() => void openDataDir()}>
            <FolderIcon size={15} />
            {t('openDataDir')}
          </button>
        </div>
      </section>

      <section className="glass flex flex-col gap-4 p-5">
        <SectionTitle title={t('sectionAbout')} icon={<GlobeIcon size={15} />} />
        <div className="flex items-center justify-between text-[12px] text-cream/75">
          <span>{t('version')}</span>
          <span className="tabular-nums text-sand/60" dir="ltr">
            1.0.0
          </span>
        </div>
        <div className="flex flex-col gap-2">
          <span className="text-[11px] tracking-wide text-sand/45">{t('protocols')}</span>
          <div className="flex flex-wrap gap-1.5">
            {['VLESS', 'VMess', 'Trojan', 'Shadowsocks', 'Hysteria2', 'AnyTLS', 'SOCKS5', 'WireGuard', 'TUIC'].map(
              (item) => (
                <span key={item} className="chip">
                  {item}
                </span>
              ),
            )}
          </div>
        </div>
      </section>

      <div className="flex items-center justify-end gap-3 pb-2">
        {savedAt && <span className="text-[11.5px] text-sand/60">{t('saved')}</span>}
        <button type="button" className="btn btn-primary min-w-[110px]" onClick={() => void save()} disabled={saving}>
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
      <h2 className="text-[12px] font-medium tracking-[0.1em] uppercase">{title}</h2>
    </div>
  )
}

function Field({
  label,
  hint,
  children,
}: {
  label: string
  hint?: string
  children: ReactNode
}) {
  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="text-[12.5px] text-cream/80">{label}</span>
        {children}
      </div>
      {hint && <p className="text-[11px] leading-5 text-sand/45">{hint}</p>}
    </div>
  )
}
