import { useEffect, useState } from 'react'
import { api, social, type GameType, type Seat } from './api'
import { useMe } from './meContext'
import { HorseIcon } from './ParcheesiGame'
import { SEATS } from './parcheesi'
import { GameView } from './GameView'
import { Piece } from './Piece'
import { Shell } from './Shell'
import { pickFriend } from './presence.ts'
import { Disc } from './Connect4Game'
import { Tile } from './Tile'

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
  const [color, setColor] = useState<Seat>('white')
  const [opponents, setOpponents] = useState(1)
  const [mode, setMode] = useState<'ai' | 'friends' | 'match'>('ai') // who sits across the board
  const [invite, setInvite] = useState<string[]>([]) // friends picked to invite
  const [searching, setSearching] = useState(false)
  const { me, go, clearGo, askSignIn, openFriends, reopened, noMatch } = useMe()
  const [elo, setElo] = useState(1800)
  const [error, setError] = useState<string | null>(null)

  const open = (id: string | null) => {
    setGameId(id)
    history.replaceState(null, '', id ? `?game=${id}` : location.pathname)
  }

  const pick = (t: GameType) => { choose(t); open(null) }

  // A match was found, or an invitation accepted: sit down at that game.
  useEffect(() => {
    if (go) {
      // oxlint-disable-next-line react/set-state-in-effect -- a server event (a match was found) arrives through context
      setSearching(false)
      open(go)
      clearGo()
    }
  }, [go]) // eslint-disable-line react-hooks/exhaustive-deps

  // The event stream dropped and came back while searching: the server may have dropped us from the queue, so join again.
  useEffect(() => {
    if (searching) social.joinQueue(type).catch(() => {})
  }, [reopened]) // eslint-disable-line react-hooks/exhaustive-deps

  // The server could not set the match up: leave the searching screen and say so.
  useEffect(() => {
    if (noMatch && searching) {
      // oxlint-disable-next-line react/set-state-in-effect -- a server event (no match could be set up) arrives through context
      setSearching(false)
      setError('The match could not be set up. Please try again.')
    }
  }, [noMatch]) // eslint-disable-line react-hooks/exhaustive-deps

  // Parcheesi seats four colours, the others two: keep the chosen colour valid for the game.
  const choose = (t: GameType) => {
    setType(t)
    setInvite([])
    const multi = t === 'parcheesi' || t === 'dominoes' || t === 'estates'
    if (multi) setMode((m) => (m === 'match' ? 'ai' : m)) // strangers are matched for two-player games only
    setColor((c) => (multi ? (SEATS.includes(c) ? c : 'red') : SEATS.includes(c) ? 'white' : c))
  }

  const multi = type === 'parcheesi' || type === 'dominoes' || type === 'estates' // more than two seats
  const limit = multi ? 3 : 1
  const toggle = (id: string) => {
    const next = pickFriend(invite, id, limit, mode)
    setInvite(next.picked)
    setMode(next.mode)
  }
  const picker = (
    <fieldset className="invite">
      <legend className="caps">Invite {limit === 1 ? 'a friend' : 'up to 3 friends'}</legend>
      {!me ? (
        <p className="note">Friends play on accounts. <button type="button" className="linkish" onClick={askSignIn}>Sign in</button> to invite them.</p>
      ) : me.friends.length === 0 ? (
        <p className="note">You have no friends yet. <button type="button" className="linkish" onClick={openFriends}>Add some</button>.</p>
      ) : (
        <div className="friendchips">
          {me.friends.map((f) => (
            <button type="button" key={f.id} className={`chip${invite.includes(f.id) ? ' on' : ''}`} aria-pressed={invite.includes(f.id)} onClick={() => toggle(f.id)}>
              <span className={`dot${f.online ? ' on' : ''}`} aria-hidden="true" />{f.username}
            </button>
          ))}
        </div>
      )}
    </fieldset>
  )
  const horsePicker = (
      <fieldset>
        <legend className="caps">You play</legend>
        <div className="sides tight">
          {SEATS.map((c) => (
            <label className="side" key={c}>
              <input type="radio" name="color" checked={color === c} onChange={() => setColor(c)} />
              <span className="puck"><HorseIcon colour={c} size={48} /></span>
              <span className="n">{c[0].toUpperCase() + c.slice(1)}</span>
            </label>
          ))}
        </div>
      </fieldset>
  )
  const colourPicker = (
    <fieldset>
      <legend className="caps">You play</legend>
      <div className="sides">
        {(['white', 'black'] as const).map((c) => (
          <label className="side" key={c}>
            <input type="radio" name="color" checked={color === c} onChange={() => setColor(c)} />
            <span className="puck">{type === 'connect4' ? <Disc side={c} size={46} /> : <Piece piece={c === 'white' ? 'wK' : 'bK'} size={46} />}</span>
            <span className="n">{type === 'connect4' ? (c === 'white' ? 'Red, first' : 'Yellow') : c === 'white' ? (type === 'chess' ? 'White, moves first' : 'White') : type === 'checkers' ? 'Black, moves first' : 'Black'}</span>
          </label>
        ))}
      </div>
    </fieldset>
  )

  if (gameId) return <GameView key={gameId} id={gameId} onExit={() => open(null)} onPick={pick} />

  if (searching) {
    return (
      <Shell active={type} onHome={() => open(null)} onPick={pick}>
        <main className="lobby waiting">
          <div className="intro">
            <h1>Looking for an opponent.</h1>
            <p>Stay on this page. As soon as another player is looking for a game of {type}, you will both be sat down.</p>
          </div>
          <p className="say"><span className="dotp" aria-hidden="true" />Searching…</p>
          <button className="leave" onClick={() => { social.leaveQueue().catch(() => {}); setSearching(false) }}>← Stop looking</button>
        </main>
      </Shell>
    )
  }

  return (
    <Shell active={type} onHome={() => open(null)} onPick={pick} invite={{ picked: mode === 'friends' ? invite : [], toggle }}>
      <main className="lobby">
        <div className="intro">
          <h1>Pull up a chair.</h1>
          <p>Take a game down from the shelf. While it is your turn, the four strongest moves you could play are laid out beside the board, each one scored.</p>
        </div>
        <form
          onSubmit={async (e) => {
            e.preventDefault()
            try {
              if (mode !== 'ai' && !me) return askSignIn()
              if (mode === 'match') {
                await social.joinQueue(type)
                return setSearching(true)
              }
              if (mode === 'friends' && invite.length === 0) return setError('Pick a friend to invite.')
              const strength = type === 'chess' && mode === 'ai' && elo < MAX_ELO ? elo : 0
              open((await api.createGame(type, color, strength, multi && mode === 'ai' ? opponents : 0, mode === 'friends' ? invite : [])).id)
            } catch (err) {
              setError((err as Error).message)
            }
          }}
        >
          <fieldset>
            <legend className="caps">The shelf</legend>
            <div className="shelf-row">
              <label className="box g-chess">
                <input type="radio" name="game" checked={type === 'chess'} onChange={() => choose('chess')} />
                <span className="cover">
                  <span className="art"><Piece piece="wN" size={92} /></span>
                  <b>Chess</b>
                  <i>against Stockfish</i>
                </span>
              </label>
              <label className="box g-checkers">
                <input type="radio" name="game" checked={type === 'checkers'} onChange={() => choose('checkers')} />
                <span className="cover">
                  <span className="art" aria-hidden="true"><span className="disc b" /><span className="disc w" /></span>
                  <b>Checkers</b>
                  <i>Go minimax</i>
                </span>
              </label>
              <label className="box g-parcheesi">
                <input type="radio" name="game" checked={type === 'parcheesi'} onChange={() => choose('parcheesi')} />
                <span className="cover">
                  <span className="art" aria-hidden="true">
                    <span className="quad">{SEATS.map((c) => <HorseIcon key={c} colour={c} size={44} />)}</span>
                  </span>
                  <b>Parcheesi</b>
                  <i>two to four players</i>
                </span>
              </label>
              <label className="box g-connect4">
                <input type="radio" name="game" checked={type === 'connect4'} onChange={() => choose('connect4')} />
                <span className="cover">
                  <span className="art" aria-hidden="true">
                    <span className="c4mini">
                      <span className="hole" /><Disc side="black" size={26} /><span className="hole" />
                      <Disc side="white" size={26} /><Disc side="black" size={26} /><Disc side="white" size={26} />
                    </span>
                  </span>
                  <b>Connect Four</b>
                  <i>Go minimax</i>
                </span>
              </label>
              <label className="box g-dominoes">
                <input type="radio" name="game" checked={type === 'dominoes'} onChange={() => choose('dominoes')} />
                <span className="cover">
                  <span className="art" aria-hidden="true">
                    <span className="pair"><Tile a={6} b={4} dir="v" /><Tile a={3} b={3} dir="v" /></span>
                  </span>
                  <b>Dominoes</b>
                  <i>two to four players</i>
                </span>
              </label>
              <label className="box g-estates">
                <input type="radio" name="game" checked={type === 'estates'} onChange={() => choose('estates')} />
                <span className="cover">
                  <span className="art" aria-hidden="true"><span className="emini"><svg viewBox="0 0 24 24" width="30" height="30"><path d="M3 12 12 4l9 8M6 10.500V20h12v-9.500" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" strokeLinecap="round" /></svg></span></span>
                  <b>Estates</b>
                  <i>buy, build, bankrupt</i>
                </span>
              </label>
            </div>
            <div className="plank" aria-hidden="true" />
          </fieldset>
          <div className="mode">
            <div className="seg" role="radiogroup" aria-label="Who plays against you">
              <button type="button" role="radio" aria-checked={mode === 'ai'} className={mode === 'ai' ? 'on' : ''} onClick={() => setMode('ai')}>Against the AI</button>
              <button type="button" role="radio" aria-checked={mode === 'friends'} className={mode === 'friends' ? 'on' : ''} onClick={() => setMode('friends')}>With friends</button>
              {!multi && (
                <button type="button" role="radio" aria-checked={mode === 'match'} className={mode === 'match' ? 'on' : ''} onClick={() => setMode('match')}>Find a match</button>
              )}
            </div>
          </div>
          <div className="row">
          {mode === 'friends' ? (
            <>
              {type === 'parcheesi' ? horsePicker : type === 'dominoes' || type === 'estates' ? null : colourPicker}
              {picker}
            </>
          ) : mode === 'match' ? (
            <p className="matchnote">You will be paired with the next player looking for a game of {type}. Colours are drawn at random.</p>
          ) : multi ? (
            <>
              {type === 'parcheesi' && horsePicker}
              <fieldset>
                <legend className="caps">Against</legend>
                <div className="sides tight">
                  {[1, 2, 3].map((n) => (
                    <label className="side" key={n}>
                      <input type="radio" name="opponents" checked={opponents === n} onChange={() => setOpponents(n)} />
                      <span className="puck"><b className="count">{n}</b></span>
                      <span className="n">{n === 1 ? 'one AI' : `${n} AIs`}</span>
                    </label>
                  ))}
                </div>
              </fieldset>
            </>
          ) : (
          colourPicker
          )}
          {type === 'chess' && mode === 'ai' && (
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
          </div>
          <div className="actions">
            {error && <p className="error" role="alert">{error}</p>}
            <button className="deal" type="submit">{mode === 'friends' ? 'Send invitations' : mode === 'match' ? 'Find me a match' : 'Deal me in'}</button>
          </div>
        </form>
      </main>
    </Shell>
  )
}
