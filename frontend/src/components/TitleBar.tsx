import { windowAction } from '../bridge'
import type { Theme } from '../types'
import { AralMark, CloseIcon, MinusIcon, MoonIcon, SunIcon } from './Icons'

type Props = {
  theme: Theme
  onToggleTheme: () => void
  appName: string
}

export function TitleBar({ theme, onToggleTheme, appName }: Props) {
  return (
    <header dir="ltr" className="drag flex h-12 shrink-0 items-center gap-2.5 px-4">
      <AralMark size={22} />
      <span className="text-[12px] font-semibold tracking-[0.14em] text-cream/70 uppercase">{appName}</span>
      <div className="flex-1" />
      <button
        type="button"
        className="win-btn"
        onClick={onToggleTheme}
        aria-label={theme === 'dark' ? 'Light theme' : 'Dark theme'}
        title={theme === 'dark' ? 'Light theme' : 'Dark theme'}
      >
        {theme === 'dark' ? <SunIcon size={15} strokeWidth={1.7} /> : <MoonIcon size={15} strokeWidth={1.7} />}
      </button>
      <button type="button" className="win-btn" onClick={() => windowAction('min')} aria-label="Minimise">
        <MinusIcon size={14} strokeWidth={1.8} />
      </button>
      <button type="button" className="win-btn close" onClick={() => windowAction('close')} aria-label="Close">
        <CloseIcon size={14} strokeWidth={1.8} />
      </button>
    </header>
  )
}
