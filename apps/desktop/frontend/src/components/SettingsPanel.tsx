import { useState } from 'react'
import { X } from 'lucide-react'
import { cn } from '@/lib/utils'
import { inputCls as baseInputCls } from '@/lib/styles'
import type { AppSettings } from '@/lib/bridge'

export type { AppSettings }

type SettingsPanelProps = {
  settings: AppSettings
  onSave: (s: AppSettings) => void
  onReset: () => void
  onClose: () => void
  onPreview?: (s: AppSettings) => void
}

const DEFAULTS: AppSettings = {
  theme: 'light', fontSize: 13, defaultTimeoutMs: 30000, proxyUrl: '', tlsSkipVerify: false,
  telemetryEnabled: false, demoServerPort: 0, conformanceServerPort: 0,
}

// The sections of the left bar a user may hide, in the bar's order (the Go core keeps only these names).
const LEFT_BAR_SECTIONS = [
  { id: 'explorer', label: 'Requests' },
  { id: 'scenarios', label: 'Scenarios' },
  { id: 'conformance', label: 'Check Conformance' },
  { id: 'specreport', label: 'Spec Report' },
  { id: 'coverage', label: 'Contracts' },
  { id: 'cli', label: 'CLI Command Builder' },
]

// Buttons that only tick the boxes above: they are not modes.
const LEFT_BAR_PRESETS = [
  { label: 'Everything', hide: [] as string[] },
  { label: 'Requests only', hide: ['scenarios', 'conformance', 'specreport', 'coverage', 'cli'] },
  { label: 'Contract Validation', hide: ['conformance', 'specreport', 'cli'] },
  { label: 'Spec Conformance', hide: ['scenarios', 'cli'] },
]

// The groups of the dialog, in the order of the list. `keys` are the settings of a group, so that a
// group whose settings differ from the defaults can be marked.
const GROUPS: { id: string; label: string; keys: (keyof AppSettings)[] }[] = [
  { id: 'appearance', label: 'Appearance', keys: ['theme', 'fontSize'] },
  { id: 'leftbar', label: 'Left bar', keys: ['hiddenSections'] },
  { id: 'network', label: 'Network', keys: ['defaultTimeoutMs', 'proxyUrl', 'tlsSkipVerify', 'clientCertFile', 'clientKeyFile', 'caFile'] },
  { id: 'servers', label: 'Dev servers', keys: ['demoServerPort', 'conformanceServerPort'] },
  { id: 'privacy', label: 'Privacy', keys: ['telemetryEnabled'] },
]

const GROUP_KEY = 'ui.settingsGroup'

// The group used last time; the first one when nothing, or something unknown, was remembered.
function rememberedGroup(): string {
  try {
    const id = localStorage.getItem(GROUP_KEY)
    if (id && GROUPS.some(g => g.id === id)) return id
  } catch { /* storage may be blocked: start on the first group */ }
  return GROUPS[0].id
}

