import { useState } from 'react'
import { FileCode, FolderOpen, Loader2, XCircle } from 'lucide-react'
import { cn } from '@/lib/utils'
import { inputCls } from '@/lib/styles'
import { createFromSpec, inspectStartSpec, pickSpecStartFile, pickSpecStartFolder, previewSpecStart } from '@/lib/bridge'
import type { SpecStartInfo, SpecStartResult } from '@/lib/bridge'

/** What to do with the workspace once it is open. */
export type SpecStartNext = { check?: boolean; run?: string[] }

type Props = {
  /** Filled in as the folder, for example the open workspace when it is still empty. */
  suggestedFolder?: string
  onClose: () => void
  /** Opens the folder that was made, and goes on to Check Conformance or runs scenario files of it. */
  onOpen: (folder: string, next: SpecStartNext) => void
}

const labelCls = 'text-xs font-medium text-[var(--color-muted-foreground)] uppercase tracking-wide'
const sideCls = 'shrink-0 flex items-center gap-1.5 rounded border border-[var(--color-border)] px-2.5 py-1 text-xs hover:bg-[var(--color-muted)] disabled:opacity-50'
const primaryCls = 'rounded bg-[var(--color-accent)] px-3 py-1.5 text-xs font-semibold text-white hover:opacity-90 disabled:opacity-50 disabled:cursor-not-allowed'
const secondaryCls = 'rounded border border-[var(--color-border)] px-3 py-1.5 text-xs hover:bg-[var(--color-muted)] disabled:opacity-50 disabled:cursor-not-allowed'

function Files({ title, names }: { title: string; names: string[] }) {
  if (names.length === 0) return null
  return (
    <details open={names.length <= 8}>
      <summary className="cursor-pointer text-xs font-medium">{title} ({names.length})</summary>
      <ul aria-label={title} className="mt-1 max-h-32 overflow-auto text-[11px] font-mono text-[var(--color-muted-foreground)]">
        {names.map(n => <li key={n}>{n}</li>)}
      </ul>
    </details>
  )
}

function Needed({ result }: { result: SpecStartResult }) {
  if (result.needed.length === 0) return <p className="text-xs">The requests need no further values.</p>
  return (
    <div className="flex flex-col gap-1">
      <p className="text-xs">
        You still need to give {result.needed.length === 1 ? 'this value' : 'these values'} in <code>environments/local.yaml</code>, where {result.needed.length === 1 ? 'it is' : 'they are'} listed as comments. Until then the operations that need them are not sent.
      </p>
      <ul aria-label="Values still needed" className="text-[11px] text-[var(--color-muted-foreground)]">
        {result.needed.map(v => (
          <li key={v.name}>
            <code className="text-[var(--color-foreground)]">{v.name}</code>{v.secret ? ' (a credential)' : ''}
            {v.usedBy.length > 0 && <> used by {v.usedBy.slice(0, 2).join(', ')}{v.usedBy.length > 2 ? ` and ${v.usedBy.length - 2} more` : ''}</>}
          </li>
        ))}
      </ul>
    </div>
  )
}

function Smoke({ result, made }: { result: SpecStartResult; made: boolean }) {
  const reasons = new Map<string, string[]>()
  for (const l of result.leftOut) reasons.set(l.reason, [...(reasons.get(l.reason) ?? []), l.operation])
  const total = result.smokeSteps + result.leftOut.length
  const files = result.scenarios.length
  const kept = result.scenarios.filter(s => result.kept.includes(s)).length
  return (
    <div data-testid="smoke-summary" className="flex flex-col gap-1">
      <p className="text-xs">
        {result.smokeSteps === 0
          ? `No smoke scenarios: none of the ${total} operations can be checked read-only with the values there are.`
          : `Smoke scenarios: ${result.smokeSteps} of ${total} operations, in ${files} ${files === 1 ? 'file' : 'files'}. They send only GET and HEAD, and check the status and the response against the spec. A pass says nothing about writes, signing in or the operations left out.`}
      </p>
      {kept > 0 && <p className="text-xs">{kept} of these files {made ? 'were' : 'are'} there already and {made ? 'were' : 'will be'} kept as they are.</p>}
      {result.leftOut.length > 0 && (
        <details>
          <summary className="cursor-pointer text-xs font-medium">Left out, and why ({result.leftOut.length})</summary>
          <ul aria-label="Left out" className="mt-1 max-h-32 overflow-auto text-[11px] text-[var(--color-muted-foreground)]">
            {[...reasons].map(([reason, operations]) => (
              <li key={reason}>
                <span className="text-[var(--color-foreground)]">{reason}</span>
                <span className="font-mono break-all">: {operations.join(', ')}</span>
              </li>
            ))}
          </ul>
        </details>
      )}
    </div>
  )
}

