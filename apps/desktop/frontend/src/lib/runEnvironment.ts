import type { RunEnvironment } from '@/lib/bridge'

export function runEnvironmentLabel(env: RunEnvironment): string {
  if (env.state === 'file') return env.name || env.path || 'environment'
  return env.state === 'none' ? 'No environment' : 'Environment not recorded'
}

export const RUN_STATUS_LABEL = {
  passed: 'PASSED',
  failed: 'FAILED',
  stopped: 'STOPPED',
  'not-run': 'NOT RUN',
} as const

export const COMBINED_ENVIRONMENTS_NOTE =
  'Passing and Failing combine all environments: each is the last result of an operation, wherever it ran.'
