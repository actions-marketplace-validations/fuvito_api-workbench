# Tips at start

**Status:** Done (accepted 2026-12-01; phases 1 and 2 released in 0.22.0; the owner has not yet reviewed the wording)

## Summary

When the app starts, show short highlights of what it can do, each with a part of a screenshot: what Contract Validation and Spec Conformance are, and how to do things in the desktop app and with `clrsig`. A checkbox stops them appearing at start, and **Help → Tips** shows them at any time.

## Goals / non-goals

- **Goal:** a new user learns what the app is for and finds a few capabilities, in a minute.
- **Goal:** one click to close, one checkbox to stop it at start, always reachable from Help.
- **Goal:** every tip is true, including its picture and command, and a test notices when it stops being true where that can be tested.
- **Non-goal:** a tour that points at parts of the live window, a wizard, or tips popping up during work.
- **Non-goal:** running anything from a tip, or lessons (that is the separate idea of public lessons, see [local test projects](2026-12-01-local-test-projects.md)).
- **Non-goal:** loading tips from the internet, or counting what a user reads.

## Requirement review

- **Conflicts with an accepted decision.** [First steps](2026-11-30-first-steps.md) (B-190) lists “a tour, a wizard, pop-up tips or a new landing page” as a non-goal. This proposal would change that for tips only; the owner decides.
- **Affects the new-user test.** The test asks whether the first page and the Workspace page are clear **without help**. Tips at start explain the answers (task A and questions 2 and 3). Run the test first, or run it with tips closed unread and say so.
- **Consistent** with `CLAUDE.md` §1 if both purposes get equal room, no tip says a spec is needed for Contract Validation, and the limits are said honestly.
- **Size:** frontend only; no new dependency, no file format change, no core change. The work is mostly the content and keeping it true.
- **Larger than it looks:** a window at start covers the app in every browser test and screenshot test, so the test double must start with tips off. Pictures go stale with every interface change.
- **Smaller alternative:** one “Tip” card on the first screen, with **Next** and **All tips**. It blocks nothing and needs no checkbox. Fewer people would read it.

## Design

### Window

Opens over the first screen when the app starts, unless switched off.

```
┌ Tips                                                    3 of 10   ✕ ┐
│  Contract Validation needs no spec                                  │
│  Say in a scenario what your code depends on, then run it again      │
│  against the new version.                                           │
│  ┌───────────────────────────────────────────────┐                  │
│  │  (part of a screenshot)                       │                  │
│  └───────────────────────────────────────────────┘                  │
│  In a terminal:  clrsig run scenarios/ --env environments/after.yaml│
│                                                            [Copy]   │
│  ☐ Don't show tips when the app starts      [‹ Previous] [Next ›]   │
│                                                    [ Close ]        │
└─────────────────────────────────────────────────────────────────────┘
```

- **Order:** the first time, the tip “Two things Clear Signal checks” comes first; the others follow in random order. Later starts shuffle all of them. Each is shown once per round.
- **Reading:** arrow keys, Escape closes, no timer. Light and dark. Everything fits at 900 × 600.
- **Checkbox:** off at first. It is remembered when ticked, also if the window is closed with Escape.
- **Help → Tips** opens the same window any time, with the checkbox showing the current choice, so tips can be switched on again. It is in the menu with and without a workspace.

### First set of tips

| # | Tip | Desktop picture | `clrsig` |
|---|---|---|---|
| 1 | Two things Clear Signal checks: **Contract Validation** (does what worked still work? no spec needed; you use or serve the API) and **Spec Conformance** (does it behave as its spec says?) | the two cards on the Workspace page | — |
| 2 | Contract Validation: scenarios check what you depend on. Only what they assert is checked | a scenario result with a failed assertion | `run` |
| 3 | Spec Conformance: every failure says what, where, why and how to fix | Check Conformance results | `conform` |
| 4 | Check an API without changing its data: read requests first | Check Conformance, the write choice | `conform --read-only` |
| 5 | Chain steps: take a value from one answer and use it in the next | the scenario editor | `run` |
| 6 | One file for each release or system: environments | the environment choice in the status bar | `run --env` |
| 7 | See what your runs never tried | Contracts | `coverage quality` |
| 8 | Before you release a changed spec: what breaks, and which scenarios | — | `diff`, `impact` |
| 9 | Get the command for your terminal or pipeline | CLI Command Builder | the built command |
| 10 | Try it without your own API: Help → Dev Servers | the menu | — |

Each tip: a title, at most two sentences, at most one picture and one command. Final wording is written in phase 1 and reviewed by the owner.

### Pictures

Cut out of the app by the screenshot tests (a part of the page, not a hand-edited image), so a rerun refreshes them. Two files each, light and dark, in `apps/desktop/frontend/public/tips/` and built into the app, so they work offline. They show the test double's sample data. Budget: 1 MB in total; report the real size.

### CLI examples

Commands only, with **Copy**; no invented output. A test checks every command and flag in the tips against the command catalog or the real command tree. Output shown in a tip, if ever added, must be captured from a real run.

### Where the choice is kept

In the app's local storage (`ui.tipsAtStart`), like the left bar's choice. No project or settings file changes. If it cannot be read, tips show.

## Phasing and acceptance criteria

| Phase | Delivers | Done when |
|---|---|---|
| 1 | Window, Help → Tips, checkbox, tips 1 to 10 as text and commands | Opens at start until switched off; reachable and switchable from Help; commands pass their test |
| 2 | Pictures from the screenshot tests | Both themes, checked by eye at 900 × 600; size reported |

## Testing

Vitest: shows at start or not by the saved choice, including unreadable storage; the first-time order; every tip once per round; checkbox; Escape; Help entry with and without a workspace; the command check. Playwright: first start, switched off, reopened from Help, 900 × 600. Other browser and screenshot tests start with tips off.

## Documentation impact

User guide (Tips, and how to switch them on again), engineering changelog, backlog, release notes. The B-190 proposal gets a note that this changes one non-goal. Screenshot step in the release process: tip pictures are refreshed too.

## Risks

- **People close it without reading.** Keep it short; it must never be in the way twice if switched off.
- **Stale pictures or text** teach something false. The command test and regenerated pictures cover part; wording needs a look at each release.
- **Random order** can put a detail before the idea it builds on. Each tip must stand alone.
- It adds a step before the first useful action.

## Open decisions

| # | Question | Recommendation |
|---|---|---|
| 1 | Change B-190's “no pop-up tips”? | **Yes, for this one window at start.** No tips during work |
| 2 | Window at start, or the card on the first screen? | **Window,** as asked |
| 3 | The two-purposes tip first the first time, then random? | **Yes.** It is what the rest builds on |
| 4 | Build before or after the new-user test? | **After.** Or before, if tips are part of what you want to test; then the tester sees them and the questions about the two purposes no longer measure the interface alone |
| 5 | Pictures in the first version? | **Yes, but as phase 2,** so wording is agreed before pictures are cut |

## Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-01 | Asked for tips at start: highlights in random order with partial screenshots, capabilities and the two purposes, desktop and CLI examples, a checkbox to stop them, and access from Help | Owner |
| 2026-12-01 | Accepted the recommendations, but build **before** the new-user test (decision 4) | Owner |
| 2026-12-01 | Both phases built together, as the request included pictures. The commands are in `lib/tips.json`; `apps/cli/tips_test.go` parses each with the real command tree. Pictures: 9 tips, 18 files, about 200 KB | Claude, building |
| 2026-12-02 | Not on the landing page: show the tips **when a workspace opens**, once per run (owner). The checkbox now says "Don’t show tips when a workspace opens" | Owner |
