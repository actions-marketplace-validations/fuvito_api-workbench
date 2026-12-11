import type { Locator } from '@playwright/test'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

// The pictures of the app's tips: a part of a page, cut by the screenshot tests so that a rerun
// brings them up to date. They are served from public/, which the app is built with.
const TIPS_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../frontend/public/tips')

export async function tipImage(target: Locator, name: string, theme: 'dark' | 'light') {
  await target.screenshot({ path: path.join(TIPS_DIR, `${name}-${theme}.png`), animations: 'disabled', scale: 'css' })
}
