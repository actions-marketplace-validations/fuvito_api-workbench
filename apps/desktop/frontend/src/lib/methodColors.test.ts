import { describe, expect, it } from 'vitest'
import colors from '../../../../../packages/core/httpmethod/colors.json'
import { HTTP_METHODS } from './httpUtils'
import { installMethodColors, methodClass, methodColorCss, methodLabel } from './methodColors'

const sources = import.meta.glob(['../**/*.{ts,tsx,css}', '!../**/*.test.{ts,tsx}'], { query: '?raw', import: 'default', eager: true }) as Record<string, string>

describe('method colours', () => {
  it('has a colour for every method the app can send', () => {
    for (const m of HTTP_METHODS) expect(Object.keys(colors)).toContain(m)
  })

  it('maps a method in any case to its class, and anything else to "other"', () => {
    expect(methodClass('GET')).toBe('method-get')
    expect(methodClass('delete')).toBe('method-delete')
    expect(methodClass('TRACE')).toBe('method-other')
    expect(methodClass('')).toBe('method-other')
    expect(methodClass('toString')).toBe('method-other')
  })

  it('writes a dark and a light rule from the shared file', () => {
    installMethodColors()
    const css = document.querySelector('style[data-source="method-colors"]')?.textContent
    expect(css).toBe(methodColorCss())
    for (const [method, c] of Object.entries(colors)) {
      expect(css).toContain(`.method-${method.toLowerCase()}{color:${c.dark}}`)
      expect(css).toContain(`:root.light .method-${method.toLowerCase()}{color:${c.light}}`)
    }
  })

  // A second table is how the screens came to disagree. Colours belong in colors.json only.
  it('no other source file maps methods to colours', () => {
    const table = /\b(GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS)\b['"]?\s*:\s*['"](text-|bg-|border-|#|rgb|oklch|hsl)/
    expect(Object.keys(sources).length).toBeGreaterThan(50)
    expect(Object.entries(sources).filter(([, text]) => table.test(text)).map(([file]) => file)).toEqual([])
  })
})

describe('methodLabel', () => {
  it('keeps the whole word except for DELETE and OPTIONS, whatever the case', () => {
    expect(['get', 'POST', 'put', 'Patch', 'HEAD'].map(methodLabel)).toEqual(['GET', 'POST', 'PUT', 'PATCH', 'HEAD'])
    expect(methodLabel('DELETE')).toBe('DEL')
    expect(methodLabel('options')).toBe('OPT')
  })
})