export function SettingsPanel({ settings, onSave, onReset, onClose, onPreview }: SettingsPanelProps) {
  const [local, setLocal] = useState<AppSettings>({ ...settings })
  const [proxyError, setProxyError] = useState('')
  const [portError, setPortError] = useState('')
  const hidden = local.hiddenSections ?? []
  const [group, setGroup] = useState(rememberedGroup)

  function chooseGroup(id: string) {
    setGroup(id)
    try { localStorage.setItem(GROUP_KEY, id) } catch { /* remembering is a convenience */ }
  }

  // Up and Down (and Home and End) move between the groups, as on any vertical tab list.
  function onGroupKey(e: React.KeyboardEvent, index: number) {
    const next = e.key === 'ArrowDown' ? (index + 1) % GROUPS.length
      : e.key === 'ArrowUp' ? (index - 1 + GROUPS.length) % GROUPS.length
      : e.key === 'Home' ? 0
      : e.key === 'End' ? GROUPS.length - 1
      : -1
    if (next < 0) return
    e.preventDefault()
    chooseGroup(GROUPS[next].id)
    document.getElementById(`settings-tab-${GROUPS[next].id}`)?.focus()
  }

  function groupChanged(keys: (keyof AppSettings)[]): boolean {
    return keys.some(k => (k === 'hiddenSections' ? hidden.length > 0 : isChanged(k)))
  }

  function isChanged<K extends keyof AppSettings>(key: K): boolean {
    return (local[key] ?? DEFAULTS[key] ?? '') !== (DEFAULTS[key] ?? '') // an unset optional setting is its default
  }

  function set<K extends keyof AppSettings>(key: K, value: AppSettings[K]) {
    const updated = { ...local, [key]: value }
    setLocal(updated)
    if (key === 'proxyUrl') setProxyError('')
    if (key === 'demoServerPort' || key === 'conformanceServerPort') setPortError('')
    onPreview?.(updated)
  }

  function handleSave() {
    if (local.proxyUrl.trim()) {
      try {
        new URL(local.proxyUrl.trim())
      } catch {
        setProxyError('Enter a valid URL, e.g. http://proxy.example.com:8080')
        chooseGroup('network')
        return
      }
    }
    const problem = portProblem(local.demoServerPort ?? 0, local.conformanceServerPort ?? 0)
    if (problem) {
      setPortError(problem)
      chooseGroup('servers')
      return
    }
    onSave(local)
    onClose()
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm">
      <div className={cn(
        'w-[640px] max-w-[95vw] h-[min(520px,90vh)] rounded-lg border border-[var(--color-border)] bg-[var(--color-card)]',
        'shadow-2xl flex flex-col',
      )}>
        {/* Header */}
        <div className="flex items-center justify-between px-4 py-3 border-b border-[var(--color-border)]">
          <span className="text-sm font-semibold text-[var(--color-foreground)]">Settings</span>
          <button type="button" onClick={onClose} aria-label="Close settings" className="text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] transition-colors">
            <X size={15} />
          </button>
        </div>

        {/* Body: the groups on the left, one group at a time on the right */}
        <div className="flex flex-1 min-h-0">
          <div
            role="tablist"
            aria-label="Settings groups"
            aria-orientation="vertical"
            className="w-40 shrink-0 flex flex-col gap-0.5 p-2 border-r border-[var(--color-border)] overflow-auto"
          >
            {GROUPS.map(({ id, label, keys }, index) => {
              const selected = id === group
              return (
                <button
                  key={id}
                  type="button"
                  role="tab"
                  id={`settings-tab-${id}`}
                  aria-selected={selected}
                  aria-controls={`settings-panel-${id}`}
                  tabIndex={selected ? 0 : -1}
                  onClick={() => chooseGroup(id)}
                  onKeyDown={e => onGroupKey(e, index)}
                  className={cn(
                    'flex items-center justify-between gap-2 rounded px-3 py-1.5 text-left text-xs transition-colors',
                    selected
                      ? 'bg-[var(--color-muted)] text-[var(--color-foreground)] font-medium'
                      : 'text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)]',
                  )}
                >
                  {label}
                  {groupChanged(keys) && (
                    <span aria-hidden="true" title="Some settings in this group differ from the defaults" className="w-1.5 h-1.5 rounded-full bg-[var(--color-accent)] shrink-0" />
                  )}
                </button>
              )
            })}
          </div>
          <div className="flex-1 min-w-0 overflow-auto p-5">
          {/* Appearance */}
          <section role="tabpanel" id="settings-panel-appearance" aria-labelledby="settings-tab-appearance" hidden={group !== 'appearance'}>
            <h3 className="text-[11px] font-semibold uppercase tracking-widest text-[var(--color-muted-foreground)] mb-3">Appearance</h3>
            <div className="flex flex-col gap-3">

              <Row label="Theme" changed={isChanged('theme')}>
                <select
                  value={local.theme}
                  onChange={e => set('theme', e.target.value as 'dark' | 'light')}
                  className={inputCls}
                >
                  <option value="dark">Dark</option>
                  <option value="light">Light</option>
                </select>
              </Row>

              <Row label={`Font size — ${local.fontSize}px`} changed={isChanged('fontSize')}>
                <input
                  type="range"
                  min={10} max={24} step={1}
                  value={local.fontSize}
                  onChange={e => set('fontSize', Number(e.target.value))}
                  className="w-full accent-[var(--color-accent)]"
                />
              </Row>

            </div>
          </section>

          {/* Left bar */}
          <section role="tabpanel" id="settings-panel-leftbar" aria-labelledby="settings-tab-leftbar" hidden={group !== 'leftbar'}>
            <h3 className="text-[11px] font-semibold uppercase tracking-widest text-[var(--color-muted-foreground)] mb-3">Show in the left bar</h3>
            <div className="flex flex-col gap-2.5">
              <p className="text-[11px] text-[var(--color-muted-foreground)]">
                Choose what the left bar lists. Nothing is switched off: a hidden page still opens from a link, and Workspace, Settings and Help are always shown. Applied when you save.
              </p>
              <div className="grid grid-cols-2 gap-x-4 gap-y-1.5">
                {LEFT_BAR_SECTIONS.map(({ id, label }) => (
                  <label key={id} className="flex items-center gap-2 text-xs text-[var(--color-foreground)] cursor-pointer">
                    <input
                      type="checkbox"
                      checked={!hidden.includes(id)}
                      onChange={e => set('hiddenSections', e.target.checked ? hidden.filter(h => h !== id) : [...hidden, id])}
                      className="accent-[var(--color-accent)]"
                    />
                    {label}
                  </label>
                ))}
              </div>
              <div className="flex flex-wrap items-center gap-1.5" role="group" aria-label="Left bar presets">
                {LEFT_BAR_PRESETS.map(({ label, hide }) => {
                  const current = LEFT_BAR_SECTIONS.every(({ id }) => hide.includes(id) === hidden.includes(id))
                  return (
                    <button
                      key={label}
                      type="button"
                      aria-pressed={current}
                      onClick={() => set('hiddenSections', [...hide])}
                      className={cn(
                        'text-[11px] rounded border px-2 py-1 transition-colors',
                        current
                          ? 'border-[var(--color-accent)] text-[var(--color-foreground)] bg-[var(--color-muted)]'
                          : 'border-[var(--color-border)] text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)]',
                      )}
                    >
                      {label}
                    </button>
                  )
                })}
              </div>
            </div>
          </section>

          {/* Network */}
          <section role="tabpanel" id="settings-panel-network" aria-labelledby="settings-tab-network" hidden={group !== 'network'}>
            <h3 className="text-[11px] font-semibold uppercase tracking-widest text-[var(--color-muted-foreground)] mb-3">Network</h3>
            <div className="flex flex-col gap-3">

              <Row label="Default timeout (ms)" changed={isChanged('defaultTimeoutMs')}>
                <input
                  type="number"
                  min={0}
                  value={local.defaultTimeoutMs}
                  onChange={e => set('defaultTimeoutMs', Number(e.target.value))}
                  className={inputCls}
                  placeholder="30000"
                />
              </Row>

              <Row label="Proxy URL" changed={isChanged('proxyUrl')}>
                <div className="flex flex-col gap-1">
                  <input
                    type="text"
                    value={local.proxyUrl}
                    onChange={e => set('proxyUrl', e.target.value)}
                    placeholder="http://proxy.example.com:8080"
                    className={cn(inputCls, proxyError && 'border-red-500')}
                  />
                  {proxyError && (
                    <span className="text-[10px] text-red-400">{proxyError}</span>
                  )}
                </div>
              </Row>

              <Row label="Skip TLS verification" changed={isChanged('tlsSkipVerify')}>
                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={local.tlsSkipVerify}
                    onChange={e => set('tlsSkipVerify', e.target.checked)}
                    className="accent-[var(--color-accent)] focus-visible:ring-2 focus-visible:ring-[var(--color-accent)] focus-visible:ring-offset-1 focus-visible:ring-offset-[var(--color-background)]"
                  />
                  <span className="text-xs text-[var(--color-muted-foreground)]">
                    Allow self-signed / invalid certificates
                  </span>
                </label>
              </Row>

              <Row label="Client certificate file" changed={isChanged('clientCertFile')}>
                <input
                  type="text"
                  value={local.clientCertFile ?? ''}
                  onChange={e => set('clientCertFile', e.target.value)}
                  placeholder="/path/to/client.pem (or ${CLIENT_CERT})"
                  aria-label="Client certificate file"
                  className={inputCls}
                />
              </Row>

              <Row label="Client key file" changed={isChanged('clientKeyFile')}>
                <input
                  type="text"
                  value={local.clientKeyFile ?? ''}
                  onChange={e => set('clientKeyFile', e.target.value)}
                  placeholder="/path/to/client.key (not password-protected)"
                  aria-label="Client key file"
                  className={inputCls}
                />
              </Row>

              <Row label="CA certificate file" changed={isChanged('caFile')}>
                <input
                  type="text"
                  value={local.caFile ?? ''}
                  onChange={e => set('caFile', e.target.value)}
                  placeholder="/path/to/ca.pem (extra CAs to trust)"
                  aria-label="CA certificate file"
                  className={inputCls}
                />
              </Row>

            </div>
          </section>
          {/* Dev servers */}
          <section role="tabpanel" id="settings-panel-servers" aria-labelledby="settings-tab-servers" hidden={group !== 'servers'}>
            <h3 className="text-[11px] font-semibold uppercase tracking-widest text-[var(--color-muted-foreground)] mb-3">Dev servers</h3>
            <div className="flex flex-col gap-3">
              <Row label="Demo Server port" changed={isChanged('demoServerPort')}>
                <input
                  type="number"
                  min={0}
                  max={65535}
                  value={local.demoServerPort || ''}
                  placeholder="Automatic"
                  onChange={e => set('demoServerPort', Number.parseInt(e.target.value, 10) || 0)}
                  aria-label="Demo Server port"
                  className={inputCls}
                />
              </Row>
              <Row label="Conformance Server port" changed={isChanged('conformanceServerPort')}>
                <input
                  type="number"
                  min={0}
                  max={65535}
                  value={local.conformanceServerPort || ''}
                  placeholder="Automatic"
                  onChange={e => set('conformanceServerPort', Number.parseInt(e.target.value, 10) || 0)}
                  aria-label="Conformance Server port"
                  className={inputCls}
                />
              </Row>
              <p className="text-[10px] text-[var(--color-muted-foreground)]">
                Leave a port empty to pick a free one automatically (from 8090 and 8120). Set a port (1024–65535) to keep the same address every time; if it is taken, the server will not start and says so.
              </p>
              {portError && <span role="alert" className="text-[10px] text-red-400">{portError}</span>}
            </div>
          </section>
          {/* Privacy */}
          <section role="tabpanel" id="settings-panel-privacy" aria-labelledby="settings-tab-privacy" hidden={group !== 'privacy'}>
            <h3 className="text-[11px] font-semibold uppercase tracking-widest text-[var(--color-muted-foreground)] mb-3">Privacy</h3>
            <div className="flex flex-col gap-3">

              <Row label="Usage telemetry" changed={isChanged('telemetryEnabled')}>
                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={local.telemetryEnabled}
                    onChange={e => set('telemetryEnabled', e.target.checked)}
                    className="accent-[var(--color-accent)] focus-visible:ring-2 focus-visible:ring-[var(--color-accent)] focus-visible:ring-offset-1 focus-visible:ring-offset-[var(--color-background)]"
                  />
                  <span className="text-xs text-[var(--color-muted-foreground)]">
                    The clrsig command line sends each run’s command, result, duration and counts, with a random installation ID, version, system and time. No URLs, headers or bodies
                  </span>
                </label>
              </Row>

            </div>
          </section>

          </div>
        </div>

        {/* Footer */}
        <div className="flex items-center justify-between px-4 py-3 border-t border-[var(--color-border)]">
          <button
            type="button"
            onClick={onReset}
            className={cn(
              'text-xs rounded px-3 py-1.5',
              'text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] transition-colors',
            )}
          >
            Reset to defaults
          </button>
          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={onClose}
              className={cn(
                'text-xs rounded px-4 py-1.5',
                'bg-[var(--color-muted)] text-[var(--color-foreground)] border border-[var(--color-border)]',
                'hover:bg-[var(--color-border)] transition-colors',
              )}
            >
              Cancel
            </button>
            <button
              type="button"
              onClick={handleSave}
              className={cn(
                'text-xs rounded px-4 py-1.5 font-semibold',
                'bg-[var(--color-accent)] text-white hover:opacity-90 transition-opacity',
              )}
            >
              Save
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}

const inputCls = cn(baseInputCls, 'w-full px-2 py-1')

// A configured Dev Server port is 0 (automatic) or 1024-65535, and the two servers cannot share one.
export function portProblem(demo: number, conformance: number): string {
  for (const [name, port] of [['Demo Server', demo], ['Conformance Server', conformance]] as const) {
    if (port !== 0 && (port < 1024 || port > 65535)) {
      return `${name} port must be 0 (automatic) or between 1024 and 65535.`
    }
  }
  if (demo !== 0 && demo === conformance) return 'The two servers need different ports.'
  return ''
}

function Row({ label, children, changed }: { label: string; children: React.ReactNode; changed?: boolean }) {
  return (
    <div className="flex items-center gap-3">
      <div className="w-40 shrink-0 flex items-center gap-1.5">
        <span className={cn('text-xs', changed ? 'text-[var(--color-foreground)]' : 'text-[var(--color-muted-foreground)]')}>
          {label}
        </span>
        {changed && <span className="w-1.5 h-1.5 rounded-full bg-[var(--color-accent)] shrink-0" title="Modified from default" />}
      </div>
      <div className="flex-1">{children}</div>
    </div>
  )
}
