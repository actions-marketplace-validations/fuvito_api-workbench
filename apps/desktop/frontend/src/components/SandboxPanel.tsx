import { useEffect, useRef, useState } from 'react'
import {
  Check, CheckCircle2, ChevronDown, ChevronRight, CircleDashed, CircleHelp, Copy, FlaskConical, FolderOpen,
  Loader2, Play, RefreshCw, Search, Square, X, XCircle,
} from 'lucide-react'
import { cn } from '@/lib/utils'
import {
  checkSandboxServer, chooseSandboxFolder, getSandbox, getSandboxCLI, runSandboxExample, sandboxCommandHelp,
  stopSandboxRun,
} from '@/lib/bridge'
import type {
  SandboxCLI, SandboxCLISource, SandboxExample, SandboxInfo, SandboxRun, SandboxServer, SandboxVerdict,
} from '@/lib/bridge'

// This page explains and runs: the real clrsig does the work, and the Go service compares.

const EXIT_MEANING: Record<number, string> = {
  0: 'success',
  1: 'a check found a problem',
  2: 'the command could not do its job',
}

const exitMeaning = (code: number) => EXIT_MEANING[code] ?? 'unusual exit code'

const VERDICTS: Record<SandboxVerdict, { label: string; meaning: string; cls: string; icon: typeof Check }> = {
  expected: { label: 'As expected', meaning: 'The exit code and the expected text match.', cls: 'text-emerald-400 border-emerald-500/40 bg-emerald-500/10', icon: CheckCircle2 },
  unexpected: { label: 'Not as expected', meaning: 'Something differs from what the sandbox expects.', cls: 'text-red-400 border-red-500/40 bg-red-500/10', icon: XCircle },
  partly: { label: 'Partly checked', meaning: 'What was compared matches; the rest only the sandbox’s own script checks.', cls: 'text-amber-400 border-amber-500/40 bg-amber-500/10', icon: CircleDashed },
  unchecked: { label: 'Not checked', meaning: 'The app could not compare the result. This is not a pass.', cls: 'text-[var(--color-muted-foreground)] border-[var(--color-border)] bg-[var(--color-muted)]', icon: CircleHelp },
}

const START_STEPS = [
  { title: 'Get the project once', command: 'git clone https://github.com/fuvito/api-workbench-sandbox' },
  { title: 'Install what it needs, in its folder', command: 'uv sync' },
  { title: 'Start it, and leave that terminal open (Ctrl+C stops it)', command: 'uv run python -m app' },
]

const nameOf = (e: SandboxExample) => e.id.slice(e.id.indexOf('/') + 1)
const cardCls = 'rounded-lg border border-[var(--color-border)] bg-[var(--color-card)]'
const labelCls = 'text-[10px] font-semibold uppercase tracking-widest text-[var(--color-muted-foreground)]'
const buttonCls = 'flex items-center gap-1.5 rounded border border-[var(--color-border)] px-2.5 py-1 text-xs hover:bg-[var(--color-muted)] disabled:opacity-40 disabled:cursor-not-allowed'

function CopyButton({ text, label }: { text: string; label: string }) {
  const [done, setDone] = useState(false)
  return (
    <button
      type="button"
      aria-label={label}
      onClick={() => {
        navigator.clipboard.writeText(text).then(() => { setDone(true); setTimeout(() => setDone(false), 1500) }).catch(() => {})
      }}
      className={cn(buttonCls, 'shrink-0')}
    >
      {done ? <Check size={12} className="text-emerald-400" aria-hidden /> : <Copy size={12} aria-hidden />}
      {done ? 'Copied' : 'Copy'}
    </button>
  )
}

function VerdictBadge({ verdict }: { verdict: SandboxVerdict }) {
  const v = VERDICTS[verdict]
  return (
    <span className={cn('inline-flex items-center gap-1.5 rounded border px-2 py-0.5 text-xs font-semibold', v.cls)}>
      <v.icon size={13} aria-hidden /> {v.label}
    </span>
  )
}

