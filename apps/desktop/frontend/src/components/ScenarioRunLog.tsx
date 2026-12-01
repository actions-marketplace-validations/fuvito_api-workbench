import { skippedText } from '@/lib/skippedText'
import { runEnvironmentLabel } from '@/lib/runEnvironment'
import { useState, useEffect, useCallback } from 'react'
import { CheckCircle2, XCircle, MinusCircle, ChevronDown, ChevronRight, RefreshCw, ScrollText, Copy } from 'lucide-react'
import { cn } from '@/lib/utils'
import type { ScenarioRunEntry, ScenarioResult, StepResult } from '@/lib/bridge'
import { getScenarioRunHistory, loadScenarioResult } from '@/lib/bridge'
import { StepExchange } from './StepExchange'

type Props = {
  workspacePath: string
  refreshTrigger?: number
  onSelectScenario?: (path: string, name: string) => void
}

function formatTime(iso: string): string {
  const d = new Date(iso)
  return d.toLocaleString(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

function formatDuration(ms: number): string {
  if (ms < 1000) return `${ms}ms`
  return `${(ms / 1000).toFixed(1)}s`
}

function statusColor(code: number): string {
  if (code < 300) return 'text-emerald-400'
  if (code < 400) return 'text-blue-400'
  if (code < 500) return 'text-amber-400'
  return 'text-red-400'
}


// ── Full step result (from cached ScenarioResult) ─────────────────────────────

function FullStepRow({ step, index }: { step: StepResult; index: number }) {
  return (
    <div className={cn(
      'border-t border-[var(--color-border)] pl-4 pr-3',
      !step.passed && !step.skipped && 'bg-red-500/5',
    )}>
      {/* Step header */}
      <div className="flex items-center gap-2 py-1.5">
        <span className="text-[9px] text-[var(--color-muted-foreground)] w-4 text-right shrink-0">{index + 1}</span>
        {step.skipped
          ? <MinusCircle size={11} className="text-[var(--color-muted-foreground)] shrink-0" />
          : step.passed
            ? <CheckCircle2 size={11} className="text-emerald-400 shrink-0" />
            : <XCircle size={11} className="text-red-400 shrink-0" />}
        <span className={cn(
          'text-[11px] flex-1 truncate font-medium',
          step.skipped ? 'text-[var(--color-muted-foreground)] italic' : 'text-[var(--color-foreground)]',
        )}>
          {step.label}
        </span>
        {step.statusCode > 0 && (
          <span className={cn('text-[10px] font-mono tabular-nums shrink-0', statusColor(step.statusCode))}>
            {step.statusCode}
          </span>
        )}
        {step.durationMs > 0 && (
          <span className="text-[10px] text-[var(--color-muted-foreground)] tabular-nums shrink-0">
            {formatDuration(step.durationMs)}
          </span>
        )}
      </div>

      {/* Error */}
      {step.error && (
        <p className="text-[10px] text-red-400 pb-1.5 pl-7 break-all">{step.error}</p>
      )}

      {/* Skipped */}
      {step.skipped && (
        <p className="text-[10px] text-[var(--color-muted-foreground)] italic pb-1.5 pl-7">
          {skippedText(step.skipReason)}
        </p>
      )}

      {/* Assertion results */}
      {step.assertions.length > 0 && (
        <div className="pl-7 pb-1.5 flex flex-col gap-1">
          {step.assertions.map((a, i) => (
            <div key={i} className="flex items-start gap-1.5">
              {a.passed
                ? <CheckCircle2 size={10} className="shrink-0 text-emerald-400 mt-0.5" />
                : <XCircle size={10} className="shrink-0 text-red-400 mt-0.5" />}
              <span className={cn(
                'text-[10px] break-all',
                a.passed ? 'text-[var(--color-muted-foreground)]' : 'text-red-300',
              )}>
                {a.message}
              </span>
            </div>
          ))}
        </div>
      )}

      {/* Extracted variables */}
      {Object.keys(step.extracted ?? {}).length > 0 && (
        <div className="pl-7 pb-1.5 flex flex-col gap-0.5">
          {Object.entries(step.extracted).map(([k, v]) => (
            <div key={k} className="flex items-center gap-1 text-[10px] group/ext">
              <span className="text-violet-400 shrink-0">→ {k}:</span>
              <span className="text-[var(--color-foreground)] font-mono break-all flex-1 truncate">{v}</span>
              <button
                type="button"
                onClick={() => navigator.clipboard.writeText(v)}
                className="shrink-0 opacity-0 group-hover/ext:opacity-100 p-0.5 text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)]"
              >
                <Copy size={9} />
              </button>
            </div>
          ))}
        </div>
      )}

      {/* Request as sent and the response, in their own colours */}
      <div className="pl-7 pr-1 pb-2">
        <StepExchange result={step} />
      </div>
    </div>
  )
}

// ── Fallback summary step (when no cached result) ─────────────────────────────

function SummaryStepRow({ step, index }: { step: { label: string; passed: boolean; skipped: boolean; statusCode?: number; durationMs?: number; error?: string }; index: number }) {
  return (
    <div className="flex items-center gap-2 py-1 pl-4 pr-3 border-t border-[var(--color-border)]">
      <span className="text-[9px] text-[var(--color-muted-foreground)] w-4 text-right shrink-0">{index + 1}</span>
      {step.skipped
        ? <MinusCircle size={11} className="text-[var(--color-muted-foreground)] shrink-0" />
        : step.passed
          ? <CheckCircle2 size={11} className="text-emerald-400 shrink-0" />
          : <XCircle size={11} className="text-red-400 shrink-0" />}
      <span className={cn(
        'text-[11px] flex-1 truncate',
        step.skipped ? 'text-[var(--color-muted-foreground)] italic' : 'text-[var(--color-foreground)]',
      )}>
        {step.label}
      </span>
      {step.statusCode != null && step.statusCode > 0 && (
        <span className={cn('text-[10px] font-mono tabular-nums shrink-0', statusColor(step.statusCode))}>
          {step.statusCode}
        </span>
      )}
      {step.durationMs != null && step.durationMs > 0 && (
        <span className="text-[10px] text-[var(--color-muted-foreground)] tabular-nums shrink-0">
          {formatDuration(step.durationMs)}
        </span>
      )}
      {step.error && (
        <span className="text-[10px] text-red-400 truncate max-w-[120px]" title={step.error}>
          {step.error}
        </span>
      )}
    </div>
  )
}

// ── Run row ───────────────────────────────────────────────────────────────────

function RunRow({ run, onSelectScenario }: { run: ScenarioRunEntry; onSelectScenario?: (path: string, name: string) => void }) {
  const [open, setOpen] = useState(false)
  const [fullResult, setFullResult] = useState<ScenarioResult | null | 'loading'>(null)
  const name = run.title || run.scenarioPath.split(/[\\/]/).pop()?.replace(/\.(yaml|yml|json)$/i, '') || 'scenario'

  async function handleToggle() {
    const opening = !open
    setOpen(opening)
    if (opening && fullResult === null) {
      setFullResult('loading')
      try {
        setFullResult(await loadScenarioResult(run.scenarioPath))
      } catch {
        setFullResult(null)
      }
    }
  }

  // The saved result is the scenario's latest run only. Another row must not borrow its steps.
  const steps = fullResult !== null && fullResult !== 'loading' && fullResult.runId === run.id ? fullResult.steps : null

  return (
    <div className="border-b border-[var(--color-border)] last:border-0">
      <div className="flex items-stretch hover:bg-[var(--color-muted)] transition-colors group">
        {/* Expand/collapse toggle */}
        <button
          type="button"
          onClick={handleToggle}
          className="shrink-0 flex items-center justify-center w-7 text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)]"
          title={open ? 'Collapse' : 'Expand detail'}
        >
          {open ? <ChevronDown size={11} /> : <ChevronRight size={11} />}
        </button>

        {/* Row body — click opens scenario */}
        <button
          type="button"
          onClick={() => onSelectScenario?.(run.scenarioPath, name)}
          className="flex-1 min-w-0 text-left py-2 pr-3"
        >
          <div className="flex items-center gap-2">
            {run.status === 'passed'
              ? <CheckCircle2 size={13} className="text-emerald-400 shrink-0" aria-label="Passed" />
              : run.status === 'failed'
                ? <XCircle size={13} className="text-red-400 shrink-0" aria-label="Failed" />
                : <MinusCircle size={13} className="text-amber-400 shrink-0" aria-label={run.status === 'stopped' ? 'Stopped' : 'Not run'} />
            }
            <span className="text-xs font-medium text-[var(--color-foreground)] flex-1 truncate">{name}</span>
            <span className="text-[10px] text-[var(--color-muted-foreground)] tabular-nums shrink-0">
              {formatDuration(run.durationMs)}
            </span>
          </div>
          <div className="flex items-center gap-2 mt-0.5 pl-5">
            <span className="text-[10px] text-[var(--color-muted-foreground)]">
              {formatTime(run.executedAt)}
            </span>
            {run.status !== 'not-run' && <span className="text-[10px] text-emerald-400">{run.stepPassed} passed</span>}
            {run.stepFailed > 0 && (
              <span className="text-[10px] text-red-400">{run.stepFailed} failed</span>
            )}
            {run.stepSkipped > 0 && (
              <span className="text-[10px] text-[var(--color-muted-foreground)]">{run.stepSkipped} skipped</span>
            )}
          </div>
          <div className="flex flex-wrap items-center gap-x-2 mt-0.5 pl-5 text-[10px] text-[var(--color-muted-foreground)]">
            <span className="font-medium text-[var(--color-foreground)] truncate" title={run.environment.path}>{runEnvironmentLabel(run.environment)}</span>
            {!!run.fromStep && run.status !== 'not-run' && <span className="text-amber-400">from step {run.fromStep + 1}</span>}
            {run.cancelled && <span className="text-amber-400">cancelled</span>}
          </div>
          {run.status === 'not-run' && (
            <p className="mt-0.5 pl-5 text-[10px] text-amber-400">Not run, nothing was sent: {run.notRunReason}.</p>
          )}
        </button>
      </div>

      {open && (
        <div className="bg-[var(--color-card)] pb-1">
          {!!run.targets?.length && (
            <p className="pl-4 pr-3 pt-1 text-[10px] text-[var(--color-muted-foreground)] break-all">Sent to {run.targets.join(', ')}</p>
          )}
          {run.seed !== undefined && (
            <p className="pl-4 pr-3 pt-1 text-[10px] text-[var(--color-muted-foreground)]">Random values used seed <span className="font-mono">{run.seed}</span></p>
          )}
          {fullResult === 'loading' && (
            <p className="pl-4 py-2 text-[10px] text-[var(--color-muted-foreground)]">Loading…</p>
          )}
          {steps !== null ? (
            steps.length > 0
              ? steps.map((step, i) => <FullStepRow key={i} step={step} index={i} />)
              : <p className="pl-4 py-2 text-[10px] text-[var(--color-muted-foreground)]">No step detail available.</p>
          ) : fullResult !== 'loading' && (
            <>
              <p className="pl-4 pr-3 py-1 text-[10px] text-[var(--color-muted-foreground)]">
                Summary only. Full request and response detail is not saved for this run.
              </p>
              {run.steps.map((step, i) => <SummaryStepRow key={i} step={step} index={i} />)}
            </>
          )}
        </div>
      )}
    </div>
  )
}

// ── Main export ───────────────────────────────────────────────────────────────

export function ScenarioRunLog({ workspacePath, refreshTrigger, onSelectScenario }: Props) {
  const [runs, setRuns] = useState<ScenarioRunEntry[]>([])
  const [loading, setLoading] = useState(false)

  const refresh = useCallback(async () => {
    if (!workspacePath) { setRuns([]); return }
    setLoading(true)
    try {
      const data = await getScenarioRunHistory(200)
      setRuns(data)
    } finally {
      setLoading(false)
    }
  }, [workspacePath])

  // eslint-disable-next-line react/set-state-in-effect
  useEffect(() => { refresh() }, [refresh, refreshTrigger])

  if (!workspacePath) {
    return (
      <div className="flex flex-col items-center gap-2 px-4 py-8 text-center">
        <ScrollText size={20} className="text-[var(--color-muted-foreground)] opacity-30" />
        <p className="text-xs text-[var(--color-muted-foreground)]">No workspace open</p>
      </div>
    )
  }

  return (
    <div className="flex flex-col h-full overflow-hidden">
      <div className="shrink-0 flex items-center justify-between px-3 py-1.5 border-b border-[var(--color-border)] bg-[var(--color-background)]">
        <span className="text-[10px] font-semibold uppercase tracking-widest text-[var(--color-muted-foreground)]">
          Run Log
        </span>
        <button
          type="button"
          onClick={refresh}
          title="Refresh"
          className="p-1 rounded text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)] transition-colors"
        >
          <RefreshCw size={11} className={loading ? 'animate-spin' : ''} />
        </button>
      </div>

      <div className="flex-1 overflow-y-auto">
        {runs.length === 0 && !loading ? (
          <div className="flex flex-col items-center gap-2 px-4 py-8 text-center">
            <ScrollText size={20} className="text-[var(--color-muted-foreground)] opacity-30" />
            <p className="text-xs text-[var(--color-muted-foreground)]">No runs yet</p>
            <p className="text-[11px] text-[var(--color-muted-foreground)] opacity-60">
              Run a scenario to see it here
            </p>
          </div>
        ) : (
          runs.map(run => <RunRow key={run.id} run={run} onSelectScenario={onSelectScenario} />)
        )}
      </div>
    </div>
  )
}
