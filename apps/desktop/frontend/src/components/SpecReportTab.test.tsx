import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { SpecReportTab } from './SpecReportTab'
import { SpecReportSidebarPanel } from './SpecReportSidebarPanel'

const bridge = vi.hoisted(() => ({ getConformContext: vi.fn(), getSpecReport: vi.fn(), exportSpecReport: vi.fn(), pickSpecFile: vi.fn(), saveContentToFile: vi.fn() }))
vi.mock('@/lib/bridge', () => bridge)

const refused = {
  source: 'api.yaml', loads: false, errors: 1, warnings: 105, possible: 1,
  groups: [
    { check: 'CS-SPEC-006', title: 'Document that breaks the OpenAPI rules', severity: 'error', why: 'Not loaded.', fix: 'Correct it.', total: 1, items: [{ what: 'no description', fix: 'Correct it.', line: 5 }] },
    { check: 'CS-SPEC-003', title: 'Example', severity: 'warning', why: 'Test data.', fix: '', total: 105, items: [{ what: 'schema S', fix: 'Correct the default.', line: 0 }] },
    { check: 'CS-SPEC-007', title: 'Component nothing refers to', severity: 'possible', why: 'May be intended.', fix: 'Remove it.', total: 1, items: [{ what: 'schema Left', fix: 'Remove it.', line: 9 }] },
  ],
}
const specs = [{ path: '/ws/api.yaml', label: 'specs/api.yaml' }]

describe('SpecReportTab', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    bridge.getConformContext.mockResolvedValue({ specs })
    bridge.getSpecReport.mockResolvedValue(refused)
    bridge.exportSpecReport.mockResolvedValue({ content: '<html>' })
  })

  it('reads nothing until asked, then reports on the chosen workspace spec', async () => {
    const onSelectionChange = vi.fn()
    render(<SpecReportTab onSelectionChange={onSelectionChange} />)
    await screen.findByRole('option', { name: 'specs/api.yaml' })
    expect(bridge.getSpecReport).not.toHaveBeenCalled()
    fireEvent.change(screen.getByLabelText('Spec in this workspace'), { target: { value: '/ws/api.yaml' } })
    expect(await screen.findByTestId('spec-report-verdict')).toHaveTextContent('The spec does not load: 1 error, 105 warnings, 1 possible problem')
    const page = screen.getByTestId('spec-report-page')
    expect(page).toHaveTextContent('there may be more')
    expect(page).toHaveTextContent('may or may not be errors')
    expect(page).toHaveTextContent('1 possible problemCS-SPEC-007')
    expect(page).toHaveTextContent('line 5')
    expect(page).toHaveTextContent('Fix: Correct the default.')
    expect(page).toHaveTextContent('104 more are in the downloaded report.')
    expect(onSelectionChange).toHaveBeenLastCalledWith('/ws/api.yaml')
  })

  it('says which workspace specs are too large to be listed', async () => {
    bridge.getConformContext.mockResolvedValue({ specs, specsTooLarge: ['specs/huge.yaml'] })
    render(<SpecReportTab />)
    expect(await screen.findByText(/Left out, larger than 64 MB: specs\/huge\.yaml/)).toBeInTheDocument()
  })

  it('takes an address or a picked file, and downloads the whole report', async () => {
    bridge.pickSpecFile.mockResolvedValue({ path: '/elsewhere/big.json' })
    render(<SpecReportTab />)
    const show = screen.getByRole('button', { name: 'Show report' })
    expect(show).toBeDisabled()
    fireEvent.change(screen.getByLabelText('Or any spec, by address or file'), { target: { value: ' https://specs.test/api.json ' } })
    fireEvent.click(show)
    expect(await screen.findByTestId('spec-report-verdict')).toBeInTheDocument()
    expect(bridge.getSpecReport).toHaveBeenLastCalledWith({ specPath: 'https://specs.test/api.json' })
    fireEvent.click(screen.getByRole('button', { name: 'Browse…' }))
    await waitFor(() => expect(bridge.getSpecReport).toHaveBeenLastCalledWith({ specPath: '/elsewhere/big.json' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Download Markdown' }))
    await waitFor(() => expect(bridge.saveContentToFile).toHaveBeenCalledWith('<html>', 'spec-report.md'))
    expect(bridge.exportSpecReport).toHaveBeenCalledWith({ specPath: '/elsewhere/big.json' }, 'markdown')
  })

  it('reports on what another page asks for, again when asked again, and says why a spec cannot be read', async () => {
    const { rerender } = render(<SpecReportTab request={{ id: 1, scenarioPath: '/ws/s.yaml' }} />)
    expect(await screen.findByTestId('spec-report-verdict')).toBeInTheDocument()
    expect(bridge.getSpecReport).toHaveBeenLastCalledWith({ specPath: undefined, scenarioPath: '/ws/s.yaml' })
    bridge.getSpecReport.mockResolvedValue({ error: 'reading spec: not there', groups: [] })
    rerender(<SpecReportTab request={{ id: 2, specPath: '/ws/api.yaml' }} />)
    expect(await screen.findByRole('alert')).toHaveTextContent('not there')
    expect(screen.queryByRole('button', { name: 'Download HTML' })).not.toBeInTheDocument()
  })

  it('lists the workspace specs in its sidebar', async () => {
    const onSelectSpec = vi.fn()
    render(<SpecReportSidebarPanel workspacePath="/ws" selectedSpec="" onSelectSpec={onSelectSpec} />)
    fireEvent.click(await screen.findByRole('button', { name: 'specs/api.yaml' }))
    expect(onSelectSpec).toHaveBeenCalledWith('/ws/api.yaml')
  })
})