function ExitCode({ code }: { code: number }) {
  return (
    <p className="flex items-baseline gap-2">
      <span className="font-mono text-2xl font-semibold">exit {code}</span>
      <span className="text-xs text-[var(--color-muted-foreground)]">{exitMeaning(code)}</span>
    </p>
  )
}

function HowToStart() {
  return (
    <section aria-label="How to start the sandbox" className={cn(cardCls, 'p-3 flex flex-col gap-2')}>
      <p className="text-xs">The sandbox is a separate project that you start yourself, in a terminal. Examples that call it need it running; the others work without it.</p>
      <ol className="flex flex-col gap-1.5">
        {START_STEPS.map((step, i) => (
          <li key={step.command} className="grid grid-cols-[1.25rem_minmax(0,1fr)_auto] items-center gap-2">
            <span className="flex h-5 w-5 items-center justify-center rounded-full bg-[var(--color-muted)] text-[10px] font-semibold">{i + 1}</span>
            <span className="min-w-0">
              <span className="block text-[11px] text-[var(--color-muted-foreground)]">{step.title}</span>
              <code className="block truncate font-mono text-xs" title={step.command}>{step.command}</code>
            </span>
            <CopyButton text={step.command} label={`Copy: ${step.command}`} />
          </li>
        ))}
      </ol>
      <p className="text-[11px] text-[var(--color-muted-foreground)]">Test data, reset and everything else: the project’s README.</p>
    </section>
  )
}

function Intro({ total }: { total: number }) {
  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-4 p-6">
      <h2 className="text-base font-semibold">Learn <code className="font-mono">clrsig</code> by running it</h2>
      <p className="text-sm text-[var(--color-muted-foreground)]">
        {total > 0 ? `Pick one of the ${total} examples on the left.` : 'Choose the sandbox folder to list its examples.'} Each shows a
        real command. <strong className="text-[var(--color-foreground)]">Run</strong> starts the real program and shows exactly what it prints.
      </p>
      <div className={cn(cardCls, 'p-3 flex flex-col gap-2')}>
        <p className={labelCls}>Two different questions</p>
        <p className="text-xs"><strong>What did clrsig say?</strong> Its exit code. A pipeline acts on this number.</p>
        <ul className="flex flex-col gap-0.5 text-xs text-[var(--color-muted-foreground)]">
          {[0, 1, 2].map(code => <li key={code}><code className="font-mono text-[var(--color-foreground)]">{code}</code> {exitMeaning(code)}</li>)}
        </ul>
        <p className="mt-1 text-xs"><strong>Did the example behave as the sandbox expects?</strong> Many examples expect a failure, so exit 1 or 2 can be right.</p>
        <ul className="flex flex-col gap-1.5">
          {(Object.keys(VERDICTS) as SandboxVerdict[]).map(v => (
            <li key={v} className="flex items-start gap-2 text-xs text-[var(--color-muted-foreground)]">
              <VerdictBadge verdict={v} /> <span className="pt-0.5">{VERDICTS[v].meaning}</span>
            </li>
          ))}
        </ul>
      </div>
      <p className="text-[11px] text-[var(--color-muted-foreground)]">
        Each run works in a temporary copy of the sandbox with its own home folder, so the examples do not touch your sandbox files or your clrsig settings and history. This does not contain a harmful example: it runs with your rights and can read your environment variables. Choose only your own copy of the sandbox.
      </p>
    </div>
  )
}

