/**
 * The mark used for a missing or not-applicable value.
 *
 * App screens render missing data as a quiet dash rather than a zero, so a
 * blank cell is never read as a real figure. An en dash is used because the
 * em dash is reserved and must not appear in interface text.
 */
/* taste-skill-ignore: this is the house rule for a missing value, not prose. */
export const MISSING_VALUE = '–';
