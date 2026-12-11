export type GameType = 'chess' | 'checkers'
export type Color = 'white' | 'black'
export type Status = 'ongoing' | 'white_won' | 'black_won' | 'draw'

export interface Player {
  name: string
  color: Color
  isAI: boolean
}

export interface MoveRecord {
  move: string
  by: Color
  score?: number
  at: string
}

export interface Game {
  id: string
  type: GameType
  players: Player[]
  moves: MoveRecord[]
  position: string
  turn: Color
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

export const api = {
  createGame: (type: GameType, humanColor: Color, elo: number) =>
    request<Game>('/games', { method: 'POST', body: JSON.stringify({ type, humanColor, elo }) }),
  getGame: (id: string) => request<Game>(`/games/${id}`),
  legalMoves: (id: string) => request<{ moves: string[] }>(`/games/${id}/legal-moves`),
  move: (id: string, move: string) =>
    request<Game>(`/games/${id}/moves`, { method: 'POST', body: JSON.stringify({ move }) }),
}

/** Opens the game's WebSocket, calls onUpdate with every new state and
 * reconnects after a drop. Returns a function that closes it for good. */
export function watchGame(id: string, onUpdate: (g: Game) => void, onThinking: (c: CandidateUpdate) => void): () => void {
  const proto = location.protocol === 'https:' ? 'wss' : 'ws'
  let ws: WebSocket
  let stopped = false
  let retry: ReturnType<typeof setTimeout>
  const connect = () => {
    ws = new WebSocket(`${proto}://${location.host}/api/games/${id}/ws`)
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
