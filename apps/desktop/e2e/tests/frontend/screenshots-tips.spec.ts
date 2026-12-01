import type { Page } from '@playwright/test'
import { test, gotoApp } from '../../fixtures/test.js'
import { tipImage } from '../../fixtures/tipImage.js'

// The tip pictures that no other screenshot test shows. The others are cut in the screenshot tests
// of their pages (see fixtures/tipImage.ts).

const SCENARIO = { title: 'What we rely on', path: '/ws/scenarios/rely.yaml', stepCount: 2 }

const step = (label: string, method: string, url: string, over: Record<string, unknown> = {}) => ({
  label, method, url, requestRef: '', failPolicy: '', assertions: [], extractions: [], ...over,
})

const DETAIL = {
  path: SCENARIO.path, title: SCENARIO.title, description: '', error: '',
  steps: [
    step('Sign in', 'POST', '{{baseUrl}}/token', {
      assertions: [{ type: 'status', path: '', operator: 'eq', expected: 200, schema: '' }],
      extractions: [{ name: 'shopToken', source: 'jsonpath', path: '$.access_token' }],
    }),
    step('Read a customer', 'GET', '{{baseUrl}}/customers/42'),
  ],
}

const RESULT = {
  title: SCENARIO.title, error: '', passed: false, durationMs: 41,
  steps: [
    {
      label: 'Read a customer', error: '', passed: false, skipped: false, statusCode: 200, durationMs: 12, extracted: {},
      assertions: [
        { type: 'status', message: 'status eq 200', passed: true },
        { type: 'jsonpath', message: '$.email: no such field (expected "ada@example.com")', passed: false },
      ],
    },
  ],
}

async function openScenario(page: Page, theme: 'dark' | 'light') {
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.addInitScript(({ scenario, detail, result, theme }) => {
    const b = (window as unknown as Record<string, Record<string, unknown>>)['__bridge']
    Object.assign(b, { workspacePath: '/ws', scenarios: [scenario], scenarioDetail: detail, scenarioResult: result })
    ;(b['settings'] as Record<string, unknown>)['theme'] = theme
  }, { scenario: SCENARIO, detail: DETAIL, result: RESULT, theme })
  await gotoApp(page)
  await page.locator('button[aria-label="Scenarios"]').click()
  await page.locator('aside').getByRole('button', { name: SCENARIO.title }).click()
  await page.getByPlaceholder('Step label').first().waitFor()
}

for (const theme of ['dark', 'light'] as const) {
  test(`@screenshot tip picture: a step takes a value (${theme})`, async ({ page }) => {
    await openScenario(page, theme)
    await tipImage(page.getByRole('button', { name: /^Extractions/ }).first().locator('xpath=ancestor::div[2]'), 'extraction', theme)
  })

  test(`@screenshot tip picture: a failed assertion (${theme})`, async ({ page }) => {
    await openScenario(page, theme)
    await page.getByRole('button', { name: 'Run', exact: true }).click()
    await page.getByText(/no such field/).first().waitFor()
    await tipImage(page.getByText(/no such field/).first().locator('xpath=ancestor::div[3]'), 'failed-assertion', theme)
  })

  test(`@screenshot tip picture: the Dev Servers menu (${theme})`, async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 800 })
    await page.addInitScript(t => {
      const b = (window as unknown as Record<string, Record<string, unknown>>)['__bridge']
      ;(b['settings'] as Record<string, unknown>)['theme'] = t
    }, theme)
    await gotoApp(page)
    await page.getByRole('menuitem', { name: 'Help' }).click()
    await page.getByRole('menuitem', { name: 'Dev Servers' }).hover()
    const entries = page.getByRole('menuitem', { name: 'Start Demo Server' }).locator('xpath=ancestor::ul[1]')
    await entries.waitFor()
    await tipImage(entries, 'dev-servers', theme)
  })
}
