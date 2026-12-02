# New-user test: first steps (B-190 phase 3)

Can a person who never saw the app find where to start, with no explanation? About 30 minutes with one person. [Proposal](../enhancements/2026-11-30-first-steps.md).

**We know it helped if, without help, the person (1) starts the right task from the first page, and (2) can say what the Workspace page is for.** One person shows problems; it does not prove the app is intuitive.

**Who:** someone who works with APIs and has not seen Clear Signal, its website, videos or screenshots.

## Prepare (before they arrive)

- [ ] Build the current `main`: `wails build` in `apps/desktop/wails`, then run `build/bin/clrsig.exe`. Releases up to 0.21.0 do **not** have these changes; 0.22.0 and later do.
- [ ] Use a computer or user account that never ran the app, so the left bar, theme, tips and recent workspaces start fresh. If you cannot, write that down, check that the left bar shows names, and check that the **Tips** window appears when the workspace opens (**Help → Tips…**: the box must be clear).
- [ ] Make an empty folder for task A.
- [ ] Try all three tasks yourself once, and compare with the answer key. Then close the app, and remove your traces if you used the same account (or write down what stayed).

## Rules for you

- Do not explain, point or confirm. If asked: “What would you try?”
- Ask them to think aloud. Write down what they say and click, not what you think they meant.
- **Stuck:** after 2 minutes with no progress, give one hint, write it down, and mark the task “with help”. After 2 more minutes, stop the task.
- Do not defend the design, during or after.

**Read to them:** “We are testing the app, not you. If something is unclear, that is the app's fault, and it is what we want to find. Please say what you are thinking as you go. I will not be able to help. You can stop at any time.” Ask before recording anything.

## The tips window

A new user sees **Tips** when the first workspace opens (not on the landing page), starting with the two purposes. Say nothing about it. Write down: closed at once, or read (which tips, how long), whether the box was ticked, and whether they opened it again. It explains what some questions ask, so an answer after reading a tip does not show that the screens explain it by themselves.

## Tasks

Read each task aloud and give it in writing. Do not use other words from the app. Order: A, B, C. Later tasks benefit from what was learned earlier, so A tells us the most.

### A. First start

*Start:* the app's first screen.

> “You want to start checking that an API keeps working. You have no documentation file for it. Use this empty folder, and get to the point where you could write your first check. Tell me when you think you are there.”

*Done when:* a new scenario exists (named, or made from a template).

### B. Will the new version break us?

*Start:* choose **Help → Dev Servers → Start Contract Validation Server** yourself, and hand over with the **Workspace** page showing.

> “Your product reads customers and orders from a shop's API, and signs in to it. The shop will soon release a new version. The current version is called ‘before’ and the new one ‘after’. Checks have already been written. Will the new version break your product? What breaks?”

*Done when:* they ran the checks against the new version and named what fails.

### C. Does it match its description?

*Start:* stop the Contract Validation Server, choose **Help → Dev Servers → Start Conformance Server**, and hand over with the **Workspace** page showing.

> “This API comes with an OpenAPI file that describes how it should behave. Does it really behave that way? If not, where does it differ?”

*Done when:* they ran a check against the file and named at least one difference.

## After the tasks

Ask in this order, and do not show the app again until question 1 is answered.

1. “One screen showed up each time a project opened. What do you think it is for?”
2. “What would you use this app for?”
3. “You saw ‘Contract Validation’ and ‘Spec Conformance’. What is the difference, in your words? Does either need an OpenAPI file?”
4. “Where were you unsure what to do next?”
5. Only if they opened **Contracts**: “What did you expect to find there?”

## Notes sheet

Do not write the person's name or anything that identifies them or their employer. Copy this part to `docs/reports/new-user-test-YYYY-MM-DD.md`; the repository is public.

**Date:** ______  **Build (commit):** ______  **Role, in general words:** ______  **Fresh account:** yes / no

**Tips window:** closed at once / read: which, how long ______  **Box ticked:** yes / no  **Opened again:** yes / no

| Task | First thing clicked | Used a Workspace page button? Which? | Where they stopped or went wrong (their words) | Hint given | Result: alone / with help / not done | Minutes |
|---|---|---|---|---|---|---|
| A | | | | | | |
| B | | | | | | |
| C | | | | | | |

| Watch for | Seen? What happened |
|---|---|
| A: finds the way from the first screen to a workspace | |
| A: looks for a spec although told there is none | |
| B: finds where to switch from “before” to “after” | |
| B: runs one scenario, or finds **Run all scenarios** | |
| B: reads why a step failed | |
| B: opens **Contracts** and expects results there | |
| C: picks Check Conformance and not Contracts | |
| Any: closes or loses the Workspace page, and tries to get back | |
| Any: a button did something they did not expect | |

**Answers to questions 1 to 5:**

| Criterion | Met? | Evidence |
|---|---|---|
| 1. Starts the right task from the first page (A, B and C, without help) | yes / no, per task | |
| 2. Can say what the Workspace page is for (“where I see how the project stands and start a task”, in any words) | yes / partly / no | |

For each “yes”, say whether the person had read a tip about it.

**Top three problems,** each as what happened, where, and why we think so (mark a guess as a guess):

1.
2.
3.

## Answer key (do not show)

**B.** With `before`, no step fails. With `after`, these fail:

| Step | What changed |
|---|---|
| Read a customer | `email` is now `emailAddress` |
| Read an order | `total` is text and the status is in capitals |
| Sign in, Read the account | The token has another name, so the second request is not sent |
| Creating an order answers 201 | Answers 200 |
| A missing customer has an "error" field | The field is now `message` |

The task says what the person's product *uses*, so the first three rows answer it. The last two are in the folder of promises to consumers; naming them too is fine. Passing checks show only that what is tested still holds, not that nothing else changed. Note whether the person claims more than that.

**C.** With the page's default (reads only), 2 operations pass and 6 fail: `GET /products/{id}` (`price` is text), `GET /categories` (`name` missing), `GET /orders` (`id` is text), `GET /widgets` (wrong content type), `GET /inventory` (`X-Total-Count` header missing), `GET /status` (undeclared 503).

## After the session

Write the report the same day. Add each confirmed problem to the [backlog](../planning/backlog.md); a new kind of failure or gap also gets a row in What We Check. Decide then whether the cards stay large once a workspace has runs (open decision 3 in the proposal) and whether the landing page should change (decision 6). Do not redesign from one person's preference; do fix what stopped them.
