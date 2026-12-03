import { useEffect, useState } from 'react'
import { X, Download, Loader2 } from 'lucide-react'
import { getSpecReport, exportSpecReport, pickSpecFile, saveContentToFile } from '@/lib/bridge'
import type { SpecReport, SpecSource } from '@/lib/bridge'
import { cn } from '@/lib/utils'

type Props = {
  /** Without one the dialog asks for a file or an address. */
  source?: SpecSource
  onClose: () => void
}

const DOWNLOADS = [
  { format: 'html', label: 'Download HTML', file: 'spec-report.html' },
  { format: 'markdown', label: 'Download Markdown', file: 'spec-report.md' },
] as const

const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`

export function SpecReportDialog({ source: given, onClose }: Props) {
  const [report, setReport] = useState<SpecReport | null>(null)
  const [error, setError] = useState('')
  const [typed, setTyped] = useState('')
  // a new object for each request, so asking again reads the spec again
  const [asked, setAsked] = useState<SpecSource | null>(null)
  const source = given ?? asked

  useEffect(() => {
    setReport(null)
    setError('')
    if (!source) return
    let current = true
    getSpecReport(source)
      .then(r => { if (current) { if (r.error) setError(r.error); else setReport(r) } })
      .catch(e => { if (current) setError(String(e)) })
    return () => { current = false }
  }, [given?.specPath, given?.scenarioPath, asked]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') onClose() }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose])

  async function browse() {
    try {
      const picked = await pickSpecFile()
      if (picked.error) setError(picked.error)
      else if (picked.path) {
        setTyped(picked.path)
        setAsked({ specPath: picked.path })
      }
    } catch (e) {
      setError(String(e))
    }
  }

  async function download(item: typeof DOWNLOADS[number]) {
    if (!source) return
    setError('')
    try {
      const res = await exportSpecReport(source, item.format)
      if (res.error) setError(res.error)
      else await saveContentToFile(res.content, item.file)
    } catch (e) {
      setError(String(e))
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60" onClick={onClose}>
      <div
        role="dialog"
        aria-label="Spec report"
        className="flex flex-col w-[800px] max-w-[92vw] h-[600px] max-h-[85vh] rounded-lg border border-[var(--color-border)] bg-[var(--color-card)] shadow-2xl overflow-hidden"
        onClick={e => e.stopPropagation()}
      >
        <div className="shrink-0 flex flex-wrap items-center gap-2 px-4 py-2.5 border-b border-[var(--color-border)]">
          <span className="flex-1 min-w-0 truncate text-sm font-semibold text-[var(--color-foreground)]">Spec report{report ? `: ${report.source}` : ''}</span>
          {report && DOWNLOADS.map(item => (
            <button key={item.format} type="button" onClick={() => void download(item)} className="flex items-center gap-1.5 rounded border border-[var(--color-border)] px-2 py-1 text-xs hover:bg-[var(--color-muted)]">
              <Download size={12} aria-hidden /> {item.label}
            </button>
          ))}
          <button type="button" aria-label="Close" onClick={onClose} className="p-1 rounded hover:bg-[var(--color-muted)]"><X size={14} aria-hidden /></button>
        </div>
        {!given && (
          <form
            className="shrink-0 flex flex-wrap items-center gap-2 px-4 py-2.5 border-b border-[var(--color-border)] text-xs"
            onSubmit={e => { e.preventDefault(); if (typed.trim()) setAsked({ specPath: typed.trim() }) }}
          >
            <input
              aria-label="Spec address or file"
              autoFocus
              value={typed}
              onChange={e => setTyped(e.target.value)}
              placeholder="https://example.com/openapi.json, or choose a file"
              className="flex-1 min-w-[12rem] rounded border border-[var(--color-border)] bg-[var(--color-background)] px-2 py-1 font-mono"
            />
            <button type="button" onClick={() => void browse()} className="rounded border border-[var(--color-border)] px-2 py-1 hover:bg-[var(--color-muted)]">Browse…</button>
            <button type="submit" disabled={!typed.trim()} className="rounded border border-[var(--color-border)] px-2 py-1 font-medium hover:bg-[var(--color-muted)] disabled:opacity-50">Show report</button>
          </form>
        )}
        <div className="flex-1 min-h-0 overflow-y-auto p-4 flex flex-col gap-3 text-xs">
          {error && <p role="alert" className="text-red-400 break-words">{error}</p>}
          {!source && <p className="text-[var(--color-muted-foreground)]">Report on any OpenAPI spec, also one outside the workspace or too large for its list.</p>}
          {source && !report && !error && <p className="flex items-center gap-2 text-[var(--color-muted-foreground)]"><Loader2 size={13} className="animate-spin" aria-hidden /> Reading the spec…</p>}
          {report && (
            <>
              <p data-testid="spec-report-verdict" className={cn('font-semibold text-sm', !report.loads || report.errors > 0 ? 'text-red-400' : 'text-emerald-400')}>
                {!report.loads ? 'The spec does not load' : report.errors > 0 ? 'The spec loads, with errors' : 'The spec loads'}
                : {plural(report.errors, 'error')}, {plural(report.warnings, 'warning')}{report.possible > 0 && `, ${plural(report.possible, 'possible problem')}`}
              </p>
              {!report.loads && <p className="text-[var(--color-muted-foreground)]">These were found in one pass; there may be more. Correct them and open the report again.</p>}
              <p className="text-[var(--color-muted-foreground)]">A line number is where the operation, path or component starts.</p>
              {report.possible > 0 && <p className="text-sky-400">Possible problems may or may not be errors: they are often intended, and they change neither the verdict nor an exit code.</p>}
              {report.groups.map(g => (
                <details key={g.severity + g.check} open={g.severity === 'error'} className="rounded border border-[var(--color-border)] px-3 py-2">
                  <summary className="cursor-pointer font-medium">
                    <span className={g.severity === 'error' ? 'text-red-400' : g.severity === 'possible' ? 'text-sky-400' : 'text-amber-400'}>{plural(g.total, g.severity === 'possible' ? 'possible problem' : g.severity)}</span>
                    <span className="ml-1.5 font-mono text-[var(--color-muted-foreground)]">{g.check}</span> {g.title}
                  </summary>
                  <p className="mt-1 text-[var(--color-muted-foreground)]">Why: {g.why}{g.fix && ` Fix: ${g.fix}`}</p>
                  <ul className="mt-2 flex flex-col gap-1.5">
                    {g.items.map((i, k) => (
                      <li key={k} className="break-words">
                        {i.line > 0 && <span className="mr-1.5 font-mono text-[var(--color-muted-foreground)]">line {i.line}</span>}
                        {i.what}
                        {!g.fix && <span className="block text-[var(--color-muted-foreground)]">Fix: {i.fix}</span>}
                      </li>
                    ))}
                  </ul>
                  {g.total > g.items.length && <p className="mt-2 text-amber-400">{g.total - g.items.length} more are in the downloaded report.</p>}
                </details>
              ))}
            </>
          )}
        </div>
      </div>
    </div>
  )
}
