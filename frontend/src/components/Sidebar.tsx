import type { ReactNode } from 'react'
import type { Translate } from '../i18n'
import { LayersIcon, ServerIcon, SettingsIcon, ShieldIcon } from './Icons'

export type Page = 'home' | 'servers' | 'subscriptions' | 'settings'

type Props = {
  page: Page
  onNavigate: (page: Page) => void
  connected: boolean
  t: Translate
}

export function Sidebar({ page, onNavigate, connected, t }: Props) {
  const items: { id: Page; label: string; icon: (p: { size?: number }) => ReactNode }[] = [
    { id: 'home', label: t('navHome'), icon: ShieldIcon },
    { id: 'servers', label: t('navServers'), icon: ServerIcon },
    { id: 'subscriptions', label: t('navSubs'), icon: LayersIcon },
    { id: 'settings', label: t('navSettings'), icon: SettingsIcon },
  ]

  return (
    <aside className="flex w-[210px] shrink-0 flex-col px-4 pb-5 pt-1">
      <nav className="flex flex-col gap-1">
        {items.map((item) => {
          const Icon = item.icon
          return (
            <button
              key={item.id}
              type="button"
              className="nav-item"
              data-active={page === item.id}
              onClick={() => onNavigate(item.id)}
            >
              <Icon size={18} />
              <span>{item.label}</span>
            </button>
          )
        })}
      </nav>

      <div className="flex-1" />

      <div className="glass-soft flex items-center gap-2.5 px-3.5 py-3">
        <span
          className={connected ? 'pulse-dot' : 'h-1.5 w-1.5 rounded-full bg-sand/30'}
          aria-hidden
        />
        <div className="min-w-0">
          <p className="truncate text-[11.5px] text-cream/75">
            {connected ? t('statusConnected') : t('statusDisconnected')}
          </p>
          <p className="text-[10px] tracking-wide text-sand/40">v1.0.0</p>
        </div>
      </div>
    </aside>
  )
}
