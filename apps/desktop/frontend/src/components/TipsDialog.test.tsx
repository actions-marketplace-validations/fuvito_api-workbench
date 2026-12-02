import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { TipsDialog } from './TipsDialog'
import { FIRST_TIP, TIPS, tipOrder, tipsAtStart } from '@/lib/tips'

const onClose = vi.fn()
const open = (theme = 'dark') => render(<TipsDialog theme={theme} onClose={onClose} />)
const title = () => screen.getByRole('article').getAttribute('aria-label')
const next = () => fireEvent.click(screen.getByRole('button', { name: 'Next' }))
const box = () => screen.getByRole('checkbox', { name: /show tips when a workspace opens/ })
const firstTitle = TIPS.find(t => t.id === FIRST_TIP)!.title

beforeEach(() => {
  vi.clearAllMocks()
  vi.restoreAllMocks()
  localStorage.clear()
})

describe('tips content', () => {
  it('has unique tips, each short, with a title and something to say', () => {
    expect(new Set(TIPS.map(t => t.id)).size).toBe(TIPS.length)
    for (const t of TIPS) {
      expect(t.title).not.toBe('')
      expect(Boolean(t.text) !== Boolean(t.points)).toBe(true)
      expect((t.text ?? '').split(/[.?!](\s|$)/).filter(s => s.trim()).length).toBeLessThanOrEqual(2)
      expect(Boolean(t.picture)).toBe(Boolean(t.alt))
    }
  })

  it('introduces both purposes, and does not ask a spec of Contract Validation', () => {
    const intro = TIPS.find(t => t.id === FIRST_TIP)!
    expect(intro.points!.map(p => p.name)).toEqual(['Contract Validation', 'Spec Conformance'])
    expect(intro.points![0].text).toContain('needs no spec')
  })
})

describe('tipOrder', () => {
  it.each([0, 0.37, 0.999])('shows every tip once (random %s)', r => {
    for (const first of [true, false]) {
      expect(tipOrder(first, () => r).map(t => t.id).sort()).toEqual(TIPS.map(t => t.id).sort())
    }
    expect(tipOrder(true, () => r)[0].id).toBe(FIRST_TIP)
  })

  it('is random after the first time', () => {
    const firsts = new Set([0, 0.15, 0.3, 0.45, 0.6, 0.75, 0.9].map(r => tipOrder(false, () => r)[0].id))
    expect(firsts.size).toBeGreaterThan(1)
  })
})

describe('TipsDialog', () => {
  it('starts with the two purposes the first time only', () => {
    const first = open()
    expect(title()).toBe(firstTitle)
    first.unmount()
    vi.spyOn(Math, 'random').mockReturnValue(0)
    open()
    expect(title()).not.toBe(firstTitle)
  })

  it('goes through every tip once, forwards and back, with buttons and arrow keys', () => {
    open()
    const seen = [title()]
    expect(screen.getByRole('button', { name: 'Previous' })).toBeDisabled()
    for (let i = 1; i < TIPS.length; i++) { next(); seen.push(title()) }
    expect(new Set(seen).size).toBe(TIPS.length)
    expect(screen.getByText(`${TIPS.length} of ${TIPS.length}`)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Next' })).toBeDisabled()
    fireEvent.keyDown(window, { key: 'ArrowRight' })
    expect(title()).toBe(seen[TIPS.length - 1])
    fireEvent.keyDown(window, { key: 'ArrowLeft' })
    expect(title()).toBe(seen[TIPS.length - 2])
    fireEvent.click(screen.getByRole('button', { name: 'Previous' }))
    expect(title()).toBe(seen[TIPS.length - 3])
  })

  it('saves the checkbox at once, both ways', () => {
    open()
    expect(box()).not.toBeChecked()
    expect(tipsAtStart()).toBe(true)
    fireEvent.click(box())
    expect(tipsAtStart()).toBe(false)
    fireEvent.click(box())
    expect(tipsAtStart()).toBe(true)
  })

  it('still works when the choice cannot be read or saved', () => {
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => { throw new Error('blocked') })
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new Error('blocked') })
    expect(tipsAtStart()).toBe(true)
    open()
    fireEvent.click(box())
    expect(box()).toBeChecked()
  })

  it('shows the picture of the theme, and leaves out a picture that cannot load', () => {
    open('light')
    const picture = screen.getByRole('img')
    expect(picture).toHaveAttribute('src', '/tips/purposes-light.png')
    expect(picture).toHaveAccessibleName(/two cards/)
    fireEvent.error(picture)
    expect(screen.queryByRole('img')).not.toBeInTheDocument()
  })

  it('copies a command', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
    open()
    while (screen.queryAllByRole('button', { name: /^Copy: / }).length === 0) next()
    const button = screen.getAllByRole('button', { name: /^Copy: / })[0]
    fireEvent.click(button)
    expect(writeText).toHaveBeenCalledWith(button.getAttribute('aria-label')!.replace('Copy: ', ''))
  })

  it.each(['Close', 'Close tips'])('closes with "%s"', name => {
    open()
    fireEvent.click(screen.getByRole('button', { name }))
    expect(onClose).toHaveBeenCalled()
  })
})
