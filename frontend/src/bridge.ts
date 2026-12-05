import {
  emptyStatus,
  type Analytics,
  type AppInfo,
  type Node,
  type Session,
  type Settings,
  type State,
  type Status,
  type UpdateInfo,
} from './types'

type GoApp = Record<string, (...args: unknown[]) => Promise<unknown>>

function goApp(): GoApp | undefined {
  const wails = (window as unknown as { go?: { main?: { App?: GoApp } } }).go
  return wails?.main?.App
}

export const isDesktop = Boolean(goApp())

/** Call a bound Go method; falls back to demo data in a plain browser. */
export async function call<T>(method: string, ...args: unknown[]): Promise<T> {
  const app = goApp()
  if (app && typeof app[method] === 'function') {
    return (await app[method](...args)) as T
  }
  return mock<T>(method, args)
}

export function onEvent(event: string, handler: (payload: unknown) => void): () => void {
  const runtime = (window as unknown as {
    runtime?: {
      EventsOn?: (name: string, cb: (data: unknown) => void) => void
      EventsOff?: (name: string) => void
    }
  }).runtime
  if (!runtime?.EventsOn) return () => {}
  runtime.EventsOn(event, handler)
  return () => runtime.EventsOff?.(event)
}

export function requestClose(): void {
  const app = goApp()
  if (app && typeof app.RequestClose === 'function') {
    void app.RequestClose()
    return
  }
  const runtime = (window as unknown as { runtime?: { Quit?: () => void } }).runtime
  runtime?.Quit?.()
}

export function requestMinimise(): void {
  const app = goApp()
  if (app && typeof app.RequestMinimise === 'function') {
    void app.RequestMinimise()
    return
  }
  const runtime = (window as unknown as { runtime?: { WindowMinimise?: () => void } }).runtime
  runtime?.WindowMinimise?.()
}

/* ------------------------------------------------------------------ */
/* Demo data, only used when the UI runs without the Go backend.        */
/* ------------------------------------------------------------------ */

const demoNodes: Node[] = [
  { id: 'demo-1', name: 'Amsterdam · Edge 01', protocol: 'vless', server: 'ams1.example.net', port: 443 },
  { id: 'demo-2', name: 'Frankfurt · Edge 02', protocol: 'trojan', server: 'fra2.example.net', port: 443 },
  { id: 'demo-3', name: 'Istanbul · Relay', protocol: 'hysteria2', server: 'ist.example.net', port: 8443 },
  { id: 'demo-4', name: 'Dubai · Direct', protocol: 'vmess', server: 'dxb.example.net', port: 2087 },
]

const demoFreeNodes: Node[] = [
  { id: 'free-1', name: 'Aral · 🇩🇪 آلمان', protocol: 'vless', server: 'de1.aral.example', port: 443 },
  { id: 'free-2', name: 'Aral · 🇳🇱 هلند', protocol: 'vless', server: 'nl1.aral.example', port: 443 },
  { id: 'free-3', name: 'Aral · 🇫🇷 فرانسه', protocol: 'vless', server: 'fr1.aral.example', port: 443 },
  { id: 'free-4', name: 'Aral · 🇹🇷 ترکیه', protocol: 'vless', server: 'tr1.aral.example', port: 443 },
]

const now = Math.floor(Date.now() / 1000)
const demoHistory: Session[] = [
  {
    id: 's1',
    nodeId: 'free-1',
    nodeName: 'Aral · 🇩🇪 آلمان',
    protocol: 'vless',
    server: 'de1.aral.example',
    startedAt: now - 5400,
    endedAt: now - 3600,
    up: 4_100_000,
    down: 96_400_000,
  },
  {
    id: 's2',
    nodeId: 'free-3',
    nodeName: 'Aral · 🇫🇷 فرانسه',
    protocol: 'vless',
    server: 'fr1.aral.example',
    startedAt: now - 96_000,
    endedAt: now - 90_000,
    up: 800_000,
    down: 12_700_000,
  },
]

