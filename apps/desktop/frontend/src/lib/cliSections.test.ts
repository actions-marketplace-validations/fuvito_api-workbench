import { describe, it, expect } from 'vitest'
import { groupBySection } from './cliSections'
import type { CliCommand } from '@/lib/bridge'

const cmd = (name: string, section: string) => ({ name, section }) as CliCommand

describe('groupBySection', () => {
  it('keeps the catalog order of headings and of commands inside them', () => {
    const groups = groupBySection([cmd('run', 'A'), cmd('diff', 'B'), cmd('validate', 'A')])
    expect(groups.map(g => [g.name, g.commands.map(c => c.name)])).toEqual([['A', ['run', 'validate']], ['B', ['diff']]])
  })

  it('puts a command without a heading under Commands', () => {
    expect(groupBySection([cmd('run', '')]).map(g => g.name)).toEqual(['Commands'])
  })
})
