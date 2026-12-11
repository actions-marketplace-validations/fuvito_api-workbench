import { describe, it, expect, vi, beforeEach } from 'vitest'
import { renderHook, act } from '@testing-library/react'

vi.mock('@/lib/bridge', () => ({
  cancelFolderRun: vi.fn(), cancelScenario: vi.fn(), runFolder: vi.fn(), listScenarios: vi.fn(), runScenario: vi.fn(), saveScenarioResult: vi.fn(),
}))

import * as bridge from '@/lib/bridge'
import type { Tabs, Workspace } from '@/hooks/appTypes'
import { useBatchRuns } from './useBatchRuns'

const b = vi.mocked(bridge)

// Windows paths, as the app gets them there
const win = (...parts: string[]) => parts.join(String.fromCharCode(92))
const OLD = win('C:', 'old')
const NEW = win('C:', 'new')

beforeEach(() => {
  vi.resetAllMocks()
  b.runScenario.mockResolvedValue({ passed: true, durationMs: 1 } as never)
  b.saveScenarioResult.mockResolvedValue(undefined as never)
})

function setup() {
  const tabs = { openRunnerTab: vi.fn() } as unknown as Tabs
  // what the hook still holds from the workspace that was open before
  const workspace = { scenarioList: [{ title: 'Old', path: win(OLD, 'scenarios', 'smoke', 'pets.yaml') }], activeEnv: { path: win(OLD, 'environments', 'prod.yaml') } } as unknown as Workspace
  return renderHook(() => useBatchRuns({ tabs, workspace, onRunLogged: vi.fn(), onBatchDone: vi.fn() }))
}

describe('running the scenario files of a workspace just opened', () => {
  it('runs only the named files of that folder, with its own active environment', async () => {
    b.listScenarios.mockResolvedValue([
      { title: 'Pets', path: win(NEW, 'scenarios', 'smoke', 'pets.yaml') },
      { title: 'Mine', path: win(NEW, 'scenarios', 'smoke', 'mine.yaml') },
    ] as never)
    const h = setup()
    await act(() => h.result.current.handleRunScenarioFiles(NEW, ['scenarios/smoke/pets.yaml']))
    expect(b.runScenario.mock.calls).toEqual([[win(NEW, 'scenarios', 'smoke', 'pets.yaml'), '']])
  })

  it('runs nothing when the folder did not open', async () => {
    b.listScenarios.mockResolvedValue([{ title: 'Old', path: win(OLD, 'scenarios', 'smoke', 'pets.yaml') }] as never)
    const h = setup()
    await act(() => h.result.current.handleRunScenarioFiles(NEW, ['scenarios/smoke/pets.yaml']))
    expect(b.runScenario).not.toHaveBeenCalled()
  })
})