function ExampleDetail({ example, source, run, running, busy, onRun, onStop }: {
  example: SandboxExample
  source: SandboxCLISource
  run?: SandboxRun
  running: boolean
  busy: boolean
  onRun: () => void
  onStop: () => void
}) {
  const [help, setHelp] = useState<{ key: string; text: string } | null>(null)
  const helpKey = `${source}:${example.group}`

  function loadHelp(open: boolean) {
    if (!open || help?.key === helpKey) return
    setHelp({ key: helpKey, text: '' })
    sandboxCommandHelp(source, example.group)
      .then(text => setHelp({ key: helpKey, text }))
      .catch(e => setHelp({ key: helpKey, text: String(e) }))
  }

  return (
    <article aria-label={nameOf(example)} className="flex flex-col gap-4 p-5">
      <header className="flex flex-col gap-1">
        <h2 className="text-lg font-semibold break-words">{nameOf(example)}</h2>
        <p className="flex flex-wrap items-center gap-1.5 text-[11px]">
          <span className="rounded bg-[var(--color-muted)] px-1.5 py-0.5 font-mono">clrsig {example.group}</span>
          <span className="rounded bg-[var(--color-muted)] px-1.5 py-0.5">{example.family} examples</span>
          {example.reference && <span className="rounded bg-[var(--color-muted)] px-1.5 py-0.5 font-mono" title="Reference in What We Check">{example.reference}</span>}
        </p>
      </header>

      <section aria-label="What this example shows" className="flex flex-col gap-1">
        <h3 className={labelCls}>What this example shows</h3>
        <p className="max-w-3xl text-sm leading-relaxed">{example.note || <span className="text-[var(--color-muted-foreground)]">The sandbox has no note for this one. Its name and command say what it tries.</span>}</p>
      </section>

      <section aria-label="Command" className="flex flex-col gap-1.5">
        <div className="flex items-center gap-2">
          <h3 className={cn(labelCls, 'flex-1')}>Command, as typed in the sandbox folder</h3>
          <CopyButton text={example.command} label="Copy the command" />
        </div>
        <pre className={cn(cardCls, 'p-3 font-mono text-xs whitespace-pre-wrap break-all')}>{example.command}</pre>
        <details onToggle={e => loadHelp(e.currentTarget.open)}>
          <summary className="cursor-pointer text-xs text-[var(--color-accent)] hover:underline">What does <code className="font-mono">clrsig {example.group}</code> do? (its own help)</summary>
          <pre className={cn(cardCls, 'mt-1.5 max-h-72 overflow-auto p-3 font-mono text-[11px] whitespace-pre-wrap')}>{help?.key === helpKey && help.text ? help.text : 'Reading the help…'}</pre>
        </details>
      </section>

      {example.unavailable ? (
        <p role="status" className="rounded border border-amber-500/40 bg-amber-500/10 px-3 py-2 text-xs text-amber-400">
          This one cannot be run here: {example.unavailable}.
        </p>
      ) : (
        <div className="flex items-center gap-2">
          <button type="button" onClick={onRun} disabled={busy} className="flex items-center gap-1.5 rounded bg-[var(--color-accent)] px-4 py-1.5 text-sm font-semibold text-white hover:opacity-90 disabled:opacity-40 disabled:cursor-not-allowed">
            {running ? <Loader2 size={14} className="animate-spin" aria-hidden /> : <Play size={14} aria-hidden />}
            {running ? 'Running…' : run ? 'Run again' : 'Run'}
          </button>
          {running && <button type="button" onClick={onStop} className={buttonCls}><Square size={12} aria-hidden /> Stop</button>}
          {busy && !running && <span className="text-xs text-[var(--color-muted-foreground)]">Another example is running.</span>}
        </div>
      )}

      <div className="grid gap-3 grid-cols-[repeat(auto-fit,minmax(16rem,1fr))]">
        <section aria-label="Expected" className={cn(cardCls, 'p-3 flex flex-col gap-1.5')}>
          <h3 className={labelCls}>The sandbox expects</h3>
          <ExitCode code={example.exit} />
          {example.maxSeconds > 0 && <p className="text-xs">To end within {example.maxSeconds} s.</p>}
          {(example.contains || example.notContains) && (
            <details>
              <summary className="cursor-pointer text-xs text-[var(--color-muted-foreground)]">Text it looks for in the output</summary>
              {example.contains && <p className="mt-1 text-[11px]">Must be there: <code className="font-mono break-all">{example.contains}</code></p>}
              {example.notContains && <p className="mt-1 text-[11px]">Must not be there: <code className="font-mono break-all">{example.notContains}</code></p>}
              <p className="mt-1 text-[10px] text-[var(--color-muted-foreground)]">These are regular expressions.</p>
            </details>
          )}
        </section>
        <section aria-label="Result" aria-live="polite" className={cn(cardCls, 'p-3 flex flex-col gap-1.5')}>
          <h3 className={labelCls}>What happened</h3>
          {!run ? (
            <p className="text-xs text-[var(--color-muted-foreground)]">{running ? 'Running…' : 'Not run yet.'}</p>
          ) : run.error ? (
            <>
              <VerdictBadge verdict={run.verdict} />
              <p className="text-xs whitespace-pre-wrap">{run.error}</p>
            </>
          ) : (
            <>
              <ExitCode code={run.exit} />
              <p className="flex flex-wrap items-center gap-2">
                <VerdictBadge verdict={run.verdict} />
                <span className="text-[11px] text-[var(--color-muted-foreground)]">{(run.durationMs / 1000).toFixed(1)} s</span>
              </p>
              {run.reasons.map(reason => <p key={reason} className="text-xs break-words">{reason}</p>)}
            </>
          )}
        </section>
      </div>

      {run && run.output && (
        <section aria-label="Output" className="flex flex-col gap-1.5">
          <div className="flex items-center gap-2">
            <h3 className={cn(labelCls, 'flex-1')}>Output, as clrsig printed it</h3>
            <CopyButton text={run.output} label="Copy the output" />
          </div>
          <pre data-testid="sandbox-output" className="max-h-[28rem] overflow-auto rounded-lg border border-[var(--color-border)] bg-[var(--color-input)] p-3 font-mono text-xs leading-relaxed whitespace-pre-wrap break-words">{run.output}</pre>
          {run.cut && <p className="text-[11px] text-amber-400">The output is longer than the page shows; the rest is cut off. Copy the command to a terminal to see all of it.</p>}
        </section>
      )}
    </article>
  )
}

