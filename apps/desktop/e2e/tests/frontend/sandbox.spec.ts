import { test, expect, gotoApp } from '../../fixtures/test.js'
import type { Page } from '@playwright/test'

// The page exists only in development runs: the test double says "built app" unless asked.
async function openSandbox(page: Page) {
  await page.addInitScript(() => { (window as unknown as Record<string, unknown>)['__sandboxDev'] = true })
  await gotoApp(page)
  await page.getByRole('menuitem', { name: 'Help' }).click()
  await page.getByRole('menuitem', { name: 'Local Test Projects' }).hover()
  await page.getByRole('menuitem', { name: 'API Sandbox…' }).click()
  return page.getByRole('dialog', { name: 'API Sandbox' })
}

test.describe('API Sandbox (development runs)', () => {
  test('is not in the Help menu of a built app', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('menuitem', { name: 'Help' }).click()
    await expect(page.getByRole('menuitem', { name: 'Dev Servers' })).toBeVisible()
    await expect(page.getByRole('menuitem', { name: 'Local Test Projects' })).toHaveCount(0)
  })

  test('explains an example, runs it and shows the result', async ({ page }) => {
    const dialog = await openSandbox(page)
    await expect(dialog.getByText('Two different questions')).toBeVisible()
    await dialog.getByRole('button', { name: 'conform-read-only' }).click()
    await expect(dialog.getByRole('region', { name: 'Result' })).toContainText('Not run yet.')
    await dialog.getByRole('button', { name: 'Run', exact: true }).click()
    await expect(dialog.getByRole('region', { name: 'Result' })).toContainText('As expected')
    await expect(dialog.getByTestId('sandbox-output')).toContainText('33 passed')
    await page.keyboard.press('Escape')
    await expect(dialog).toHaveCount(0)
  })

  test('keeps Run in view at 900 x 600 when the server is not running', async ({ page }) => {
    await page.setViewportSize({ width: 900, height: 600 })
    await page.addInitScript(() => {
      (window as unknown as { __bridge: Record<string, unknown> }).__bridge.sandboxServer = { running: false, detail: 'nothing answered' }
    })
    const dialog = await openSandbox(page)
    const how = dialog.getByRole('region', { name: 'How to start the sandbox' })
    await expect(how).toBeVisible()
    await dialog.getByRole('button', { name: 'conform-read-only' }).click()
    await expect(how).toHaveCount(0)
    await expect(dialog.getByRole('button', { name: 'Run', exact: true })).toBeInViewport({ ratio: 1 })
    await dialog.getByRole('button', { name: 'How to start' }).click()
    await expect(how).toBeVisible()
    const nav = await dialog.getByRole('navigation', { name: 'Examples' }).boundingBox()
    expect(nav!.height).toBeGreaterThan(150)
  })
})
