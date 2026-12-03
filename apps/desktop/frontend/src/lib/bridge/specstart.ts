// Start from a spec: a new workspace made from an OpenAPI spec.
// Part of lib/bridge.ts, which is what the rest of the app imports.
import {
  PickSpecFile as WailsPickSpecFile,
  PickFolder as WailsPickFolder,
  Inspect as WailsInspect,
  Preview as WailsPreview,
  Create as WailsCreate,
} from '@wailsjs/go/main/SpecStartService'

export interface SpecStartInfo {
  title: string
  version: string
  operations: number
  /** GET and HEAD operations, which a read-only check sends. */
  reads: number
  servers: string[]
  error?: string
}

export interface SpecStartInput {
  /** A file path or an http(s) address of the spec. */
  source: string
  folder: string
  server: string
  /** Also make read-only smoke scenarios. */
  smoke: boolean
}

export interface SpecStartNeeded {
  name: string
  secret: boolean
  usedBy: string[]
}

export interface SpecStartLeftOut {
  operation: string
  reason: string
}

export interface SpecStartResult {
  folder: string
  spec: string
  requests: number
  created: string[]
  kept: string[]
  needed: SpecStartNeeded[]
  /** Smoke scenario files, their steps, and the operations that got none. */
  scenarios: string[]
  smokeSteps: number
  leftOut: SpecStartLeftOut[]
  error?: string
}

export async function pickSpecStartFile(): Promise<string> {
  return WailsPickSpecFile()
}

export async function pickSpecStartFolder(): Promise<string> {
  return WailsPickFolder()
}

export async function inspectStartSpec(source: string): Promise<SpecStartInfo> {
  return (await WailsInspect(source)) as unknown as SpecStartInfo
}

export async function previewSpecStart(input: SpecStartInput): Promise<SpecStartResult> {
  return (await WailsPreview(input as never)) as unknown as SpecStartResult
}

export async function createFromSpec(input: SpecStartInput): Promise<SpecStartResult> {
  return (await WailsCreate(input as never)) as unknown as SpecStartResult
}
