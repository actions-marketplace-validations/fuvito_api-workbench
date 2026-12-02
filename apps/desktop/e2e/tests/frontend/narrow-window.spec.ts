import { test, expect, gotoApp } from '../../fixtures/test.js'

// The smallest window the app supports is 900 x 600. With the left bar and a side panel open, a page gets
// about 30rem. The mock's short names hide what real names do, so these tests use long ones and look at the
// widths of the things a user must be able to read and use.
const LONG = 'customer-onboarding-and-billing-reconciliation-service-v2-final'
const OP = 'GET /v2/customers/{customerId}/billing-accounts/{accountId}/reconciliation-statements/{statementId}'

test.describe('main pages at 900 px with long names', () => {
  test.beforeEach(async ({ page }) => {
    await page.setViewportSize({ width: 900, height: 600 })
    await gotoApp(page)
    await page.evaluate(([L, op]) => {
      const b = (window as any).__bridge
      const spec = `specs/${L}.yaml`
      b.conformContext = {
        workspace: '/workspace', activeEnvironment: `/workspace/environments/${L}-staging-eu-west.yaml`,
        specs: [{ path: `/workspace/${spec}`, label: spec }],
        environments: [{ path: `/workspace/environments/${L}-staging-eu-west.yaml`, label: `environments/${L}-staging-eu-west.yaml` }],
      }
      b.coverage = [{
        specFile: spec, covered: 1, total: 2, percent: 50, totalRuns: 3, passedRuns: 3, failedRuns: 0, lastRunAt: '2026-11-21T10:00:00Z',
        exercised: [op], missed: ['DELETE ' + op.slice(4)], operationResults: { [op]: { lastPassed: true, lastRunAt: '2026-11-21T10:00:00Z' } },
        quality: { neverExercised: [], happyPathOnly: [], securedNeverAuthed: [], errorsNeverTriggered: [] },
      }]
    }, [LONG, OP])
  })

  async function noSidewaysPageScroll(page: import('@playwright/test').Page) {
    const wide = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth + 1)
    expect(wide, 'the page scrolls sideways').toBe(false)
  }

  test('Check Conformance: the Spec and Environment lists are wide enough to read', async ({ page }) => {
    await page.getByRole('button', { name: 'Check Conformance', exact: true }).first().click()
    for (const label of [/^Spec/, /^Environment/]) {
      const box = await page.getByLabel(label).boundingBox()
      expect(box!.width, `${label} is ${box!.width}px wide`).toBeGreaterThanOrEqual(160)
    }
    await expect(page.getByRole('button', { name: 'Run conformance check' })).toBeInViewport()
    await noSidewaysPageScroll(page)
  })

  test('Contracts: the title does not run under Export and Refresh, and the table scrolls instead of cutting columns', async ({ page }) => {
    await page.getByRole('button', { name: 'Contracts', exact: true }).first().click()
    await page.getByRole('button', { name: new RegExp(LONG) }).first().click()
    const refresh = page.getByRole('button', { name: 'Refresh', exact: true }).last()
    await expect(refresh).toBeInViewport()
    const heading = page.locator('span.font-semibold[title="' + LONG + '.yaml"]')
    const exportButton = page.getByRole('button', { name: /^Export/ })
    await expect(heading).toBeVisible()
    await expect(exportButton).toBeVisible()
    const title = await heading.boundingBox()
    const export_ = await exportButton.boundingBox()
    expect(title!.x + title!.width, 'the title overlaps the Export button').toBeLessThanOrEqual(export_!.x)
    // the columns keep their widths: the last-result text is whole and the path has room
    await expect(page.getByText('✓ Pass')).toBeVisible()
    const path = await page.getByText(OP.slice(4), { exact: false }).first().boundingBox()
    expect(path!.width).toBeGreaterThanOrEqual(150)
    await noSidewaysPageScroll(page)
  })

  test('CLI Command Builder: the command is not squeezed to a letter per line', async ({ page }) => {
    await page.getByRole('button', { name: 'CLI Command Builder', exact: true }).first().click()
    const command = await page.getByTestId('cli-command').boundingBox()
    expect(command!.width, `the command is ${command!.width}px wide`).toBeGreaterThanOrEqual(300)
    await noSidewaysPageScroll(page)
  })
})
