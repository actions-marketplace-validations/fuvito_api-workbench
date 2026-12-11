import type { FolderRunItem } from '@/lib/bridge'

// Something the Workspace page asks a sidebar to open: a one-time request, cleared by whoever acts on it
// so that it is not repeated when the sidebar is shown again.
export type SidebarRequest = 'new-scenario' | 'templates' | 'requests' | 'import'

export type FileClipboard = {
  op: 'copy' | 'cut'
  kind: 'request' | 'scenario'
  srcPath: string
}

export interface RunAllEntry {
  path: string
  name: string
  passed: boolean
  nothingChecked?: boolean
  durationMs: number
  error?: string
}

export interface RunAllState {
  running: boolean
  done: number
  total: number
  passed: number
  results: RunAllEntry[]
}

export interface FolderRunState {
  folderPath: string
  folderName: string
  running: boolean
  // true when the user pressed Stop: the results are the requests finished before that
  stopped?: boolean
  results: FolderRunItem[]
}

export type KVPair = {
  id: string
  name: string
  value: string
  enabled: boolean
  extensions?: string
}

export type BodyType = 'none' | 'json' | 'raw' | 'form-urlencoded' | 'multipart'

export type BodyState = {
  type: BodyType
  content: string
  extensions?: string
}

export type AuthType = 'none' | 'bearer' | 'basic' | 'apikey'

export type AuthState = { extensions?: string } & (
  | { type: 'none' }
  | { type: 'bearer'; token: string }
  | { type: 'basic'; username: string; password: string }
  | { type: 'apikey'; key: string; value: string; location: 'header' | 'query' }
)
