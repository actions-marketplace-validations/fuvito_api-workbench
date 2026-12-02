import { test, expect, gotoApp } from '../../fixtures/test.js'

test.describe('App shell', () => {
  test('renders without errors', async ({ page }) => {
    await gotoApp(page)
    // No unhandled errors during load
    const errors: string[] = []
    page.on('pageerror', e => errors.push(e.message))
    expect(errors).toHaveLength(0)
  })

  test('activity rail shows Requests and Scenarios buttons, and History sits next to the requests list', async ({ page }) => {
    await gotoApp(page)
    await expect(page.locator('button[aria-label="Requests"]')).toBeVisible()
    await expect(page.locator('button[aria-label="Scenarios"]')).toBeVisible()
    await expect(page.getByTitle('History')).toHaveCount(0)
    await expect(page.getByRole('button', { name: 'History' })).toBeVisible()
  })

  test('Requests panel is active by default', async ({ page }) => {
    await gotoApp(page)
    // With an empty workspace the Requests panel shows the empty state
    await expect(page.getByText('No request files yet')).toBeVisible()
  })

  test('switching to the History view shows the history empty state', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('button', { name: 'History' }).click()
    await expect(page.getByText('Send a request to see it here')).toBeVisible()
  })

  test('request editor URL input is present', async ({ page }) => {
    await gotoApp(page)
    await expect(page.getByPlaceholder('https://api.example.com/endpoint')).toBeVisible()
  })

  test('Send button is disabled when URL is empty', async ({ page }) => {
    await gotoApp(page)
    await expect(page.getByRole('button', { name: 'Send' })).toBeDisabled()
  })

  test('response area shows placeholder text before first request', async ({ page }) => {
    await gotoApp(page)
    await expect(page.getByText('Send a request to see the response.')).toBeVisible()
  })

  test('settings gear button is present in toolbar', async ({ page }) => {
    await gotoApp(page)
    await expect(page.locator('button[aria-label="Settings"]')).toBeVisible()
  })

  // Names are shown so people know where to go: a cut-off or wrapped name does not do that
  test('every rail name fits on one line', async ({ page }) => {
    await gotoApp(page)
    const names = page.locator('div:has(> nav[aria-label="Activity"])').locator('button[aria-label] > span.text-xs')
    await expect(names).toHaveCount(8)
    const broken = await names.evaluateAll(spans => spans
      .filter(s => s.scrollWidth > s.clientWidth && getComputedStyle(s).overflow === 'hidden'
        || s.getBoundingClientRect().height > parseFloat(getComputedStyle(s).lineHeight) * 1.5)
      .map(s => s.textContent))
    expect(broken).toEqual([])
  })

  // The font size setting goes up to 24 px, and fonts differ between systems: the bar follows its names
  test('every rail name fits on one line at the largest font size', async ({ page }) => {
    await page.addInitScript(() => {
      ;((window as unknown as Record<string, Record<string, Record<string, unknown>>>)['__bridge']['settings'])['fontSize'] = 24
    })
    await gotoApp(page)
    const names = page.locator('div:has(> nav[aria-label="Activity"])').locator('button[aria-label] > span.text-xs')
    await expect(names).toHaveCount(8)
    const broken = await names.evaluateAll(spans => spans
      .filter(s => s.scrollWidth > s.clientWidth || s.getBoundingClientRect().height > parseFloat(getComputedStyle(s).lineHeight) * 1.5)
      .map(s => s.textContent))
    expect(broken).toEqual([])
  })

  // At the smallest window, so the dialog's Save and Cancel must stay reachable below a long body
  test('a section hidden in Settings leaves the left bar, and Everything brings it back', async ({ page }) => {
    await page.setViewportSize({ width: 900, height: 600 })
    await gotoApp(page)
    const rail = (name: string) => page.locator(`button[aria-label="${name}"]`)
    // the page has another Save (the request's), so the dialog is found by its section
    const save = () => page.locator('div.fixed').filter({ hasText: 'Show in the left bar' }).getByRole('button', { name: 'Save', exact: true }).click()
    await expect(rail('CLI Command Builder')).toBeVisible()

    await rail('Settings').click()
    await page.getByRole('tab', { name: 'Left bar' }).click()
    await page.getByRole('checkbox', { name: 'CLI Command Builder' }).uncheck()
    await save()
    await expect(rail('CLI Command Builder')).toHaveCount(0)
    // only what was hidden goes; Workspace, Settings and Help stay
    for (const name of ['Workspace', 'Requests', 'Scenarios', 'Check Conformance', 'Contracts', 'Settings', 'Help']) {
      await expect(rail(name)).toBeVisible()
    }

    await rail('Settings').click()
    await page.getByRole('tab', { name: 'Left bar' }).click()
    await page.getByRole('button', { name: 'Everything' }).click()
    await save()
    await expect(rail('CLI Command Builder')).toBeVisible()
  })

  // The reason for the groups: one long page scrolled at this size and pushed Save out of sight
  test('every group of Settings fits the smallest window without scrolling, and Save, Cancel and Reset stay in view', async ({ page }) => {
    await page.setViewportSize({ width: 900, height: 600 })
    await gotoApp(page)
    await page.locator('button[aria-label="Settings"]').click()
    const dialog = page.locator('div.fixed').filter({ hasText: 'Reset to defaults' })
    const list = dialog.getByRole('tablist', { name: 'Settings groups' })
    const groups = ['Appearance', 'Left bar', 'Network', 'Dev servers', 'Privacy']
    await expect(list.getByRole('tab')).toHaveCount(groups.length)
    for (const name of groups) {
      await list.getByRole('tab', { name }).click()
      const panel = dialog.getByRole('tabpanel')
      await expect(panel).toBeVisible()
      const scrolls = await panel.evaluate(el => el.parentElement!.scrollHeight > el.parentElement!.clientHeight + 1)
      expect(scrolls, `${name} needs scrolling`).toBe(false)
      for (const button of ['Save', 'Cancel', 'Reset to defaults']) {
        await expect(dialog.getByRole('button', { name: button, exact: true })).toBeInViewport()
      }
    }
  })

  test('the request URL field is not clipped at the smallest window, 900 px', async ({ page }) => {
    await page.setViewportSize({ width: 900, height: 600 })
    await gotoApp(page)
    const url = await page.getByPlaceholder('https://api.example.com/endpoint').boundingBox()
    const response = await page.getByText('Send a request to see the response.').boundingBox()
    expect(url!.x + url!.width).toBeLessThan(response!.x - 12)
  })

  // The URL is the most important field of the request screen: at 1280 px it must stay usable, with
  // the timeout and redirect options wrapping to a second line instead of squeezing it.
  test('the request URL field keeps a usable width at 1280 px', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 800 })
    await gotoApp(page)
    const url = page.getByPlaceholder('https://api.example.com/endpoint')
    await expect(url).toBeVisible()
    const box = await url.boundingBox()
    expect(box!.width).toBeGreaterThanOrEqual(250)
    await expect(page.getByPlaceholder('default')).toBeVisible()
    await expect(page.getByRole('button', { name: 'Send', exact: true })).toBeVisible()
  })
})
