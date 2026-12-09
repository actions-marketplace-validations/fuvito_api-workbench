# New-user test (first step of B-034)

**Goal:** find where a developer who has never seen Clear Signal stops. Five people, each alone, 30 to 45 minutes.

## Who

Developers who work on an HTTP API that has an OpenAPI spec, and are not involved in this project. Note their operating system. At least two on Windows: the program is signed, but a new certificate has little reputation, so SmartScreen may still warn (note what the person does).

## Before

- Use the current release from https://clrsig.com. Do not install it for them.
- Ask them to use their own spec and a **test** server if they can; otherwise the Demo Server. `conform` sends writes unless it is read-only: say so before task 2.
- Do not record secrets, spec contents or screen images of private APIs without their agreement.

## Tasks, in this order

Read each aloud, then say nothing. Ask them to think aloud.

1. "Install it, starting at the website."
2. "Find out whether your API matches its spec."
3. "Pick one failure, and tell me what is wrong and what you would change." (With no failure, use the Conformance Server.)
4. "Make this check run in your CI." (Stop after they have a command or workflow they believe in.)

Do not help. If they are stuck for five minutes, note it, give the smallest hint, and mark the task as **helped**.

## Record, per person

| Field | Value |
|---|---|
| Date, version, operating system | |
| Their own spec, or the demo | |
| Minutes to the first result they understood | |
| Each task: done / helped / gave up | |
| Where they stopped, in their words | |
| Exact error messages seen | |
| Warnings from the operating system when installing | |
| Did they open the app, the command line, or both | |

## Afterwards

- Ask: "What would you use this for?" and "What do you use today?". Do not ask whether they like it.
- A week later, note whether they ran it again **without being asked**.
- Put each problem two or more people hit into the backlog. After five people, compare the minutes to a first result and decide what to fix before more promotion.
