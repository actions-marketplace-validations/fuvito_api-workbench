import type { Page } from '@playwright/test'

// What the app's service answers for clrsig/fixtures/refused-spec-two-faults.yaml of the sandbox.
const REPORT = {
  "source": "refused-spec-two-faults.yaml",
  "loads": false,
  "errors": 2,
  "warnings": 0,
  "possible": 2,
  "groups": [
    {
      "check": "CS-SPEC-006",
      "title": "Document that breaks the OpenAPI rules",
      "severity": "error",
      "why": "The document breaks the OpenAPI rules, so it is not loaded and nothing can be checked against it.",
      "fix": "Correct what the message says, at the place it names.",
      "total": 2,
      "items": [
        {
          "what": "invalid paths: invalid path /a: invalid operation GET: a short description of the response is required",
          "fix": "Correct what the message says, at the place it names.",
          "line": 7
        },
        {
          "what": "invalid paths: operations \"GET /a\" and \"GET /b\" have the same operation id \"same\"",
          "fix": "Correct what the message says, at the place it names.",
          "line": 7
        }
      ]
    },
    {
      "check": "CS-SPEC-008",
      "title": "Success response without a schema",
      "severity": "possible",
      "why": "This may be intended, for a response without a body. If there is one, nothing in it is checked.",
      "fix": "If the response has a body, declare its schema.",
      "total": 2,
      "items": [
        {
          "what": "GET /a response 200 declares no schema.",
          "fix": "If the response has a body, declare its schema.",
          "line": 7
        },
        {
          "what": "GET /b response 200 declares no schema.",
          "fix": "If the response has a body, declare its schema.",
          "line": 11
        }
      ]
    }
  ]
}

/** Opens the Spec Report page with a report on it, for the pictures in the documents. */
export async function showSpecReport(page: Page) {
  await page.evaluate(data => {
    const go = (window as unknown as { go: { main: { ConformanceService: Record<string, unknown> } } }).go
    go.main.ConformanceService['SpecReport'] = () => Promise.resolve(data)
  }, REPORT)
  await page.getByRole('navigation', { name: 'Activity' }).getByRole('button', { name: 'Spec Report' }).click()
  const report = page.getByTestId('spec-report-page')
  await report.getByLabel('Or any spec, by address or file').fill('/work/fixtures/refused-spec-two-faults.yaml')
  await report.getByRole('button', { name: 'Show report' }).click()
  await report.getByText('Success response without a schema').click()
}
