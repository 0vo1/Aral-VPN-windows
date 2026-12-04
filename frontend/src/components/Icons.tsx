type IconProps = {
  size?: number
  className?: string
  strokeWidth?: number
}

function frame({ size = 20, className, strokeWidth = 1.7 }: IconProps) {
  return {
    width: size,
    height: size,
    viewBox: '0 0 24 24',
    fill: 'none',
    stroke: 'currentColor',
    strokeWidth,
    strokeLinecap: 'round' as const,
    strokeLinejoin: 'round' as const,
    className,
    'aria-hidden': true,
  }
}

/** The Aral VPN mark: a soft shield holding an A. */
export function AralMark({ size = 24, className }: IconProps) {
  return (
    <svg width={size} height={size} viewBox="0 0 64 64" className={className} aria-hidden>
      <defs>
        <linearGradient id="aralMarkGradient" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#C9B39B" />
          <stop offset="1" stopColor="#6F4E37" />
        </linearGradient>
      </defs>
      <rect x="2" y="2" width="60" height="60" rx="19" fill="url(#aralMarkGradient)" opacity="0.16" />
      <rect x="2" y="2" width="60" height="60" rx="19" stroke="url(#aralMarkGradient)" strokeWidth="1.4" fill="none" opacity="0.85" />
      <path
        d="M20.5 44.5 32 19.5l11.5 25"
        stroke="url(#aralMarkGradient)"
        strokeWidth="3.2"
        strokeLinecap="round"
        strokeLinejoin="round"
        fill="none"
      />
      <path d="M26 36.5h12" stroke="url(#aralMarkGradient)" strokeWidth="3.2" strokeLinecap="round" />
    </svg>
  )
}

export function ShieldIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="M12 3.2 5 6v5.6c0 4.3 2.9 7.7 7 9.2 4.1-1.5 7-4.9 7-9.2V6l-7-2.8Z" />
      <path d="m9.4 12.1 1.9 1.9 3.4-3.6" />
    </svg>
  )
}

export function ServerIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <rect x="3.2" y="4.2" width="17.6" height="6.2" rx="2.2" />
      <rect x="3.2" y="13.6" width="17.6" height="6.2" rx="2.2" />
      <path d="M7 7.3h.01M7 16.7h.01" />
    </svg>
  )
}

export function LayersIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="m12 3.4 8.4 4.3L12 12 3.6 7.7 12 3.4Z" />
      <path d="m4.2 12.4 7.8 4 7.8-4" />
      <path d="m4.2 16.6 7.8 4 7.8-4" />
    </svg>
  )
}

export function SettingsIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="M12 15.2a3.2 3.2 0 1 0 0-6.4 3.2 3.2 0 0 0 0 6.4Z" />
      <path d="M19.1 14.2c.1-.7.1-1.4 0-2.1l1.6-1.2-1.5-2.6-1.9.6c-.6-.4-1.2-.8-1.9-1l-.3-2h-3l-.3 2c-.7.2-1.3.6-1.9 1l-1.9-.6-1.5 2.6 1.6 1.2c-.1.7-.1 1.4 0 2.1l-1.6 1.2 1.5 2.6 1.9-.6c.6.4 1.2.8 1.9 1l.3 2h3l.3-2c.7-.2 1.3-.6 1.9-1l1.9.6 1.5-2.6-1.6-1.2Z" />
    </svg>
  )
}

export function PowerIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="M12 3.5v7.2" />
      <path d="M6.6 6.9a7.6 7.6 0 1 0 10.8 0" />
    </svg>
  )
}

export function DownloadIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="M12 4v10.2" />
      <path d="m7.8 10 4.2 4.2 4.2-4.2" />
      <path d="M4.6 19.2h14.8" />
    </svg>
  )
}

export function UploadIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="M12 19.4V9.2" />
      <path d="m7.8 13.4 4.2-4.2 4.2 4.2" />
      <path d="M4.6 4.8h14.8" />
    </svg>
  )
}

export function SearchIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <circle cx="11" cy="11" r="6.2" />
      <path d="m15.6 15.6 4 4" />
    </svg>
  )
}

export function PlusIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="M12 5.4v13.2M5.4 12h13.2" />
    </svg>
  )
}

export function RefreshIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="M20 12a8 8 0 1 1-2.5-5.8" />
      <path d="M20 4.4V9h-4.6" />
    </svg>
  )
}

export function TrashIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="M4.8 6.8h14.4" />
      <path d="M9.4 4.4h5.2" />
      <path d="M6.6 6.8 7.4 19a1.6 1.6 0 0 0 1.6 1.5h6a1.6 1.6 0 0 0 1.6-1.5l.8-12.2" />
      <path d="M10.4 10.4v6M13.6 10.4v6" />
    </svg>
  )
}

