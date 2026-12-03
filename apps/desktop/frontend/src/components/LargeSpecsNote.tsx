/** Names the workspace specs a list leaves out because of their size. */
export function LargeSpecsNote({ names }: { names?: string[] }) {
  if (!names?.length) return null
  return <p className="text-[11px] text-amber-400 break-words">Left out, larger than 64 MB: {names.join(', ')}. The command line reads any size.</p>
}
