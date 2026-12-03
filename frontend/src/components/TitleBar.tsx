import { windowAction } from '../bridge'
import { AralMark, CloseIcon, MinusIcon, SquareIcon } from './Icons'

export function TitleBar() {
  return (
    <header dir="ltr" className="drag flex h-11 shrink-0 items-center gap-3 px-4">
      <div className="flex items-center gap-2.5">
        <AralMark size={22} />
        <span className="text-[12.5px] font-medium tracking-[0.08em] text-cream/75">ARAL VPN</span>
      </div>
      <div className="h-3.5 w-px bg-sand/15" />
      <span className="text-[11px] tracking-[0.14em] text-sand/45 uppercase">windows</span>
      <div className="flex-1" />
      <div className="flex items-center gap-0.5">
        <button type="button" className="win-btn" onClick={() => windowAction('min')} aria-label="Minimise">
          <MinusIcon size={14} strokeWidth={1.8} />
        </button>
        <button type="button" className="win-btn" onClick={() => windowAction('max')} aria-label="Maximise">
          <SquareIcon size={12} strokeWidth={1.8} />
        </button>
        <button type="button" className="win-btn close" onClick={() => windowAction('close')} aria-label="Close">
          <CloseIcon size={14} strokeWidth={1.8} />
        </button>
      </div>
    </header>
  )
}
