import { readFileSync } from 'node:fs'
import { test, expect, gotoApp } from '../../fixtures/test.js'

// Component tests see only class names. This sees that the app installs the shared colours and that
// no other style rule wins over them.

const colors = JSON.parse(
  readFileSync(new URL('../../../../../packages/core/httpmethod/colors.json', import.meta.url), 'utf8'),
) as Record<string, { dark: string; light: string }>

const rgb = (hex: string) => `rgb(${[1, 3, 5].map(i => parseInt(hex.slice(i, i + 2), 16)).join(', ')})`

test('the method selector and the tab show the shared colour in both themes', async ({ page }) => {
  await gotoApp(page)
  const select = page.locator('select').first()
  const tabMethod = page.getByRole('tab').first().locator('[class*="method-"]')
  for (const method of ['GET', 'POST', 'PATCH', 'OPTIONS']) {
    await select.selectOption(method)
    for (const theme of ['dark', 'light'] as const) {
      await page.evaluate(light => document.documentElement.classList.toggle('light', light), theme === 'light')
      await expect(select, `${method} selector, ${theme}`).toHaveCSS('color', rgb(colors[method][theme]))
      await expect(tabMethod, `${method} tab, ${theme}`).toHaveCSS('color', rgb(colors[method][theme]))
    }
  }
})
