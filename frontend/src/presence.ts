/** Online friends first, then by name. */
export const byPresence = <T extends { username: string; online: boolean }>(friends: T[]) =>
  [...friends].sort((a, b) => Number(b.online) - Number(a.online) || a.username.localeCompare(b.username))

/** Friend requests and game invitations still waiting for an answer. */
export const waitingCount = (me: { requests: unknown[]; invites: unknown[] }) => me.requests.length + me.invites.length
