import { useEffect, useState } from 'react'
import { cn } from '@/lib/utils'
import { getConformContext } from '@/lib/bridge'
import type { CliFile } from '@/lib/bridge'

type Props = {
  workspacePath: string
  selectedSpec: string
  // Shows the report about the spec.
  onSelectSpec: (path: string) => void
}

export function SpecReportSidebarPanel({ workspacePath, selectedSpec, onSelectSpec }: Props) {
  const [specs, setSpecs] = useState<CliFile[] | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    let current = true
    getConformContext()
      .then(c => { if (current) { setSpecs(c.specs); setError('') } })
      .catch(e => { if (current) setError(String(e)) })
    return () => { current = false }
  }, [workspacePath])

  return (
    <div data-testid="sidebar-specreport" className="flex flex-col flex-1 overflow-auto text-xs">
      <h3 className="px-3 pt-3 pb-1 text-[10px] font-semibold uppercase tracking-widest text-[var(--color-muted-foreground)]">Specs</h3>
      {error && <p role="alert" className="px-3 py-2 text-red-400">{error}</p>}
      {specs?.length === 0 && <p className="px-3 pb-2 text-[var(--color-muted-foreground)]">No OpenAPI spec was found in this workspace. The page also takes an address or any file.</p>}
      <ul aria-label="Specs to report on">
        {specs?.map(f => (
          <li key={f.path}>
            <button
              type="button"
              title={f.path}
              aria-pressed={f.path === selectedSpec}
              onClick={() => onSelectSpec(f.path)}
              className={cn('w-full text-left px-3 py-1.5 truncate hover:bg-[var(--color-muted)]', f.path === selectedSpec && 'bg-[var(--color-muted)] border-l-2 border-[var(--color-accent)] pl-[10px]')}
            >
              {f.label}
            </button>
          </li>
        ))}
      </ul>
    </div>
  )
}
