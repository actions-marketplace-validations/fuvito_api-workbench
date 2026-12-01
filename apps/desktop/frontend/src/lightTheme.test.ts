/// <reference types="node" />
import { readFileSync } from 'node:fs'
import { describe, it, expect } from 'vitest'

// The 300 shades are made for dark backgrounds: on the light theme's white they are hard to read
// (B-193). index.css gives each one that is used a darker color there; this fails for one that has none.
const sources = import.meta.glob(['./**/*.{ts,tsx}', '!./**/*.test.*'], { query: '?raw', import: 'default', eager: true }) as Record<string, string>
// read from disk: the test runner hands out CSS imports as empty text
const css = readFileSync(`${process.cwd()}/src/index.css`, 'utf8')

const PALE = /(?<![\w-])(?:(?:hover|focus|group-hover):)?text-[a-z]+-(?:100|200|300)(?:\/\d+)?/g
const escapeClass = (name: string) => name.replace(/[:/]/g, m => `\\${m}`)

describe('light theme', () => {
  const used = [...new Set(Object.values(sources).flatMap(source => source.match(PALE) ?? []))].sort()

  it('finds the pale shades it is meant to guard', () => {
    expect(Object.keys(sources).length).toBeGreaterThan(50)
    expect(css).toContain(':root.light')
  })

  it('gives every pale text shade in use a color of its own', () => {
    const missing = used.filter(name => !css.includes(`:root.light .${escapeClass(name)}${name.includes(':') ? ':' : ' '}`))
    expect(missing).toEqual([])
  })
})
