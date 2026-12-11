/** Standard values: what each piece is worth to the side that takes it.
 * "m" is a checkers piece (men and kings are not told apart when taken). */
export const VALUE: Record<string, number> = { q: 9, r: 5, b: 3, n: 3, p: 1, m: 1 }

/** Pieces a side has taken: piece letter -> how many. */
export type Captured = Record<string, number>

export const points = (c: Captured) => Object.entries(c).reduce((sum, [k, n]) => sum + n * (VALUE[k] ?? 1), 0)
