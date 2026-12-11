import { useState } from 'react'
import { api, type Color, type GameType } from './api'
import { GameView } from './GameView'
import { Piece } from './Piece'
import { Shell } from './Shell'

// 800 to 1320 is Stockfish's weakest setting plus random slips; above that it is
// Stockfish's own UCI_Elo scale, whose top (3190) is full strength.
const MIN_ELO = 800
const MAX_ELO = 3190
const rungs: [number, string][] = [
  [1000, 'still learning how the pieces move'],
  [1450, 'just learning the moves'],
  [1700, 'a friendly club regular'],
  [2000, 'a tournament regular'],
  [2300, 'an expert'],
  [2700, 'a master'],
  [MAX_ELO, 'a grandmaster'],
]
const describe = (elo: number) => (elo >= MAX_ELO ? 'full strength, no mercy' : rungs.find(([top]) => elo < top)![1])

export default function App() {
  const [gameId, setGameId] = useState<string | null>(() => new URLSearchParams(location.search).get('game'))
  const [type, setType] = useState<GameType>('chess')
  const [color, setColor] = useState<Color>('white')
  const [elo, setElo] = useState(1800)
  const [error, setError] = useState<string | null>(null)

  const open = (id: string | null) => {
    setGameId(id)
    history.replaceState(null, '', id ? `?game=${id}` : location.pathname)
  }

  if (gameId) return <GameView id={gameId} onExit={() => open(null)} />

  return (
    <Shell>
      <main className="lobby">
        <div className="intro">
          <h1>Pull up a chair.</h1>
          <p>Take a game down from the shelf. While it is your turn, the four strongest moves you could play are laid out beside the board, each one scored.</p>
        </div>
        <form
          onSubmit={async (e) => {
            e.preventDefault()
            try {
              open((await api.createGame(type, color, type === 'chess' && elo < MAX_ELO ? elo : 0)).id)
            } catch (err) {
              setError((err as Error).message)
            }
          }}
        >
          <fieldset>
            <legend className="caps">The shelf</legend>
            <div className="shelf-row">
              <label className="box">
                <input type="radio" name="game" checked={type === 'chess'} onChange={() => setType('chess')} />
                <span className="cover">
                  <span className="art"><Piece piece="wN" size={92} /></span>
                  <b>Chess</b>
                  <i>against Stockfish</i>
                </span>
              </label>
              <label className="box">
                <input type="radio" name="game" checked={type === 'checkers'} onChange={() => setType('checkers')} />
                <span className="cover">
                  <span className="art" aria-hidden="true"><span className="disc b" /><span className="disc w" /></span>
                  <b>Checkers</b>
                  <i>Go minimax</i>
                </span>
              </label>
              <div className="box soon">
                <span className="cover"><span className="art" /><b>More games soon</b></span>
              </div>
            </div>
            <div className="plank" aria-hidden="true" />
          </fieldset>
          <div className="row">
          <fieldset>
            <legend className="caps">You play</legend>
            <div className="sides">
              <label className="side">
                <input type="radio" name="color" checked={color === 'white'} onChange={() => setColor('white')} />
                <span className="puck"><Piece piece="wK" size={46} /></span>
                <span className="n">{type === 'chess' ? 'White, moves first' : 'White'}</span>
              </label>
              <label className="side">
                <input type="radio" name="color" checked={color === 'black'} onChange={() => setColor('black')} />
                <span className="puck"><Piece piece="bK" size={46} /></span>
                <span className="n">{type === 'checkers' ? 'Black, moves first' : 'Black'}</span>
              </label>
            </div>
          </fieldset>
          {type === 'chess' && (
            <fieldset className="dial">
              <legend className="caps">Your opponent</legend>
              <p className="reading">
                <output htmlFor="elo">{elo >= MAX_ELO ? 'Full' : elo}</output>
                <span>{describe(elo)}</span>
              </p>
              <input
                id="elo"
                type="range"
                min={MIN_ELO}
                max={MAX_ELO}
                step={10}
                value={elo}
                onChange={(e) => setElo(+e.target.value)}
                aria-label="Opponent strength, Elo"
                aria-valuetext={elo >= MAX_ELO ? 'full strength' : `${elo} Elo, ${describe(elo)}`}
              />
              <p className="ends" aria-hidden="true"><span>{MIN_ELO}</span><span>Stockfish’s scale from 1320</span><span>{MAX_ELO}</span></p>
            </fieldset>
          )}
          <button className="deal" type="submit">Deal me in</button>
          </div>
          {error && <p className="error" role="alert">{error}</p>}
        </form>
      </main>
    </Shell>
  )
}
