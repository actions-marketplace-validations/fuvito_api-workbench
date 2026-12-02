import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { SettingsPanel, portProblem } from './SettingsPanel'
import type { AppSettings } from '@/lib/bridge'

const defaults: AppSettings = { theme: 'light', fontSize: 13, defaultTimeoutMs: 30000, proxyUrl: '', tlsSkipVerify: false, telemetryEnabled: false }

function setup(settings: AppSettings = defaults, withPreview = true) {
  const h = { onSave: vi.fn(), onReset: vi.fn(), onClose: vi.fn(), onPreview: withPreview ? vi.fn() : undefined }
  render(<SettingsPanel settings={settings} {...h} />)
  return h
}

const modifiedDots = () => screen.queryAllByTitle('Modified from default')

describe('SettingsPanel', () => {
  it('starts from the supplied settings and flags nothing as modified at defaults', () => {
    setup()
    expect((screen.getByDisplayValue('Light') as HTMLSelectElement).value).toBe('light')
    expect(screen.getByText('Font size — 13px')).toBeInTheDocument()
    expect(modifiedDots()).toHaveLength(0)
  })

  it('flags every setting that differs from the defaults', () => {
    setup({ theme: 'dark', fontSize: 16, defaultTimeoutMs: 1000, proxyUrl: 'http://p:1', tlsSkipVerify: true, telemetryEnabled: true })
    expect(modifiedDots()).toHaveLength(6)
  })

  it('previews each change live and updates the modified marker', () => {
    const h = setup()
    fireEvent.change(screen.getByDisplayValue('Light'), { target: { value: 'dark' } })
    expect(h.onPreview).toHaveBeenLastCalledWith({ ...defaults, theme: 'dark' })
    expect(modifiedDots()).toHaveLength(1)

    fireEvent.change(screen.getByRole('slider'), { target: { value: '18' } })
    expect(h.onPreview).toHaveBeenLastCalledWith({ ...defaults, theme: 'dark', fontSize: 18 })
    expect(screen.getByText('Font size — 18px')).toBeInTheDocument()

    fireEvent.change(screen.getByPlaceholderText('30000'), { target: { value: '5000' } })
    expect(h.onPreview).toHaveBeenLastCalledWith(expect.objectContaining({ defaultTimeoutMs: 5000 }))

    const boxes = screen.getAllByRole('checkbox')
    const [tls, telemetry] = boxes.slice(-2)
    fireEvent.click(tls)
    fireEvent.click(telemetry)
    expect(h.onPreview).toHaveBeenLastCalledWith(expect.objectContaining({ tlsSkipVerify: true, telemetryEnabled: true }))
  })

  it('works without a preview callback', () => {
    setup(defaults, false)
    expect(() => fireEvent.change(screen.getByDisplayValue('Light'), { target: { value: 'dark' } })).not.toThrow()
  })

  it('saves the edited settings and closes', () => {
    const h = setup()
    fireEvent.change(screen.getByPlaceholderText('http://proxy.example.com:8080'), { target: { value: ' http://proxy.test:3128 ' } })
    fireEvent.click(screen.getByText('Save'))
    expect(h.onSave).toHaveBeenCalledWith({ ...defaults, proxyUrl: ' http://proxy.test:3128 ' })
    expect(h.onClose).toHaveBeenCalled()
  })

  it('rejects an invalid proxy URL without saving, and clears the error when edited', () => {
    const h = setup()
    const input = screen.getByPlaceholderText('http://proxy.example.com:8080')
    fireEvent.change(input, { target: { value: 'not a url' } })
    fireEvent.click(screen.getByText('Save'))
    expect(screen.getByText(/Enter a valid URL/)).toBeInTheDocument()
    expect(h.onSave).not.toHaveBeenCalled()
    expect(h.onClose).not.toHaveBeenCalled()
    expect(input.className).toContain('border-red-500')

    fireEvent.change(input, { target: { value: 'http://ok.test' } })
    expect(screen.queryByText(/Enter a valid URL/)).not.toBeInTheDocument()
    fireEvent.click(screen.getByText('Save'))
    expect(h.onSave).toHaveBeenCalledTimes(1)
  })

  it('allows saving with an empty or whitespace proxy', () => {
    const h = setup()
    fireEvent.change(screen.getByPlaceholderText('http://proxy.example.com:8080'), { target: { value: '   ' } })
    fireEvent.click(screen.getByText('Save'))
    expect(h.onSave).toHaveBeenCalled()
  })

  it('cancel and the close icon close without saving', () => {
    const h = setup()
    fireEvent.click(screen.getByText('Cancel'))
    fireEvent.click(screen.getByLabelText('Close settings'))
    expect(h.onClose).toHaveBeenCalledTimes(2)
    expect(h.onSave).not.toHaveBeenCalled()
  })

  it('reset delegates to the parent', () => {
    const h = setup()
    fireEvent.click(screen.getByText('Reset to defaults'))
    expect(h.onReset).toHaveBeenCalledTimes(1)
  })
})

