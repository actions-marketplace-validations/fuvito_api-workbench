// The tips shown when a workspace opens (once per run) and from Help. The content is data, so that a test in apps/cli
// can check every command in it against the real command tree.
import data from './tips.json'

export type Tip = {
  id: string
  title: string
  text?: string
  points?: { name: string; text: string }[]
  commands: string[]
  // the name of the pictures in public/tips, or empty
  picture: string
  alt: string
}

export const TIPS: Tip[] = data

// The idea the other tips rest on: a first-time reader gets it first
export const FIRST_TIP = 'purposes'

const OFF = 'ui.tipsAtStart'
const SEEN = 'ui.tipsSeen'

const read = (key: string): string | null => {
  try { return localStorage.getItem(key) } catch { return null }
}
const write = (key: string, value: string) => {
  try { localStorage.setItem(key, value) } catch { /* best effort: the tips show again */ }
}

// tips show until someone switches them off, also when the choice cannot be read
export const tipsAtStart = () => read(OFF) !== 'false'
export const setTipsAtStart = (on: boolean) => write(OFF, String(on))
export const tipsSeen = () => read(SEEN) === 'true'
export const markTipsSeen = () => write(SEEN, 'true')

export function tipOrder(first: boolean, random: () => number = Math.random): Tip[] {
  const order = [...TIPS]
  for (let i = order.length - 1; i > 0; i--) {
    const j = Math.floor(random() * (i + 1))
    ;[order[i], order[j]] = [order[j], order[i]]
  }
  if (first) order.unshift(...order.splice(order.findIndex(t => t.id === FIRST_TIP), 1))
  return order
}
