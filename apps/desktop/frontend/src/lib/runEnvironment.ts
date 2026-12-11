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
  'In all environments together, an operation is Failing if its latest run in any environment failed: a pass in one does not clear a failure in another.'
