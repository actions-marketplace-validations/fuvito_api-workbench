import type { Page, Locator } from '@playwright/test'
import * as fs from 'fs'
import * as path from 'path'

export const BASE = 'http://127.0.0.1:34215'
export const OUT = 'C:/dev/clrsig-project-notes/course-walkthrough/assets/screenshots'

export async function shot(page: Page, name: string) {
  fs.mkdirSync(OUT, { recursive: true })
  await page.screenshot({ path: path.join(OUT, `${name}.png`) })
  console.log(`[shot] ${name}.png`)
}

export async function openWs(page: Page, dir: string) {
  await page.addInitScript(() => localStorage.setItem('ui.tipsAtStart', 'false'))
  await page.goto(BASE + '/')
  await page.getByRole('menubar').waitFor({ timeout: 30_000 })
  await page.evaluate(async (d) => (window as any).go.main.WorkspaceService.OpenWorkspaceByPath(d), dir)
  await page.reload()
  await page.getByRole('navigation', { name: 'Activity' }).waitFor({ timeout: 30_000 })
}

export async function conformPage(page: Page, o: { spec: string; env: string; writes?: boolean; options?: boolean }) {
  await page.getByRole('navigation', { name: 'Activity' }).getByRole('button', { name: 'Check Conformance' }).click()
  const main = page.getByRole('main')
  await main.getByRole('combobox', { name: 'Spec *' }).selectOption(o.spec)
  await main.getByRole('combobox', { name: 'Environment' }).selectOption(o.env)
  const w = main.getByRole('checkbox', { name: /Also send write/ })
  if (o.writes) await w.check(); else await w.uncheck()
  if (o.options) await openOptions(page)
  return main
}

export async function openOptions(page: Page) {
  const g = page.getByRole('main').locator('details').first()
  if (!(await g.evaluate((e: HTMLDetailsElement) => e.open))) await g.locator('summary').click()
}

export async function runConform(page: Page) {
  const main = page.getByRole('main')
  await main.getByRole('button', { name: 'Run conformance check' }).click()
  await main.getByRole('region', { name: 'Conformance results' }).waitFor({ timeout: 120_000 })
  await page.waitForTimeout(800)
}

export async function scrollTo(loc: Locator) {
  await loc.scrollIntoViewIfNeeded()
}
