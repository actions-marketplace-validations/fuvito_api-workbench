# Show in the left bar: choose which sections the left bar lists

**Status:** Done in the code (2026-12-02; the owner agreed to the rail-only version in chat); not released. Follow-up: the Workspace page's cards and the empty states, after the new-user test.

## Summary

The left bar lists eight things: Workspace, Requests, Scenarios, Check Conformance, Contracts, CLI Command Builder, Settings and Help. A person who only sends requests, or only checks a spec, or never uses the CLI Command Builder, still sees all of them. **Proposal:** a checklist in Settings, **Show in the left bar**, that hides sections from the left bar only. Default: everything shown. It changes what the bar lists and nothing else: no feature is disabled, no file, setting or result is removed.

## Goals / non-goals

- **Goal:** less clutter for a person who knows what they use, without a second product or a mode that changes behaviour.
- **Goal:** nothing dead-ends: a hidden section that something else links to still opens.
- **Goal:** the default and every document still show both purposes as equal.
- **Non-goal:** disabling a feature, hiding menu items or the command palette entries, changing the Workspace page, or per-workspace choices. (The Workspace page's "What do you want to do?" cards stay as they are; revisit after the new-user test.)
- **Non-goal:** presets as "modes". The presets below only tick boxes.
- **Non-goal:** a change to any project file format.

## Requirement review

- **Consistent with `CLAUDE.md`:** the setting lives in the app settings (Go domain and settings service, same layers as the theme); the frontend only reads it to decide which buttons to draw. No new dependency. It is a **user preference**, not a feature flag: the code of every section is always built and reachable.
- **Both purposes stay equal.** Nothing in the default changes. A user may hide Check Conformance or Scenarios; that choice must never cause a "you are missing a spec" message, and no text may present a spec as needed for Contract Validation.
- **Size:** small: one settings field and its cleaning, one prop of the rail, one Settings section. The risk is not code but **discoverability**: a newcomer who hides something may not find it again. The new-user test has not been run; the owner chose to build this before it.
- **A smaller alternative:** only allow hiding the CLI Command Builder. Rejected by the owner in favour of the checklist.

## Design

### What the user sees

Settings, a new section **Show in the left bar**: five checkboxes (Requests, Scenarios, Check Conformance, Contracts, CLI Command Builder), all ticked by default, and a line saying that Workspace, Settings and Help are always shown. Four buttons tick the boxes for you: **Everything**, **Requests only**, **Contract Validation** (hides Check Conformance and the CLI Command Builder), **Spec Conformance** (hides Scenarios and the CLI Command Builder). The left bar changes when the user presses Save; Cancel discards the choice (the settings preview only handles the theme and the font, and a bar that moves behind an open dialog adds nothing).

### Rules

- A hidden section is not drawn in the left bar, **unless it is the one in use**: when something opens its page (a "Get CLI command" button, a button on the Workspace page, Quick Open), the page opens, its icon is shown while it is the active one, and it goes again when the user moves on.
- Workspace, Settings and Help cannot be hidden: nobody can lock themselves out.
- Unknown names in the setting (from a newer version) are dropped when settings are read or saved, and a name is never stored twice.
- The setting is per user (the app settings file), not per workspace.

### Architecture

- `packages/core/domain`: `Settings.HiddenSections []string` (`json:"hiddenSections,omitempty"`) and `CleanHiddenSections`, which keeps only the five known names, once each, in the bar's order.
- `apps/desktop/wails` settings service: cleaned on load and on save.
- Frontend: `AppSettings.hiddenSections`, an `ActivityRail` prop `hidden`, the Settings section. The rail is the only reader.

## Phasing and acceptance criteria

One phase. Done when: the default bar is unchanged; unticking a box removes that icon; a hidden section whose page is opened by a link shows its icon while active; Workspace, Settings and Help cannot be hidden; unknown names are dropped; the choice survives a restart; Cancel discards it; the user guide and the engineering changelog say what it does and does not do.

## Testing

Go: cleaning (unknown names, duplicates, order, empty), the service saving and loading. Vitest: the rail with each section hidden, the active-but-hidden case, the Settings section and presets, the settings default. Playwright: hide the CLI Command Builder in Settings and see it gone; open it from a link and see it appear.

## Documentation impact

User guide (Settings), the engineering changelog, the backlog. Tips, the course and the website do not mention it yet (it is a setting, not a headline).

## Risks

- **Hidden and forgotten.** A user cannot find a section they hid. Mitigation: the setting is one click away in Settings, the line under the checklist says what is always shown, and Quick Open and links still reach hidden pages.
- **Docs and screenshots assume everything is visible.** They stay true for the default.
- **Test combinations.** Only the rail reads the setting, so the combinations are tested at the rail, not across the app.

## Open decisions

| # | Question | Recommendation |
|---|---|---|
| 1 | Rail only; the Workspace page's cards unchanged | **Yes** (agreed) |
| 2 | A hidden section shows while it is the active one | **Yes** |
| 3 | Four presets that only tick the boxes | **Yes** |
| 4 | Revisit the Workspace page's cards and the empty states after the new-user test | **Yes** |

## Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-02 | Asked whether users could show only what they use (requests, Contract Validation, Spec Conformance, no CLI Command Builder); the rail-only checklist was proposed and **agreed** ("rail only version is awesome") | Owner |