describe('SettingsPanel — client certificates', () => {
  it('edits the three file paths and saves them', () => {
    const h = setup()
    fireEvent.change(screen.getByLabelText('Client certificate file'), { target: { value: '/c/client.pem' } })
    fireEvent.change(screen.getByLabelText('Client key file'), { target: { value: '/c/client.key' } })
    fireEvent.change(screen.getByLabelText('CA certificate file'), { target: { value: '${CA_FILE}' } })
    fireEvent.click(screen.getByRole('button', { name: /save/i }))
    expect(h.onSave).toHaveBeenCalledWith(expect.objectContaining({
      clientCertFile: '/c/client.pem', clientKeyFile: '/c/client.key', caFile: '${CA_FILE}',
    }))
  })

  it('shows saved paths', () => {
    setup({ ...defaults, clientCertFile: '/c/client.pem' })
    expect((screen.getByLabelText('Client certificate file') as HTMLInputElement).value).toBe('/c/client.pem')
    expect((screen.getByLabelText('Client key file') as HTMLInputElement).value).toBe('')
  })
})

describe('SettingsPanel Dev server ports', () => {
  it('saves the configured ports', () => {
    const h = setup()
    fireEvent.change(screen.getByLabelText('Demo Server port'), { target: { value: '9090' } })
    fireEvent.change(screen.getByLabelText('Conformance Server port'), { target: { value: '9120' } })
    fireEvent.click(screen.getByRole('button', { name: /save/i }))
    expect(h.onSave).toHaveBeenCalledWith(expect.objectContaining({ demoServerPort: 9090, conformanceServerPort: 9120 }))
  })

  it('refuses an out-of-range port or two servers on the same port', () => {
    const h = setup()
    fireEvent.change(screen.getByLabelText('Demo Server port'), { target: { value: '80' } })
    fireEvent.click(screen.getByRole('button', { name: /save/i }))
    expect(screen.getByRole('alert')).toHaveTextContent('between 1024 and 65535')
    expect(h.onSave).not.toHaveBeenCalled()

    fireEvent.change(screen.getByLabelText('Demo Server port'), { target: { value: '9000' } })
    fireEvent.change(screen.getByLabelText('Conformance Server port'), { target: { value: '9000' } })
    fireEvent.click(screen.getByRole('button', { name: /save/i }))
    expect(screen.getByRole('alert')).toHaveTextContent('different ports')
    expect(h.onSave).not.toHaveBeenCalled()
  })

  it('treats 0 as automatic for both', () => {
    expect(portProblem(0, 0)).toBe('')
    expect(portProblem(0, 9000)).toBe('')
    expect(portProblem(1023, 0)).not.toBe('')
    expect(portProblem(70000, 0)).not.toBe('')
  })

  describe('Show in the left bar', () => {
    const box = (name: string) => screen.getByRole('checkbox', { name }) as HTMLInputElement

    it('lists the five sections that can be hidden, all ticked by default, and says what is always shown', () => {
      setup()
      for (const name of ['Requests', 'Scenarios', 'Check Conformance', 'Contracts', 'CLI Command Builder']) {
        expect(box(name).checked).toBe(true)
      }
      expect(screen.getByText(/Workspace, Settings and Help are always shown/)).toBeInTheDocument()
      expect(modifiedDots()).toHaveLength(0)
    })

    it('hides a section when its box is cleared and saves the choice (the Go core puts the names in the bar\'s order)', () => {
      const h = setup()
      fireEvent.click(box('CLI Command Builder'))
      fireEvent.click(box('Scenarios'))
      expect(box('Scenarios').checked).toBe(false)
      fireEvent.click(screen.getByText('Save'))
      expect(h.onSave).toHaveBeenCalledWith(expect.objectContaining({ hiddenSections: ['cli', 'scenarios'] }))
    })

    it('brings a section back when its box is ticked again', () => {
      setup({ ...defaults, hiddenSections: ['cli', 'coverage'] })
      expect(box('CLI Command Builder').checked).toBe(false)
      fireEvent.click(box('CLI Command Builder'))
      expect(box('CLI Command Builder').checked).toBe(true)
      expect(box('Contracts').checked).toBe(false)
    })

    it('has presets that only tick the boxes, and marks the one that matches', () => {
      setup()
      const everything = screen.getByRole('button', { name: 'Everything' })
      expect(everything).toHaveAttribute('aria-pressed', 'true')
      fireEvent.click(screen.getByRole('button', { name: 'Requests only' }))
      expect(box('Requests').checked).toBe(true)
      for (const name of ['Scenarios', 'Check Conformance', 'Contracts', 'CLI Command Builder']) expect(box(name).checked).toBe(false)
      expect(screen.getByRole('button', { name: 'Requests only' })).toHaveAttribute('aria-pressed', 'true')
      expect(everything).toHaveAttribute('aria-pressed', 'false')

      fireEvent.click(screen.getByRole('button', { name: 'Contract Validation' }))
      expect(box('Check Conformance').checked).toBe(false)
      expect(box('Scenarios').checked).toBe(true)
      expect(box('Contracts').checked).toBe(true)

      fireEvent.click(screen.getByRole('button', { name: 'Spec Conformance' }))
      expect(box('Scenarios').checked).toBe(false)
      expect(box('Check Conformance').checked).toBe(true)

      fireEvent.click(everything)
      expect(everything).toHaveAttribute('aria-pressed', 'true')
    })

    it('does not save anything when the dialog is closed with Cancel', () => {
      const h = setup()
      fireEvent.click(box('CLI Command Builder'))
      fireEvent.click(screen.getByText('Cancel'))
      expect(h.onSave).not.toHaveBeenCalled()
      expect(h.onClose).toHaveBeenCalled()
    })
  })
})
