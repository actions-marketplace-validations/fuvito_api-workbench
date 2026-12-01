import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor, within } from '@testing-library/react'
import { SandboxPanel } from './SandboxPanel'
import type { SandboxExample, SandboxRun } from '@/lib/bridge'

const bridge = vi.hoisted(() => ({
  getSandbox: vi.fn(), chooseSandboxFolder: vi.fn(), checkSandboxServer: vi.fn(), getSandboxCLI: vi.fn(),
  sandboxCommandHelp: vi.fn(), runSandboxExample: vi.fn(), stopSandboxRun: vi.fn(),
}))
vi.mock('@/lib/bridge', () => bridge)

const example = (over: Partial<SandboxExample>): SandboxExample => ({
  id: 'ok/conform-read-only', group: 'conform', family: 'ok', note: 'Only reads are sent.', reference: 'CS-NC-007',
  command: 'clrsig conform specs/ok.yaml --read-only', exit: 0, contains: 'PASSED', notContains: '', maxSeconds: 0,
  notChecked: [], unavailable: '', ...over,
})
const examples = [
  example({}),
  example({ id: 'ok/conform-tags', note: 'Tags.', reference: '', exit: 2 }),
  example({ id: 'ok/run-seed', group: 'run', note: '', reference: '' }),
  example({ id: 'x/big', group: 'generate', unavailable: 'it needs a generated document' }),
]
const result = (over: Partial<SandboxRun> = {}): SandboxRun => ({
  exit: 0, output: 'PASSED 33', durationMs: 1200, verdict: 'expected', reasons: [], stopped: false, cut: false, ...over,
})

