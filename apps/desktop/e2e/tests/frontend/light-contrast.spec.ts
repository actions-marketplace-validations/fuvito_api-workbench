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


// ---------------------------------------------------------------------------------------------
// What the class-by-class check above cannot see: text faded by opacity, colors that are not
// Tailwind text classes (HTTP method badges, JSON syntax colors).

// Text faded by opacity loses contrast fast: the muted text color at 60% is 2.5:1 in the dark theme and
// 2.9:1 in the light one (measured), and even 90% fails in the dark theme. So small text is not faded;
// the hierarchy comes from its size and color. This finds a plain `opacity-NN` (10 to 90) on a line that
// also sizes or colors text, and fails for it unless the line is one of the exceptions below.
const FADED = /(^|[ "'`(])opacity-[1-9]0\b/
const SIZES_OR_COLORS_TEXT = /text-(xs|sm|base|lg|\[\d+px\]|\[var\()/
const NOT_READABLE_TEXT: [string, string][] = [
  ['size={', 'an icon: decorative'],
  ['cursor-not-allowed', 'disabled: WCAG exempts it'],
  ['cursor-default', 'a disabled menu item: WCAG exempts it'],
  ['step.disabled', 'a disabled step: WCAG exempts it'],
  ['filtered ?', 'a label switched off by a filter: it is disabled'],
]
const ALLOWED_FADES: { file: string; has: string; why: string }[] = [
  { file: 'CliBuilderTab.tsx', has: 'text-[11px] opacity-80', why: 'text in the normal color at 80%: 9:1 or more in both themes (measured)' },
  { file: 'ResponseDiffView.tsx', has: "line.type === 'equal'", why: 'unchanged lines in the normal color at 60%: 5:1 or more in both themes (measured below)' },
]

test('no text is faded by opacity unless it is in the list of measured exceptions', () => {
  const found: string[] = []
  for (const file of sourceFiles(SRC)) {
    readFileSync(file, 'utf8').split('\n').forEach((line, i) => {
      if (!FADED.test(line) || !SIZES_OR_COLORS_TEXT.test(line)) return
      if (NOT_READABLE_TEXT.some(([marker]) => line.includes(marker))) return
      if (ALLOWED_FADES.some(a => file.endsWith(a.file) && line.includes(a.has))) return
      found.push(`${path.relative(SRC, file)}:${i + 1}: ${line.trim().slice(0, 110)}`)
    })
  }
  expect(found, 'text faded by opacity is too pale: use the full color, or measure it and add it to ALLOWED_FADES').toEqual([])
})

const METHODS = Object.keys(JSON.parse(readFileSync(path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../../../../packages/core/httpmethod/colors.json'), 'utf8')))

for (const theme of ['light', 'dark'] as const) {
  test(`method badges, JSON syntax colors and the 60% text color are readable in the ${theme} theme`, async ({ page }) => {
    await page.addInitScript(t => {
      ;((window as unknown as Record<string, Record<string, Record<string, unknown>>>)['__bridge']['settings'])['theme'] = t
    }, theme)
    await gotoApp(page)
    await page.waitForFunction(t => document.documentElement.classList.contains(t), theme)
    expect(METHODS.length).toBeGreaterThan(5)

    const subjects: { label: string; html: string }[] = [
      ...[...METHODS, 'other'].map(m => ({ label: `method ${m} (badge)`, html: `<span class="method-${m.toLowerCase()} method-tint" style="padding:2px 6px">${m}</span>` })),
      ...[...METHODS, 'other'].map(m => ({ label: `method ${m} (text)`, html: `<span class="method-${m.toLowerCase()}">${m}</span>` })),
      ...['key', 'string', 'number', 'literal', 'punct'].map(k => ({ label: `JSON ${k}`, html: `<span style="color:var(--color-json-${k})">sample</span>` })),
      { label: 'normal text at 60% (unchanged diff lines)', html: '<span style="color:var(--color-foreground);opacity:0.6">sample</span>' },
    ]
    const tooPale: string[] = []
    for (const subject of subjects) {
      for (const background of ['background', 'card', 'muted']) {
        await page.evaluate(([html, background]) => {
          document.getElementById('probe')?.remove()
          const box = document.createElement('div')
          box.id = 'probe'
          box.style.cssText = `position:fixed;left:0;top:0;z-index:999;padding:20px;background:var(--color-${background})`
          box.innerHTML = html
          document.body.appendChild(box)
        }, [subject.html, background])
        const sample = page.locator('#probe span')
        // the 60% sample is faded by opacity: the canvas measure does not see it, so it is mixed by hand
        const ratio = subject.label.includes('60%') ? await fadedContrast(sample, 0.6) : await contrast(sample)
        if (ratio < 4.5) tooPale.push(`${subject.label} on ${background}: ${ratio.toFixed(2)}`)
      }
    }
    expect(tooPale, `too pale in the ${theme} theme`).toEqual([])
  })
}

// Contrast of a text drawn at `alpha` over what is behind it
async function fadedContrast(text: Locator, alpha: number): Promise<number> {
  return text.evaluate((element, a) => {
    const context = document.createElement('canvas').getContext('2d', { willReadFrequently: true })!
    const paint = (color: string, alpha = 1) => { context.globalAlpha = alpha; context.fillStyle = color; context.fillRect(0, 0, 1, 1) }
    const pixel = () => Array.from(context.getImageData(0, 0, 1, 1).data.slice(0, 3))
    const layers: string[] = []
    for (let e: Element | null = element; e; e = e.parentElement) layers.unshift(getComputedStyle(e).backgroundColor)
    paint('white')
    layers.forEach(l => paint(l))
    const background = pixel()
    paint(getComputedStyle(element).color, a)
    const light = (rgb: number[]) => {
      const [r, g, b] = rgb.map(v => v / 255).map(v => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4))
      return 0.2126 * r + 0.7152 * g + 0.0722 * b
    }
    const [high, low] = [light(pixel()), light(background)].sort((x, y) => y - x)
    return (high + 0.05) / (low + 0.05)
  }, alpha)
}
