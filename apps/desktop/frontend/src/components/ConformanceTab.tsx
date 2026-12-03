import { useEffect, useRef, useState } from 'react'
import { ShieldCheck, Terminal, Play, Square, AlertTriangle, Download } from 'lucide-react'
import { cn } from '@/lib/utils'
import { SpecReportDialog } from './SpecReportDialog'
import {
  getConformContext, inspectConformSpec, runConformance, cancelConformance,
  exportConformReport, recordConformBaseline, saveContentToFile, openInSystemViewer, onConformanceProgress,
} from '@/lib/bridge'
import { isLocalUrl, parseVars, parsePathLimits, splitList, cliValues } from '@/lib/conformHelpers'
import { FindingView } from '@/components/FindingView'
import type { ConformSummary } from '@/components/ConformanceSidebarPanel'
import type { ConformProgress, ConformContext, ConformSpecInfo, ConformRunOutput, ConformOperation, ConformReportFormat, RecordedBaseline, ConformBaseline, ConformViolation, SpecIssue } from '@/lib/bridge'

const inputClass =
  'w-full rounded border border-[var(--color-border)] bg-[var(--color-background)] px-2 py-1 text-xs text-[var(--color-foreground)] outline-none focus:border-[var(--color-accent)]'

function Tile({ label, value, total, tone }: { label: string; value: number; total: number; tone: 'neutral' | 'good' | 'bad' | 'warn' }) {
  const active = value > 0
  const color = tone === 'neutral' || !active
    ? 'text-[var(--color-foreground)]'
    : tone === 'good' ? 'text-emerald-400' : tone === 'bad' ? 'text-red-400' : 'text-amber-400'
  const share = total > 0 ? Math.round((value / total) * 100) : 0
  return (
    <div className="rounded border border-[var(--color-border)] bg-[var(--color-card)] px-3 py-2">
      <div className="text-[11px] text-[var(--color-muted-foreground)]">{label}</div>
      <div className={cn('text-xl font-semibold tabular-nums', color)}>{value}</div>
      <div className="text-[11px] text-[var(--color-muted-foreground)]">{share}% of {total}</div>
    </div>
  )
}

const KIND_LABEL: Record<string, string> = {
  'wrong-type': 'wrong type',
  'missing-field': 'missing field',
  'missing-value': 'missing value',
  'undeclared-status': 'undeclared status',
  'wrong-content-type': 'wrong content type',
  'missing-header': 'missing header',
  'bad-header': 'bad header',
  'request': 'invalid request',
  'no-response': 'no answer',
  'other': 'other difference',
}

function isWrite(method: string): boolean {
  const m = method.toUpperCase()
  return m !== 'GET' && m !== 'HEAD'
}

// An operation is named as the spec writes it, like in the reports the page exports.
const shownPath = (op: ConformOperation) => op.specPath || op.path

function ProblemCard({ op }: { op: ConformOperation }) {
  const findings = op.findings ?? []
  return (
    <article aria-label={`${op.method} ${shownPath(op)} fails`} className="rounded border border-red-500/40 bg-red-500/5 p-3 flex flex-col gap-2">
      <header className="flex flex-wrap items-baseline gap-x-2 text-xs">
        <span className="rounded bg-red-500/20 px-1.5 py-0.5 text-[10px] font-bold text-red-400">
          {op.status === 'error' ? 'NO ANSWER' : op.status === 'blocked' ? 'NOT SENT' : 'FAILED'}
        </span>
        <span className="font-mono font-semibold">{op.method}</span>
        <span className="font-mono">{shownPath(op)}</span>
        {op.statusCode > 0 && <span className="text-[var(--color-muted-foreground)]">answered {op.statusCode} in {op.durationMs} ms</span>}
      </header>
      {findings.map((f, i) => <FindingView key={i} f={f} context={`${op.method} ${shownPath(op)}`} />)}
      {findings.length === 0 && (
        <ul className="list-disc pl-5 font-mono text-[11px] text-red-400">
          {op.error && <li className="break-all">{op.error}</li>}
          {op.violations.map((v, i) => <li key={i} className="break-all">{v}</li>)}
        </ul>
      )}
    </article>
  )
}

const EXPORTS: { format: ConformReportFormat; label: string; file: string }[] = [
  { format: 'html', label: 'HTML report', file: '' },
  { format: 'junit', label: 'JUnit XML', file: 'conformance.xml' },
  { format: 'json', label: 'JSON', file: 'conformance.json' },
  { format: 'markdown', label: 'Markdown', file: 'conformance.md' },
]

function ExportMenu({ disabled }: { disabled: boolean }) {
  const [open, setOpen] = useState(false)
  const [error, setError] = useState('')

  async function run(item: (typeof EXPORTS)[number]) {
    setOpen(false)
    setError('')
    try {
      const res = await exportConformReport(item.format)
      if (res.error) { setError(res.error); return }
      if (item.format === 'html') {
        const err = await openInSystemViewer(res.content, 'html')
        if (err) setError(err)
      } else {
        await saveContentToFile(res.content, item.file)
      }
    } catch (e) {
      setError(String(e))
    }
  }

  return (
    <div className="relative flex items-center gap-2">
      {error && <span role="alert" className="text-[11px] text-red-400 truncate max-w-[16rem]" title={error}>{error}</span>}
      <button
        type="button"
        disabled={disabled}
        onClick={() => setOpen(o => !o)}
        className="flex items-center gap-1.5 rounded border border-[var(--color-border)] px-2 py-1 text-xs text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)] disabled:opacity-40 disabled:hover:bg-transparent"
      >
        <Download size={12} aria-hidden /> Export report
      </button>
      {open && !disabled && (
        <div className="absolute right-0 top-full mt-1 z-50 min-w-[9rem] rounded border border-[var(--color-border)] bg-[var(--color-card)] shadow-lg py-1 text-xs">
          {EXPORTS.map(item => (
            <button key={item.format} type="button" onClick={() => run(item)} className="w-full text-left px-3 py-1.5 hover:bg-[var(--color-muted)]">
              {item.label}
            </button>
          ))}
        </div>
      )}
    </div>
  )
}

