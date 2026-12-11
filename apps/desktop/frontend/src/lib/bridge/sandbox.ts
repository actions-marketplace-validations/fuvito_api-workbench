// The API Sandbox page of development runs.
// Part of lib/bridge.ts, which is what the rest of the app imports.
import {
  Available as WailsSandboxAvailable,
  GetSandbox as WailsGetSandbox,
  ChooseFolder as WailsChooseSandboxFolder,
  CheckServer as WailsCheckSandboxServer,
  GetCLI as WailsGetSandboxCLI,
  CommandHelp as WailsSandboxCommandHelp,
  Run as WailsRunSandbox,
  Stop as WailsStopSandbox,
} from '@wailsjs/go/main/SandboxService'

export type SandboxCLISource = 'repository' | 'installed'

export interface SandboxExample {
  id: string
  group: string
  family: string
  note: string
  reference: string
  command: string
  exit: number
  contains: string
  notContains: string
  maxSeconds: number
  notChecked: string[]
  unavailable: string
}

export interface SandboxInfo {
  baseUrl: string
  repo: string
  folder: string
  examples: SandboxExample[]
  error?: string
}

export interface SandboxServer {
  running: boolean
  detail: string
}

export interface SandboxCLI {
  version: string
  path: string
  error?: string
}

export type SandboxVerdict = 'expected' | 'unexpected' | 'partly' | 'unchecked'

export interface SandboxRun {
  exit: number
  output: string
  durationMs: number
  verdict: SandboxVerdict
  reasons: string[]
  stopped: boolean
  cut: boolean
  error?: string
}

export async function sandboxAvailable(): Promise<boolean> {
  return await WailsSandboxAvailable()
}

export async function getSandbox(): Promise<SandboxInfo> {
  return (await WailsGetSandbox()) as unknown as SandboxInfo
}

export async function chooseSandboxFolder(): Promise<SandboxInfo> {
  return (await WailsChooseSandboxFolder()) as unknown as SandboxInfo
}

export async function checkSandboxServer(): Promise<SandboxServer> {
  return (await WailsCheckSandboxServer()) as unknown as SandboxServer
}

export async function getSandboxCLI(source: SandboxCLISource): Promise<SandboxCLI> {
  return (await WailsGetSandboxCLI(source)) as unknown as SandboxCLI
}

export async function sandboxCommandHelp(source: SandboxCLISource, command: string): Promise<string> {
  return await WailsSandboxCommandHelp(source, command)
}

export async function runSandboxExample(id: string, source: SandboxCLISource): Promise<SandboxRun> {
  return (await WailsRunSandbox(id, source)) as unknown as SandboxRun
}

export async function stopSandboxRun(): Promise<void> {
  await WailsStopSandbox()
}
