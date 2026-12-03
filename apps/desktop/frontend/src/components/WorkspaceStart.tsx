import { useId } from 'react'
import { Play, ShieldCheck } from 'lucide-react'
import { cn } from '@/lib/utils'

export type StartAction = 'scenarios' | 'new-scenario' | 'templates' | 'conformance' | 'request' | 'import' | 'start-spec'

type Props = {
  requests: number
  scenarios: number
  specs: number
  onStart: (action: StartAction) => void
}

const primaryCls = 'rounded border border-[var(--color-border)] bg-[var(--color-muted)] px-2.5 py-1 text-xs font-semibold hover:bg-[var(--color-border)]'
const secondaryCls = 'rounded border border-[var(--color-border)] px-2.5 py-1 text-xs hover:bg-[var(--color-muted)]'
const linkCls = 'text-xs underline text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)]'

function PurposeCard({ icon: Icon, iconCls, name, tooltip, text, state, children }: {
  icon: React.ComponentType<{ size?: number; className?: string }>
  iconCls: string
  name: string
  tooltip?: string
  text: string
  state: string
  children: React.ReactNode
}) {
  const id = useId()
  return (
    <div role="group" aria-labelledby={id} title={tooltip} className="flex flex-col gap-1 rounded border border-[var(--color-border)] bg-[var(--color-card)] px-3 py-2.5">
      <h3 id={id} className="flex items-center gap-2 text-sm font-semibold">
        <Icon size={15} className={cn('shrink-0', iconCls)} aria-hidden /> {name}
      </h3>
      <p className="text-xs">{text}</p>
      <p className="text-xs text-[var(--color-muted-foreground)]">{state}</p>
      <div className="mt-auto pt-1 flex flex-wrap items-center gap-3">{children}</div>
    </div>
  )
}

// The first thing on the Workspace page: the two purposes, equal, with a single request visibly smaller.
// Every button only opens something; the user starts any run, request or import there.
export function WorkspaceStart({ requests, scenarios, specs, onStart }: Props) {
  return (
    <section aria-label="What do you want to do?" className="flex flex-col gap-2">
      <h2 className="text-sm font-semibold">What do you want to do?</h2>
      <div className="grid gap-3 grid-cols-[repeat(auto-fit,minmax(15rem,1fr))]">
        <PurposeCard
          icon={Play} iconCls="text-violet-400" name="Contract Validation"
          tooltip="Checks what your scenarios assert. Consumer needs that no test covers are not protected."
          text="Check that what worked still works. No spec needed."
          state={scenarios === 0 ? 'No scenarios yet.' : `${scenarios} ${scenarios === 1 ? 'scenario' : 'scenarios'}`}
        >
          {scenarios === 0 ? (
            <>
              <button type="button" onClick={() => onStart('new-scenario')} className={primaryCls}>Create your first scenario</button>
              <button type="button" onClick={() => onStart('templates')} className={linkCls}>Browse templates</button>
            </>
          ) : (
            <button type="button" onClick={() => onStart('scenarios')} className={primaryCls}>Open Scenarios</button>
          )}
        </PurposeCard>
        <PurposeCard
          icon={ShieldCheck} iconCls="text-sky-400" name="Spec Conformance"
          text="Check that an API behaves as its OpenAPI spec says."
          state={specs === 0 ? 'You need its OpenAPI spec and a running API.' : `${specs} ${specs === 1 ? 'spec' : 'specs'} named by scenarios`}
        >
          <button type="button" onClick={() => onStart('conformance')} className={primaryCls}>Check Conformance</button>
        </PurposeCard>
      </div>
      <p className="flex flex-wrap items-center gap-2 text-xs text-[var(--color-muted-foreground)]">
        Or try a single endpoint:
        <button type="button" onClick={() => onStart('request')} className={cn(secondaryCls, 'text-[var(--color-foreground)]')}>Send a request</button>
      </p>
      {requests === 0 && scenarios === 0 && (
        <p className="flex flex-wrap items-center gap-2 text-xs text-[var(--color-muted-foreground)]">
          Have an OpenAPI spec or a collection?
          <button type="button" onClick={() => onStart('start-spec')} className={cn(secondaryCls, 'text-[var(--color-foreground)]')}>Start from a spec…</button>
          <button type="button" onClick={() => onStart('import')} className={cn(secondaryCls, 'text-[var(--color-foreground)]')}>Import it as requests</button>
        </p>
      )}
    </section>
  )
}
