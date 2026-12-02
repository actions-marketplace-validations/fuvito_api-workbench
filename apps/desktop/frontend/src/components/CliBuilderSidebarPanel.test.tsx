import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { CliBuilderSidebarPanel } from './CliBuilderSidebarPanel'

const bridge = vi.hoisted(() => ({ getCliCatalog: vi.fn() }))
vi.mock('@/lib/bridge', () => bridge)

const catalog = [
  { name: 'run', goal: 'Run scenarios' },
  { name: 'conform', goal: 'Check a server against its spec' },
  { name: 'diff', goal: 'Compare two spec versions' },
]

describe('CliBuilderSidebarPanel', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    bridge.getCliCatalog.mockResolvedValue(catalog)
  })

  it('lists every command with its goal and marks the selected one', async () => {
    render(<CliBuilderSidebarPanel selected="conform" onSelect={vi.fn()} />)
    expect(await screen.findByRole('button', { name: /clrsig run/ })).toHaveTextContent('Run scenarios')
    expect(screen.getByRole('button', { name: /clrsig conform/ })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: /clrsig diff/ })).toHaveAttribute('aria-pressed', 'false')
  })

  it('lists the commands under the catalog headings, in the catalog order', async () => {
    bridge.getCliCatalog.mockResolvedValue([
      { name: 'run', section: 'Run and check', goal: 'Run scenarios' },
      { name: 'diff', section: 'Changes', goal: 'Compare two spec versions' },
      { name: 'impact', section: 'Changes', goal: 'Find which scenarios a spec change breaks' },
      { name: 'coverage quality', section: 'Coverage', goal: 'Show what is untested' },
    ])
    render(<CliBuilderSidebarPanel selected="" onSelect={vi.fn()} />)
    await screen.findByRole('button', { name: /clrsig run/ })
    expect(screen.getAllByRole('heading', { level: 4 }).map(h => h.textContent)).toEqual(['Run and check', 'Changes', 'Coverage'])
    const changes = screen.getByRole('region', { name: 'Changes' })
    expect(changes).toHaveTextContent('clrsig diff')
    expect(changes).toHaveTextContent('clrsig impact')
    expect(changes).not.toHaveTextContent('clrsig run')
    expect(screen.getByRole('button', { name: /clrsig coverage quality/ })).toBeInTheDocument()
  })

  it('selects a command on the page', async () => {
    const onSelect = vi.fn()
    render(<CliBuilderSidebarPanel selected="" onSelect={onSelect} />)
    fireEvent.click(await screen.findByRole('button', { name: /clrsig diff/ }))
    expect(onSelect).toHaveBeenCalledWith('diff')
  })

  it('reports a failed load', async () => {
    bridge.getCliCatalog.mockRejectedValue(new Error('boom'))
    render(<CliBuilderSidebarPanel selected="" onSelect={vi.fn()} />)
    expect(await screen.findByRole('alert')).toHaveTextContent('boom')
  })
})
