import { describe, it, expect } from 'vitest'
import { parseChangelog } from './changelog'
import changelog from '../../../wails/help/changelog.md?raw'

describe('parseChangelog', () => {
  it('reads headings and their lines, whatever the line endings, and ignores the rest', () => {
    const text = '# Changelog\r\n\r\n- not in a release\r\n## 1.2.0 — 2026-01-02\r\n\r\n- one\r\nprose\r\n- two\r\n## Notes\r\n## 1.1.0 — 2026-01-01\r\n- three\r\n'
    expect(parseChangelog(text)).toEqual([
      { version: '1.2.0', date: '2026-01-02', items: ['one', 'two'] },
      { version: '1.1.0', date: '2026-01-01', items: ['three'] },
    ])
  })

  it('reads the shipped file: every release has changes, newest first, none twice', () => {
    const releases = parseChangelog(changelog)
    expect(releases.length).toBeGreaterThanOrEqual(35)
    expect(releases.every(r => r.items.length > 0)).toBe(true)
    // every "## " heading of the file was understood
    expect(releases.length).toBe(changelog.split('\n').filter(l => l.startsWith('## ')).length)
    // a pre-release (0.24.0-rc.1, then -rc.2) comes before the release it leads to (0.24.0) and after the one before
    const key = (version: string) => {
      const [base, label] = version.split('-')
      const numbers = (label ?? '').match(/\d+/g)?.map(Number) ?? []
      return [...base.split('.').map(Number), label ? 0 : 1, ...numbers]
    }
    const newer = (a: number[], b: number[]) => {
      for (let i = 0; i < Math.max(a.length, b.length); i++) {
        const diff = (a[i] ?? 0) - (b[i] ?? 0)
        if (diff !== 0) return diff > 0
      }
      return false
    }
    const keys = releases.map(r => key(r.version))
    for (let i = 1; i < keys.length; i++) {
      expect(newer(keys[i - 1], keys[i]), `${releases[i - 1].version} must be newer than ${releases[i].version}`).toBe(true)
    }
  })

  it('reads a pre-release version with its label', () => {
    const releases = parseChangelog('## 0.24.0-rc.1 — 2026-12-02\n\n- A change\n\n## 0.23.0 — 2026-12-01\n\n- An older change\n')
    expect(releases.map(r => r.version)).toEqual(['0.24.0-rc.1', '0.23.0'])
    expect(releases[0].items).toEqual(['A change'])
    expect(releases[1].items).toEqual(['An older change'])
  })
})
