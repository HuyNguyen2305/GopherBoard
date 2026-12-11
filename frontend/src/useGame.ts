import { useCallback, useEffect, useState } from 'react'
import { api, watchGame, type CandidateUpdate, type Game } from './api'

/** Keeps a game in sync with the server over WebSocket. */
export function useGame(id: string) {
  const [game, setGame] = useState<Game | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [thinking, setThinking] = useState<CandidateUpdate | null>(null)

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

  const human = game?.players.find((p) => !p.isAI)
  const myTurn = !!game && game.status === 'ongoing' && game.turn === human?.color
  return { game, error, thinking, play, humanColor: human?.color ?? 'white', myTurn }
}