export function SandboxPanel({ onClose }: { onClose: () => void }) {
  const [info, setInfo] = useState<SandboxInfo | null>(null)
  const [server, setServer] = useState<SandboxServer | null>(null)
  const [source, setSource] = useState<SandboxCLISource>('repository')
  const [cli, setCli] = useState<{ source: SandboxCLISource; value: SandboxCLI } | null>(null)
  const [showStart, setShowStart] = useState<boolean | null>(null)
  const [query, setQuery] = useState('')
  const [closed, setClosed] = useState<Record<string, boolean>>({})
  const [selected, setSelected] = useState('')
  const [runs, setRuns] = useState<Record<string, SandboxRun>>({})
  const [running, setRunning] = useState('')
  const detail = useRef<HTMLDivElement>(null)

  function askServer() {
    checkSandboxServer().then(setServer).catch(e => setServer({ running: false, detail: String(e) }))
  }

  function checkServer() {
    setServer(null)
    askServer()
  }

  useEffect(() => {
    getSandbox().then(setInfo).catch(e => setInfo({ baseUrl: '', repo: '', folder: '', examples: [], error: String(e) }))
    askServer()
    return () => { void stopSandboxRun().catch(() => {}) }
  }, [])

  useEffect(() => {
    getSandboxCLI(source)
      .then(value => setCli({ source, value }))
      .catch(e => setCli({ source, value: { version: '', path: '', error: String(e) } }))
  }, [source])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') onClose() }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose])

  useEffect(() => { if (detail.current) detail.current.scrollTop = 0 }, [selected])

  const examples = info?.examples ?? []
  const wanted = query.trim().toLowerCase()
  const shown = wanted ? examples.filter(e => `${e.id} ${e.note} ${e.reference} ${e.command}`.toLowerCase().includes(wanted)) : examples
  const groups = [...new Set(shown.map(e => e.group))]
    .map(group => ({ group, items: shown.filter(e => e.group === group) }))
    .sort((a, b) => b.items.length - a.items.length || a.group.localeCompare(b.group))
  const current = examples.find(e => e.id === selected)
  const cliNow = cli?.source === source ? cli.value : null
  // until the reader chooses, the steps show while they are needed, and make room once an example is
  // open: in a small window they would push Run out of view
  const startOpen = showStart ?? (server !== null && !server.running && !current)

  function run(id: string) {
    setRunning(id)
    setRuns(prev => { const next = { ...prev }; delete next[id]; return next })
    runSandboxExample(id, source)
      .then(result => setRuns(prev => ({ ...prev, [id]: result })))
      .catch(e => setRuns(prev => ({ ...prev, [id]: { exit: 0, output: '', durationMs: 0, verdict: 'unchecked', reasons: [], stopped: false, cut: false, error: String(e) } })))
      .finally(() => setRunning(''))
  }

  function chooseSource(next: SandboxCLISource) {
    if (next === source) return
    setSource(next)
    // results of the other program would read as this one's
    setRuns({})
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50 backdrop-blur-sm" onClick={e => { if (e.target === e.currentTarget) onClose() }}>
      <div role="dialog" aria-modal="true" aria-label="API Sandbox" className="flex h-full w-full max-w-[1800px] flex-col overflow-hidden rounded-xl border border-[var(--color-border)] bg-[var(--color-background)] shadow-2xl">
        <header className="flex items-center gap-3 border-b border-[var(--color-border)] bg-[var(--color-card)] px-4 py-2.5">
          <FlaskConical size={18} className="shrink-0 text-violet-400" aria-hidden />
          <div className="min-w-0 flex-1">
            <h1 className="flex items-center gap-2 text-sm font-semibold">
              API Sandbox
              <span className="rounded border border-violet-500/40 bg-violet-500/10 px-1.5 py-0.5 text-[10px] font-medium uppercase tracking-wide text-violet-400">development only</span>
            </h1>
            <p className="truncate text-xs text-[var(--color-muted-foreground)]">Run the sandbox’s command examples with the real clrsig, and read what happens.</p>
          </div>
          <button type="button" onClick={onClose} aria-label="Close" className="rounded p-1 text-[var(--color-muted-foreground)] hover:bg-[var(--color-muted)] hover:text-[var(--color-foreground)]"><X size={16} aria-hidden /></button>
        </header>

        <div className="flex flex-col gap-2 border-b border-[var(--color-border)] px-4 py-2.5">
          <div className="flex flex-wrap items-center gap-x-6 gap-y-2 text-xs">
            <div role="status" aria-label="Sandbox server" className="flex items-center gap-2">
              <span className={cn('h-2 w-2 rounded-full', server === null ? 'bg-[var(--color-muted-foreground)] animate-pulse' : server.running ? 'bg-emerald-400' : 'bg-amber-400')} aria-hidden />
              <span title={server?.detail}>{server === null ? 'Checking the server…' : server.running ? 'Server running' : 'Server not running'}</span>
              <button type="button" onClick={checkServer} className={buttonCls}><RefreshCw size={11} aria-hidden /> Check again</button>
              <button type="button" aria-expanded={startOpen} onClick={() => setShowStart(!startOpen)} className={buttonCls}>How to start</button>
            </div>
            <div className="flex min-w-0 items-center gap-2">
              <span className="text-[var(--color-muted-foreground)]">clrsig</span>
              <div role="radiogroup" aria-label="Which clrsig runs" className="flex overflow-hidden rounded border border-[var(--color-border)]">
                {([['repository', 'This repository'], ['installed', 'Installed']] as const).map(([value, label]) => (
                  <button key={value} type="button" role="radio" aria-checked={source === value} disabled={running !== ''} onClick={() => chooseSource(value)}
                    className={cn('px-2.5 py-1 disabled:opacity-60', source === value ? 'bg-[var(--color-accent)] text-white' : 'text-[var(--color-muted-foreground)] hover:bg-[var(--color-muted)]')}>
                    {label}
                  </button>
                ))}
              </div>
              <span data-testid="sandbox-cli" className="truncate font-mono text-[11px] text-[var(--color-muted-foreground)]" title={cliNow?.path}>
                {cliNow === null ? (source === 'repository' ? 'building it, the first time takes a while…' : 'looking for it…') : cliNow.error ? '' : cliNow.version}
              </span>
            </div>
            <div className="flex min-w-[18rem] flex-1 items-center justify-end gap-2">
              <span className="truncate font-mono text-[11px] text-[var(--color-muted-foreground)]" title={info?.folder}>{info?.folder || 'No sandbox folder chosen'}</span>
              <button type="button" disabled={running !== ''} onClick={() => chooseSandboxFolder().then(next => { setInfo(next); setRuns({}) }).catch(() => {})} className={cn(buttonCls, 'shrink-0')}>
                <FolderOpen size={12} aria-hidden /> {info?.folder ? 'Change folder' : 'Choose folder'}
              </button>
            </div>
          </div>
          {cliNow?.error && <p role="alert" className="text-xs text-red-400 whitespace-pre-wrap max-h-24 overflow-auto">clrsig cannot be used: {cliNow.error}</p>}
          {info?.error && <p role="alert" className="text-xs text-red-400">{info.error}</p>}
          {startOpen && <HowToStart />}
        </div>

        <div className="flex min-h-0 flex-1">
          <nav aria-label="Examples" className="flex w-72 shrink-0 flex-col border-r border-[var(--color-border)] bg-[var(--color-card)]">
            <label className="flex items-center gap-1.5 border-b border-[var(--color-border)] px-3 py-2">
              <Search size={12} className="shrink-0 text-[var(--color-muted-foreground)]" aria-hidden />
              <input value={query} onChange={e => setQuery(e.target.value)} aria-label="Search examples" placeholder="Search: name, flag, check ID…" className="min-w-0 flex-1 bg-transparent text-xs outline-none" />
            </label>
            <div className="min-h-0 flex-1 overflow-y-auto py-1">
              {info === null && <p className="px-3 py-2 text-xs text-[var(--color-muted-foreground)]">Reading the examples…</p>}
              {info !== null && shown.length === 0 && <p className="px-3 py-2 text-xs text-[var(--color-muted-foreground)]">{wanted ? 'No example matches.' : 'No examples yet.'}</p>}
              {groups.map(({ group, items }) => {
                const open = wanted !== '' || !closed[group]
                return (
                  <div key={group}>
                    <button type="button" aria-expanded={open} onClick={() => setClosed(prev => ({ ...prev, [group]: open }))} className="flex w-full items-center gap-1.5 px-2 py-1 text-left hover:bg-[var(--color-muted)]">
                      {open ? <ChevronDown size={12} aria-hidden /> : <ChevronRight size={12} aria-hidden />}
                      <span className="font-mono text-xs font-semibold">{group}</span>
                      <span className="text-[10px] text-[var(--color-muted-foreground)]">{items.length}</span>
                    </button>
                    {open && (
                      <ul>
                        {items.map(e => {
                          const result = runs[e.id]
                          const Icon = result ? VERDICTS[result.verdict].icon : null
                          return (
                            <li key={e.id}>
                              <button type="button" aria-current={selected === e.id ? 'true' : undefined} onClick={() => setSelected(e.id)} title={e.id}
                                className={cn('flex w-full items-center gap-2 border-l-2 py-1 pl-6 pr-2 text-left text-xs', selected === e.id ? 'border-[var(--color-accent)] bg-[var(--color-muted)]' : 'border-transparent hover:bg-[var(--color-muted)]', e.unavailable && 'text-[var(--color-muted-foreground)]')}>
                                <span className="min-w-0 flex-1 truncate">{nameOf(e)}</span>
                                {running === e.id && <Loader2 size={12} className="shrink-0 animate-spin" aria-label="Running" />}
                                {result && Icon && <Icon size={12} className={cn('shrink-0', VERDICTS[result.verdict].cls.split(' ')[0])} aria-label={VERDICTS[result.verdict].label} />}
                              </button>
                            </li>
                          )
                        })}
                      </ul>
                    )}
                  </div>
                )
              })}
            </div>
          </nav>
          <div ref={detail} className="min-w-0 flex-1 overflow-y-auto">
            {current ? (
              <ExampleDetail key={current.id} example={current} source={source} run={runs[current.id]} running={running === current.id} busy={running !== ''}
                onRun={() => run(current.id)} onStop={() => { void stopSandboxRun().catch(() => {}) }} />
            ) : <Intro total={examples.length} />}
          </div>
        </div>
      </div>
    </div>
  )
}
