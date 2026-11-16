/**
 * The mark used for a missing or not-applicable value.
 *
 * App screens render missing data as a grey dash rather than a zero, so a
 * blank cell is never read as a real figure. Every place that renders a
 * possibly-absent value uses this constant so the mark stays consistent.
 */
/* taste-skill-ignore: this is the house rule for a missing value, not a prose dash. */
export const MISSING_VALUE = '—';
