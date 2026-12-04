import type { ReactNode } from 'react'
import type { Translate } from '../i18n'
import { ChartIcon, LayersIcon, SettingsIcon, ShieldIcon, TerminalIcon } from './Icons'

export type Page = 'home' | 'configs' | 'stats' | 'logs' | 'settings'

type Props = {
  page: Page
  onNavigate: (page: Page) => void
  connected: boolean
  t: Translate
}

export function BottomNav({ page, onNavigate, connected, t }: Props) {
  const items: { id: Page; label: string; icon: (p: { size?: number; strokeWidth?: number }) => ReactNode }[] = [
    { id: 'home', label: t('navHome'), icon: ShieldIcon },
    { id: 'configs', label: t('navConfigs'), icon: LayersIcon },
    { id: 'stats', label: t('navStats'), icon: ChartIcon },
    { id: 'logs', label: t('navLogs'), icon: TerminalIcon },
    { id: 'settings', label: t('navSettings'), icon: SettingsIcon },
  ]

  return (
    <nav className="tabbar">
      <div className="tabbar-inner">
        {items.map((item) => {
          const Icon = item.icon
          const active = page === item.id
          return (
            <button
              key={item.id}
              type="button"
              className="tab"
              data-active={active}
              onClick={() => onNavigate(item.id)}
              aria-current={active}
            >
              <span className="tab-icon">
                <Icon size={18} strokeWidth={1.7} />
                {item.id === 'home' && connected && <span className="tab-dot" aria-hidden />}
              </span>
              <span className="tab-label">{item.label}</span>
            </button>
          )
        })}
      </div>
    </nav>
  )
}