function SpecHealth({ issues }: { issues: SpecIssue[] }) {
  if (issues.length === 0) return null
  const errors = issues.filter(i => i.severity === 'error').length
  return (
    <details open={errors > 0} role="region" aria-label="Spec health" className="rounded border border-amber-500/40 bg-amber-500/5 px-3 py-2 text-xs">
      <summary data-testid="spec-health" className="cursor-pointer font-medium text-amber-400">
        The spec itself has {issues.length} problem{issues.length === 1 ? '' : 's'}{errors > 0 ? ` (${errors} to fix first)` : ''}: response violations blame the server for what the spec got wrong
      </summary>
      <ul className="mt-2 flex flex-col gap-2">
        {issues.map((i, k) => (
          <li key={k}>
            <p><span className={i.severity === 'error' ? 'text-red-400' : 'text-amber-400'}>{i.severity}</span> <span className="font-mono text-[var(--color-muted-foreground)]">{i.check}</span> {i.what}</p>
            <p className="text-[var(--color-muted-foreground)]">Why: {i.why} Fix: {i.fix}</p>
          </li>
        ))}
      </ul>
    </details>
  )
}

function BaselineSummary({ b }: { b: ConformBaseline }) {
  const list = (label: string, items: ConformViolation[], tone: string) => items.length > 0 && (
    <details className="mt-1" open={label === 'New'}>
      <summary className={cn('cursor-pointer text-[11px] font-medium', tone)}>{label} ({items.length})</summary>
      <ul className="mt-1 text-[11px]">
        {items.map((v, i) => (
          <li key={i} className="py-0.5">
            <span className="font-mono">{v.operation}</span>
            {v.check && <span className="ml-1.5 font-mono text-[var(--color-muted-foreground)]">{v.check}</span>}
            {v.where && <span className="ml-1.5 font-mono text-[var(--color-muted-foreground)]">{v.where}</span>}
            <span className="ml-1.5">{v.summary}</span>
          </li>
        ))}
      </ul>
    </details>
  )
  return (
    <div role="region" aria-label="Baseline" className="rounded border border-[var(--color-border)] px-3 py-2 text-xs">
      <p data-testid="baseline-summary" className="font-medium">
        Against the baseline: {b.known.length} known, <span className={b.new.length > 0 ? 'text-red-400' : ''}>{b.new.length} new</span>, {b.fixed.length} fixed
      </p>
      {list('New', b.new, 'text-red-400')}
      {list('Fixed', b.fixed, 'text-emerald-400')}
      {list('Known', b.known, 'text-[var(--color-muted-foreground)]')}
      {b.fixed.length > 0 && <p className="mt-1 text-[11px] text-[var(--color-muted-foreground)]">Fixed violations stay in the baseline until you record it again.</p>}
      {b.legacy && <p className="mt-1 text-[11px] text-amber-400">This baseline uses the old format (written by clrsig 0.8.9 or earlier). It still works; recording a new baseline upgrades it.</p>}
    </div>
  )
}

// A choice made in the Check Conformance sidebar; `id` changes with every click so the same choice can be made again.
export type ConformRequest = { id: number; specPath?: string; envPath?: string }

type Props = {
  onOpenCliBuilder?: (values: Record<string, string>) => void
  request?: ConformRequest | null
  // The spec and environment now chosen on the page, and the totals of the last run, for the sidebar.
  onSelectionChange?: (sel: { specPath: string; envPath: string }) => void
  onResult?: (summary: ConformSummary) => void
}

