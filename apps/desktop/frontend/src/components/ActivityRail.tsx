import { FolderOpen, Play, BarChart2, Settings, HelpCircle, ChevronsRight, ChevronsLeft, Terminal, ShieldCheck, LayoutDashboard, FileSearch } from 'lucide-react'
import { cn } from '@/lib/utils'

import type { RailIcon } from '@/lib/railIcons'

export type RailTab = RailIcon

type NavItem = {
  tab: RailTab
  icon: React.ComponentType<{ size?: number; className?: string }>
  label: string
  title: string
  activeColor: string
}

const NAV_ITEMS: NavItem[] = [
  { tab: 'explorer',  icon: FolderOpen, label: 'Requests',  title: 'Requests',  activeColor: 'text-sky-400' },
  { tab: 'scenarios', icon: Play,       label: 'Scenarios', title: 'Scenarios', activeColor: 'text-violet-400' },
  // beside Scenarios: the two purposes are equal, and Contracts shows what their runs covered
  { tab: 'conformance', icon: ShieldCheck, label: 'Check Conformance', title: 'Check Conformance', activeColor: 'text-orange-400' },
  { tab: 'specreport', icon: FileSearch, label: 'Spec Report', title: 'Spec Report', activeColor: 'text-amber-400' },
  { tab: 'coverage',  icon: BarChart2,  label: 'Contracts', title: 'Contracts', activeColor: 'text-emerald-400' },
]

type ActivityRailProps = {
  // The icon whose sidebar is showing, and the only one lit.
  activeTab: RailTab
  expanded: boolean
  onTabClick: (tab: RailTab) => void
  onToggleExpanded: () => void
  onShowSettings: () => void
  onShowHelp: () => void
  demoRunning?: boolean
  onStopDemo?: () => void
  // Sections the user chose not to list. One that is the active page is still drawn, so a link that
  // opens it never dead-ends; it goes again when the user moves on.
  hidden?: readonly string[]
}

export function ActivityRail({
  activeTab, expanded,
  onTabClick, onToggleExpanded, onShowSettings, onShowHelp, demoRunning, onStopDemo, hidden = [],
}: ActivityRailProps) {
  const listed = (tab: RailTab) => !hidden.includes(tab) || activeTab === tab
  return (
    <div
      className="shrink-0 flex flex-col border-r border-[var(--color-border)] bg-[var(--color-card)] overflow-hidden"
      // expanded: as wide as the longest name needs, whatever the font and the font size setting, but not
      // narrower than the look we designed (184), and not more than 40% of the window, so that an
      // extreme font cannot take the whole screen (a fixed 320 cut a name at 24 px in a wide font)
      style={expanded ? { width: 'max-content', minWidth: 184, maxWidth: '40vw' } : { width: 44 }}
    >
      {/* Primary nav */}
      <nav role="navigation" aria-label="Activity" className="flex flex-col py-1 mt-1">
        {(() => {
          const active = activeTab === 'workspace'
          return (
            <button
              type="button"
              title={expanded ? undefined : 'Workspace'}
              aria-label="Workspace"
              aria-current={active ? 'page' : undefined}
              onClick={() => onTabClick('workspace')}
              className={cn(
                'relative flex items-center h-9 transition-colors',
                expanded ? 'gap-2.5 px-3' : 'justify-center w-11',
                active
                  ? 'text-sky-400 bg-[var(--color-muted)]'
                  : 'text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)]',
              )}
            >
              {active && (
                <span className="absolute left-0 inset-y-1 w-[3px] rounded-r-full bg-current opacity-70" aria-hidden />
              )}
              <LayoutDashboard size={16} className="shrink-0" aria-hidden />
              {expanded && <span className="text-xs font-medium truncate">Workspace</span>}
            </button>
          )
        })()}
        <div role="separator" className="my-1 mx-2 border-t border-[var(--color-border)]" />
        {NAV_ITEMS.filter(({ tab }) => listed(tab)).map(({ tab, icon: Icon, label, title, activeColor }) => {
          const active = activeTab === tab
          return (
            <button
              key={tab}
              type="button"
              title={expanded ? undefined : title}
              aria-label={title}
              aria-current={active ? 'page' : undefined}
              onClick={() => onTabClick(tab)}
              className={cn(
                'relative flex items-center h-9 transition-colors',
                expanded ? 'gap-2.5 px-3' : 'justify-center w-11',
                active
                  ? cn(activeColor, 'bg-[var(--color-muted)]')
                  : 'text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)]',
              )}
            >
              {active && (
                <span className="absolute left-0 inset-y-1 w-[3px] rounded-r-full bg-current opacity-70" aria-hidden />
              )}
              <Icon size={16} className="shrink-0" aria-hidden />
              {expanded && (
                <span className="text-xs font-medium truncate">{label}</span>
              )}
            </button>
          )
        })}
      </nav>

      {/* Bottom: settings + help + expand toggle */}
      <div className="mt-auto flex flex-col py-1 border-t border-[var(--color-border)]">
        {demoRunning && (
          <button
            type="button"
            onClick={onStopDemo}
            title="Demo server running — click to stop"
            aria-label="Stop demo server"
            className={cn(
              'flex items-center h-9 text-emerald-400 hover:text-red-400 hover:bg-[var(--color-muted)] transition-colors',
              expanded ? 'gap-2 px-3' : 'justify-center w-11',
            )}
          >
            <span className="w-1.5 h-1.5 rounded-full bg-current animate-pulse shrink-0" aria-hidden />
            {expanded && <span className="text-[10px] font-medium flex-1 truncate">Stop Demo</span>}
          </button>
        )}

        {([
          ...(listed('cli') ? [{ icon: Terminal, label: 'CLI Command Builder', title: 'CLI Command Builder', onClick: () => onTabClick('cli'), active: activeTab === 'cli' }] : []),
          { icon: Settings,   label: 'Settings', title: 'Settings', onClick: onShowSettings },
          { icon: HelpCircle, label: 'Help',     title: 'Help',     onClick: onShowHelp },
        ] as { icon: React.ComponentType<{ size?: number; className?: string }>; label: string; title: string; onClick: () => void; active?: boolean }[]).map(({ icon: Icon, label, title, onClick, active }) => (
          <button
            key={label}
            type="button"
            title={expanded ? undefined : title}
            aria-label={title}
            aria-current={active ? 'page' : undefined}
            onClick={onClick}
            className={cn(
              'relative flex items-center h-9 transition-colors',
              expanded ? 'gap-2.5 px-3' : 'justify-center w-11',
              active
                ? 'text-sky-400 bg-[var(--color-muted)]'
                : 'text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)]',
            )}
          >
            {active && <span className="absolute left-0 inset-y-1 w-[3px] rounded-r-full bg-current opacity-70" aria-hidden />}
            <Icon size={16} className="shrink-0" aria-hidden />
            {expanded && <span className="text-xs font-medium truncate">{label}</span>}
          </button>
        ))}

        {/* Expand / collapse toggle */}
        <button
          type="button"
          title={expanded ? 'Collapse rail' : 'Expand rail'}
          onClick={onToggleExpanded}
          className={cn(
            'flex items-center h-8 text-[var(--color-muted-foreground)] hover:text-[var(--color-foreground)] hover:bg-[var(--color-muted)] transition-colors',
            expanded ? 'gap-2.5 px-3' : 'justify-center w-11',
          )}
        >
          {expanded
            ? <ChevronsLeft size={14} className="shrink-0" />
            : <ChevronsRight size={14} className="shrink-0" />
          }
          {expanded && <span className="text-[10px]">Collapse</span>}
        </button>
      </div>
    </div>
  )
}
