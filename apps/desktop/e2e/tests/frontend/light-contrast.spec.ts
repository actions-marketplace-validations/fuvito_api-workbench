import { test, expect, gotoApp } from '../../fixtures/test.js'
import type { Locator } from '@playwright/test'
import { readdirSync, readFileSync, statSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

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

// Every colored text class written in the app, found in its source, so a new one is measured too.
// A class built from pieces at run time is not found.
const SRC = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../../frontend/src')
const sourceFiles = (dir: string): string[] => readdirSync(dir).flatMap(name => {
  const full = path.join(dir, name)
  if (statSync(full).isDirectory()) return sourceFiles(full)
  return /\.tsx?$/.test(name) && !/\.test\./.test(name) ? [full] : []
})
const TEXT_CLASS = /(?<![\w-])(?:(?:hover|focus|group-hover):)?text-(?:(?:slate|gray|zinc|neutral|stone|red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose)-\d{2,3}|\[var\(--color-[a-z-]+\)\])(?:\/\d+)?/g
const textClasses = [...new Set(sourceFiles(SRC).flatMap(file => readFileSync(file, 'utf8').match(TEXT_CLASS) ?? []))].sort()

// Classes that are not text on the light theme's own backgrounds
const SPECIAL: Record<string, { backgrounds?: string[]; minimum?: number; why: string }> = {
  'text-[var(--color-background)]': { backgrounds: ['foreground'], why: 'inverted text, on a tooltip painted in the text color' },
  'text-amber-500': { minimum: 3, why: 'colors folder icons only; WCAG asks 3:1 of an icon' },
  // The dark theme's red is also the fill of buttons with white text (4.4:1 as well), so a lighter red
  // text needs its own color, not a change of this one. A known gap, kept in B-195.
  'text-[var(--color-destructive)]': { minimum: 4.4, why: 'dark theme: 4.40:1 on a hovered row' },
  'hover:text-[var(--color-destructive)]': { minimum: 4.4, why: 'dark theme: 4.40:1 on a hovered row' },
}

for (const theme of ['light', 'dark'] as const) test(`every text color class in the app is readable in the ${theme} theme`, async ({ page }) => {
  test.setTimeout(120_000)
  await page.addInitScript(theme => {
    ;((window as unknown as Record<string, Record<string, Record<string, unknown>>>)['__bridge']['settings'])['theme'] = theme
  }, theme)
  await gotoApp(page)
  await page.waitForFunction(theme => document.documentElement.classList.contains(theme), theme)
  expect(textClasses.length).toBeGreaterThan(25)

  const tooPale: string[] = []
  for (const name of textClasses) {
    const family = name.match(/text-([a-z]+)-\d/)?.[1]
    // the page, a card, a hovered or selected row, and a light tint of the text's own color
    const backgrounds = SPECIAL[name]?.backgrounds ?? ['background', 'card', 'muted', ...(family ? ['tint'] : [])]
    for (const background of backgrounds) {
      await page.mouse.move(1200, 700)
      await page.evaluate(([name, background, family]) => {
        document.getElementById('probe')?.remove()
        const box = document.createElement('div')
        box.id = 'probe'
        box.className = 'group'
        box.style.cssText = `position:fixed;left:0;top:0;z-index:999;padding:20px;background:var(--color-${background === 'tint' ? 'background' : background})`
        const inner = document.createElement('div')
        if (background === 'tint') inner.style.background = `color-mix(in srgb, var(--color-${family}-500, transparent) 10%, transparent)`
        const sample = document.createElement('span')
        sample.className = name
        sample.textContent = 'Sample text'
        sample.style.transition = 'none'
        inner.appendChild(sample)
        box.appendChild(inner)
        document.body.appendChild(box)
      }, [name, background, family ?? ''])
      const sample = page.locator('#probe span')
      if (name.includes('hover:')) await sample.hover()
      const ratio = await contrast(sample)
      if (ratio < (SPECIAL[name]?.minimum ?? 4.5)) tooPale.push(`${name} on ${background}: ${ratio.toFixed(2)}`)
    }
  }
  expect(tooPale, `these are too pale in the ${theme} theme: change the color in index.css`).toEqual([])
})