// A workspace made from an OpenAPI spec. The dialog only asks and shows: what is made, and that nothing is
// replaced, is decided by the core. Nothing is written before Create, and nothing is sent to the API.
export function StartFromSpecDialog({ suggestedFolder = '', onClose, onOpen }: Props) {
  const [source, setSource] = useState('')
  const [info, setInfo] = useState<SpecStartInfo | null>(null)
  const [server, setServer] = useState('')
  const [folder, setFolder] = useState(suggestedFolder)
  const [smoke, setSmoke] = useState(true)
  const [preview, setPreview] = useState<{ key: string; result: SpecStartResult } | null>(null)
  const [done, setDone] = useState<SpecStartResult | null>(null)
  const [busy, setBusy] = useState('')
  const [error, setError] = useState('')

  const input = { source: source.trim(), folder: folder.trim(), server: server.trim(), smoke }
  const key = JSON.stringify(input)
  // a preview counts only for exactly what is in the fields now
  const current = preview && preview.key === key ? preview.result : null
  const ready = !!info && !info.error && input.server !== '' && input.folder !== ''

  // only files made just now are offered to run: a kept file may be anything, writes included
  const runnable = done ? done.scenarios.filter(s => done.created.includes(s)) : []

  async function attempt<T>(what: string, run: () => Promise<T>): Promise<T | undefined> {
    setBusy(what)
    setError('')
    try {
      return await run()
    } catch (err) {
      setError(String(err))
      return undefined
    } finally {
      setBusy('')
    }
  }

  async function read(from: string) {
    const result = await attempt('read', () => inspectStartSpec(from.trim()))
    if (!result) return
    setInfo(result)
    setPreview(null)
    if (!result.error) setServer(result.servers[0] ?? '')
  }

  async function chooseFile() {
    const path = await attempt('file', pickSpecStartFile)
    if (!path) return
    setSource(path)
    await read(path)
  }

  async function chooseFolder() {
    const path = await attempt('folder', pickSpecStartFolder)
    if (path) setFolder(path)
  }

  async function showPreview() {
    const result = await attempt('preview', () => previewSpecStart(input))
    if (!result) return
    if (result.error) setError(result.error)
    else setPreview({ key, result })
  }

  async function create() {
    const result = await attempt('create', () => createFromSpec(input))
    if (!result) return
    if (result.error) setError(result.error)
    else setDone(result)
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-6">
      <div role="dialog" aria-modal="true" aria-label="Start from a spec" className="flex flex-col w-full max-w-2xl max-h-[90vh] rounded-lg border border-[var(--color-border)] bg-[var(--color-card)] shadow-2xl">
        <div className="flex items-center gap-3 px-5 py-3 border-b border-[var(--color-border)] shrink-0">
          <FileCode size={16} className="text-[var(--color-accent)] shrink-0" aria-hidden />
          <h2 className="text-sm font-semibold text-[var(--color-foreground)]">{done ? 'Workspace made' : 'Start from a spec'}</h2>
        </div>

        <div className="px-5 py-4 flex flex-col gap-4 overflow-auto text-[var(--color-foreground)]">
          {done ? (
            <>
              <p className="text-xs">
                {done.requests} {done.requests === 1 ? 'request' : 'requests'}, a project file and two environments are in <code className="break-all">{done.folder}</code>. Nothing was sent to the API.
              </p>
              <Files title="Made" names={done.created} />
              <Files title="Kept as they were" names={done.kept} />
              <Needed result={done} />
              {smoke && <Smoke result={done} made />}
              <p className="text-xs text-[var(--color-muted-foreground)]">
                Check Conformance sends only GET and HEAD for this workspace.{runnable.length > 0 && ' The smoke scenarios send real requests to the server of the active environment, which is the local one for a new workspace.'}
              </p>
            </>
          ) : (
            <>
              <p className="text-xs text-[var(--color-muted-foreground)]">
                Makes a workspace around an OpenAPI spec: a copy of the spec, a project file, environments, one request per operation and, if you like, read-only smoke scenarios. A file that is already there is never changed. To check that what works keeps working, a scenario needs no spec.
              </p>

              <div className="flex flex-col gap-1.5">
                <label htmlFor="start-source" className={labelCls}>OpenAPI spec (file or web address)</label>
                <div className="flex gap-2">
                  <input id="start-source" value={source} spellCheck={false} placeholder="https://api.example.com/openapi.yaml"
                    onChange={e => { setSource(e.target.value); setInfo(null) }}
                    onKeyDown={e => { if (e.key === 'Enter' && source.trim()) void read(source) }}
                    className={cn(inputCls, 'flex-1 min-w-0 text-xs font-mono')} />
                  <button type="button" onClick={() => void chooseFile()} disabled={!!busy} className={sideCls}><FolderOpen size={12} aria-hidden /> Choose file…</button>
                  <button type="button" onClick={() => void read(source)} disabled={!!busy || !source.trim()} className={sideCls}>Read spec</button>
                </div>
                {info?.error && <p role="alert" className="text-xs text-red-400">{info.error}</p>}
                {info && !info.error && (
                  <p data-testid="spec-info" className="text-xs">
                    <b>{info.title || 'Untitled'}</b> {info.version}: {info.operations} {info.operations === 1 ? 'operation' : 'operations'}, {info.reads} of them reading.
                  </p>
                )}
              </div>

              {info && !info.error && (
                <>
                  <div className="flex flex-col gap-1.5">
                    <label htmlFor="start-server" className={labelCls}>Server the requests go to</label>
                    <input id="start-server" value={server} spellCheck={false} list="start-servers" placeholder="http://localhost:8080"
                      onChange={e => setServer(e.target.value)} className={cn(inputCls, 'text-xs font-mono')} />
                    <datalist id="start-servers">{info.servers.map(s => <option key={s} value={s} />)}</datalist>
                    <p className="text-[11px] text-[var(--color-muted-foreground)]">
                      {info.servers.length === 0 ? 'The spec declares no full address: type one.' : info.servers.length === 1 ? 'The address the spec declares. Change it if you test another server.' : `The spec declares ${info.servers.length} addresses: ${info.servers.join(', ')}`}
                    </p>
                  </div>
                  <div className="flex flex-col gap-1.5">
                    <label htmlFor="start-folder" className={labelCls}>Folder for the workspace</label>
                    <div className="flex gap-2">
                      <input id="start-folder" value={folder} spellCheck={false} onChange={e => setFolder(e.target.value)} className={cn(inputCls, 'flex-1 min-w-0 text-xs font-mono')} />
                      <button type="button" onClick={() => void chooseFolder()} disabled={!!busy} className={sideCls}><FolderOpen size={12} aria-hidden /> Choose folder…</button>
                    </div>
                  </div>
                  <label className="flex items-start gap-2 text-xs">
                    <input type="checkbox" checked={smoke} onChange={e => setSmoke(e.target.checked)} className="mt-0.5" />
                    <span>Make read-only smoke scenarios: a step for each GET or HEAD operation that needs nothing the spec does not give</span>
                  </label>
                </>
              )}

              {current && (
                <div role="region" aria-label="Preview" className="flex flex-col gap-2 rounded border border-[var(--color-border)] p-3">
                  <p className="text-xs font-semibold">{current.created.length === 0 ? 'Nothing to make: this folder is already set up.' : 'Nothing is written yet. Create will make:'}</p>
                  <Files title="To be made" names={current.created} />
                  <Files title="Kept as they are" names={current.kept} />
                  <Needed result={current} />
                  {smoke && <Smoke result={current} made={false} />}
                </div>
              )}
            </>
          )}
          {error && (
            <p role="alert" className="flex items-start gap-2 text-xs text-red-400"><XCircle size={13} className="shrink-0 mt-0.5" aria-hidden /> {error}</p>
          )}
        </div>

        <div className="flex flex-wrap items-center justify-end gap-2 px-5 py-3 border-t border-[var(--color-border)] shrink-0">
          {busy && <Loader2 size={13} className="animate-spin text-[var(--color-muted-foreground)]" aria-label="Working" />}
          {done ? (
            <>
              <button type="button" onClick={onClose} className={secondaryCls}>Close</button>
              <button type="button" onClick={() => onOpen(done.folder, {})} className={secondaryCls}>Open workspace</button>
              {runnable.length > 0 && <button type="button" onClick={() => onOpen(done.folder, { run: runnable })} className={secondaryCls}>Open and run the smoke scenarios</button>}
              <button type="button" onClick={() => onOpen(done.folder, { check: true })} className={primaryCls}>Open and Check Conformance</button>
            </>
          ) : (
            <>
              <button type="button" onClick={onClose} className={secondaryCls}>Cancel</button>
              <button type="button" onClick={() => void showPreview()} disabled={!ready || !!busy} className={current ? secondaryCls : primaryCls}>Preview</button>
              <button type="button" onClick={() => void create()} disabled={!current || current.created.length === 0 || !!busy} className={primaryCls}>Create</button>
            </>
          )}
        </div>
      </div>
    </div>
  )
}
