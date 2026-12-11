import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { ActivityRail } from './ActivityRail'

function setup(over: Partial<React.ComponentProps<typeof ActivityRail>> = {}) {
  const props: React.ComponentProps<typeof ActivityRail> = {
    activeTab: 'explorer',
    expanded: false,
    onTabClick: vi.fn(),
    onToggleExpanded: vi.fn(),
    onShowSettings: vi.fn(),
    onShowHelp: vi.fn(),
    ...over,
  }
  const utils = render(<ActivityRail {...props} />)
  return { props, ...utils }
}

describe('ActivityRail', () => {
  it('renders the three primary tabs, settings, help and toggle', () => {
    setup()
    for (const name of ['Requests', 'Scenarios', 'Contracts', 'Settings', 'Help']) {
      expect(screen.getByRole('button', { name })).toBeInTheDocument()
    }
    expect(screen.getByTitle('Expand rail')).toBeInTheDocument()
  })

  it('renders all six icons, Workspace first', () => {
    setup()
    for (const name of ['Workspace', 'Requests', 'Scenarios', 'Contracts', 'Check Conformance', 'CLI Command Builder']) {
      expect(screen.getByRole('button', { name })).toBeInTheDocument()
    }
    const first = screen.getByRole('navigation', { name: 'Activity' }).querySelector('button')
    expect(first).toHaveAttribute('aria-label', 'Workspace')
  })

  it('does not list a section the user hid, and keeps Workspace, Settings and Help whatever the setting says', () => {
    setup({ hidden: ['scenarios', 'cli', 'workspace', 'settings', 'help'] })
    for (const name of ['Scenarios', 'CLI Command Builder']) {
      expect(screen.queryByRole('button', { name })).not.toBeInTheDocument()
    }
    for (const name of ['Workspace', 'Requests', 'Check Conformance', 'Contracts', 'Settings', 'Help']) {
      expect(screen.getByRole('button', { name })).toBeInTheDocument()
    }
  })

  it('still draws a hidden section while its page is the one in use, so a link to it does not dead-end', () => {
    const { unmount } = setup({ hidden: ['conformance', 'cli'], activeTab: 'conformance' })
    expect(screen.getByRole('button', { name: 'Check Conformance' })).toHaveAttribute('aria-current', 'page')
    expect(screen.queryByRole('button', { name: 'CLI Command Builder' })).not.toBeInTheDocument()
    unmount()
    setup({ hidden: ['conformance', 'cli'], activeTab: 'cli' })
    expect(screen.getByRole('button', { name: 'CLI Command Builder' })).toHaveAttribute('aria-current', 'page')
    expect(screen.queryByRole('button', { name: 'Check Conformance' })).not.toBeInTheDocument()
  })

  it('lists everything when nothing is hidden', () => {
    setup({ hidden: [] })
    expect(screen.getAllByRole('button').length).toBeGreaterThanOrEqual(8)
    for (const name of ['Scenarios', 'CLI Command Builder', 'Check Conformance']) {
      expect(screen.getByRole('button', { name })).toBeInTheDocument()
    }
  })

  it('lights each section in its own colour, so no two icons look the same when lit', () => {
    const lit = (tab: React.ComponentProps<typeof ActivityRail>['activeTab'], name: string) => {
      const { unmount } = setup({ activeTab: tab })
      const cls = screen.getByRole('button', { name }).className
      unmount()
      return cls.split(/\s+/).find(c => /^text-[a-z]+-\d+$/.test(c))
    }
    const colours = [lit('explorer', 'Requests'), lit('scenarios', 'Scenarios'), lit('conformance', 'Check Conformance'), lit('coverage', 'Contracts')]
    expect(colours.every(Boolean)).toBe(true)
    expect(new Set(colours).size).toBe(colours.length)
  })

  it('keeps both purposes together above Contracts, with the tools below', () => {
    setup()
    const names = (el: Element) => Array.from(el.querySelectorAll('button'), b => b.getAttribute('aria-label') ?? b.textContent)
    const nav = screen.getByRole('navigation', { name: 'Activity' })
    expect(names(nav)).toEqual(['Workspace', 'Requests', 'Scenarios', 'Check Conformance', 'Spec Report', 'Contracts'])
    expect(names(nav.nextElementSibling!).slice(0, 3)).toEqual(['CLI Command Builder', 'Settings', 'Help'])
  })

  it('lights exactly the icon the app names, whatever kind it is', () => {
    for (const [tab, name] of [['workspace', 'Workspace'], ['explorer', 'Requests'], ['scenarios', 'Scenarios'], ['coverage', 'Contracts'], ['conformance', 'Check Conformance'], ['cli', 'CLI Command Builder']] as const) {
      const { unmount } = setup({ activeTab: tab })
      expect(document.querySelectorAll('[aria-current="page"]')).toHaveLength(1)
      expect(screen.getByRole('button', { name })).toHaveAttribute('aria-current', 'page')
      unmount()
    }
    setup({ activeTab: 'coverage' })
    expect(screen.queryByRole('button', { name: 'History' })).not.toBeInTheDocument()
  })

  it('reports tab clicks', () => {
    const { props } = setup()
    fireEvent.click(screen.getByRole('button', { name: 'Scenarios' }))
    fireEvent.click(screen.getByRole('button', { name: 'Contracts' }))
    fireEvent.click(screen.getByRole('button', { name: 'Workspace' }))
    fireEvent.click(screen.getByRole('button', { name: 'Check Conformance' }))
    fireEvent.click(screen.getByRole('button', { name: 'CLI Command Builder' }))
    expect(props.onTabClick).toHaveBeenNthCalledWith(1, 'scenarios')
    expect(props.onTabClick).toHaveBeenNthCalledWith(2, 'coverage')
    expect(props.onTabClick).toHaveBeenNthCalledWith(3, 'workspace')
    expect(props.onTabClick).toHaveBeenNthCalledWith(4, 'conformance')
    expect(props.onTabClick).toHaveBeenNthCalledWith(5, 'cli')
  })

  it('opens settings and help', () => {
    const { props } = setup()
    fireEvent.click(screen.getByRole('button', { name: 'Settings' }))
    fireEvent.click(screen.getByRole('button', { name: 'Help' }))
    expect(props.onShowSettings).toHaveBeenCalledTimes(1)
    expect(props.onShowHelp).toHaveBeenCalledTimes(1)
  })

  it('toggles expansion', () => {
    const { props } = setup()
    fireEvent.click(screen.getByTitle('Expand rail'))
    expect(props.onToggleExpanded).toHaveBeenCalledTimes(1)
  })

  it('is narrow and label-free when collapsed', () => {
    const { container } = setup()
    expect((container.firstChild as HTMLElement).style.width).toBe('44px')
    expect(screen.queryByText('Collapse')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Requests' })).toHaveAttribute('title', 'Requests')
  })

  it('shows labels and no tooltips when expanded', () => {
    const { container } = setup({ expanded: true })
    const rail = container.firstChild as HTMLElement
    expect(rail.style.width).toBe('max-content')
    expect(rail.style.minWidth).toBe('184px')
    expect(rail.style.maxWidth).toBe('40vw')
    expect(screen.getByText('Requests')).toBeInTheDocument()
    expect(screen.getByText('Contracts')).toBeInTheDocument()
    expect(screen.getByText('Collapse')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Requests' })).not.toHaveAttribute('title')
    expect(screen.getByTitle('Collapse rail')).toBeInTheDocument()
  })

  it('hides the demo indicator unless the demo server is running', () => {
    setup()
    expect(screen.queryByRole('button', { name: 'Stop demo server' })).not.toBeInTheDocument()
  })

  it('shows a stop-demo control while the demo runs', () => {
    const onStopDemo = vi.fn()
    setup({ demoRunning: true, onStopDemo })
    fireEvent.click(screen.getByRole('button', { name: 'Stop demo server' }))
    expect(onStopDemo).toHaveBeenCalledTimes(1)
    expect(screen.queryByText('Stop Demo')).not.toBeInTheDocument()
  })

  it('labels the stop-demo control when expanded', () => {
    setup({ demoRunning: true, expanded: true })
    expect(screen.getByText('Stop Demo')).toBeInTheDocument()
  })
})
