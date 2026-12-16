/** Online friends first, then by name. */
export const byPresence = <T extends { username: string; online: boolean }>(friends: T[]) =>
  [...friends].sort((a, b) => Number(b.online) - Number(a.online) || a.username.localeCompare(b.username))

/** Friend requests and game invitations still waiting for an answer. */
export const waitingCount = (me: { requests: unknown[]; invites: unknown[] }) => me.requests.length + me.invites.length

/**
 * Pressing Invite on a friend in the lobby. A one-seat game holds one pick (a new pick replaces it); others hold `limit`.
 * Adding a pick switches the lobby to "With friends"; taking one back leaves the mode alone.
 */
export function pickFriend<M extends string>(picked: string[], id: string, limit: number, mode: M): { picked: string[]; mode: M | 'friends' } {
  if (picked.includes(id)) return { picked: picked.filter((x) => x !== id), mode }
  return { picked: limit === 1 ? [id] : [...picked, id].slice(0, limit), mode: 'friends' }
}
