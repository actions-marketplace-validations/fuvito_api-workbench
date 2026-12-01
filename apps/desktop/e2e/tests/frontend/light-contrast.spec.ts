import { test, expect, gotoApp } from '../../fixtures/test.js'
import type { Locator } from '@playwright/test'

// The contrast between a text and what is painted behind it (WCAG ratio). The colors are painted on
// a canvas, which turns any CSS color notation into pixels and blends the see-through layers.
async function contrast(text: Locator): Promise<number> {
  return text.evaluate(element => {
    const context = document.createElement('canvas').getContext('2d', { willReadFrequently: true })!
    const paint = (color: string) => { context.fillStyle = color; context.fillRect(0, 0, 1, 1) }
    const pixel = () => Array.from(context.getImageData(0, 0, 1, 1).data.slice(0, 3))
    const layers: string[] = []
    for (let e: Element | null = element; e; e = e.parentElement) layers.unshift(getComputedStyle(e).backgroundColor)
    paint('white')
    layers.forEach(paint)
    const background = pixel()
    paint(getComputedStyle(element).color)
    const light = (rgb: number[]) => {
      const [r, g, b] = rgb.map(v => v / 255).map(v => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4))
      return 0.2126 * r + 0.7152 * g + 0.0722 * b
    }
    const [high, low] = [light(pixel()), light(background)].sort((a, b) => b - a)
    return (high + 0.05) / (low + 0.05)
  })
}

const SCENARIO = { title: 'What we rely on', path: '/ws/scenarios/rely.yaml', stepCount: 1 }
const MESSAGE = '$.email: no such field'
const DETAIL = {
  path: SCENARIO.path, title: SCENARIO.title, description: '', error: '',
  steps: [{ label: 'Read a customer', method: 'GET', url: 'https://x.test/c', requestRef: '', failPolicy: '', assertions: [], extractions: [] }],
}
const RESULT = {
  title: SCENARIO.title, error: '', passed: false, durationMs: 12,
  steps: [{ label: 'Read a customer', error: '', passed: false, skipped: false, statusCode: 200, durationMs: 12, extracted: {}, assertions: [{ type: 'jsonpath', message: MESSAGE, passed: false }] }],
}

for (const theme of ['light', 'dark'] as const) {
  test(`a failed assertion is readable in the ${theme} theme`, async ({ page }) => {
    await page.addInitScript(({ scenario, detail, result, theme }) => {
      const b = (window as unknown as Record<string, Record<string, unknown>>)['__bridge']
      Object.assign(b, { workspacePath: '/ws', scenarios: [scenario], scenarioDetail: detail, scenarioResult: result })
      ;(b['settings'] as Record<string, unknown>)['theme'] = theme
    }, { scenario: SCENARIO, detail: DETAIL, result: RESULT, theme })
    await gotoApp(page)
    await page.locator('button[aria-label="Scenarios"]').click()
    await page.locator('aside').getByRole('button', { name: SCENARIO.title }).click()
    await page.getByRole('button', { name: 'Run', exact: true }).click()

    const messages = page.getByText(MESSAGE)
    await messages.first().waitFor()
    const ratios: number[] = []
    for (const message of await messages.all()) {
      if (await message.isVisible()) ratios.push(await contrast(message))
    }
    expect(ratios.length).toBeGreaterThan(0)
    // 4.5 is the WCAG AA minimum for text of this size
    expect(Math.min(...ratios), `contrast ratios: ${ratios.map(r => r.toFixed(2)).join(', ')}`).toBeGreaterThanOrEqual(4.5)
  })
}
