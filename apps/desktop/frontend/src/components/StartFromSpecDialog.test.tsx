import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, act } from '@testing-library/react'
import type { SpecStartResult } from '@/lib/bridge'

vi.mock('@/lib/bridge', () => ({
  pickSpecStartFile: vi.fn(), pickSpecStartFolder: vi.fn(), inspectStartSpec: vi.fn(), previewSpecStart: vi.fn(), createFromSpec: vi.fn(),
}))

import * as bridge from '@/lib/bridge'
import { StartFromSpecDialog } from './StartFromSpecDialog'

const b = vi.mocked(bridge)

const made: SpecStartResult = {
  folder: '/work/pets', spec: 'specs/pets.yaml', requests: 2,
  created: ['clrsig.yaml', 'environments/local.yaml', 'specs/pets.yaml'], kept: [],
  needed: [{ name: 'token', secret: true, usedBy: ['POST /pets', 'GET /pets/{id}', 'DELETE /pets/{id}'] }],
}

beforeEach(() => {
  vi.resetAllMocks()
  b.inspectStartSpec.mockResolvedValue({ title: 'Pets', version: '1', operations: 3, reads: 2, servers: ['https://pets.test', 'http://localhost:9'] })
  b.previewSpecStart.mockResolvedValue(made)
  b.createFromSpec.mockResolvedValue(made)
  b.pickSpecStartFile.mockResolvedValue('/downloads/pets.yaml')
  b.pickSpecStartFolder.mockResolvedValue('/work/pets')
})

function setup(suggestedFolder?: string) {
  const h = { onClose: vi.fn(), onOpen: vi.fn() }
  render(<StartFromSpecDialog suggestedFolder={suggestedFolder} {...h} />)
  const click = async (name: RegExp | string) => { await act(async () => { fireEvent.click(screen.getByRole('button', { name })) }) }
  const type = (label: RegExp, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } })
  return { ...h, click, type }
}

describe('StartFromSpecDialog', () => {
  it('goes from a spec file to a workspace, writing nothing before Create', async () => {
    const d = setup()
    expect(screen.getByRole('button', { name: 'Preview' })).toBeDisabled()
    await d.click(/Choose file/)
    expect(b.inspectStartSpec).toHaveBeenCalledWith('/downloads/pets.yaml')
    expect(screen.getByTestId('spec-info')).toHaveTextContent('Pets 1: 3 operations, 2 of them reading.')
    expect(screen.getByLabelText(/Server the requests/)).toHaveValue('https://pets.test')
    expect(screen.getByRole('button', { name: 'Create' })).toBeDisabled()

    await d.click(/Choose folder/)
    await d.click('Preview')
    expect(b.previewSpecStart).toHaveBeenCalledWith({ source: '/downloads/pets.yaml', folder: '/work/pets', server: 'https://pets.test' })
    expect(b.createFromSpec).not.toHaveBeenCalled()
    expect(screen.getByRole('region', { name: 'Preview' })).toHaveTextContent('Nothing is written yet')
    expect(screen.getByRole('list', { name: 'To be made' })).toHaveTextContent('environments/local.yaml')
    expect(screen.getByRole('list', { name: 'Values still needed' })).toHaveTextContent('token (a credential) used by POST /pets, GET /pets/{id} and 1 more')

    await d.click('Create')
    expect(screen.getByRole('heading', { name: 'Workspace made' })).toBeInTheDocument()
    expect(screen.getByRole('dialog')).toHaveTextContent('Nothing was sent to the API')
    await d.click('Open and Check Conformance')
    expect(d.onOpen).toHaveBeenCalledWith('/work/pets', true)
  })

  it('asks for a new preview when something changes, so Create never makes what was not shown', async () => {
    const d = setup('/work/pets')
    await d.click(/Choose file/)
    expect(screen.getByLabelText(/Folder for the workspace/)).toHaveValue('/work/pets')
    await d.click('Preview')
    expect(screen.getByRole('button', { name: 'Create' })).toBeEnabled()
    d.type(/Server the requests/, 'http://localhost:9')
    expect(screen.queryByRole('region', { name: 'Preview' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Create' })).toBeDisabled()
  })

  it('shows why a spec or a folder cannot be used, and keeps the form', async () => {
    b.inspectStartSpec.mockResolvedValueOnce({ title: '', version: '', operations: 0, reads: 0, servers: [], error: 'this is a Swagger 2.0 spec' })
    const d = setup('/work/pets')
    d.type(/OpenAPI spec/, 'old.yaml')
    await d.click('Read spec')
    expect(screen.getByRole('alert')).toHaveTextContent('Swagger 2.0')
    expect(screen.queryByLabelText(/Server the requests/)).not.toBeInTheDocument()

    d.type(/OpenAPI spec/, 'pets.yaml')
    await d.click('Read spec')
    b.previewSpecStart.mockResolvedValueOnce({ ...made, created: [], error: 'choose a folder' })
    await d.click('Preview')
    expect(screen.getByRole('alert')).toHaveTextContent('choose a folder')
    expect(screen.getByRole('button', { name: 'Create' })).toBeDisabled()

    b.previewSpecStart.mockResolvedValueOnce({ ...made, created: [], kept: ['clrsig.yaml'], needed: [] })
    await d.click('Preview')
    expect(screen.getByRole('region', { name: 'Preview' })).toHaveTextContent('Nothing to make')
    expect(screen.getByRole('button', { name: 'Create' })).toBeDisabled()
  })

  it('does not suggest that a spec is needed to check that something still works', () => {
    setup()
    const text = screen.getByRole('dialog').textContent ?? ''
    expect(text).toContain('a scenario needs no spec')
    expect(text).not.toMatch(/spec is required|you need a spec/i)
  })
})
