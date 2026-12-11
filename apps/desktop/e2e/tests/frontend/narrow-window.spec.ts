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
    for (const label of ['#conf-spec', '#conf-env']) {
      const box = await page.locator(label).boundingBox()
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

  test('Contracts: one environment can be shown alone, and the rule for all of them is said', async ({ page }) => {
    await page.evaluate(([spec, op]) => {
      const b = (window as unknown as { __bridge: { coverage: Array<Record<string, unknown>> } }).__bridge
      const at = '2026-11-21T10:00:00Z'
      const long = 'environments/' + spec + '-after-the-change.yaml'
      b.coverage[0].operationResults = { [op]: { lastPassed: false, lastRunAt: at, failedIn: [long] } }
      b.coverage[0].environments = [
        { key: long, label: long, operationResults: { [op]: { lastPassed: false, lastRunAt: at } } },
        { key: 'environments/before.yaml', label: 'environments/before.yaml', operationResults: { [op]: { lastPassed: true, lastRunAt: at } } },
      ]
    }, [LONG, OP])
    await page.getByRole('button', { name: 'Contracts', exact: true }).first().click()
    await page.getByRole('button', { name: new RegExp(LONG) }).first().click()
    await expect(page.getByText('✗ Fail')).toBeVisible()
    await expect(page.getByText(/a pass in one does not clear a failure in another/)).toBeVisible()
    const choice = page.getByRole('combobox', { name: 'Environment', exact: true })
    await expect(choice).toBeInViewport()
    await choice.selectOption('environments/before.yaml')
    await expect(page.getByText('✓ Pass')).toBeVisible()
    await noSidewaysPageScroll(page)
  })

  test('CLI Command Builder: the command is not squeezed to a letter per line', async ({ page }) => {
    await page.getByRole('button', { name: 'CLI Command Builder', exact: true }).first().click()
    const command = await page.getByTestId('cli-command').boundingBox()
    expect(command!.width, `the command is ${command!.width}px wide`).toBeGreaterThanOrEqual(300)
    await noSidewaysPageScroll(page)
  })
})

test.describe('scenario and request editors at 900 px with long names', () => {
  test.beforeEach(async ({ page }) => {
    await page.setViewportSize({ width: 900, height: 600 })
    await page.addInitScript((L) => {
      const b = (window as any).__bridge
      b.workspacePath = '/workspace'
      b.environments = [{ name: `${L}-staging-eu-west`, path: `/workspace/environments/${L}.yaml` }]
      b.activeEnv = b.environments[0]
      b.scenarios = [{ title: 'Long flow', path: '/workspace/scenarios/long.yaml', stepCount: 1 }]
      b.scenarioDetail = { path: '/workspace/scenarios/long.yaml', title: `${L} happy path`, description: '', error: '', steps: [{ label: `Create ${L} reconciliation statement`, method: 'POST', url: `https://billing.example.com/v2/${L}`, requestRef: '', failPolicy: '', assertions: [], extractions: [] }] }
    }, LONG)
    await gotoApp(page)
  })

  async function openScenario(page: import('@playwright/test').Page) {
    await page.getByRole('button', { name: 'Scenarios', exact: true }).first().click()
    await page.locator('aside').getByRole('button', { name: 'Long flow' }).click()
    await expect(page.getByRole('listbox', { name: 'Scenario steps' }).getByRole('option').first()).toBeVisible()
  }

  test('the step list shows the step label, and its buttons appear on hover without taking its room', async ({ page }) => {
    await openScenario(page)
    const row = page.getByRole('listbox', { name: 'Scenario steps' }).getByRole('option').first()
    const label = row.getByText(/^Create /)
    expect((await label.boundingBox())!.width, 'the label has no room').toBeGreaterThanOrEqual(60)
    await row.hover()
    await expect(row.getByTitle('Remove step')).toBeVisible()
    expect((await label.boundingBox())!.width).toBeGreaterThanOrEqual(60)
  })

  test('a long environment name does not push Run off the screen', async ({ page }) => {
    await openScenario(page)
    await expect(page.getByRole('button', { name: /^Run/ }).first()).toBeInViewport({ ratio: 1 })
    const select = (await page.getByTitle('Environment for this run').boundingBox())!
    expect(select.x + select.width).toBeLessThanOrEqual(900)
  })

  test('the request tabs stay on one line and Auth can be reached', async ({ page }) => {
    const params = page.getByRole('button', { name: 'Query Params' })
    expect((await params.boundingBox())!.height, '"Query Params" wraps').toBeLessThanOrEqual(32)
    const auth = page.getByRole('button', { name: 'Auth', exact: true })
    await auth.click()
    await expect(auth).toBeInViewport({ ratio: 0.95 })
  })
})

test.describe('landing page in a short window', () => {
  async function openLanding(page: import('@playwright/test').Page, height: number) {
    await page.setViewportSize({ width: 900, height })
    await page.addInitScript(() => {
      const b = (window as any).__bridge
      b.workspacePath = ''
      b.recentWorkspaces = Array.from({ length: 6 }, (_, i) => `/work/customer-onboarding-and-billing-service/project-${i}`)
    })
    await page.goto('/')
  }

  // 560 is about what the smallest window (900 x 600) leaves under its title bar.
  for (const height of [560, 700, 900]) {
    test(`everything is on screen without scrolling at 900 x ${height}`, async ({ page }) => {
      await openLanding(page, height)
      await expect(page.getByRole('img', { name: 'Clear Signal' })).toBeInViewport({ ratio: 1 })
      for (let i = 0; i < 6; i++) {
        await expect(page.getByRole('button', { name: new RegExp(`project-${i}`) }).last()).toBeInViewport({ ratio: 1 })
      }
    })
  }

  test('in a window too short for everything, the icon and the last recent workspace can both be scrolled to', async ({ page }) => {
    await openLanding(page, 360)
    const icon = page.getByRole('img', { name: 'Clear Signal' })
    await expect(icon).toBeInViewport({ ratio: 1 })
    const last = page.getByRole('button', { name: /project-5/ })
    await last.scrollIntoViewIfNeeded()
    await expect(last).toBeInViewport({ ratio: 1 })
    await icon.scrollIntoViewIfNeeded()
    await expect(icon).toBeInViewport({ ratio: 1 })
  })
})
