import { test, expect, gotoApp } from '../../fixtures/test.js'

test.describe('CLI Command Builder', () => {
  test('builds, explains and shows a command per shell', async ({ page }) => {
    await gotoApp(page)

    await page.getByRole('button', { name: 'CLI Command Builder' }).click()
    await expect(page.getByRole('heading', { name: 'CLI Command Builder' })).toBeVisible()
    await expect(page.getByRole('tab', { name: /CLI Command Builder/ })).toBeVisible()

    const command = page.getByTestId('cli-command')
    // The settled state of an untouched form. The "Fill in the fields" placeholder only lasts until the
    // first command is built, so asserting it would race that build.
    await expect(command).toHaveText('clrsig run')
    await expect(page.getByRole('button', { name: 'Copy', exact: true })).toBeDisabled()
    await expect(page.getByText('Fix the problems below')).toHaveCount(0)

    await page.getByLabel('Choose Scenario or folder from the workspace').selectOption('/workspace/scenarios/user-lifecycle.yaml')
    await page.getByLabel('Coverage report').check()
    await expect(command).toContainText('clrsig run scenarios/user-lifecycle.yaml')
    await expect(command).toContainText('--coverage')

    await page.getByLabel('Choose Environment from the workspace').selectOption('/workspace/environments/ci.yaml')
    await expect(page.getByRole('region', { name: 'Environment variables' })).toContainText('API_TOKEN')

    await page.getByRole('tab', { name: 'cmd' }).click()
    await expect(command).toContainText('scenarios\\user-lifecycle.yaml')

    await expect(page.getByRole('region', { name: 'Explanation' })).toContainText('The pipeline step fails')
  })

  test('runs a whole folder: shows what the CLI will find and uses the folder name for the report', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('button', { name: 'CLI Command Builder' }).click()
    await page.getByLabel('Choose Scenario or folder from the workspace').selectOption('/workspace/scenarios')

    const command = page.getByTestId('cli-command')
    await expect(command).toContainText('clrsig run scenarios')
    await expect(page.getByText('3 scenarios found in scenarios and its sub-folders')).toBeVisible()

    await page.getByLabel('Report format').selectOption('junit')
    await expect(page.getByRole('button', { name: 'Use reports/run-scenarios.xml' })).toBeVisible()
  })

  test('suggests a file name for a non-text report and uses it', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('button', { name: 'CLI Command Builder' }).click()
    await page.getByLabel('Choose Scenario or folder from the workspace').selectOption('/workspace/scenarios/user-lifecycle.yaml')
    await page.getByLabel('Report format').selectOption('html')

    const command = page.getByTestId('cli-command')
    await expect(command).toContainText('--format html')
    await expect(page.getByText(/printed to the screen/)).toBeVisible()

    await page.getByRole('button', { name: 'Use reports/run-user-lifecycle.html' }).click()
    await expect(page.getByLabel('Save report to')).toHaveValue('reports/run-user-lifecycle.html')
    await expect(command).toContainText('--output reports/run-user-lifecycle.html')
    await expect(page.getByText(/printed to the screen/)).toHaveCount(0)
  })

  test('blocks copying until required inputs are filled', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('button', { name: 'CLI Command Builder' }).click()
    await page.getByLabel('Coverage report').check()
    await expect(page.getByText('Scenario or folder is required')).toBeVisible()
    await expect(page.getByRole('button', { name: /Copy/ })).toBeDisabled()
  })

  test('is a single page tab', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('button', { name: 'CLI Command Builder' }).click()
    await page.getByRole('button', { name: 'CLI Command Builder' }).click()
    await expect(page.getByRole('tab', { name: /CLI Command Builder/ })).toHaveCount(1)
  })

  test('lists the commands under headings and opens the heading of the chosen one', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('button', { name: 'CLI Command Builder' }).click()
    const group = page.getByRole('radiogroup', { name: 'What do you want to do?' })
    const run = group.locator('details', { hasText: 'Run and check' })
    const coverage = group.locator('details', { hasText: 'Coverage' })
    await expect(run).toHaveAttribute('open', '')
    await expect(coverage).not.toHaveAttribute('open', '')

    await coverage.locator('summary').click()
    await group.getByRole('radio', { name: /what your tests have not proven/ }).click()
    await expect(coverage).toHaveAttribute('open', '')
    await expect(run).not.toHaveAttribute('open', '')
  })

  test('a sub-command is built as two words, and the open workspace is its folder', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('button', { name: 'CLI Command Builder' }).click()
    await page.getByRole('radiogroup', { name: 'What do you want to do?' }).locator('summary', { hasText: 'Coverage' }).click()
    await page.getByRole('radio', { name: /what your tests have not proven/ }).click()
    await expect(page.locator('#cli-workspace')).toHaveValue('/workspace')
    await page.locator('#cli-spec-file').fill('openapi.yaml')
    await expect(page.getByTestId('cli-command')).toContainText('clrsig coverage quality openapi.yaml')
  })

  test('the chooser fits the smallest window, 900 x 600', async ({ page }) => {
    await page.setViewportSize({ width: 900, height: 600 })
    await gotoApp(page)
    await page.getByRole('button', { name: 'CLI Command Builder' }).click()
    const group = page.getByRole('radiogroup', { name: 'What do you want to do?' })
    await expect(group).toBeVisible()
    const box = await group.boundingBox()
    const form = await page.getByLabel('Run from folder').boundingBox()
    expect(box!.x + box!.width).toBeLessThanOrEqual(900)
    expect(form).not.toBeNull()
  })

  test('commands without a form are listed under Also exists, closed until opened', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('button', { name: 'CLI Command Builder' }).click()
    const also = page.getByLabel('Also exists')
    await expect(also).not.toHaveAttribute('open', '')
    await also.locator('summary').click()
    await expect(also).toContainText('Let an AI assistant use clrsig')
    await expect(also.getByRole('button', { name: 'Copy clrsig mcp' })).toBeVisible()
  })
})
