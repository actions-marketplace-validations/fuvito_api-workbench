// The colours of HTTP methods. They are defined in one file, shared with the Go HTML reports, and
// turned into CSS classes here: change a colour there, never in a component.
import colors from '../../../../../packages/core/httpmethod/colors.json'

const known: Record<string, { dark: string; light: string }> = colors

/** The class that gives a method name its colour. */
export function methodClass(method: string): string {
  const key = method.toUpperCase()
  return `method-${(Object.hasOwn(known, key) ? key : 'other').toLowerCase()}`
}

/** One rule per method and theme, and `method-tint` for a badge background in the same colour. */
export function methodColorCss(): string {
  const rules = Object.entries(known).flatMap(([method, c]) => [
    `.method-${method.toLowerCase()}{color:${c.dark}}`,
    `:root.light .method-${method.toLowerCase()}{color:${c.light}}`,
  ])
  rules.push('.method-tint{background-color:color-mix(in srgb,currentColor 10%,transparent)}')
  return rules.join('\n')
}

export function installMethodColors(doc: Document = document): void {
  const style = doc.createElement('style')
  style.dataset.source = 'method-colors'
  style.textContent = methodColorCss()
  doc.head.appendChild(style)
}
