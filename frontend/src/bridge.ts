import { emptyStatus, type Node, type Settings, type State, type Status } from './types'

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

export function windowAction(action: 'min' | 'max' | 'close'): void {
  const runtime = (window as unknown as {
    runtime?: {
      WindowMinimise?: () => void
      WindowToggleMaximise?: () => void
      Quit?: () => void
    }
  }).runtime
  if (!runtime) return
  if (action === 'min') runtime.WindowMinimise?.()
  if (action === 'max') runtime.WindowToggleMaximise?.()
  if (action === 'close') runtime.Quit?.()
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

const demoState: State = {
  settings: {
    language: 'fa',
    proxyMode: 'system',
    routingMode: 'rule',
    mixedPort: 2080,
    autoConnect: false,
    lastNodeId: '',
    theme: 'dark',
    widgetHidden: false,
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
}

const demoStatus: Status = { ...emptyStatus, coreReady: true, corePath: 'C:\\Users\\you\\AppData\\Roaming\\Aral VPN\\engine\\core\\mihomo.exe' }

async function mock<T>(method: string, args: unknown[]): Promise<T> {
  switch (method) {
    case 'GetState':
      return structuredClone(demoState) as T
    case 'GetStatus':
      return { ...demoStatus } as T
    case 'AppVersion':
      return '1.1.0' as T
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
    case 'Disconnect':
      demoStatus.connected = false
      return undefined as T
    case 'ToggleConnection':
      return undefined as T
    case 'SaveSettings': {
      demoState.settings = { ...demoState.settings, ...(args[0] as Settings) }
      return undefined as T
    }
    case 'SetTheme': {
      demoState.settings.theme = args[0] === 'light' ? 'light' : 'dark'
      return undefined as T
    }
    case 'SetMiniWidget': {
      demoState.settings.widgetHidden = !args[0]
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
      return { 'demo-1': 42, 'demo-2': 88, 'demo-3': 61, 'demo-4': 0, 'free-1': 71, 'free-2': 0, 'free-3': 133, 'free-4': 96 } as T
    case 'PingSubscription':
      return { 'free-1': 71, 'free-2': 0, 'free-3': 133, 'free-4': 96 } as T
    case 'PingNode':
      return 60 as T
    case 'InstallCore':
      return demoStatus.corePath as T
    case 'GetLogs':
      return ['demo mode: no core running'] as T
    case 'OpenDataDir':
      return undefined as T
    default:
      return undefined as T
  }
}
