export type Language = 'fa' | 'en'
export type Theme = 'dark' | 'light'
export type ProxyMode = 'system' | 'tun'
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
  widgetHidden: boolean
}

export type State = {
  settings: Settings
  subscriptions: Subscription[]
  manualNodes: Node[]
  activeNodeId: string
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
}