export function CheckIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="m5.4 12.6 4.2 4.2 9-9.6" />
    </svg>
  )
}

export function CloseIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="m6.4 6.4 11.2 11.2M17.6 6.4 6.4 17.6" />
    </svg>
  )
}

export function MinusIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="M6 12h12" />
    </svg>
  )
}

export function SquareIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <rect x="6.6" y="6.6" width="10.8" height="10.8" rx="1.8" />
    </svg>
  )
}

export function BoltIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="M13.4 3.4 6.2 13.2h4.6l-.6 7.4 7.6-10h-4.8l.4-7.2Z" />
    </svg>
  )
}

export function FolderIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="M3.6 7.4A2.4 2.4 0 0 1 6 5h3.4l2 2.2H18a2.4 2.4 0 0 1 2.4 2.4v6.6A2.4 2.4 0 0 1 18 18.6H6a2.4 2.4 0 0 1-2.4-2.4V7.4Z" />
    </svg>
  )
}

export function AlertIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="M12 4.6 21 19.4H3L12 4.6Z" />
      <path d="M12 9.8v4.4M12 17.1h.01" />
    </svg>
  )
}

export function SunIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <circle cx="12" cy="12" r="4" />
      <path d="M12 2.6v2.2M12 19.2v2.2M2.6 12h2.2M19.2 12h2.2M5.4 5.4l1.6 1.6M17 17l1.6 1.6M18.6 5.4 17 7M7 17l-1.6 1.6" />
    </svg>
  )
}

export function MoonIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="M20 14.4A8.4 8.4 0 0 1 9.6 4a8.6 8.6 0 1 0 10.4 10.4Z" />
    </svg>
  )
}

export function ChevronIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="m6.4 9.2 5.6 5.6 5.6-5.6" />
    </svg>
  )
}

export function TerminalIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <rect x="3.2" y="4.4" width="17.6" height="15.2" rx="2.6" />
      <path d="m7.4 10 2.4 2.2-2.4 2.2M12.6 14.6h4.2" />
    </svg>
  )
}

export function GaugeIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="M4.2 17.2a8.4 8.4 0 1 1 15.6 0" />
      <path d="m12 13.4 3.6-3.4" />
      <circle cx="12" cy="14.6" r="1.4" />
    </svg>
  )
}

export function StarIcon({ filled, ...props }: IconProps & { filled?: boolean }) {
  return (
    <svg {...frame(props)} fill={filled ? 'currentColor' : 'none'}>
      <path d="m12 4.2 2.5 5.1 5.6.8-4 4 1 5.6-5.1-2.7-5.1 2.7 1-5.6-4-4 5.6-.8 2.5-5.1Z" />
    </svg>
  )
}

export function ChartIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="M4.2 19.2h15.6" />
      <path d="M7.2 19.2v-6.4M12 19.2V7.6M16.8 19.2v-4.2" />
    </svg>
  )
}

export function LockIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <rect x="4.6" y="10.4" width="14.8" height="9.4" rx="2.4" />
      <path d="M8.4 10.4V8a3.6 3.6 0 0 1 7.2 0v2.4" />
      <path d="M12 14.2v2" />
    </svg>
  )
}

export function CopyIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <rect x="8.4" y="8.4" width="11.2" height="11.2" rx="2.2" />
      <path d="M15.6 8.4V6.6a2.2 2.2 0 0 0-2.2-2.2H6.6a2.2 2.2 0 0 0-2.2 2.2v6.8a2.2 2.2 0 0 0 2.2 2.2h1.8" />
    </svg>
  )
}

export function DownloadFolderIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <path d="M3.6 7.4A2.4 2.4 0 0 1 6 5h3.4l2 2.2H18a2.4 2.4 0 0 1 2.4 2.4v6.6A2.4 2.4 0 0 1 18 18.6H6a2.4 2.4 0 0 1-2.4-2.4V7.4Z" />
      <path d="M12 11.4v4.6M9.8 13.8 12 16l2.2-2.2" />
    </svg>
  )
}

export function GlobeIcon(props: IconProps) {
  return (
    <svg {...frame(props)}>
      <circle cx="12" cy="12" r="8.2" />
      <path d="M3.8 12h16.4M12 3.8c2.2 2.4 3.3 5.2 3.3 8.2s-1.1 5.8-3.3 8.2c-2.2-2.4-3.3-5.2-3.3-8.2s1.1-5.8 3.3-8.2Z" />
    </svg>
  )
}