const demoState: State = {
  settings: {
    language: 'fa',
    proxyMode: 'system',
    routingMode: 'rule',
    mixedPort: 2080,
    autoConnect: false,
    lastNodeId: '',
    theme: 'dark',
    autoStart: false,
    startMinimized: false,
    closeToTray: true,
    minimizeToTray: false,
    killSwitch: false,
    autoSelect: false,
    proxyScope: 'all',
    proxyApps: [],
    notifyConnect: true,
    notifyDisconnect: false,
    notifyError: true,
    notifySubscription: true,
    notifyUpdate: true,
  },
  subscriptions: [
    {
      id: 'aral-free',
      name: 'Aral Free',
      url: 'https://raw.githubusercontent.com/Aral-Dev/Aral-config-free/main/Free%20Config',
      updatedAt: new Date().toISOString(),
      nodes: demoFreeNodes,
      public: true,
    },
    {
      id: 'demo-sub',
      name: 'Aral Demo',
      url: 'https://example.com/sub',
      updatedAt: new Date().toISOString(),
      nodes: demoNodes,
    },
  ],
  manualNodes: [],
  activeNodeId: '',
  favorites: ['free-1'],
  health: {
    'free-1': { delay: 71, checkedAt: now - 60 },
    'free-3': { delay: 133, checkedAt: now - 60 },
    'demo-1': { delay: 42, checkedAt: now - 90 },
    'demo-4': { delay: 0, checkedAt: now - 90 },
  },
  sessions: demoHistory,
}

const demoStatus: Status = {
  ...emptyStatus,
  coreReady: true,
  corePath: 'C:\\Users\\you\\AppData\\Roaming\\Aral VPN\\engine\\core\\mihomo.exe',
  isAdmin: true,
}

function demoAnalytics(): Analytics {
  const total = demoState.sessions.reduce(
    (acc, session) => ({ up: acc.up + session.up, down: acc.down + session.down, sessions: acc.sessions + 1 }),
    { up: 0, down: 0, sessions: 0 },
  )
  return {
    history: [...demoState.sessions].reverse(),
    today: total,
    month: total,
    total,
    live: demoStatus.connected
      ? {
          id: 'live',
          nodeId: demoStatus.nodeId,
          nodeName: demoStatus.nodeName,
          protocol: demoStatus.protocol,
          server: demoStatus.server,
          startedAt: demoStatus.startedAt,
          endedAt: 0,
          up: demoStatus.up,
          down: demoStatus.down,
        }
      : undefined,
  }
}

function demoApps(): AppInfo[] {
  return [
    { name: 'chrome.exe', path: 'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe' },
    { name: 'Code.exe', path: 'C:\\Users\\you\\AppData\\Local\\Programs\\Microsoft VS Code\\Code.exe' },
    { name: 'Discord.exe', path: 'C:\\Users\\you\\AppData\\Local\\Discord\\app-1.0\\Discord.exe' },
    { name: 'Telegram.exe', path: 'C:\\Users\\you\\AppData\\Roaming\\Telegram Desktop\\Telegram.exe' },
  ]
}

