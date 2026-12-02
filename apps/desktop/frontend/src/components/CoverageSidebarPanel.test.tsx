import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { CoverageSidebarPanel } from './CoverageSidebarPanel'
import * as bridge from '@/lib/bridge'
import type { AccumulatedCoverage } from '@/lib/bridge'

vi.mock('@/lib/bridge', () => ({ listAccumulatedCoverage: vi.fn() }))

const b = vi.mocked(bridge)

function entry(over: Partial<AccumulatedCoverage> = {}): AccumulatedCoverage {
  return {
    specFile: 'specs/users.yaml', covered: 9, total: 10, percent: 90, totalRuns: 3, passedRuns: 3, failedRuns: 0,
    exercised: [], missed: [], ...over,
  }
}

beforeEach(() => { vi.clearAllMocks(); b.listAccumulatedCoverage.mockResolvedValue([]) })

describe('CoverageSidebarPanel', () => {
  it('shows a placeholder without a workspace and does not fetch', () => {
    render(<CoverageSidebarPanel workspacePath="" selectedSpecFile={null} onSelectSpec={vi.fn()} />)
    expect(screen.getByText('No workspace open')).toBeInTheDocument()
    expect(b.listAccumulatedCoverage).not.toHaveBeenCalled()
  })

  it('shows an empty state with no data', async () => {
    render(<CoverageSidebarPanel workspacePath="/ws" selectedSpecFile={null} onSelectSpec={vi.fn()} />)
    expect(await screen.findByText('Nothing recorded in Contracts yet')).toBeInTheDocument()
  })

  // Project rule: a scenario without a spec is information, never a problem, and a spec is not presented
  // as a requirement for Contract Validation.
  it('says that a scenario without a spec is not a problem, and never that a spec is required', async () => {
    render(<CoverageSidebarPanel workspacePath="/ws" selectedSpecFile={null} onSelectSpec={vi.fn()} />)
    const empty = (await screen.findByText('Nothing recorded in Contracts yet')).parentElement!
    expect(empty).toHaveTextContent('A scenario without a spec does not appear here, and that is not a problem')
    expect(empty).toHaveTextContent('Workspace page')
    expect(empty.textContent).not.toMatch(/(required|must|need(s|ed)? a spec)/i)
  })

  it('lists specs with percentage, ops and run summary', async () => {
    b.listAccumulatedCoverage.mockResolvedValue([entry({ failedRuns: 1, totalRuns: 1, passedRuns: 0 })])
    render(<CoverageSidebarPanel workspacePath="/ws" selectedSpecFile="specs/users.yaml" onSelectSpec={vi.fn()} />)
    expect(await screen.findByText('users.yaml')).toBeInTheDocument()
    expect(screen.getByText('90%')).toBeInTheDocument()
    expect(screen.getByText('9/10 ops')).toBeInTheDocument()
    expect(screen.getByText('1 run')).toBeInTheDocument()
    expect(screen.getByText('1 failed')).toBeInTheDocument()
  })

  it.each([[90, 'text-emerald-400'], [50, 'text-amber-400'], [5, 'text-red-400']])('colours %i%%', async (percent, cls) => {
    b.listAccumulatedCoverage.mockResolvedValue([entry({ percent })])
    render(<CoverageSidebarPanel workspacePath="/ws" selectedSpecFile="specs/users.yaml" onSelectSpec={vi.fn()} />)
    expect((await screen.findByText(`${percent}%`)).className).toContain(cls)
  })

  it('auto-selects the first spec when nothing is selected', async () => {
    b.listAccumulatedCoverage.mockResolvedValue([entry({ specFile: 'a.yaml' }), entry({ specFile: 'b.yaml' })])
    const onSelectSpec = vi.fn()
    render(<CoverageSidebarPanel workspacePath="/ws" selectedSpecFile={null} onSelectSpec={onSelectSpec} />)
    await waitFor(() => expect(onSelectSpec).toHaveBeenCalledWith('a.yaml'))
  })

  it('does not override an existing selection', async () => {
    b.listAccumulatedCoverage.mockResolvedValue([entry({ specFile: 'a.yaml' })])
    const onSelectSpec = vi.fn()
    render(<CoverageSidebarPanel workspacePath="/ws" selectedSpecFile="b.yaml" onSelectSpec={onSelectSpec} />)
    await screen.findAllByText('a.yaml')
    expect(onSelectSpec).not.toHaveBeenCalled()
  })

  it('selects a spec on click and refreshes on demand', async () => {
    b.listAccumulatedCoverage.mockResolvedValue([entry({ specFile: 'a.yaml' }), entry({ specFile: 'b.yaml' })])
    const onSelectSpec = vi.fn()
    render(<CoverageSidebarPanel workspacePath="/ws" selectedSpecFile="a.yaml" onSelectSpec={onSelectSpec} />)
    fireEvent.click((await screen.findAllByText('b.yaml'))[0])
    expect(onSelectSpec).toHaveBeenCalledWith('b.yaml')
    fireEvent.click(screen.getByTitle('Refresh'))
    await waitFor(() => expect(b.listAccumulatedCoverage).toHaveBeenCalledTimes(2))
  })

  it('shows where each spec comes from, so two specs with the same file name can be told apart', async () => {
    b.listAccumulatedCoverage.mockResolvedValue([
      entry({ specFile: 'http://localhost:8090/openapi.yaml' }),
      entry({ specFile: 'specs/openapi.yaml', totalRuns: 1, passedRuns: 1 }),
    ])
    render(<CoverageSidebarPanel workspacePath="/ws" selectedSpecFile="specs/openapi.yaml" onSelectSpec={vi.fn()} />)
    await waitFor(() => expect(screen.getAllByTestId('spec-location')).toHaveLength(2))
    expect(screen.getAllByText('openapi.yaml')).toHaveLength(2)
    const where = screen.getAllByTestId('spec-location').map(e => e.textContent)
    expect(where).toEqual(['http://localhost:8090/openapi.yaml', 'specs/openapi.yaml'])
    expect(screen.getAllByTestId('spec-location')[0]).toHaveAttribute('title', 'http://localhost:8090/openapi.yaml')
  })
})
