import { FileCode, FolderOpen, FolderPlus, Play, Clock, ChevronRight, Loader2, RotateCcw } from 'lucide-react'
import { cn } from '@/lib/utils'

type Props = {
  recentWorkspaces: string[]
  demoStarting: boolean
  demoRunning: boolean
  onNewWorkspace: () => void
  onOpenWorkspace: () => void
  onStartFromSpec: () => void
  onOpenRecentWorkspace: (path: string) => void
  onTryDemo: () => void
  onStopDemo: () => void
}

function workspaceName(p: string) {
  return p.replace(/\\/g, '/').split('/').filter(Boolean).pop() ?? p
}

export function LandingPage({
  recentWorkspaces, demoStarting, demoRunning,
  onNewWorkspace, onOpenWorkspace, onStartFromSpec, onOpenRecentWorkspace, onTryDemo, onStopDemo,
}: Props) {
  return (
    <div className="flex-1 min-h-0 flex bg-[var(--color-background)] overflow-auto">
      {/* Centred by auto margins: align-items would push the top out of scroll reach in a short window. */}
      <div className="m-auto flex flex-col items-center w-full max-w-3xl gap-8 px-6 py-10 [@media(max-height:760px)]:gap-3 [@media(max-height:760px)]:py-2">

        {/* Brand */}
        <div className="flex flex-col items-center gap-2 text-center select-none [@media(max-height:760px)]:gap-1">
          <img src="/appicon.png" alt="Clear Signal" className="w-16 h-16 rounded-2xl shadow-lg mb-1 [@media(max-height:760px)]:w-12 [@media(max-height:760px)]:h-12 [@media(max-height:760px)]:mb-0" draggable={false} />
          <h1 className="text-2xl font-bold text-[var(--color-foreground)] tracking-tight">Clear Signal</h1>
          <p className="text-xs text-[var(--color-muted-foreground)]">Contract Validation &amp; Spec Conformance</p>
        </div>

        {/* Primary actions */}
        <div className="flex flex-col gap-2 w-full max-w-xs [@media(max-height:760px)]:gap-1.5">
          {recentWorkspaces.length > 0 && (
            <button
              type="button"
              onClick={() => onOpenRecentWorkspace(recentWorkspaces[0])}
              className={cn(
                'flex items-center gap-2.5 px-4 py-2.5 [@media(max-height:760px)]:py-1.5 rounded-lg text-sm font-semibold',
                'bg-[var(--color-accent)] text-white hover:opacity-90 transition-opacity',
              )}
            >
              <RotateCcw size={15} className="shrink-0" />
              <span className="flex-1 text-left truncate">Resume {workspaceName(recentWorkspaces[0])}</span>
            </button>
          )}
          <button
            type="button"
            onClick={onNewWorkspace}
            className={cn(
              'flex items-center gap-2.5 px-4 py-2.5 [@media(max-height:760px)]:py-1.5 rounded-lg text-sm',
              recentWorkspaces.length === 0
                ? 'bg-[var(--color-accent)] text-white hover:opacity-90 transition-opacity font-semibold'
                : 'bg-[var(--color-muted)] text-[var(--color-foreground)] border border-[var(--color-border)] hover:bg-[var(--color-border)] transition-colors',
            )}
          >
            <FolderPlus size={15} className="shrink-0" />
            New Workspace
          </button>
          <button
            type="button"
            onClick={onOpenWorkspace}
            className={cn(
              'flex items-center gap-2.5 px-4 py-2.5 [@media(max-height:760px)]:py-1.5 rounded-lg text-sm',
              'bg-[var(--color-muted)] text-[var(--color-foreground)] border border-[var(--color-border)]',
              'hover:bg-[var(--color-border)] transition-colors',
            )}
          >
            <FolderOpen size={15} className="shrink-0" />
            Open Workspace…
          </button>
          <button
            type="button"
            onClick={onStartFromSpec}
            className={cn(
              'flex items-center gap-2.5 px-4 py-2.5 [@media(max-height:760px)]:py-1.5 rounded-lg text-sm',
              'bg-[var(--color-muted)] text-[var(--color-foreground)] border border-[var(--color-border)]',
              'hover:bg-[var(--color-border)] transition-colors',
            )}
          >
            <FileCode size={15} className="shrink-0" />
            Start from a spec…
          </button>
        </div>

        {/* Demo */}
        <div className="w-full max-w-xs rounded-lg border border-[var(--color-accent)]/30 bg-[var(--color-accent)]/5 px-4 py-3.5 [@media(max-height:760px)]:py-2">
          <p className="text-xs font-semibold text-[var(--color-foreground)] mb-1">Not sure where to start?</p>
          <p className="text-[11px] text-[var(--color-muted-foreground)] mb-3 leading-relaxed [@media(max-height:760px)]:mb-1.5 [@media(max-height:760px)]:leading-snug">
            Launch a local sample API server and explore Clear Signal in one click.
            {' '}<span className="text-[var(--color-muted-foreground)]">Opens a temporary demo workspace.</span>
          </p>
          {demoRunning ? (
            <button
              type="button"
              onClick={onStopDemo}
              className="flex items-center gap-1.5 text-xs text-red-400 hover:underline"
            >
              <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse" />
              Demo running — Stop demo
            </button>
          ) : (
            <button
              type="button"
              onClick={onTryDemo}
              disabled={demoStarting}
              className="flex items-center gap-1.5 text-xs font-semibold text-[var(--color-accent)] hover:underline disabled:opacity-50 transition-opacity"
            >
              {demoStarting
                ? <><Loader2 size={11} className="animate-spin" /> Starting demo…</>
                : <><Play size={11} /> Try the demo</>
              }
            </button>
          )}
        </div>

        {/* Recent workspaces */}
        {recentWorkspaces.length > 0 && (
          <div className="w-full">
            <p className="text-[10px] uppercase font-semibold text-[var(--color-muted-foreground)] tracking-wider mb-2 flex items-center gap-1.5">
              <Clock size={10} />
              Recent
            </p>
            <ul className="grid grid-cols-3 gap-x-2">
              {recentWorkspaces.slice(0, 6).map(p => (
                <li key={p} className="min-w-0">
                  <button
                    type="button"
                    onClick={() => onOpenRecentWorkspace(p)}
                    title={p}
                    className="w-full flex items-center gap-2 px-2 py-1.5 rounded text-left text-xs text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)] transition-colors group"
                  >
                    <FolderOpen size={12} className="shrink-0 opacity-50" />
                    <div className="flex-1 min-w-0">
                      <span className="font-medium text-[var(--color-foreground)] truncate block">{workspaceName(p)}</span>
                      {/* Right-to-left box so a long path is cut at its start and keeps the folder; bdi keeps the path itself in order. */}
                      <span dir="rtl" className="text-[10px] text-[var(--color-muted-foreground)] truncate block text-left"><bdi dir="ltr">{p}</bdi></span>
                    </div>
                    <ChevronRight size={11} className="shrink-0 opacity-0 group-hover:opacity-60 transition-opacity" />
                  </button>
                </li>
              ))}
            </ul>
          </div>
        )}
      </div>
    </div>
  )
}