async function mock<T>(method: string, args: unknown[]): Promise<T> {
  switch (method) {
    case 'GetState':
      return structuredClone(demoState) as T
    case 'GetStatus':
      return { ...demoStatus, killSwitch: demoState.settings.killSwitch, killSwitchArmed: demoStatus.connected && demoState.settings.killSwitch } as T
    case 'AppVersion':
      return '1.3.0' as T
    case 'Connect': {
      const all = [...demoState.manualNodes, ...demoState.subscriptions.flatMap((s) => s.nodes)]
      const node = all.find((n) => n.id === args[0])
      demoStatus.connected = Boolean(node)
      demoStatus.nodeId = node?.id ?? ''
      demoStatus.nodeName = node?.name ?? ''
      demoStatus.protocol = node?.protocol ?? ''
      demoStatus.server = node?.server ?? ''
      demoStatus.port = node?.port ?? 0
      demoStatus.startedAt = Math.floor(Date.now() / 1000)
      return undefined as T
    }
    case 'ConnectBest': {
      const best = demoFreeNodes[0]
      demoStatus.connected = true
      demoStatus.nodeId = best.id
      demoStatus.nodeName = best.name
      demoStatus.protocol = best.protocol
      demoStatus.server = best.server
      demoStatus.port = best.port
      demoStatus.startedAt = Math.floor(Date.now() / 1000)
      return best as T
    }
    case 'Disconnect':
      demoStatus.connected = false
      return undefined as T
    case 'SaveSettings': {
      demoState.settings = { ...demoState.settings, ...(args[0] as Settings) }
      return undefined as T
    }
    case 'SetTheme': {
      demoState.settings.theme = args[0] === 'light' ? 'light' : 'dark'
      return undefined as T
    }
    case 'SetFavorite': {
      const id = String(args[0])
      const on = Boolean(args[1])
      const set = new Set(demoState.favorites)
      if (on) set.add(id)
      else set.delete(id)
      demoState.favorites = [...set]
      return undefined as T
    }
    case 'AddLinks':
      return 1 as T
    case 'AddSubscription': {
      demoState.subscriptions = [
        ...demoState.subscriptions,
        { id: `demo-${Date.now()}`, name: String(args[0] || 'Demo'), url: String(args[1]), updatedAt: new Date().toISOString(), nodes: demoNodes },
      ]
      return undefined as T
    }
    case 'RemoveSubscription':
      demoState.subscriptions = demoState.subscriptions.filter((s) => s.id !== args[0])
      return undefined as T
    case 'RefreshSubscription':
      return 4 as T
    case 'PingAll':
    case 'PingSubscription':
      return { 'demo-1': 42, 'demo-2': 88, 'demo-3': 61, 'demo-4': 0, 'free-1': 71, 'free-2': 0, 'free-3': 133, 'free-4': 96 } as T
    case 'PingNode':
      return 60 as T
    case 'InstallCore':
      return demoStatus.corePath as T
    case 'GetLogs':
      return ['demo mode: no core running'] as T
    case 'OpenDataDir':
      return undefined as T
    case 'RunningApps':
      return demoApps() as T
    case 'PickApps':
      return [demoApps()[0]] as T
    case 'GetAnalytics':
      return demoAnalytics() as T
    case 'ClearHistory':
      demoState.sessions = []
      return undefined as T
    case 'RunDiagnostics': {
      const checks = [
        { key: 'internet', ok: true, detail: 'HTTP 204', duration: 84 },
        { key: 'dns', ok: true, detail: '2 addresses', duration: 32 },
        { key: 'server', ok: true, detail: 'de1.aral.example:***:443 · 71 ms', duration: 71 },
        { key: 'core', ok: true, detail: 'mihomo v1.19.0', duration: 5 },
        { key: 'mode', ok: true, detail: '127.0.0.1:2080', duration: 0 },
        { key: 'killswitch', ok: true, detail: 'disabled', duration: 0 },
        { key: 'permissions', ok: true, detail: 'administrator', duration: 0 },
      ]
      const report = ['Aral VPN diagnostics', 'Demo mode', '', ...checks.map((c) => `[${c.ok ? 'OK' : 'FAIL'}] ${c.key} ${c.detail}`)].join('\n')
      return { generatedAt: Math.floor(Date.now() / 1000), checks, report } as T
    }
    case 'SaveDiagnostics':
      return 'C:\\Users\\you\\AppData\\Roaming\\Aral VPN\\diagnostics-demo.txt' as T
    case 'CheckForUpdates':
      return { current: '1.3.0', latest: '1.3.0', available: false } as UpdateInfo as T
    case 'RestartElevated':
      return undefined as T
    default:
      return undefined as T
  }
}
