import { test, expect, gotoApp } from '../../fixtures/test.js'

// At the smallest window, with a large spec and long paths: the buttons must stay in view.
test.describe('Start from a spec', () => {
  test('from the File menu to a made workspace, at 900 x 600', async ({ page }) => {
    await page.setViewportSize({ width: 900, height: 600 })
    await gotoApp(page)
    await page.getByRole('menuitem', { name: 'File', exact: true }).click()
    await page.getByText('Start from a Spec…').click()
    const dialog = page.getByRole('dialog', { name: 'Start from a spec' })
    await expect(dialog).toBeVisible()

    await dialog.getByRole('button', { name: /Choose file/ }).click()
    await expect(dialog.getByTestId('spec-info')).toContainText('40 operations, 22 of them reading')
    await dialog.getByRole('button', { name: /Choose folder/ }).click()
    await dialog.getByRole('button', { name: 'Preview' }).click()
    await expect(dialog.getByRole('region', { name: 'Preview' })).toContainText('Nothing is written yet')
    await expect(dialog.getByTestId('smoke-summary')).toContainText('18 of 40 operations')
    await dialog.getByText('Left out, and why (22)').click()
    for (const name of ['Cancel', 'Preview', 'Create']) await expect(dialog.getByRole('button', { name, exact: true })).toBeInViewport()

    await dialog.getByRole('button', { name: 'Create', exact: true }).click()
    await expect(dialog.getByRole('heading', { name: 'Workspace made' })).toBeVisible()
    for (const name of ['Close', 'Open workspace', 'Open and run the smoke scenarios', 'Open and Check Conformance']) await expect(dialog.getByRole('button', { name, exact: true })).toBeInViewport()
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1)).toBe(true)
    await dialog.getByRole('button', { name: 'Close', exact: true }).click()
    await expect(dialog).not.toBeVisible()
  })
})
