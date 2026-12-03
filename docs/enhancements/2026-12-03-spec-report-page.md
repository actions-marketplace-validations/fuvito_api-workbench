# A place of its own for the Spec report

**Status:** In progress: accepted and built 2026-12-03, not released · Backlog: B-224 · Follows [Spec report](2026-12-03-spec-report.md)

## 1. Summary

The Spec report is reached by two small underlined links under the spec list on Check Conformance. The owner could not find the one for another file or address. It is also about the document alone, while that page is about calling a running API. Give it a page of its own, with an icon in the left bar.

## 2. Goals / non-goals

**Goals:** found without being told where; any spec (workspace, file, address) chosen in one place; the findings readable on a full page; download as today.

**Non-goals:** new checks; changes to `clrsig`; raising the 4 MB limit of the spec lists (B-223); keeping a history of reports.

## 3. Requirement review

- **Fits** the architecture: the page shows what `ConformanceService.SpecReport` already returns. No core, format or dependency change.
- **Consistency:** a new left-bar icon must also be in **Settings → Left bar** (B-208), the View menu if rail pages are listed there, and `railIcons`.
- **Cost:** one more icon in the left bar.
- **Smaller alternative:** a bordered **Spec report** block on Check Conformance with the address field in it. Less work, but the report stays on a page about running checks.

## 4. Design

- **Left bar:** **Spec Report**, below Check Conformance. One tab (like Check Conformance).
- **Top of the page:** a choice of workspace spec, a field for an address or file, **Browse…**, **Show report**. Works without a workspace.
- **Below:** the verdict and counts, the groups as in today's window, **Download HTML**, **Download Markdown**.
- **Check Conformance** keeps one link, **Spec report**, which opens the page with its chosen spec already reported. The second link goes.
- **A scenario that could not start** opens the page for the scenario's spec.
- **The window** (`SpecReportDialog`) is replaced by the page, so there is one place.
- **Security:** unchanged. A file is read only from the workspace or after being chosen in the file dialog; an address is fetched only on request.

## 5. Phasing and acceptance criteria

One phase. Done when: the icon opens the page; a workspace spec, a picked file and an address each give a report; both old entry points lead there; the icon can be hidden in Settings; no window is left.

## 6. Testing

Component tests for the page and both entry points, the left-bar and Settings tests, a browser test, and a screenshot for the documents.

## 7. Documentation impact

User guide, engineering changelog, release notes, screenshots; Course 2 chapter 2 step 5 and the website afterwards.

## 8. Risks

The left bar grows. Users of 0.28.3 and 0.28.4 find the window gone.

## 9. Open decisions

| Question | Recommendation |
|---|---|
| Own page, a block on Check Conformance, or a second tab inside it? | Own page |

## 10. Decision log

| Date | Decision | Who |
|---|---|---|
| 2026-12-03 | Give the Spec report a dedicated place (B-224), and finish it first | Owner |
| 2026-12-03 | A page of its own, not a block or a tab on Check Conformance | Owner |
