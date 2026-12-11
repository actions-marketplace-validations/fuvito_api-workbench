import { useEffect, useRef, useState } from 'react'
import { Check, ChevronLeft, ChevronRight, Copy, Lightbulb, X } from 'lucide-react'
import { cn } from '@/lib/utils'
import { markTipsSeen, setTipsAtStart, tipOrder, tipsAtStart, tipsSeen } from '@/lib/tips'

const buttonCls = 'flex items-center gap-1 rounded border border-[var(--color-border)] px-3 py-1.5 text-xs hover:bg-[var(--color-muted)] disabled:opacity-40 disabled:cursor-not-allowed'

function Command({ command }: { command: string }) {
  const [done, setDone] = useState(false)
  return (
    <div className="flex items-center gap-2 rounded border border-[var(--color-border)] bg-[var(--color-input)] py-1.5 pl-3 pr-1.5">
      <code className="min-w-0 flex-1 break-all font-mono text-xs">{command}</code>
      <button
        type="button"
        aria-label={`Copy: ${command}`}
        onClick={() => { navigator.clipboard.writeText(command).then(() => { setDone(true); setTimeout(() => setDone(false), 1500) }).catch(() => {}) }}
        className={cn(buttonCls, 'shrink-0 px-2 py-1')}
      >
        {done ? <Check size={12} className="text-emerald-400" aria-hidden /> : <Copy size={12} aria-hidden />}
        {done ? 'Copied' : 'Copy'}
      </button>
    </div>
  )
}

export function TipsDialog({ theme, onClose }: { theme: string; onClose: () => void }) {
  // one order for as long as the window is open, so Previous goes back to what was read
  const [order] = useState(() => tipOrder(!tipsSeen()))
  const [index, setIndex] = useState(0)
  const [atStart, setAtStart] = useState(tipsAtStart)
  const [broken, setBroken] = useState<Record<string, boolean>>({})
  const dialog = useRef<HTMLDivElement>(null)
  const tip = order[index]
  const last = index === order.length - 1

  useEffect(() => {
    markTipsSeen()
    dialog.current?.focus()
  }, [])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
      else if (e.key === 'ArrowRight') setIndex(i => Math.min(i + 1, order.length - 1))
      else if (e.key === 'ArrowLeft') setIndex(i => Math.max(i - 1, 0))
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose, order.length])

  // saved at once, so it holds however the window is closed
  function choose(hide: boolean) {
    setAtStart(!hide)
    setTipsAtStart(!hide)
  }

  const picture = tip.picture ? `/tips/${tip.picture}-${theme === 'light' ? 'light' : 'dark'}.png` : ''

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50 backdrop-blur-sm" onClick={e => { if (e.target === e.currentTarget) onClose() }}>
      <div ref={dialog} tabIndex={-1} role="dialog" aria-modal="true" aria-label="Tips" className="flex h-[34rem] max-h-full w-full max-w-2xl flex-col overflow-hidden rounded-xl border border-[var(--color-border)] bg-[var(--color-card)] shadow-2xl outline-none">
        <header className="flex items-center gap-2 border-b border-[var(--color-border)] px-4 py-2.5">
          <Lightbulb size={16} className="shrink-0 text-amber-400" aria-hidden />
          <span className="text-sm font-semibold">Tips</span>
          <span className="ml-auto text-xs tabular-nums text-[var(--color-muted-foreground)]" aria-live="polite">{index + 1} of {order.length}</span>
          <button type="button" onClick={onClose} aria-label="Close tips" className="rounded p-1 text-[var(--color-muted-foreground)] hover:bg-[var(--color-muted)] hover:text-[var(--color-foreground)]"><X size={15} aria-hidden /></button>
        </header>

        <article key={tip.id} aria-label={tip.title} className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto px-5 py-4">
          <h2 className="text-lg font-semibold">{tip.title}</h2>
          {tip.text && <p className="text-sm leading-relaxed">{tip.text}</p>}
          {tip.points && (
            <dl className="flex flex-col gap-2">
              {tip.points.map(p => (
                <div key={p.name} className="rounded border border-[var(--color-border)] px-3 py-2">
                  <dt className="text-sm font-semibold">{p.name}</dt>
                  <dd className="text-sm text-[var(--color-muted-foreground)]">{p.text}</dd>
                </div>
              ))}
            </dl>
          )}
          {tip.commands.length > 0 && (
            <div className="flex flex-col gap-1.5">
              <p className="text-[10px] font-semibold uppercase tracking-widest text-[var(--color-muted-foreground)]">In a terminal</p>
              {tip.commands.map(c => <Command key={c} command={c} />)}
            </div>
          )}
          {picture && !broken[picture] && (
            <figure className="flex flex-col gap-1">
              <figcaption className="text-[10px] font-semibold uppercase tracking-widest text-[var(--color-muted-foreground)]">In the app (sample data)</figcaption>
              <img src={picture} alt={tip.alt} onError={() => setBroken(prev => ({ ...prev, [picture]: true }))} className="max-h-56 w-auto max-w-full self-start rounded-lg border border-[var(--color-border)] object-contain" />
            </figure>
          )}
        </article>

        <footer className="flex flex-wrap items-center gap-x-3 gap-y-2 border-t border-[var(--color-border)] px-4 py-2.5">
          <label className="flex cursor-pointer items-center gap-2 text-xs">
            <input type="checkbox" checked={!atStart} onChange={e => choose(e.target.checked)} />
            Don’t show tips when a workspace opens
          </label>
          <span className="text-[11px] text-[var(--color-muted-foreground)]">Always in Help → Tips</span>
          <div className="ml-auto flex items-center gap-2">
            <button type="button" disabled={index === 0} onClick={() => setIndex(index - 1)} className={buttonCls}><ChevronLeft size={13} aria-hidden /> Previous</button>
            <button type="button" disabled={last} onClick={() => setIndex(index + 1)} className={buttonCls}>Next <ChevronRight size={13} aria-hidden /></button>
            <button type="button" onClick={onClose} className="rounded bg-[var(--color-accent)] px-4 py-1.5 text-xs font-semibold text-white hover:opacity-90">Close</button>
          </div>
        </footer>
      </div>
    </div>
  )
}
