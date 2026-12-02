# First steps: a Workspace page that says what to do (B-190)

**Status:** In progress (accepted 2026-11-30; phases 1 and 2 released in 0.22.0; phase 3, the new-user test, open)

## Summary

After opening a workspace, people land on the Workspace page and do not know what to do next. The owner got stuck there too. The page shows **how things stand**, not **what to do**.

**Proposal: keep the Workspace page as the home page, put three clear actions at its top, move Check Conformance up in the left bar, and show the bar's names by default.**

## What happens today (code read 2026-11-30, not tried with a new user)

| # | Finding | Where |
|---|---|---|
| 1 | The app starts on the **landing page** (New, Open, Resume, Try the demo). The last workspace is not reopened by itself | `NewWorkspaceService` |
| 2 | After New, Open, Resume or the demo, the **Workspace page** opens with its sidebar | `onWorkspaceOpened` |
| 3 | Its buttons deal with problems, open contents or manage the workspace. None says "start here" | `WorkspaceTab` |
| 4 | **Check Conformance** is in the lower group, with CLI Command Builder, Settings and Help, although Spec Conformance is one of the two main purposes | `ActivityRail` |
| 5 | The left bar shows **icons only** unless the user expands it | `ui.railExpanded` is off unless set |
| 6 | Empty Requests and Scenarios sidebars already offer a first step ("Import OpenAPI spec", "New scenario", "Browse templates") | `WorkspacePanel`, `WorkspaceScenarioSection` |

So the first steps exist, but the first page does not lead to them.

## Goals / non-goals

- **Goal:** after opening a workspace, a new user can start any of the three tasks with one click, without knowing the icons.
- **Goal:** both purposes are equally visible, and neither suggests that a spec is needed for Contract Validation.
- **Goal:** the Workspace page stays the home page and keeps everything it shows today.
- **Non-goal:** a tour, a wizard, pop-up tips or a new landing page.
- **Non-goal:** renaming pages or commands, or changing what any run does.

## Requirement review

- **Consistent** with `CLAUDE.md` §1: equal purposes; the workbench features support them. So the two purposes come first, and "Send a request" is visibly smaller.
- **Names:** the page names stay. The two large buttons are **new** text that uses the purpose names, each saying which page it opens.
- **No new dependency, no file format change, no core change.** Frontend only: the buttons call actions the app already has. No Go business logic moves to the frontend.
- **Larger than it looks:** screenshots, browser tests, user guide, website and course show this page and bar.
- **Smaller alternative:** only move Check Conformance and show the names (phase 1). It makes the pages easier to find, but the Workspace page would still not say what to do.
- **Alternative considered and not recommended: open on Requests.** It looks familiar, but the app would read as one more API client, and neither purpose would be seen.

## Design

### Left bar

```
 TODAY (icons only)          PROPOSED (names shown)

 [▦]                         ▦  Workspace
 ───                         ──────────────────────
 [🗀] Requests                🗀  Requests
 [▷] Scenarios               ▷  Scenarios
 [▥] Contracts               🛡  Check Conformance   ← moved up
                             ▥  Contracts
   ⋮                            ⋮
 [🛡] Check Conformance       >_  CLI Command Builder
 [>_] CLI Command Builder    ⚙  Settings
 [⚙] Settings                ?  Help
 [?] Help                    «  Collapse
 [»] Expand
```

- Names are shown by default, in a bar 184 pixels wide (today 44; 160 was planned, but two names did not fit). A person who collapses it keeps it collapsed. Anyone who never pressed the button sees the names.
- **Contracts** comes after the two ways of checking, because it shows their coverage results.

### Workspace page, with content

```
┌──────────────────────────────────────────────────────────────────────────┐
│ shop-api                              [Refresh] [Show files] [Close]     │
│ C:/work/shop-api                                                         │
│                                                                          │
│ What do you want to do?                                                  │
│ ┌──────────────────────────────┐  ┌──────────────────────────────┐       │
│ │ ▷  Contract Validation       │  │ 🛡  Spec Conformance          │       │
│ │ Check that what worked still │  │ Check that an API behaves as │       │
│ │ works. No spec needed.       │  │ its OpenAPI spec says.       │       │
│ │ 8 scenarios                  │  │ 2 specs named by scenarios   │       │
│ │ [ Open Scenarios ]           │  │ [ Check Conformance ]        │       │
│ └──────────────────────────────┘  └──────────────────────────────┘       │
│  Or try a single endpoint:  [ Send a request ]                           │
│                                                                          │
│ ┌ NEEDS ATTENTION  2 ───────────────┐  ┌ CONTENTS ─────────────┐         │
│ │ …                                 │  │ 21 requests …         │         │
│ ├ SPECS ────────────────────────────┤  ├ PROJECT FILE ─────────┤         │
│ ├ LAST RESULTS ─────────────────────┤  ├ ENVIRONMENT ──────────┤         │
└──────────────────────────────────────────────────────────────────────────┘
```

### Empty workspace

