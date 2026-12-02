# Settings in groups: a list of groups beside the settings, so the dialog does not scroll

**Status:** Done in the code (accepted 2026-12-02: the owner agreed to all four decisions); to be released in 0.25.0.

## Summary

The Settings dialog is one long page of five sections (Appearance, Show in the left bar, Network, Dev servers, Privacy), about twenty controls. With the left bar section added on 2026-12-02 it is taller than a 600 px window (the smallest the app allows), so it scrolls, and its Save and Cancel only stayed reachable after a height cap. **Proposal:** show the five groups as a list on the left of the dialog and one group at a time on the right, with one Save and one Cancel for the whole dialog.

## Goals / non-goals

- **Goal:** no scrolling for the common settings, at 900 × 600; every group fits.
- **Goal:** nothing is lost by moving between groups: values, validation errors and the "modified from default" marks stay.
- **Goal:** the same controls, the same Save, Cancel and Reset, the same stored settings.
- **Non-goal:** a new setting, a changed default, or a change to how settings are saved or stored.
- **Non-goal:** settings that apply per workspace; a search box over settings (about twenty controls do not need one).

## Requirement review

- **Consistent with `CLAUDE.md`:** frontend only; no Go change, no dependency, no format change. The settings file and the Wails binding are untouched.
- **Size:** small to medium: one component restructured (`SettingsPanel.tsx`, 370 lines) and its tests. No decision about the product.
- **Not a new area:** it rearranges an existing dialog, so it needs this short proposal because it changes how every setting is reached, not because it is large.
- **Alternatives considered:**
  - *One page with an index of links:* least change, but still scrolls.
  - *Tabs along the top:* five tabs do not fit well in a 460 px dialog and read as a different kind of page than the left bar users already know.
  - *Collapsible sections:* hides settings behind clicks and the dialog still changes height as sections open.
  - **Chosen: a list on the left**, in the style of the left bar.

## Design

### What the user sees

A dialog about 640 px wide and a fixed height (the smaller of 520 px and 90% of the window), so it does not jump in size between groups. On the left a list: **Appearance**, **Left bar**, **Network**, **Dev servers**, **Privacy**. On the right the controls of the selected group. Footer as today: **Reset to defaults** on the left, **Cancel** and **Save** on the right, always visible.

| Group | Controls |
|---|---|
| Appearance | Theme, Font size |
| Left bar | The five checkboxes and the four presets |
| Network | Default timeout, Proxy URL, Skip TLS verification, Client certificate file, Client key file, CA certificate file |
| Dev servers | Demo Server port, Conformance Server port |
| Privacy | Usage telemetry |

### Rules

- Choosing a group changes nothing that is saved. Save applies every group; Cancel discards every group.
- The dialog opens on the group used last time (remembered in the browser storage of the window, as other layout choices are), and on Appearance the first time.
- **Errors are never hidden:** when Save finds a problem (a proxy address that is not an address, a port that is taken or out of range), the dialog switches to the group that holds it and shows the message there.
- A group whose settings differ from the defaults shows the same small dot the rows show.
- Panels of groups that are not shown stay in the page (hidden), so what was typed is kept.
- Keyboard: the list is a vertical tab list (`role="tablist"`, `aria-orientation="vertical"`); Up and Down move between groups, Tab moves into the controls.

### Architecture

Frontend only: `SettingsPanel.tsx` gets a group list and the existing sections become its panels. Preview of the theme and font size works as it does today.

## Phasing and acceptance criteria

One phase. Done when, at 900 × 600, every group is fully visible without scrolling and Save, Cancel and Reset are visible; a change in one group and a change in another are both saved by one Save; Cancel discards both; an error in a group that is not shown switches to it; the dialog opens on the last group; the list works with the arrow keys; every existing control and its stored setting is unchanged.

## Testing

Vitest: the groups and their controls, switching keeps typed values, Save saves all groups, Cancel saves none, an error opens its group, the remembered group, the group dot, the arrow keys. Playwright: at 900 × 600 every group fits and Save is reachable (the existing left-bar test already checks that Save can be clicked at this size); change a setting in two groups and save. The settings screenshots (`09`, dark and light) are regenerated and looked at.

## Documentation impact

The user guide's Settings section (the table follows the groups), the settings screenshots (`docs/images/09-settings*.png`, and the copies in the website and the course), the engineering changelog.

## Risks

- **One more click** to reach a setting. For a dialog opened rarely, accepted.
- **Hidden errors.** Handled by switching to the group; a test covers it.
- **Test churn.** Some existing tests read controls of several groups at once, or count the modified dots across the whole dialog. They need the group to be shown, or the hidden panels to count; the panels stay in the page, so most queries keep working.
- **Stale pictures** in the gallery, the website and the course until they are regenerated.

## Open decisions

| # | Question | Recommendation |
|---|---|---|
| 1 | A list on the left, not tabs along the top | **Yes** |
| 2 | Remember the last group | **Yes** |
| 3 | A dot on a group that differs from the defaults | **Yes** |
| 4 | Release with the next minor version (0.25.0), not with 0.24.0 | **Yes**: 0.24.0 is tagged |

## Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-02 | Asked whether the Settings screen should be arranged in tabs, because it is tall and needs scrolling; a proposal was requested | Owner |
| 2026-12-02 | Agreed to all four open decisions: a list on the left, remember the last group, a dot on a group that differs from the defaults, release with 0.25.0. Built the same day; the Settings pictures (`09`) show the Network group | Owner |
