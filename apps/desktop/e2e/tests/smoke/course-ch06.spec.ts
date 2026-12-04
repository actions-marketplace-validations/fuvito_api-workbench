/**
 * Course-2 Chapter 6 screenshot capture: Contract Validation Server
 * (before/after environments, Run All, failure detail, currency assertion).
 * Runs against `wails dev` (real Go backend) on http://127.0.0.1:34215 —
 * NOT the playwright webServer; that port is started manually because 34115
 * is already owned by another dev instance.
 *
 * Run: E2E_SMOKE=1 npx playwright test tests/smoke/course-ch06.spec.ts --project=smoke
 */
import { test, expect } from '@playwright/test'
import * as fs from 'fs'
import * as path from 'path'

const BASE = 'http://127.0.0.1:34215'
const OUT = 'C:/dev/clrsig-project-notes/course-walkthrough/assets/screenshots'

test.describe.configure({ mode: 'serial' })
test.setTimeout(300_000)

async function shot(page: import('@playwright/test').Page, name: string) {
  fs.mkdirSync(OUT, { recursive: true })
  await page.screenshot({ path: path.join(OUT, `${name}.png`) })
  console.log(`[shot] ${name}.png`)
}

test('ch06 contract validation server walkthrough', async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem('ui.tipsAtStart', 'false'))
  await page.goto(BASE + '/')
  await page.getByRole('menubar').waitFor({ timeout: 30_000 })

  // Help → Dev Servers → Start Contract Validation Server
  await page.getByRole('menubar').getByRole('menuitem', { name: 'Help', exact: true }).click()
  const devServers = page.getByRole('menuitem', { name: 'Dev Servers' })
  await devServers.waitFor({ timeout: 5_000 })
  await devServers.hover()
  await page.waitForTimeout(400)
  await shot(page, 'ch06-menu-devservers')
  const startItem = page.getByRole('menuitem', { name: 'Start Contract Validation Server' })
  if (await startItem.count()) {
    await startItem.click()
  } else {
    // server already running from an earlier pass — its temp workspace is already open
    await page.keyboard.press('Escape')
  }

  // Temporary workspace opens; status bar gets an Environment select with before/after
  const envSel = page.locator('footer select[aria-label="Environment"]')
  await envSel.waitFor({ timeout: 60_000 })
  await expect(envSel.locator('option', { hasText: 'before' })).toHaveCount(1)
  await expect(envSel.locator('option', { hasText: 'after' })).toHaveCount(1)
  const wsDir = await page.evaluate(async () => (window as any).go.main.WorkspaceService.GetWorkspacePath())
  console.log('[ws]', wsDir)

  // Scenarios sidebar: the shipped scenario tree
  await page.locator('button[aria-label="Scenarios"]').click()
  await page.getByRole('button', { name: /1-what-we-rely-on/ }).waitFor({ timeout: 15_000 })
  await page.waitForTimeout(500)
  await shot(page, 'ch06-temp-workspace')

  // Run All with "before" — everything passes
  await envSel.selectOption({ label: 'before' })
  await page.locator('button[title="Run all scenarios"]').click()
  await page.getByText('All passed').waitFor({ timeout: 90_000 })
  await page.waitForTimeout(400)
  await shot(page, 'ch06-run-before-all-passed')

  // Switch environment to "after", run again — 3 of 4 fail
  await envSel.selectOption({ label: 'after' })
  await page.getByRole('button', { name: 'Run Again' }).click()
  await page.getByText('3 failed', { exact: true }).waitFor({ timeout: 90_000 })
  await page.waitForTimeout(400)
  await shot(page, 'ch06-run-after-failures')

  // Open the failed scenario — step-level detail (rows are file names)
  await page.getByRole('row', { name: /1-what-we-rely-on/ }).click()
  await page.getByRole('option', { name: /Read a customer/ }).waitFor({ timeout: 15_000 })
  await page.getByRole('option', { name: /Read a customer/ }).click()
  // Result tab (step pane) shows the failed assertion against the real response
  await page.getByRole('tablist', { name: 'Step views' }).getByRole('tab', { name: 'Result' }).click().catch(() => {})
  await page.waitForTimeout(800)
  await shot(page, 'ch06-scenario-failed-steps')

  // Currency exercise: add the missing assertion to the scenario file on disk,
  // refresh, run that scenario — the unnoticed change is now caught.
  const scenPath = path.join(
    wsDir.replace(/\//g, path.sep),
    'scenarios', '3-what-gets-through', '1-harmless-and-unnoticed.yaml')
  const yaml = fs.readFileSync(scenPath, 'utf8')
  if (!yaml.includes('path: $[0].currency')) {
    const out = yaml.replace(
      'expected: 49.9',
      'expected: 49.9\n      - type: jsonpath\n        path: $[0].currency\n        operator: eq\n        expected: "EUR"')
    if (out === yaml) throw new Error('currency assertion insert failed: anchor not found')
    fs.writeFileSync(scenPath, out)
    console.log('[edit] currency assertion added to', scenPath)
  }
  await page.locator('button[title="Refresh scenarios"]').click()
  await page.getByRole('button', { name: /1-harmless-and-unnoticed/ }).click()
  await page.getByRole('option', { name: /List products/ }).waitFor({ timeout: 15_000 })
  await page.getByRole('button', { name: 'Run', exact: true }).click()
  await page.waitForTimeout(4000)
  await page.getByRole('tablist', { name: 'Step views' }).getByRole('tab', { name: 'Result' }).click().catch(() => {})
  await page.waitForTimeout(500)
  await shot(page, 'ch06-currency-assertion-caught')

  // Cleanup: stop the dev server (removes temp workspace, restores previous)
  await page.evaluate(async () => {
    try { await (window as any).go.main.ContractServerService.Stop() } catch {}
  })
})
