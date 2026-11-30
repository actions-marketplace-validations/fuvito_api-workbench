// Why a step was not run, as the core says it: a step is also skipped when it is disabled or the run
// started later, so the app must not guess.
export function skippedText(reason?: string): string {
  return reason ? `Skipped: ${reason}.` : 'Skipped.'
}
