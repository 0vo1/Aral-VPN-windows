export type Language = 'fa' | 'en'
export type Theme = 'dark' | 'light'
export type ProxyMode = 'system' | 'tun'
export type ProxyScope = 'all' | 'apps'

export type AppInfo = {
  name: string
  path?: string
}
export type RoutingMode = 'rule' | 'global' | 'direct'

export type Node = {
  id: string
  name: string
  protocol: string
  server: string
  port: number
  link?: string
  subscriptionId?: string
}

export type Subscription = {
  id: string
  name: string
  url: string
  updatedAt: string
  nodes: Node[]
  error?: string
  public?: boolean
}

export type Settings = {
  language: Language
  proxyMode: ProxyMode
  routingMode: RoutingMode
  mixedPort: number
  autoConnect: boolean
  lastNodeId: string
  theme: Theme
  autoStart: boolean
  startMinimized: boolean
  closeToTray: boolean
  minimizeToTray: boolean
  killSwitch: boolean
  autoSelect: boolean
  proxyScope: ProxyScope
  proxyApps: string[]
  notifyConnect: boolean
  notifyDisconnect: boolean
  notifyError: boolean
  notifySubscription: boolean
  notifyUpdate: boolean
}

export type NodeHealth = {
  delay: number
  checkedAt: number
}

export type Session = {
  id: string
  nodeId: string
  nodeName: string
  protocol: string
  server: string
  startedAt: number
  endedAt: number
  up: number
  down: number
}

export type Usage = {
  up: number
  down: number
  sessions: number
}

export type Analytics = {
  history: Session[]
  today: Usage
  month: Usage
  total: Usage
  live?: Session
}

export type State = {
  settings: Settings
  subscriptions: Subscription[]
  manualNodes: Node[]
  activeNodeId: string
  favorites: string[]
  health: Record<string, NodeHealth>
  sessions: Session[]
}

export type Status = {
  connected: boolean
  nodeId: string
  nodeName: string
  protocol: string
  server: string
  port: number
  mode: ProxyMode
  startedAt: number
  up: number
  down: number
  upSpeed: number
  downSpeed: number
  coreReady: boolean
  corePath: string
  error: string
  killSwitch: boolean
  killSwitchArmed: boolean
  killSwitchFailed: boolean
  isAdmin: boolean
  scope: ProxyScope
  appCount: number
}

export type DiagnosticsCheck = {
  key: string
  ok: boolean
  detail: string
  duration: number
  skipped?: boolean
}

export type Diagnostics = {
  generatedAt: number
  checks: DiagnosticsCheck[]
  report: string
}

export type UpdateInfo = {
  current: string
  latest: string
  available: boolean
}

export const emptyStatus: Status = {
  connected: false,
  nodeId: '',
  nodeName: '',
  protocol: '',
  server: '',
  port: 0,
  mode: 'system',
  startedAt: 0,
  up: 0,
  down: 0,
  upSpeed: 0,
  downSpeed: 0,
  coreReady: false,
  corePath: '',
  error: '',
  killSwitch: false,
  killSwitchArmed: false,
  killSwitchFailed: false,
  isAdmin: false,
  scope: 'all',
  appCount: 0,
}
