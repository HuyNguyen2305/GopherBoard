import { useCallback, useEffect, useState } from 'react'
import { useMe } from './meContext'
import { api, getSeat, watchGame, type CandidateUpdate, type Game, type MySeat } from './api'

/** Keeps a game in sync with the server over WebSocket. */
export function useGame(id: string) {
  const [game, setGame] = useState<Game | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [thinking, setThinking] = useState<CandidateUpdate | null>(null)
  const { me } = useMe()

  useEffect(() => {
    // Only accept newer states: an HTTP reply and a socket push can race.
    const accept = (g: Game) => setGame((prev) => (prev && prev.moves.length > g.moves.length ? prev : g))
    const stop = watchGame(id, accept, setThinking)
    // A game that can't be loaded (deleted, server restarted) will never
    // connect, so stop the socket from retrying forever.
    api.getGame(id).then(accept, (e: Error) => {
      setError(e.message)
      stop()
    })
    return stop
  }, [id])

  const play = useCallback(
    async (move: string) => {
      setError(null)
      try {
        const g = await api.move(id, move)
        setGame((prev) => (prev && prev.moves.length > g.moves.length ? prev : g))
      } catch (e) {
        setError((e as Error).message)
      }
    },
    [id],
  )

  // Your seat is the one this browser joined with; a visitor with none is only watching,
  // and sees the board from the first person's side.
  const stored = getSeat(id)
  const mine = game?.players.find((p) => p.userId && p.userId === me?.id)
  const seat: MySeat | null = mine ? { color: mine.color, token: stored?.token ?? '' } : stored
  const watcher = game?.players.find((p) => !p.isAI)
  const humanColor = seat?.color ?? watcher?.color ?? 'white'
  const waiting = !!game?.players.some((p) => p.open || p.declined)
  const myTurn = !!game && !!seat && !waiting && game.status === 'ongoing' && game.turn === seat.color
  return { game, error, thinking, play, humanColor, myTurn, seat, waiting }
}
