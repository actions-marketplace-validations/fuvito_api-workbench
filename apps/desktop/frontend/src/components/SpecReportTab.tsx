import { useCallback, useEffect, useState } from 'react'
import { Download, FileSearch, Loader2 } from 'lucide-react'
import { getConformContext, getSpecReport, exportSpecReport, pickSpecFile, saveContentToFile } from '@/lib/bridge'
import type { CliFile, SpecReport, SpecSource } from '@/lib/bridge'
import { cn } from '@/lib/utils'
import { LargeSpecsNote } from './LargeSpecsNote'

/** A spec another page asks this one to report on. A new id asks again. */
export type SpecReportRequest = SpecSource & { id: number }

type Props = {
  workspacePath?: string
  request?: SpecReportRequest | null
  /** Tells the sidebar which workspace spec is shown */
  onSelectionChange?: (specPath: string) => void
}

const DOWNLOADS = [
  { format: 'html', label: 'Download HTML', file: 'spec-report.html' },
  { format: 'markdown', label: 'Download Markdown', file: 'spec-report.md' },
] as const

const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`

const field = 'rounded border border-[var(--color-border)] bg-[var(--color-background)] px-2 py-1'
const button = 'rounded border border-[var(--color-border)] px-2 py-1 hover:bg-[var(--color-muted)] disabled:opacity-50'

export function SpecReportTab({ workspacePath = '', request, onSelectionChange }: Props) {
  const [specs, setSpecs] = useState<CliFile[]>([])
  const [tooLarge, setTooLarge] = useState<string[]>([])
  const [typed, setTyped] = useState('')
  // a new object for each request, so asking again reads the spec again
  const [source, setSource] = useState<SpecSource | null>(null)
  const [report, setReport] = useState<SpecReport | null>(null)
  const [error, setError] = useState('')

  const readSpecs = useCallback(() => {
    getConformContext().then(c => { setSpecs(c.specs); setTooLarge(c.specsTooLarge ?? []) }).catch(() => setSpecs([]))
  }, [])
  useEffect(() => { readSpecs() }, [workspacePath, readSpecs])

  useEffect(() => {
    if (!request) return
    setTyped('')
    setSource({ specPath: request.specPath, scenarioPath: request.scenarioPath })
  }, [request?.id]) // eslint-disable-line react-hooks/exhaustive-deps

  const chosen = specs.some(f => f.path === source?.specPath) ? source!.specPath! : ''
  useEffect(() => { onSelectionChange?.(chosen) }, [chosen]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    setReport(null)
    setError('')
    if (!source) return
    let current = true
    getSpecReport(source)
      .then(r => { if (current) { if (r.error) setError(r.error); else setReport(r) } })
      .catch(e => { if (current) setError(String(e)) })
    return () => { current = false }
  }, [source])

  async function browse() {
    try {
      const picked = await pickSpecFile()
      if (picked.error) setError(picked.error)
      else if (picked.path) {
        setTyped(picked.path)
        setSource({ specPath: picked.path })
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
    <div data-testid="spec-report-page" className="flex flex-col h-full w-full overflow-hidden bg-[var(--color-background)]">
      <div className="shrink-0 px-5 py-3 border-b border-[var(--color-border)] bg-[var(--color-card)]">
        <h1 className="flex items-center gap-2 text-sm font-semibold text-[var(--color-foreground)]">
          <FileSearch size={15} className="text-amber-400" aria-hidden />
          Spec Report
        </h1>
        <p className="mt-0.5 text-xs text-[var(--color-muted-foreground)]">
          What is wrong, doubtful or worth a look in an OpenAPI document. Nothing is sent to the API it describes; to check
          that an API behaves as its spec says, use Check Conformance.
        </p>
      </div>

      <div className="flex-1 min-h-0 overflow-y-auto p-5 flex flex-col gap-4 text-xs">
        <div className="shrink-0 flex flex-col gap-3 max-w-3xl">
          <label className="flex flex-col gap-1">
            <span className="font-medium">Spec in this workspace</span>
            <select
              value={chosen}
              onFocus={readSpecs}
              onChange={e => { if (e.target.value) { setTyped(''); setSource({ specPath: e.target.value }) } }}
              className={field}
            >
              <option value="">{specs.length === 0 ? 'No spec found in the workspace' : 'Choose a spec…'}</option>
              {specs.map(f => <option key={f.path} value={f.path}>{f.label}</option>)}
            </select>
          </label>
          <LargeSpecsNote names={tooLarge} />
          <form className="flex flex-col gap-1" onSubmit={e => { e.preventDefault(); if (typed.trim()) setSource({ specPath: typed.trim() }) }}>
            <label htmlFor="spec-report-address" className="font-medium">Or any spec, by address or file</label>
            <div className="flex flex-wrap items-center gap-2">
              <input
                id="spec-report-address"
                value={typed}
                onChange={e => setTyped(e.target.value)}
                placeholder="https://example.com/openapi.json, or choose a file"
                className={cn(field, 'flex-1 min-w-[12rem] font-mono')}
              />
              <button type="button" onClick={() => void browse()} className={button}>Browse…</button>
              <button type="submit" disabled={!typed.trim()} className={cn(button, 'font-medium')}>Show report</button>
            </div>
            <span className="text-[11px] text-[var(--color-muted-foreground)]">Up to 64 MB. A workspace is not needed.</span>
          </form>
        </div>

        {error && <p role="alert" className="text-red-400 break-words">{error}</p>}
        {source && !report && !error && <p className="flex items-center gap-2 text-[var(--color-muted-foreground)]"><Loader2 size={13} className="animate-spin" aria-hidden /> Reading the spec…</p>}
        {report && (
          <div className="flex flex-col gap-3">
            <div className="flex flex-wrap items-center gap-2">
              <p data-testid="spec-report-verdict" className={cn('flex-1 min-w-[16rem] font-semibold text-sm', !report.loads || report.errors > 0 ? 'text-red-400' : 'text-emerald-400')}>
                {!report.loads ? 'The spec does not load' : report.errors > 0 ? 'The spec loads, with errors' : 'The spec loads'}
                : {plural(report.errors, 'error')}, {plural(report.warnings, 'warning')}{report.possible > 0 && `, ${plural(report.possible, 'possible problem')}`}
              </p>
              {DOWNLOADS.map(item => (
                <button key={item.format} type="button" onClick={() => void download(item)} className={cn(button, 'flex items-center gap-1.5')}>
                  <Download size={12} aria-hidden /> {item.label}
                </button>
              ))}
            </div>
            <p className="font-mono text-[var(--color-muted-foreground)] break-all">{report.source}</p>
            {!report.loads && <p className="text-[var(--color-muted-foreground)]">These were found in one pass; there may be more. Correct them and read the report again.</p>}
            <p className="text-[var(--color-muted-foreground)]">A line number is where the operation, path or component starts.</p>
            {report.possible > 0 && <p className="text-sky-400">Possible problems may or may not be errors: they are often intended, and they change neither the verdict nor an exit code.</p>}
            {report.groups.map(g => (
              <details key={report.source + g.severity + g.check} open={g.severity === 'error'} className="rounded border border-[var(--color-border)] px-3 py-2">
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
          </div>
        )}
      </div>
    </div>
  )
}