describe('SandboxPanel', () => {
  const onClose = vi.fn()
  beforeEach(() => {
    vi.clearAllMocks()
    bridge.getSandbox.mockResolvedValue({ baseUrl: 'http://127.0.0.1:8080', repo: '', folder: '/work/sandbox', examples })
    bridge.checkSandboxServer.mockResolvedValue({ running: true, detail: 'answered 200' })
    bridge.getSandboxCLI.mockImplementation((s: string) => Promise.resolve({ version: `clrsig ${s}`, path: '/tmp/clrsig' }))
    bridge.sandboxCommandHelp.mockResolvedValue('Usage: clrsig conform')
    bridge.runSandboxExample.mockResolvedValue(result())
    bridge.stopSandboxRun.mockResolvedValue(undefined)
    bridge.chooseSandboxFolder.mockResolvedValue({ baseUrl: '', repo: '', folder: '/other', examples: [] })
  })

  const open = async () => {
    render(<SandboxPanel onClose={onClose} />)
    await screen.findByRole('button', { name: 'conform-read-only' })
  }
  const pick = (name: string) => fireEvent.click(screen.getByRole('button', { name }))
  const region = (name: string) => within(screen.getByRole('region', { name }))

  it('starts with how to read a result, and says which clrsig and server it uses', async () => {
    await open()
    expect(screen.getByText('Two different questions')).toBeInTheDocument()
    expect(await screen.findByTestId('sandbox-cli')).toHaveTextContent('clrsig repository')
    expect(screen.getByRole('status', { name: 'Sandbox server' })).toHaveTextContent('Server running')
    expect(screen.queryByRole('region', { name: 'How to start the sandbox' })).not.toBeInTheDocument()
    expect(bridge.runSandboxExample).not.toHaveBeenCalled()
  })

  it('makes room for an example, and brings the start commands back on request', async () => {
    bridge.checkSandboxServer.mockResolvedValue({ running: false, detail: 'nothing answered' })
    await open()
    await screen.findByRole('region', { name: 'How to start the sandbox' })
    pick('conform-read-only')
    expect(screen.queryByRole('region', { name: 'How to start the sandbox' })).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'How to start' }))
    expect(screen.getByRole('region', { name: 'How to start the sandbox' })).toBeInTheDocument()
  })

  it('shows the start commands while the server is not running, and hides them on request', async () => {
    bridge.checkSandboxServer.mockResolvedValue({ running: false, detail: 'nothing answered' })
    await open()
    const how = await screen.findByRole('region', { name: 'How to start the sandbox' })
    expect(how).toHaveTextContent('uv run python -m app')
    fireEvent.click(screen.getByRole('button', { name: 'How to start' }))
    expect(screen.queryByRole('region', { name: 'How to start the sandbox' })).not.toBeInTheDocument()
  })

  it('groups the examples by command and searches them', async () => {
    await open()
    expect(screen.getByRole('button', { name: /^conform\s*2$/ })).toHaveAttribute('aria-expanded', 'true')
    fireEvent.click(screen.getByRole('button', { name: /^conform\s*2$/ }))
    expect(screen.queryByRole('button', { name: 'conform-read-only' })).not.toBeInTheDocument()
    fireEvent.change(screen.getByRole('textbox', { name: 'Search examples' }), { target: { value: 'cs-nc-007' } })
    expect(screen.getByRole('button', { name: 'conform-read-only' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'run-seed' })).not.toBeInTheDocument()
    fireEvent.change(screen.getByRole('textbox', { name: 'Search examples' }), { target: { value: 'zzz' } })
    expect(screen.getByText('No example matches.')).toBeInTheDocument()
  })

  it('explains an example before anything runs', async () => {
    await open()
    pick('conform-read-only')
    expect(region('What this example shows').getByText('Only reads are sent.')).toBeInTheDocument()
    expect(region('Command').getByText('clrsig conform specs/ok.yaml --read-only')).toBeInTheDocument()
    expect(region('Expected').getByText('exit 0')).toBeInTheDocument()
    expect(region('Result').getByText('Not run yet.')).toBeInTheDocument()
    expect(bridge.runSandboxExample).not.toHaveBeenCalled()
    pick('run-seed')
    expect(region('What this example shows').getByText(/no note for this one/)).toBeInTheDocument()
  })

  it('runs the chosen example and shows the exit code apart from the verdict', async () => {
    bridge.runSandboxExample.mockResolvedValue(result({ exit: 2, verdict: 'expected' }))
    await open()
    pick('conform-tags')
    pick('Run')
    expect(await region('Result').findByText('exit 2')).toBeInTheDocument()
    expect(region('Result').getByText('As expected')).toBeInTheDocument()
    expect(screen.getByTestId('sandbox-output')).toHaveTextContent('PASSED 33')
    expect(bridge.runSandboxExample).toHaveBeenCalledWith('ok/conform-tags', 'repository')
    expect(within(screen.getByRole('navigation', { name: 'Examples' })).getByLabelText('As expected')).toBeInTheDocument()
  })

  it.each([
    ['unexpected', 'Not as expected'], ['partly', 'Partly checked'], ['unchecked', 'Not checked'],
  ] as const)('says %s with its reason', async (verdict, label) => {
    bridge.runSandboxExample.mockResolvedValue(result({ verdict, reasons: ['the reason'] }))
    await open()
    pick('conform-read-only')
    pick('Run')
    expect(await region('Result').findByText(label)).toBeInTheDocument()
    expect(region('Result').getByText('the reason')).toBeInTheDocument()
  })

  it('shows why a run did not happen, without an exit code', async () => {
    bridge.runSandboxExample.mockRejectedValue(new Error('boom'))
    await open()
    pick('conform-read-only')
    pick('Run')
    expect(await region('Result').findByText(/boom/)).toBeInTheDocument()
    expect(region('Result').queryByText(/^exit /)).not.toBeInTheDocument()
    expect(region('Result').getByText('Not checked')).toBeInTheDocument()
  })

  it('offers Stop while running and runs one at a time', async () => {
    let finish: (r: SandboxRun) => void = () => {}
    bridge.runSandboxExample.mockReturnValue(new Promise<SandboxRun>(r => { finish = r }))
    await open()
    pick('conform-read-only')
    pick('Run')
    fireEvent.click(screen.getByRole('button', { name: 'Stop' }))
    expect(bridge.stopSandboxRun).toHaveBeenCalled()
    expect(screen.getByRole('radio', { name: 'Installed' })).toBeDisabled()
    pick('conform-tags')
    expect(screen.getByRole('button', { name: 'Run' })).toBeDisabled()
    finish(result())
    await waitFor(() => expect(screen.getByRole('button', { name: 'Run' })).toBeEnabled())
  })

  it('drops earlier results when another clrsig is chosen', async () => {
    await open()
    pick('conform-read-only')
    pick('Run')
    await region('Result').findByText('As expected')
    fireEvent.click(screen.getByRole('radio', { name: 'Installed' }))
    expect(region('Result').getByText('Not run yet.')).toBeInTheDocument()
    await waitFor(() => expect(screen.getByTestId('sandbox-cli')).toHaveTextContent('clrsig installed'))
  })

  it('does not offer Run for an example that cannot run here', async () => {
    await open()
    pick('big')
    expect(screen.getByText(/cannot be run here: it needs a generated document/)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Run' })).not.toBeInTheDocument()
  })

  it('reads the command help only when it is opened', async () => {
    await open()
    pick('conform-read-only')
    expect(bridge.sandboxCommandHelp).not.toHaveBeenCalled()
    const details = screen.getByText(/its own help/).closest('details')!
    details.open = true
    fireEvent(details, new Event('toggle'))
    expect(await screen.findByText('Usage: clrsig conform')).toBeInTheDocument()
    expect(bridge.sandboxCommandHelp).toHaveBeenCalledWith('repository', 'conform')
  })

  it('says what is wrong when clrsig cannot be used or the folder is wrong', async () => {
    bridge.getSandboxCLI.mockResolvedValue({ version: '', path: '', error: 'building failed' })
    bridge.getSandbox.mockResolvedValue({ baseUrl: '', repo: '', folder: '', examples: [], error: 'wrong folder' })
    render(<SandboxPanel onClose={onClose} />)
    expect(await screen.findByText('clrsig cannot be used: building failed')).toBeInTheDocument()
    expect(screen.getByText('wrong folder')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Choose folder' }))
    expect(await screen.findByText('/other')).toBeInTheDocument()
  })

  it('closes on Escape, and stops a run when it goes away', async () => {
    const view = render(<SandboxPanel onClose={onClose} />)
    fireEvent.keyDown(window, { key: 'Escape' })
    expect(onClose).toHaveBeenCalled()
    view.unmount()
    expect(bridge.stopSandboxRun).toHaveBeenCalled()
  })
})
