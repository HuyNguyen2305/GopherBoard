export type GameType = 'chess' | 'checkers' | 'parcheesi' | 'dominoes' | 'connect4' | 'estates'
export type Color = 'white' | 'black'
/** Anyone who can sit at a table: chess and checkers use white/black, Parcheesi four colours. */
export type Seat = Color | 'red' | 'blue' | 'yellow' | 'green'
export type Status = 'ongoing' | 'draw' | `${Seat}_won`

export interface Player {
  name: string
  color: Seat
  isAI: boolean
  userId?: string // the account sitting here
  open?: boolean // a chair kept for an invited friend who has not answered yet
  declined?: boolean // the invited friend said no
}

export interface MoveRecord {
  move: string
  by: Seat
  score?: number
  at: string
}

export interface Game {
  id: string
  type: GameType
  players: Player[]
  moves: MoveRecord[]
  position: string
  turn: Seat
  status: Status
  elo?: number // the AI's strength; absent means full strength
  thinking: boolean
  createdAt: string
  updatedAt: string
}

/** One reply the AI has scored while it thinks (streamed over the WebSocket). */
export interface Candidate {
  move: string
  score: number // centipawns from the AI's view
}
export interface CandidateUpdate {
  position: string // the position the AI is thinking about
  total: number // how many replies it will score
  candidates: Candidate[]
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`/api${path}`, {
    headers: { 'Content-Type': 'application/json' },
    ...init,
  })
  // A proxy error (backend down) returns HTML, so parsing can fail.
  const body = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(body.error ?? res.statusText)
  return body as T
}

/** The seat this browser holds in a game: its colour and the secret that proves it. */
export interface MySeat {
  color: Seat
  token: string
}
const seatKey = (id: string) => `gb:seat:${id}`
export const getSeat = (id: string): MySeat | null => {
  try {
    return JSON.parse(localStorage.getItem(seatKey(id)) ?? 'null')
  } catch {
    return null
  }
}
const seatHeaders = (id: string) => ({ 'Content-Type': 'application/json', 'X-Player-Token': getSeat(id)?.token ?? '' })
const saveSeat = (id: string, g: Seated) => localStorage.setItem(seatKey(id), JSON.stringify({ color: g.you, token: g.token }))

/** What creating or joining returns: the game plus the seat the caller now holds. */
export type Seated = Game & { token: string; you: Seat }

export const api = {
  createGame: async (type: GameType, humanColor: Seat, elo: number, opponents = 0, invite: string[] = []) => {
    const g = await request<Seated>('/games', { method: 'POST', body: JSON.stringify({ type, humanColor, elo, opponents, invite }) })
    saveSeat(g.id, g)
    return g
  },
  // The token lets the server show this browser its own hand (dominoes); without it every hand is hidden.
  getGame: (id: string) => request<Game>(`/games/${id}`, { headers: seatHeaders(id) }),
  legalMoves: (id: string) => request<{ moves: string[] }>(`/games/${id}/legal-moves`, { headers: seatHeaders(id) }),
  move: (id: string, move: string) =>
    request<Game>(`/games/${id}/moves`, {
      method: 'POST',
      headers: seatHeaders(id),
      body: JSON.stringify({ move }),
    }),
}

/** Opens the game's WebSocket, calls onUpdate with every new state and
 * reconnects after a drop. Returns a function that closes it for good. */
export function watchGame(id: string, onUpdate: (g: Game) => void, onThinking: (c: CandidateUpdate) => void): () => void {
  const proto = location.protocol === 'https:' ? 'wss' : 'ws'
  let ws: WebSocket
  let stopped = false
  let retry: ReturnType<typeof setTimeout>
  const connect = () => {
    ws = new WebSocket(`${proto}://${location.host}/api/games/${id}/ws?token=${encodeURIComponent(getSeat(id)?.token ?? '')}`)
    ws.onmessage = (e) => {
      const msg = JSON.parse(e.data)
      if ('candidates' in msg) onThinking(msg as CandidateUpdate)
      else onUpdate(msg as Game)
    }
    ws.onclose = () => {
      if (!stopped) retry = setTimeout(connect, 1000)
    }
  }
  connect()
  return () => {
    stopped = true
    clearTimeout(retry)
    ws.close()
  }
}

// ---- accounts, friends, invitations, matchmaking ----

export interface Person {
  id: string
  username: string
  online: boolean
}
export interface Invite {
  gameId: string
  type: GameType
  fromId: string
  fromName: string
}
export interface Me {
  id: string
  username: string
  friends: Person[]
  requests: Person[]
  invites: Invite[]
}
export type SocialEvent = { type: 'changed' } | { type: 'nomatch' } | { type: 'match'; gameId: string }

const post = (path: string, body?: unknown) =>
  request<void>(path, { method: 'POST', body: body === undefined ? undefined : JSON.stringify(body) })

export const social = {
  me: () => request<Me>('/me'),
  register: (username: string, password: string) => request<Me>('/auth/register', { method: 'POST', body: JSON.stringify({ username, password }) }),
  login: (username: string, password: string) => request<Me>('/auth/login', { method: 'POST', body: JSON.stringify({ username, password }) }),
  logout: () => post('/auth/logout'),
  requestFriend: (username: string) => post('/friends/request', { username }),
  respondFriend: (userId: string, accept: boolean) => post('/friends/respond', { userId, accept }),
  unfriend: (id: string) => request<void>(`/friends/${id}`, { method: 'DELETE' }),
  respondInvite: (gameId: string, accept: boolean) => request<Game | undefined>(`/invites/${gameId}/respond`, { method: 'POST', body: JSON.stringify({ accept }) }),
  joinQueue: (game: GameType) => post('/queue', { game }),
  leaveQueue: () => request<void>('/queue', { method: 'DELETE' }),
}

/** Opens the signed-in user's event stream; reconnects after a drop. Returns a function that closes it. */
export function watchMe(onEvent: (e: SocialEvent) => void, onOpen: () => void): () => void {
  const proto = location.protocol === 'https:' ? 'wss' : 'ws'
  let ws: WebSocket
  let stopped = false
  let retry: ReturnType<typeof setTimeout>
  const connect = () => {
    ws = new WebSocket(`${proto}://${location.host}/api/me/ws`)
    ws.onopen = onOpen
    ws.onmessage = (e) => onEvent(JSON.parse(e.data))
    ws.onclose = () => {
      if (!stopped) retry = setTimeout(connect, 1500)
    }
  }
  connect()
  return () => {
    stopped = true
    clearTimeout(retry)
    ws.close()
  }
}
