import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { SpecReportDialog } from './SpecReportDialog'

const bridge = vi.hoisted(() => ({ getSpecReport: vi.fn(), exportSpecReport: vi.fn(), pickSpecFile: vi.fn(), saveContentToFile: vi.fn() }))
vi.mock('@/lib/bridge', () => bridge)

const refused = {
  source: 'api.yaml', loads: false, errors: 1, warnings: 105, possible: 1,
  groups: [
    { check: 'CS-SPEC-006', title: 'Document that breaks the OpenAPI rules', severity: 'error', why: 'Not loaded.', fix: 'Correct it.', total: 1, items: [{ what: 'no description', fix: 'Correct it.', line: 5 }] },
    { check: 'CS-SPEC-003', title: 'Example', severity: 'warning', why: 'Test data.', fix: '', total: 105, items: [{ what: 'schema S', fix: 'Correct the default.', line: 0 }] },
    { check: 'CS-SPEC-007', title: 'Component nothing refers to', severity: 'possible', why: 'May be intended.', fix: 'Remove it.', total: 1, items: [{ what: 'schema Left', fix: 'Remove it.', line: 9 }] },
  ],
}

describe('SpecReportDialog', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    bridge.getSpecReport.mockResolvedValue(refused)
    bridge.exportSpecReport.mockResolvedValue({ content: '<html>' })
  })

  it('says whether the spec loads, lists the findings and how many are only in the download', async () => {
    render(<SpecReportDialog source={{ specPath: '/ws/api.yaml' }} onClose={() => {}} />)
    expect(await screen.findByTestId('spec-report-verdict')).toHaveTextContent('The spec does not load: 1 error, 105 warnings, 1 possible problem')
    const dialog = screen.getByRole('dialog', { name: 'Spec report' })
    expect(dialog).toHaveTextContent('there may be more')
    expect(dialog).toHaveTextContent('may or may not be errors')
    expect(dialog).toHaveTextContent('1 possible problemCS-SPEC-007')
    expect(dialog).toHaveTextContent('line 5')
    expect(dialog).toHaveTextContent('Fix: Correct the default.')
    expect(dialog).toHaveTextContent('104 more are in the downloaded report.')
  })

  it('asks for an address or a file when it is not told which spec', async () => {
    bridge.pickSpecFile.mockResolvedValue({ path: '/elsewhere/big.json' })
    render(<SpecReportDialog onClose={() => {}} />)
    expect(bridge.getSpecReport).not.toHaveBeenCalled()
    const show = screen.getByRole('button', { name: 'Show report' })
    expect(show).toBeDisabled()
    fireEvent.change(screen.getByLabelText('Spec address or file'), { target: { value: ' https://specs.test/api.json ' } })
    fireEvent.click(show)
    expect(await screen.findByTestId('spec-report-verdict')).toBeInTheDocument()
    expect(bridge.getSpecReport).toHaveBeenLastCalledWith({ specPath: 'https://specs.test/api.json' })
    fireEvent.click(screen.getByRole('button', { name: 'Browse…' }))
    await waitFor(() => expect(bridge.getSpecReport).toHaveBeenLastCalledWith({ specPath: '/elsewhere/big.json' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Download Markdown' }))
    await waitFor(() => expect(bridge.exportSpecReport).toHaveBeenCalledWith({ specPath: '/elsewhere/big.json' }, 'markdown'))
  })

  it('downloads the whole report', async () => {
    render(<SpecReportDialog source={{ scenarioPath: '/ws/s.yaml' }} onClose={() => {}} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Download HTML' }))
    await waitFor(() => expect(bridge.saveContentToFile).toHaveBeenCalledWith('<html>', 'spec-report.html'))
    expect(bridge.exportSpecReport).toHaveBeenCalledWith({ scenarioPath: '/ws/s.yaml' }, 'html')
  })

  it('shows why a spec cannot be read, and closes with Escape', async () => {
    bridge.getSpecReport.mockResolvedValue({ error: 'reading spec: not there', groups: [] })
    const onClose = vi.fn()
    render(<SpecReportDialog source={{ specPath: '/ws/x.yaml' }} onClose={onClose} />)
    expect(await screen.findByRole('alert')).toHaveTextContent('not there')
    expect(screen.queryByRole('button', { name: 'Download HTML' })).not.toBeInTheDocument()
    fireEvent.keyDown(window, { key: 'Escape' })
    expect(onClose).toHaveBeenCalled()
  })
})