```
│ What do you want to do?                                                  │
│ ┌──────────────────────────────┐  ┌──────────────────────────────┐       │
│ │ ▷  Contract Validation       │  │ 🛡  Spec Conformance          │       │
│ │ Check that what worked still │  │ Check that an API behaves as │       │
│ │ works. No spec needed.       │  │ its OpenAPI spec says.       │       │
│ │ No scenarios yet.            │  │ You need its OpenAPI spec    │       │
│ │                              │  │ and a running API.           │       │
│ │ [ Create your first scenario]│  │ [ Check Conformance ]        │       │
│ │   Browse templates           │  │                              │       │
│ └──────────────────────────────┘  └──────────────────────────────┘       │
│  Or try a single endpoint:  [ Send a request ]                           │
│  Have an OpenAPI spec or a collection?  [ Import it as requests ]        │
```

### Narrow window (the smallest is 900 × 600)

```
│ ▦ Workspace  │ side │ What do you want to do?      │
│ 🗀 Requests   │ bar  │ ┌──────────────────────────┐ │
│ …            │      │ │ ▷ Contract Validation    │ │
│              │      │ ├──────────────────────────┤ │
│              │      │ │ 🛡 Spec Conformance       │ │
│              │      │ └──────────────────────────┘ │
```

The two cards stack when they do not fit side by side. At 900 × 600 both buttons should be visible without scrolling.

### What each button does

| Button | Does | Sends anything? |
|---|---|---|
| Open Scenarios | Shows the Scenarios sidebar and its last tab | No |
| Create your first scenario | Does what **New scenario** does today, then opens it | No |
| Browse templates | Opens the existing template gallery | No |
| Check Conformance | Opens the Check Conformance page | No. The user presses Run there |
| Send a request | Shows Requests and opens a new, unsaved request | No. The user presses Send |
| Import it as requests | Opens the existing import choices | No. Importing from a URL downloads the file after the user confirms |

**Honest text:** the Contract Validation card must not promise more than the tests check. Its tooltip says: "Checks what your scenarios assert. Consumer needs that no test covers are not protected."

### Accessibility

Real buttons, reachable with the keyboard in reading order, each with a name that makes sense alone. Colour is not the only difference between the cards. The bar keeps its accessible names, also when collapsed.

## Phasing and acceptance criteria

| Phase | Delivers | Done when |
|---|---|---|
| 1 | Left bar: new order, names by default | The order and names are as drawn. A saved "collapsed" choice is kept. Keyboard use and the highlighted icon work as before |
| 2 | The three actions, filled and empty states | Each button does what the table says and sends nothing. The cards stack in a narrow window. At 900 × 600 both main buttons are visible without scrolling |
| 3 | The new-user test with these changes ([script](../process/new-user-test.md)) | A person who never saw the app gets a task and no explanation. We write down where they stop, and compare with the questions below |

**How we know it helped:** in phase 3, without help, the person (1) starts the right task from the first page, and (2) can say what the Workspace page is for. One person shows problems; it does not prove the page is intuitive.

## Testing

Vitest for the bar order, the saved choice, both states and every button, including that none starts a run or a request. Playwright for the first-open path, the empty workspace and a 900 × 600 window. Check the screenshots by eye, in both themes.

## Documentation impact

User guide (the left bar and Workspace page), screenshots and demo GIF, engineering changelog and backlog. Check the website, the course and Learn cards that describe where things are. The Learn videos are postponed. No What We Check row: no check changes.

## Risks

- **The cards push the status down.** A returning user scrolls more to reach Needs attention. See open decision 3.
- **Less room:** the wider bar takes 116 pixels, which matters most in a small window.
- **Buttons alone may not be enough.** The next page may be where a new user stops. Phase 3 is meant to find this.
- **Habit:** Check Conformance moves for people who know where it is. With no users as of 2026-11-26, this costs little now.

## Open decisions

| # | Question | Recommendation |
|---|---|---|
| 1 | Workspace first in the bar, or after Scenarios? | **First, set apart,** as a home button. The owner suggested after Scenarios; with the page opening at start, the lit icon would then sit in the middle of the bar |
| 2 | Names shown by default? | **Yes** |
| 3 | Once the workspace has runs, keep the cards large? | **Yes at first.** A smaller or dismissible version adds a second state to design and test; decide after phase 3 |
| 4 | "Send a request" smaller than the two purposes? | **Yes** |
| 5 | Use the purpose names on the cards? | **Yes,** with the page each opens on its button. Page names stay |
| 6 | Change the landing page too? | **Not now.** It already offers New, Open and the demo. Revisit if phase 3 shows people stop there |
| 7 | Order against B-188 phase 3 (coverage per environment) | **This first.** It affects every new user's first minutes |

## Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-11-30 | Raised that users get stuck on the Workspace page; asked for thoughts, then this proposal | Owner |
| 2026-11-30 | Accepted with all seven recommendations; start phase 1 | Owner |
| 2026-12-01 | The non-goal “pop-up tips” is changed for one window at start, which can be switched off ([tips at start](2026-12-01-startup-tips.md)). No tips appear during work | Owner |
| 2026-11-30 | Start phase 2, and with it say in the empty Contracts sidebar that scenarios without a spec do not appear there | Owner |
