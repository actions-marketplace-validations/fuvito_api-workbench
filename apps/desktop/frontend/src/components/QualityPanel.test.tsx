import { describe, it, expect } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { QualityPanel } from './QualityPanel'
import type { QualityReport } from '@/lib/bridge'

const empty: QualityReport = { neverExercised: [], happyPathOnly: [], securedNeverAuthed: [], errorsNeverTriggered: [] }
const full: QualityReport = {
  neverExercised: ['DELETE /users/{id}'],
  happyPathOnly: ['GET /users', 'POST /users'],
  securedNeverAuthed: ['GET /admin'],
  errorsNeverTriggered: [{ operation: 'GET /users', missing: [404, 500] }],
}

describe('QualityPanel — full view', () => {
  it('celebrates when there is nothing to report', () => {
    render(<QualityPanel quality={empty} />)
    expect(screen.getByText('Quality signals clear')).toBeInTheDocument()
  })

  it('tolerates missing arrays from the backend', () => {
    render(<QualityPanel quality={{} as QualityReport} />)
    expect(screen.getByText('Quality signals clear')).toBeInTheDocument()
  })

  it('counts each operation with a gap once, uncovered ones included', () => {
    const q = { ...empty, neverExercised: ['GET /never'], happyPathOnly: ['GET /a'], securedNeverAuthed: ['GET /a', 'GET /b'], errorsNeverTriggered: [{ operation: 'GET /a', missing: [404] }] }
    render(<QualityPanel quality={q} />)
    expect(screen.getByText('3 operations with gaps')).toBeInTheDocument()
    expect(screen.getByText('only 2xx seen')).toBeInTheDocument()
    expect(screen.queryByText('Happy-path only')).not.toBeInTheDocument()
  })

  it('uses the singular for one operation', () => {
    render(<QualityPanel quality={{ ...empty, happyPathOnly: ['GET /a'] }} />)
    expect(screen.getByText('1 operation with gaps')).toBeInTheDocument()
  })

  it('counts uncovered operations without listing them again', () => {
    render(<QualityPanel quality={{ ...empty, neverExercised: ['GET /a'] }} />)
    expect(screen.getByText('1 operation with gaps')).toBeInTheDocument()
    expect(screen.getByText('Includes 1 not covered operation, listed in the table above.')).toBeInTheDocument()
    expect(screen.queryByText('/a')).not.toBeInTheDocument()
    expect(screen.queryByText('Quality signals clear')).not.toBeInTheDocument()
  })

  it('opens the three issue sections by default and shows their operations', () => {
    render(<QualityPanel quality={full} />)
    expect(screen.getByText('POST')).toBeInTheDocument()
    expect(screen.getByText('/admin')).toBeInTheDocument()
    expect(screen.getByText('Never triggered:')).toBeInTheDocument()
    expect(screen.getByText('404')).toBeInTheDocument()
    expect(screen.getByText('500')).toBeInTheDocument()
  })

  it('collapses an open section when its header is clicked', () => {
    render(<QualityPanel quality={full} />)
    fireEvent.click(screen.getByText('Secured — never tested with auth'))
    expect(screen.queryByText('/admin')).not.toBeInTheDocument()
  })

  it('omits sections that have no entries', () => {
    render(<QualityPanel quality={{ ...empty, happyPathOnly: ['GET /a'] }} />)
    expect(screen.queryByText('Secured — never tested with auth')).not.toBeInTheDocument()
  })

  it('renders operations without a path or with an unknown method', () => {
    render(<QualityPanel quality={{ ...empty, happyPathOnly: ['WEIRD', 'TRACE /x'] }} />)
    expect(screen.getByText('WEIRD')).toBeInTheDocument()
    expect(screen.getByText('TRACE')).toBeInTheDocument()
  })
})

describe('QualityPanel — compact', () => {
  it('renders nothing when clear', () => {
    const { container } = render(<QualityPanel quality={empty} compact />)
    expect(container).toBeEmptyDOMElement()
  })

  it('summarises every kind of gap on one line', () => {
    render(<QualityPanel quality={full} compact />)
    expect(screen.getByText(/operations? with gaps: 1 not covered · .* with untriggered errors .*· 1 auth gap/)).toBeInTheDocument()
  })

  it('lists only the gaps that exist', () => {
    render(<QualityPanel quality={{ ...empty, securedNeverAuthed: ['GET /a'] }} compact />)
    expect(screen.getByText('1 operation with gaps: 1 auth gap')).toBeInTheDocument()
  })
})
