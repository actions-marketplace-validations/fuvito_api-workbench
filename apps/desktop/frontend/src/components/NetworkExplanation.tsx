/** The plain explanation of a request that got no response, shown above the unchanged error. */
export interface Explanation {
  id?: string
  what: string
  check: string[]
}

export function NetworkExplanation({ explanation }: { explanation: Explanation }) {
  return (
    <section aria-label="What happened" className="rounded border border-[var(--color-border)] bg-[var(--color-card)] px-3 py-2 text-xs">
      <p>{explanation.what}</p>
      <p className="mt-2 font-semibold">What to check</p>
      <ul className="mt-1 list-disc pl-5">
        {explanation.check.map(c => <li key={c}>{c}</li>)}
      </ul>
      {explanation.id && <p className="mt-2 font-mono text-[10px] text-[var(--color-muted-foreground)]">{explanation.id}</p>}
    </section>
  )
}