export function ConformanceTab({ onOpenCliBuilder, request, onSelectionChange, onResult }: Props) {
  const [ctx, setCtx] = useState<ConformContext | null>(null)
  const [loadError, setLoadError] = useState('')
  const [specPath, setSpecPath] = useState('')
  const [reportFor, setReportFor] = useState('')
  const [reportOther, setReportOther] = useState(false)
  const [info, setInfo] = useState<ConformSpecInfo | null>(null)
  const [baseUrl, setBaseUrl] = useState('')
  const [envPath, setEnvPath] = useState('')
  const [allowWrites, setAllowWrites] = useState(false)
  const [confirmedRemote, setConfirmedRemote] = useState(false)
  const [tagsText, setTagsText] = useState('')
  const [pathsText, setPathsText] = useState('')
  const [timeoutText, setTimeoutText] = useState('')
  const [maxResponseText, setMaxResponseText] = useState('')
  const [pathLimitsText, setPathLimitsText] = useState('')
  const [varsText, setVarsText] = useState('')
  const [optionsOpen, setOptionsOpen] = useState(false)
  const [negative, setNegative] = useState(false)
  const [failFast, setFailFast] = useState(false)
  const [failOnWarning, setFailOnWarning] = useState(false)
  const [setupPath, setSetupPath] = useState('')
  const [baselinePath, setBaselinePath] = useState('')
  const [confirmRecord, setConfirmRecord] = useState(false)
  const [recorded, setRecorded] = useState<RecordedBaseline | null>(null)
  const [recordCoverage, setRecordCoverage] = useState(false)
  const [running, setRunning] = useState(false)
  const [progress, setProgress] = useState<ConformProgress | null>(null)
  const [output, setOutput] = useState<ConformRunOutput | null>(null)

  const [defaultsApplied, setDefaultsApplied] = useState(false)
  const [defaultsNote, setDefaultsNote] = useState('')
  const pendingBaseUrl = useRef('')

  const [appliedRequest, setAppliedRequest] = useState<ConformRequest | null>(null)
  if ((request ?? null) !== appliedRequest) {
    setAppliedRequest(request ?? null)
    if (request) {
      if (request.specPath !== undefined) setSpecPath(request.specPath)
      if (request.envPath !== undefined) setEnvPath(request.envPath)
    }
  }

  useEffect(() => { onSelectionChange?.({ specPath, envPath }) }, [specPath, envPath]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (!output || output.error) return
    onResult?.({ specPath, specTitle: output.specTitle, total: output.total, covered: output.covered, passing: output.passing, failing: output.failing, failed: !!output.failed, nothingChecked: output.outcome === 'nothing-checked' })
  }, [output]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    getConformContext().then(setCtx).catch(e => setLoadError(String(e)))
  }, [])

  // The workspace's clrsig.yaml chooses the starting point, once. It never turns on writes.
  useEffect(() => {
    if (!ctx || defaultsApplied) return
    setDefaultsApplied(true)
    const d = ctx.projectDefaults
    if (!d?.found) return
    const parts: string[] = []
    if (d.applied?.length) parts.push(`Starting values from ${d.file ?? 'clrsig.yaml'}: ${d.applied.join(', ')}.`)
    else if (d.note) parts.push(`${d.file ?? 'clrsig.yaml'} was found but gave nothing.`)
    if (d.note) parts.push(d.note + '.')
    setDefaultsNote(parts.join(' '))
    if (!specPath && d.specPath && ctx.specs.some(f => f.path === d.specPath)) {
      pendingBaseUrl.current = d.baseUrl ?? ''
      setSpecPath(d.specPath)
    }
    if (!envPath && d.environmentPath && ctx.environments.some(f => f.path === d.environmentPath)) setEnvPath(d.environmentPath)
    if (d.tags?.length) setTagsText(d.tags.join(', '))
    if (d.paths?.length) setPathsText(d.paths.join(', '))
    if (d.negative) setNegative(true)
    if (d.failOnWarning) setFailOnWarning(true)
    if (d.setupPath && (ctx.scenarios ?? []).some(f => f.path === d.setupPath)) setSetupPath(d.setupPath)
    if (d.baselinePath && (ctx.baselines ?? []).some(f => f.path === d.baselinePath)) setBaselinePath(d.baselinePath)
    if (d.requestTimeoutMs > 0) setTimeoutText(String(d.requestTimeoutMs))
    if (d.maxResponseTimeMs > 0) setMaxResponseText(String(d.maxResponseTimeMs))
    if (d.maxResponseTimeFor?.length) setPathLimitsText(d.maxResponseTimeFor.join('\n'))
    if (d.tags?.length || d.paths?.length || d.negative || d.failOnWarning || d.requestTimeoutMs > 0 || d.maxResponseTimeMs > 0 || d.maxResponseTimeFor?.length || d.setupPath || d.baselinePath) setOptionsOpen(true)
  }, [ctx]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (!running) return
    return onConformanceProgress(setProgress)
  }, [running])

  useEffect(() => {
    setOutput(null)
    setConfirmedRemote(false)
    if (!specPath) { setInfo(null); setBaseUrl(''); return }
    let current = true
    inspectConformSpec(specPath).then(i => {
      if (!current) return
      setInfo(i)
      setBaseUrl(pendingBaseUrl.current || i.serverUrl)
      pendingBaseUrl.current = ''
    }).catch(e => current && setInfo({ title: '', version: '', serverUrl: '', reads: 0, writes: 0, error: String(e) }))
    return () => { current = false }
  }, [specPath])

  if (loadError) return <div className="p-6 text-sm text-red-400" role="alert">Could not load the page: {loadError}</div>
  if (!ctx) return <div className="p-6 text-sm text-[var(--color-muted-foreground)]">Loading…</div>

  const remote = baseUrl !== '' && !isLocalUrl(baseUrl)
  const writes = info?.writes ?? 0
  const reads = info?.reads ?? 0
  const filtered = splitList(tagsText).length > 0 || splitList(pathsText).length > 0
  const timeoutMs = Number.parseInt(timeoutText, 10)
  const timeoutBad = timeoutText !== '' && !(timeoutMs > 0)
  const maxResponseMs = Number.parseInt(maxResponseText, 10)
  const maxResponseBad = maxResponseText !== '' && !(maxResponseMs > 0)
  const pathLimits = parsePathLimits(pathLimitsText)
  const parsedVars = parseVars(varsText)
  const canRun = !timeoutBad && !maxResponseBad && pathLimits.bad.length === 0 && parsedVars.bad.length === 0 && !!specPath && !info?.error && baseUrl.trim() !== '' && (!remote || confirmedRemote) && !running

  const sep = ctx.workspace.includes('\\') ? '\\' : '/'
  const recordPath = baselinePath || `${ctx.workspace}${sep}conform-baseline.yaml`
  const baselineExists = (ctx.baselines ?? []).some(f => f.path === recordPath)
  const recordLabel = (ctx.baselines ?? []).find(f => f.path === recordPath)?.label ?? recordPath.slice(ctx.workspace.length + 1)

  async function record() {
    setConfirmRecord(false)
    try {
      const r = await recordConformBaseline(recordPath)
      setRecorded(r)
      if (!r.error) {
        setCtx(await getConformContext())
        setBaselinePath(r.path)
      }
    } catch (e) {
      setRecorded({ path: recordPath, violations: 0, replaced: false, error: String(e) })
    }
  }

  async function run() {
    setRunning(true)
    setProgress(null)
    setOutput(null)
    setRecorded(null)
    setConfirmRecord(false)
    try {
      setOutput(await runConformance({
        specPath, baseUrl, envPath, allowWrites, confirmedRemote,
        tags: splitList(tagsText), paths: splitList(pathsText), negative, failFast, failOnWarning, setupScenario: setupPath, baselinePath,
        timeoutMs: timeoutBad || !timeoutText ? 0 : timeoutMs,
        maxResponseTimeMs: maxResponseBad || !maxResponseText ? 0 : maxResponseMs,
        maxResponseTimeFor: pathLimits.lines,
        recordCoverage: recordCoverage && !filtered,
        vars: parsedVars.vars,
      }))
    } catch (e) {
      setOutput({ error: String(e), specTitle: '', baseUrl, writes: allowWrites, durationMs: 0, operations: [], total: 0, covered: 0, notCovered: 0, passing: 0, failing: 0, probes: [], warnings: [] })
    } finally {
      setRunning(false)
    }
  }

  return (
    <div className="@container flex flex-col h-full w-full overflow-hidden bg-[var(--color-background)]">
      <div className="shrink-0 px-5 py-3 border-b border-[var(--color-border)] bg-[var(--color-card)] flex items-start gap-3">
        <div className="flex-1 min-w-0">
          <h1 className="flex items-center gap-2 text-sm font-semibold text-[var(--color-foreground)]">
            <ShieldCheck size={15} className="text-emerald-400" aria-hidden />
            Check Conformance
          </h1>
          <p className="mt-0.5 text-xs text-[var(--color-muted-foreground)]">
            Spec Conformance: call every operation in an OpenAPI spec and check that each response matches what the spec declares.
          </p>
          {defaultsNote && <p data-testid="project-defaults-note" className="mt-1 text-[11px] text-sky-400">{defaultsNote}</p>}
        </div>
        {onOpenCliBuilder && (
          <button
            type="button"
            onClick={() => onOpenCliBuilder(cliValues({
              specPath, baseUrl, envPath, activeEnvironment: ctx.activeEnvironment ?? '',
              tags: splitList(tagsText), paths: splitList(pathsText), negative, failFast, failOnWarning, setupPath, timeoutText, maxResponseText, allowWrites,
            }))}
            title="Open the CLI Command Builder with the choices on this page"
            className="shrink-0 flex items-center gap-1.5 rounded border border-[var(--color-border)] px-2 py-1 text-xs text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)]"
          >
            <Terminal size={12} aria-hidden /> Get CLI command
          </button>
        )}
      </div>

      <div className="flex flex-col @3xl:flex-row flex-1 min-h-0 overflow-y-auto @3xl:overflow-hidden">
      <div className="shrink-0 @3xl:shrink @3xl:flex-1 min-w-0 @3xl:overflow-y-auto p-5 flex flex-col gap-5">
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="flex flex-col gap-1">
            <label htmlFor="conf-spec" className="text-xs font-medium">Spec <span className="text-red-400">*</span></label>
            <select id="conf-spec" value={specPath} onChange={e => setSpecPath(e.target.value)} className={inputClass}>
              <option value="">Choose a spec…</option>
              {ctx.specs.map(f => <option key={f.path} value={f.path}>{f.label}</option>)}
            </select>
            {ctx.specs.length === 0 && (
              <p className="text-[11px] text-[var(--color-muted-foreground)]">No OpenAPI spec was found in this workspace. Import one from the Requests panel.</p>
            )}
            {info?.error && <p role="alert" className="text-[11px] text-red-400">{info.error}</p>}
            {specPath && (
              <button type="button" onClick={() => setReportFor(specPath)} className="self-start text-[11px] underline text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)]">
                Spec report
              </button>
            )}
            <button type="button" onClick={() => setReportOther(true)} className="self-start text-[11px] underline text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)]">
              Report on another file or address…
            </button>
          </div>

          <div className="flex flex-col gap-1">
            <label htmlFor="conf-env" className="text-xs font-medium">Environment</label>
            <select id="conf-env" value={envPath} onChange={e => setEnvPath(e.target.value)} className={inputClass}>
              <option value="">Active environment</option>
              {ctx.environments.map(f => <option key={f.path} value={f.path}>{f.label}</option>)}
            </select>
          </div>

          <div className="flex flex-col gap-1 sm:col-span-2">
            <label htmlFor="conf-base" className="text-xs font-medium">Base URL{info && !info.serverUrl && <span className="text-red-400"> *</span>}</label>
            <input id="conf-base" value={baseUrl} onChange={e => { setBaseUrl(e.target.value); setConfirmedRemote(false) }} placeholder="http://localhost:8120" className={cn(inputClass, 'font-mono')} />
            <p className="text-[11px] text-[var(--color-muted-foreground)]">
              {!info ? 'Choose a spec first; the address starts as the first server it declares.'
                : info.serverUrl ? 'Starts as the first server in the spec; change it to test another deployment.'
                : 'The spec declares no server, so enter the address to test.'}
            </p>
          </div>
        </div>

        {info && !info.error && <SpecHealth issues={info.lint ?? []} />}

        {remote && (
          <label className="flex items-start gap-2 rounded border border-amber-500/40 bg-amber-500/10 p-3 text-xs cursor-pointer">
            <input type="checkbox" checked={confirmedRemote} onChange={e => setConfirmedRemote(e.target.checked)} className="mt-0.5" />
            <span>
              <span className="font-semibold text-amber-400"><AlertTriangle size={12} className="inline -mt-0.5 mr-1" aria-hidden />This address is not on your computer.</span>{' '}
              Requests will go to <span className="font-mono">{baseUrl}</span>. I confirm I may test it.
            </span>
          </label>
        )}

        <div className="flex flex-col gap-1">
          <label className="flex items-center gap-2 text-xs cursor-pointer">
            <input type="checkbox" checked={allowWrites} onChange={e => setAllowWrites(e.target.checked)} />
            <span className="font-medium">Also send write requests (POST, PUT, PATCH, DELETE)</span>
          </label>
          <p data-testid="conform-send-note" className={cn('text-[11px]', allowWrites && writes > 0 ? 'text-amber-400' : 'text-[var(--color-muted-foreground)]')}>
            {!specPath
              ? 'By default only read requests (GET, HEAD) are sent.'
              : allowWrites
                ? `Will send ${reads} read and ${writes} write request${writes === 1 ? '' : 's'}. Writes can create, change or delete data.`
                : `Will send ${reads} read request${reads === 1 ? '' : 's'}. ${writes} write operation${writes === 1 ? ' is' : 's are'} skipped.`}
          </p>
        </div>

        <details
          open={optionsOpen}
          onToggle={e => setOptionsOpen((e.currentTarget as HTMLDetailsElement).open)}
          className="rounded border border-[var(--color-border)] bg-[var(--color-card)] px-3 py-2"
        >
          <summary className="cursor-pointer text-xs font-medium">Options</summary>
          <div className="mt-3 flex flex-col gap-1">
            <label htmlFor="conf-setup" className="text-xs font-medium">Run a scenario first</label>
            <select id="conf-setup" value={setupPath} onChange={e => setSetupPath(e.target.value)} className={inputClass}>
              <option value="">None</option>
              {(ctx.scenarios ?? []).map(f => <option key={f.path} value={f.path}>{f.label}</option>)}
            </select>
            <p className="text-[11px] text-[var(--color-muted-foreground)]">
              Usually a login. What its steps extract (a token, an id) is available to the generated requests as {'{{name}}'}, so secured operations are sent. If it fails, the check does not start.
            </p>
          </div>
          <div className="mt-3 flex flex-col gap-1">
            <label htmlFor="conf-baseline" className="text-xs font-medium">Baseline</label>
            <select id="conf-baseline" value={baselinePath} onChange={e => setBaselinePath(e.target.value)} className={inputClass}>
              <option value="">None</option>
              {(ctx.baselines ?? []).map(f => <option key={f.path} value={f.path}>{f.label}</option>)}
            </select>
            <p className="text-[11px] text-[var(--color-muted-foreground)]">
              Violations recorded in the baseline are accepted and only new ones fail the run, so an API with known problems can adopt the check and improve gradually. After a run, <strong>Record as baseline</strong> saves its violations.
            </p>
          </div>
          <div className="mt-3 grid gap-3 sm:grid-cols-3">
            <div className="flex flex-col gap-1">
              <label htmlFor="conf-tags" className="text-xs font-medium">Tags</label>
              <input id="conf-tags" value={tagsText} onChange={e => setTagsText(e.target.value)} placeholder="users, orders" className={inputClass} />
              <p className="text-[11px] text-[var(--color-muted-foreground)]">Only operations with one of these OpenAPI tags.</p>
            </div>
            <div className="flex flex-col gap-1">
              <label htmlFor="conf-paths" className="text-xs font-medium">Path prefixes</label>
              <input id="conf-paths" value={pathsText} onChange={e => setPathsText(e.target.value)} placeholder="/users, /orders" className={cn(inputClass, 'font-mono')} />
              <p className="text-[11px] text-[var(--color-muted-foreground)]">Only paths that start with one of these.</p>
            </div>
            <div className="flex flex-col gap-1">
              <label htmlFor="conf-timeout" className="text-xs font-medium">Request timeout (ms)</label>
              <input id="conf-timeout" value={timeoutText} onChange={e => setTimeoutText(e.target.value)} placeholder="10000" inputMode="numeric" className={cn(inputClass, 'font-mono')} />
              {timeoutBad && <p role="alert" className="text-[11px] text-red-400">Enter a number above 0, or leave empty.</p>}
            </div>
            <div className="flex flex-col gap-1">
              <label htmlFor="conf-max-response" className="text-xs font-medium">Slowest acceptable response (ms)</label>
              <input id="conf-max-response" value={maxResponseText} onChange={e => setMaxResponseText(e.target.value)} placeholder="no limit" inputMode="numeric" className={cn(inputClass, 'font-mono')} />
              {maxResponseBad
                ? <p role="alert" className="text-[11px] text-red-400">Enter a number above 0, or leave empty.</p>
                : <p className="text-[11px] text-[var(--color-muted-foreground)]">A slower operation fails; its response is still compared with the spec. Leave a margin.</p>}
            </div>
          </div>
          <div className="mt-3 flex flex-col gap-1">
            <label htmlFor="conf-path-limits" className="text-xs font-medium">Response-time limits for paths</label>
            <textarea
              id="conf-path-limits" value={pathLimitsText} onChange={e => setPathLimitsText(e.target.value)}
              rows={2} placeholder="/reports=2000" spellCheck={false} className={cn(inputClass, 'font-mono')}
            />
            {pathLimits.bad.length > 0
              ? <p role="alert" className="text-[11px] text-red-400">Use /path-prefix=ms, tag:name=ms or GET /path=ms, one per line: {pathLimits.bad.join(', ')}</p>
              : <p className="text-[11px] text-[var(--color-muted-foreground)]">One per line: /prefix=ms, tag:name=ms or GET /path=ms. An operation wins over a path prefix, and a prefix over tags; the strictest tag holds. Each wins over the limit above; 0 turns it off. Not carried into Get CLI command.</p>}
          </div>
          <div className="mt-3 flex flex-col gap-1">
            <label htmlFor="conf-vars" className="text-xs font-medium">Variable overrides</label>
            <textarea
              id="conf-vars"
              value={varsText}
              onChange={e => setVarsText(e.target.value)}
              rows={3}
              placeholder={'id=1\nname=Lamp'}
              spellCheck={false}
              className={cn(inputClass, 'font-mono resize-y')}
            />
            <p className="text-[11px] text-[var(--color-muted-foreground)]">
              One name=value per line. They replace or add environment variables for this run only; nothing is saved. They are not part of Get CLI command (add <span className="font-mono">--var name=value</span> yourself). Do not put secrets here.
            </p>
            {parsedVars.bad.length > 0 && (
              <p role="alert" className="text-[11px] text-red-400">Each line must look like name=value: {parsedVars.bad[0]}</p>
            )}
          </div>
          <div className="mt-3 flex flex-col gap-2">
            <label className="flex items-start gap-2 text-xs cursor-pointer">
              <input type="checkbox" checked={negative} onChange={e => setNegative(e.target.checked)} className="mt-0.5" />
              <span><span className="font-medium">Also run negative probes</span> — send malformed or unauthorized requests that the server should reject.</span>
            </label>
            <label className="flex items-center gap-2 text-xs cursor-pointer">
              <input type="checkbox" checked={failFast} onChange={e => setFailFast(e.target.checked)} />
              <span className="font-medium">Stop after the first failure</span>
            </label>
            <label className="flex items-start gap-2 text-xs cursor-pointer">
              <input type="checkbox" checked={failOnWarning} onChange={e => setFailOnWarning(e.target.checked)} className="mt-0.5" />
              <span><span className="font-medium">Fail on warnings</span> — a warning is always shown; with this on it also fails the run, like <code>--fail-on warning</code>.</span>
            </label>
            <label className={cn('flex items-start gap-2 text-xs', filtered ? 'opacity-50' : 'cursor-pointer')}>
              <input type="checkbox" checked={recordCoverage && !filtered} disabled={filtered} onChange={e => setRecordCoverage(e.target.checked)} className="mt-0.5" />
              <span>
                <span className="font-medium">Add this run to Contracts coverage</span> — operations that got a response are counted.
                {filtered && ' Not available while tags or path prefixes are set.'}
              </span>
            </label>
          </div>
        </details>

        <div className="flex items-center gap-2">
          {!running ? (
            <button
              type="button"
              disabled={!canRun}
              onClick={run}
              className="flex items-center gap-1.5 rounded bg-[var(--color-accent)] px-3 py-1.5 text-xs font-medium text-white disabled:opacity-40"
            >
              <Play size={12} aria-hidden /> Run conformance check
            </button>
          ) : (
            <button
              type="button"
              onClick={() => cancelConformance()}
              className="flex items-center gap-1.5 rounded border border-[var(--color-border)] px-3 py-1.5 text-xs font-medium hover:bg-[var(--color-muted)]"
            >
              <Square size={12} aria-hidden /> Cancel
            </button>
          )}
          {running && (
            <div className="flex items-center gap-2 min-w-0 text-xs text-[var(--color-muted-foreground)]">
              <progress
                aria-label="Conformance run progress"
                value={progress?.done ?? 0}
                max={progress?.total || 1}
                className="w-32 h-1.5 shrink-0 accent-[var(--color-accent)]"
              />
              <span data-testid="conform-progress" className="truncate">
                {progress ? `${progress.done} of ${progress.total} · ${progress.operation}` : 'Starting…'}
              </span>
            </div>
          )}
        </div>

        {output?.error && <p role="alert" className="text-xs text-red-400">{output.error}</p>}

        {output?.setupNote && !output.error && (
          <p data-testid="conform-setup-note" className="text-[11px] text-[var(--color-muted-foreground)]">{output.setupNote}</p>
        )}

        {output && output.warnings?.length > 0 && (
          <ul aria-label="Environment warnings" className="rounded border border-amber-500/40 bg-amber-500/10 p-3 text-xs text-amber-400">
            {output.warnings.map((w, i) => <li key={i}>{w}</li>)}
          </ul>
        )}

        {output && !output.error && (
          <section aria-label="Conformance results" className="flex flex-col gap-4">
            {(() => {
              const problems = output.operations.filter(o => o.status === 'failed' || o.status === 'error' || o.status === 'blocked')
              const blocked = problems.filter(o => o.status === 'blocked').length
              const missing = output.missingValues ?? []
              const passed = output.operations.filter(o => o.status === 'passed')
              const notRun = output.operations.filter(o => o.status === 'skipped')
              const kinds = new Map<string, number>()
              for (const op of problems) {
                for (const kind of new Set((op.findings ?? []).map(f => f.kind))) kinds.set(kind, (kinds.get(kind) ?? 0) + 1)
              }
              const noAnswer = problems.filter(o => o.status === 'error').length
              const broken = problems.length - blocked - noAnswer
              const accepted = !!output.baseline && !output.failed && problems.length > 0
              // A run that judged nothing is not a pass, whatever the counts of problems say.
              const nothingChecked = output.outcome === 'nothing-checked'
              let headline: string
              if (nothingChecked) {
                headline = 'Nothing was checked, so this run proves nothing'
              } else if (problems.length === 0) {
                const withWarnings = passed.filter(o => (o.warnings ?? 0) > 0).length
                headline = `All ${passed.length} checked operations match the spec` + (withWarnings > 0 ? `, ${withWarnings} with warnings` : '')
              } else if (output.covered === 0 && noAnswer > 0) {
                headline = `No operation was reached: is the server running at ${output.baseUrl}?`
              } else if (broken === 0 && noAnswer === 0) {
                headline = `${blocked} of ${output.total} operations could not be checked`
              } else {
                const parts: string[] = []
                if (broken > 0) parts.push(`${broken} of ${output.total} operations break the spec`)
                if (noAnswer > 0) parts.push(`${noAnswer} got no answer`)
                if (blocked > 0) parts.push(`${blocked} could not be checked`)
                headline = parts.join(', ')
              }
              return (
                <>
                  <div>
                    <h2 data-testid="conform-headline" className={cn('text-sm font-semibold', accepted || nothingChecked ? 'text-amber-400' : problems.length > 0 || output.failed ? 'text-red-400' : 'text-emerald-400')}>
                      {headline}{accepted ? ' (all known to the baseline)' : ''}
                    </h2>
                    {notRun.length > 0 && (
                      <p data-testid="conform-skipped" className="mt-1 text-[11px] text-[var(--color-muted-foreground)]">
                        {notRun.length} skipped (not sent: read-only mode or a filter left them out)
                      </p>
                    )}
                    {kinds.size > 0 && (
                      <p className="mt-1 flex flex-wrap gap-1.5 text-[11px]">
                        <span className="text-[var(--color-muted-foreground)]">Why they fail:</span>
                        {[...kinds].map(([kind, n]) => (
                          <span key={kind} className="rounded border border-[var(--color-border)] px-1.5 py-0.5">{KIND_LABEL[kind] ?? kind} × {n}</span>
                        ))}
                      </p>
                    )}
                  </div>

                  {output.baseline && <BaselineSummary b={output.baseline} />}

                  {missing.length > 0 && (
                    <div role="region" aria-label="Missing values" className="rounded border border-amber-500/40 bg-amber-500/10 p-3 text-xs">
                      <p className="font-semibold text-amber-400">
                        {output.blockedOperations ?? blocked} {(output.blockedOperations ?? blocked) === 1 ? 'operation was' : 'operations were'} not sent: no value for {missing.map(m => `{{${m}}}`).join(', ')}
                      </p>
                      <p className="mt-1">Nothing was compared for them, so they are not counted as passing. Add the values to the environment, or give them under Options → Variable overrides.</p>
                      <button
                        type="button"
                        onClick={() => {
                          const have = new Set(parseVars(varsText).vars.map(v => v.slice(0, v.indexOf('=')).trim()))
                          const lines = missing.filter(m => !have.has(m)).map(m => `${m}=`)
                          if (lines.length) setVarsText(t => (t.trim() ? t.replace(/\n*$/, '\n') : '') + lines.join('\n'))
                          setOptionsOpen(true)
                        }}
                        className="mt-2 rounded border border-amber-500/50 px-2 py-1 text-xs hover:bg-amber-500/20"
                      >
                        Add these to Variable overrides
                      </button>
                    </div>
                  )}

                  {problems.length > 0 && (
                    <div role="region" aria-label="Problems" className="flex flex-col gap-2.5">
                      {problems.map(op => <ProblemCard key={`${op.method} ${shownPath(op)}`} op={op} />)}
                    </div>
                  )}

                  {passed.length > 0 && (
                    <details open role="region" aria-label="Passing operations" className="rounded border border-[var(--color-border)] px-3 py-2">
                      <summary className="cursor-pointer text-xs font-semibold text-emerald-400">Passing ({passed.length})</summary>
                      <ul className="mt-2 text-xs">
                        {passed.map(op => (
                          <li key={`${op.method} ${shownPath(op)}`} className="flex flex-wrap gap-2 border-b border-[var(--color-border)] py-1 last:border-0">
                            <span className="font-mono font-semibold w-14 shrink-0">{op.method}</span>
                            <span className="font-mono flex-1 min-w-0 break-all">{shownPath(op)}</span>
                            {(op.warnings ?? 0) > 0 && (
                              <span data-testid="op-warnings" className="shrink-0 text-amber-400">⚠ {op.warnings} {op.warnings === 1 ? 'warning' : 'warnings'}</span>
                            )}
                            <span className="font-mono text-[var(--color-muted-foreground)]">{op.statusCode} · {op.durationMs} ms</span>
                            {(op.warnings ?? 0) > 0 && (
                              <div className="basis-full mb-1 flex flex-col gap-1.5">
                                {(op.findings ?? []).filter(f => f.severity === 'warning').map((f, i) => <FindingView key={i} f={f} context={`${op.method} ${shownPath(op)}`} />)}
                              </div>
                            )}
                          </li>
                        ))}
                      </ul>
                    </details>
                  )}

                  {notRun.length > 0 && (
                    <details role="region" aria-label="Not run" className="rounded border border-[var(--color-border)] px-3 py-2">
                      <summary className="cursor-pointer text-xs font-semibold text-[var(--color-muted-foreground)]">Not run ({notRun.length})</summary>
                      <ul className="mt-2 text-xs">
                        {notRun.map(op => (
                          <li key={`${op.method} ${shownPath(op)}`} className="flex gap-2 border-b border-[var(--color-border)] py-1 last:border-0">
                            <span className="font-mono font-semibold w-14 shrink-0">{op.method}</span>
                            <span className="font-mono flex-1 min-w-0 break-all">{shownPath(op)}</span>
                            <span className="text-[var(--color-muted-foreground)]">
                              {isWrite(op.method) && !output.writes ? 'write request, not sent' : 'left out by the tag or path filter'}
                            </span>
                          </li>
                        ))}
                      </ul>
                    </details>
                  )}
                </>
              )
            })()}

            {output.coverageNote && (
              <p data-testid="conform-coverage-note" className="text-[11px] text-[var(--color-muted-foreground)]">{output.coverageNote}</p>
            )}

            {output.probes.length > 0 && (
              <div role="region" aria-label="Negative probes" className="flex flex-col gap-1.5">
                <h2 className="text-xs font-semibold">Negative probes</h2>
                <p className="text-[11px] text-[var(--color-muted-foreground)]">
                  {output.probes.filter(p => p.status === 'rejected' && !p.warning).length} rejected as they should be,{' '}
                  <span className={output.probes.some(p => p.status === 'accepted') ? 'text-red-400' : ''}>
                    {output.probes.filter(p => p.status === 'accepted').length} accepted by the server
                  </span>{' '}
                  (it should have refused them).
                  {output.probes.some(p => p.status === 'rejected' && p.warning) && (
                    <span className="text-amber-400"> {output.probes.filter(p => p.status === 'rejected' && p.warning).length} refused, maybe for another reason.</span>
                  )}
                  {output.probes.some(p => p.status === 'not-checked') && (
                    <span className="text-amber-400"> {output.probes.filter(p => p.status === 'not-checked').length} not checked (rate limited).</span>
                  )}
                </p>
                <ul className="text-xs">
                  {output.probes.map((p, i) => (
                    <li key={i} className="flex gap-2 border-b border-[var(--color-border)] py-1">
                      <span className={cn('w-16 shrink-0 font-medium', p.status === 'accepted' || p.status === 'error' ? 'text-red-400' : p.warning ? 'text-amber-400' : p.status === 'rejected' ? 'text-emerald-400' : 'text-[var(--color-muted-foreground)]')}>{p.status === 'rejected' && p.warning ? 'warning' : p.status}</span>
                      <span className="font-mono shrink-0">{p.method} {p.path}</span>
                      <span className="text-[var(--color-muted-foreground)] min-w-0">{p.description}{p.statusCode > 0 ? ` (${p.statusCode})` : ''}{p.error ? `: ${p.error}` : ''}{p.warning && <span className="block text-amber-400">{p.warning}</span>}</span>
                    </li>
                  ))}
                </ul>
              </div>
            )}
          </section>
        )}
      </div>

      <aside role="region" aria-label="Summary" className="@3xl:w-80 shrink-0 @3xl:overflow-y-auto border-t @3xl:border-t-0 @3xl:border-l border-[var(--color-border)] bg-[var(--color-card)] p-4 flex flex-col gap-3">
        <div className="flex items-center justify-end gap-2">
          <button
            type="button"
            disabled={!output || !!output.error || filtered}
            title={filtered ? 'Not available while tags or path prefixes are set: a baseline from a limited run would drop the other operations' : 'Save the violations of this run as the baseline'}
            onClick={() => (baselineExists ? setConfirmRecord(true) : void record())}
            className="rounded border border-[var(--color-border)] px-2 py-1 text-xs hover:bg-[var(--color-muted)] disabled:opacity-50"
          >
            Record as baseline
          </button>
          <ExportMenu disabled={!output || !!output.error} />
        </div>
        {confirmRecord && (
          <div role="alertdialog" aria-label="Replace the baseline" className="rounded border border-amber-500/40 bg-amber-500/10 p-2 text-xs">
            <p>Replace <span className="font-mono">{recordLabel}</span> with the violations of this run? Entries for violations that are fixed now are dropped.</p>
            <div className="mt-2 flex gap-2">
              <button type="button" onClick={() => void record()} className="rounded border border-amber-500/50 px-2 py-0.5 hover:bg-amber-500/20">Replace</button>
              <button type="button" onClick={() => setConfirmRecord(false)} className="rounded border border-[var(--color-border)] px-2 py-0.5 hover:bg-[var(--color-muted)]">Cancel</button>
            </div>
          </div>
        )}
        {recorded && (
          <p data-testid="baseline-recorded" role="status" className={cn('text-[11px]', recorded.error ? 'text-red-400' : 'text-emerald-400')}>
            {recorded.error ? recorded.error : `Recorded ${recorded.violations} violation${recorded.violations === 1 ? '' : 's'} in ${recordLabel}${recorded.replaced ? ' (replaced the old file)' : ''}. Later runs can compare with it.`}
          </p>
        )}
        {recorded?.warning && (
          <p data-testid="baseline-warning" role="alert" className="text-[11px] text-amber-400">{recorded.warning}</p>
        )}
        {output && !output.error ? (
          <>
            <div className="grid grid-cols-2 gap-2">
              <Tile label="Covered" value={output.covered} total={output.total} tone="neutral" />
              <Tile label="Not covered" value={output.notCovered} total={output.total} tone="warn" />
              <Tile label="Passing" value={output.passing} total={output.total} tone="good" />
              <Tile label="Failing" value={output.failing} total={output.total} tone="bad" />
            </div>
            <p className="text-[11px] text-[var(--color-muted-foreground)]">
              {output.specTitle} at {output.baseUrl} · {output.writes ? 'reads and writes' : 'read requests only'} · {output.durationMs} ms
            </p>
          </>
        ) : (
          <p className="text-xs text-[var(--color-muted-foreground)]">
            After a run, the four totals appear here: how many operations were reached (Covered), how many were not (Not covered), and how many of the reached ones match the spec (Passing) or do not (Failing).
          </p>
        )}
      </aside>
      </div>
      {reportFor && <SpecReportDialog source={{ specPath: reportFor }} onClose={() => setReportFor('')} />}
      {reportOther && <SpecReportDialog onClose={() => setReportOther(false)} />}
    </div>
  )
}
