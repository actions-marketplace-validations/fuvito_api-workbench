import fs from 'fs'
import path from 'path'
import { fileURLToPath } from 'url'
import type { Page } from '@playwright/test'

const here = path.dirname(fileURLToPath(import.meta.url))

// The CLI builder's real catalog, written by a Go test (cli_builder_service_test.go) so a screenshot
// shows the commands the app really offers. Call it before gotoApp.
export async function useRealCliCatalog(page: Page) {
  const real = JSON.parse(fs.readFileSync(path.join(here, 'cli-catalog.json'), 'utf8')) as { catalog: unknown; notes: unknown }
  await page.addInitScript(({ catalog, notes }) => {
    const b = (window as unknown as Record<string, Record<string, unknown>>)['__bridge']
    b['cliCatalog'] = catalog
    b['cliNotes'] = notes
  }, real)
}
