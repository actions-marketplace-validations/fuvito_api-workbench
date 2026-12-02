import { Folder, Pencil, X } from 'lucide-react'
import { cn, shortenPath } from '@/lib/utils'
import type { EnvInfo } from '@/lib/bridge'

type StatusBarProps = {
  environments: EnvInfo[]
  activeEnv: EnvInfo | null
  workspacePath: string
  activeFilePath?: string | null
  demoRunning: boolean
  demoPort: number
  conformancePort?: number
  onStopConformance?: () => void
  contractPort?: number
  onStopContract?: () => void
  onEnvChange: (path: string) => void
  onEditEnv: () => void
  onStopDemo: () => void
}

export function StatusBar({
  environments, activeEnv, workspacePath, activeFilePath,
  demoRunning, demoPort, conformancePort = 0, onStopConformance, contractPort = 0, onStopContract,
  onEnvChange, onEditEnv, onStopDemo,
}: StatusBarProps) {
  const workspaceName = workspacePath
    ? workspacePath.replace(/\\/g, '/').split('/').filter(Boolean).pop() ?? null
    : null

  return (
    <footer className="flex items-center gap-2 px-2 h-7 shrink-0 border-t border-[var(--color-border)] bg-[var(--color-card)]">
      <div className="flex items-center gap-1.5 min-w-0 flex-1 text-xs">
        {workspacePath && (
          <>
            <span className="text-[var(--color-muted-foreground)] select-none">Environment</span>
            {environments.length > 0 && (
              <select
                aria-label="Environment"
                value={activeEnv?.path ?? ''}
                onChange={e => onEnvChange(e.target.value)}
                className={cn(
                  'bg-transparent border-none outline-none cursor-pointer text-xs max-w-[140px]',
                  activeEnv ? 'text-[var(--color-accent)]' : 'text-[var(--color-muted-foreground)]',
                )}
              >
                <option value="">No environment</option>
                {environments.map(env => (
                  <option key={env.path} value={env.path}>{env.name}</option>
                ))}
              </select>
            )}
            <button
              type="button"
              onClick={onEditEnv}
              title={activeEnv ? `Edit environment: ${activeEnv.name}` : 'Create environment'}
              aria-label={activeEnv ? `Edit environment: ${activeEnv.name}` : 'Create environment'}
              className="text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] transition-colors leading-none"
            >
              <Pencil size={10} />
            </button>
            {demoRunning && <span className="w-px h-3 bg-[var(--color-border)]" />}
          </>
        )}

        {demoRunning && (
          <>
            <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse shrink-0" />
            <button
              type="button"
              onClick={() => navigator.clipboard.writeText(`http://localhost:${demoPort}`).catch(() => {})}
              title={`Copy base URL · http://localhost:${demoPort}`}
              className="text-emerald-400 font-mono hover:text-emerald-300 transition-colors"
            >
              Demo :{demoPort}
            </button>
            <button
              type="button"
              onClick={onStopDemo}
              title="Stop demo server"
              className="text-[var(--color-muted-foreground)] hover:text-red-400 transition-colors leading-none"
            >
              <X size={10} />
            </button>
          </>
        )}

        {conformancePort > 0 && (
          <>
            <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse shrink-0" />
            <button
              type="button"
              onClick={() => navigator.clipboard.writeText(`http://localhost:${conformancePort}`).catch(() => {})}
              title={`Copy base URL · http://localhost:${conformancePort}`}
              className="text-emerald-400 font-mono hover:text-emerald-300 transition-colors"
            >
              Conformance :{conformancePort}
            </button>
            <button
              type="button"
              onClick={onStopConformance}
              title="Stop conformance server"
              className="text-[var(--color-muted-foreground)] hover:text-red-400 transition-colors leading-none"
            >
              <X size={10} />
            </button>
          </>
        )}

        {contractPort > 0 && (
          <>
            <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse shrink-0" />
            <button
              type="button"
              onClick={() => navigator.clipboard.writeText(`http://localhost:${contractPort}`).catch(() => {})}
              title={`Copy base URL · http://localhost:${contractPort}`}
              className="text-emerald-400 font-mono hover:text-emerald-300 transition-colors"
            >
              Contract :{contractPort}
            </button>
            <button
              type="button"
              onClick={onStopContract}
              title="Stop contract validation server"
              className="text-[var(--color-muted-foreground)] hover:text-red-400 transition-colors leading-none"
            >
              <X size={10} />
            </button>
          </>
        )}

        {activeFilePath && (
          <span
            data-testid="status-file-path"
            className="ml-auto min-w-0 truncate font-mono text-[11px] text-[var(--color-muted-foreground)] select-text"
            title={activeFilePath}
          >
            {shortenPath(activeFilePath)}
          </span>
        )}
      </div>

      {workspaceName && (
        <span
          className="ml-auto flex items-center gap-1 min-w-0 text-xs text-[var(--color-muted-foreground)] select-none"
          title={workspacePath}
        >
          <Folder size={11} aria-hidden="true" className="shrink-0" />
          <span className="truncate max-w-[200px]">{workspaceName}</span>
        </span>
      )}
    </footer>
  )
}
