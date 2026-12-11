import type { CliCommand } from '@/lib/bridge'

// The catalog's commands under their headings, in the order the catalog lists them.
export function groupBySection(catalog: CliCommand[]): Array<{ name: string; commands: CliCommand[] }> {
  const out: Array<{ name: string; commands: CliCommand[] }> = []
  for (const c of catalog) {
    const heading = c.section || 'Commands'
    const group = out.find(g => g.name === heading)
    if (group) group.commands.push(c)
    else out.push({ name: heading, commands: [c] })
  }
  return out
}
