import { Chess } from 'chess.js'
import { useEffect, useMemo, useState } from 'react'
import { api, type Color, type GameType } from './api'
import { CheckersBoard } from './CheckersBoard'
import { ChessGame } from './ChessGame'
import { Connect4Table } from './Connect4Game'
import { DominoesTable } from './DominoesGame'
import { EstatesTable } from './EstatesGame'
import { ParcheesiTable } from './ParcheesiGame'
import { Waiting } from './Waiting'
import { Piece } from './Piece'
import { RulesButton } from './Rules'
import { Shell } from './Shell'
import { type Captured, points } from './material'
import { Shelf } from './Shelf'
import { Taken } from './Taken'
import { useGame } from './useGame'

const statusText: Record<string, string> = {
  white_won: 'White wins',
  black_won: 'Black wins',
  draw: 'Draw',
}

export function GameView({ id, onExit, onPick }: { id: string; onExit: () => void; onPick: (type: GameType) => void }) {
  const { game, error, thinking, play, humanColor: seat, myTurn, seat: mySeat, waiting } = useGame(id)
  const humanColor = seat as Color // chess and checkers only; Parcheesi uses `seat`
  const [hints, setHints] = useState(() => localStorage.getItem('hints') !== 'off')
  const [legal, setLegal] = useState<{ position: string; moves: string[] }>({ position: '', moves: [] })

  // Chess moves are stored as UCI; the history reads better in standard notation.
  // Replaying them also tells what each side has taken (a promotion would fool a piece count).
  const { names, taken } = useMemo(() => {
    const taken: Record<Color, Captured> = { white: {}, black: {} }
    if (!game || game.type === 'parcheesi' || game.type === 'dominoes' || game.type === 'connect4' || game.type === 'estates') return { names: [], taken } // these have their own log
    if (game.type !== 'chess') {
      for (const m of game.moves) taken[m.by as Color].m = (taken[m.by as Color].m ?? 0) + m.move.split('x').length - 1
      return { names: game.moves.map((m) => m.move), taken }
    }
    const chess = new Chess()
    const names = game.moves.map((m) => {
      const mv = chess.move({ from: m.move.slice(0, 2), to: m.move.slice(2, 4), promotion: m.move[4] })
      if (mv.captured) taken[m.by as Color][mv.captured] = (taken[m.by as Color][mv.captured] ?? 0) + 1
      return mv.san
    })
    return { names, taken }
  }, [game])

  // Checkers needs the server's legal moves (mandatory captures, multi-jumps).
  const position = game?.position
  const needLegal = (game?.type === 'checkers' || game?.type === 'parcheesi' || game?.type === 'dominoes' || game?.type === 'estates') && myTurn
  useEffect(() => {
    if (!needLegal || !position) return
    let cancelled = false
    api
      .legalMoves(id)
      .then((r) => !cancelled && setLegal({ position, moves: r.moves }))
      .catch(() => {}) // board stays unclickable; the next position retries
    return () => {
      cancelled = true
    }
  }, [id, position, needLegal])

  if (!game) {
    if (!error) return <Shell onHome={onExit} onPick={onPick}><p className="note" role="status" style={{ padding: '2rem' }}>Connecting…</p></Shell>
    return (
      <Shell onHome={onExit} onPick={onPick}>
        <main className="lobby">
          <div className="intro">
            <h1>Couldn’t open this game</h1>
            <p className="error">{error}. If the server restarted, its games are gone.</p>
          </div>
          <button className="deal" onClick={onExit}>Start a new game</button>
        </main>
      </Shell>
    )
  }

  // A table with empty chairs: the host shares the link, a friend takes a seat.
  if (waiting) {
    return (
      <Shell active={game.type} onHome={onExit} onPick={onPick}>
        <Waiting game={game} onExit={onExit} />
      </Shell>
    )
  }

  if (game.type === 'connect4') {
    return (
      <Shell active="connect4" onHome={onExit} onPick={onPick}>
        <Connect4Table game={game} humanColor={seat} myTurn={myTurn} error={error} play={play} onExit={onExit} />
      </Shell>
    )
  }

  if (game.type === 'estates') {
    return (
      <Shell active="estates" onHome={onExit} onPick={onPick}>
        <EstatesTable
          game={game}
          humanColor={seat}
          myTurn={myTurn}
          legal={legal.position === game.position ? legal.moves : []}
          error={error}
          play={play}
          onExit={onExit}
        />
      </Shell>
    )
  }

  if (game.type === 'dominoes') {
    return (
      <Shell active="dominoes" onHome={onExit} onPick={onPick}>
        <DominoesTable
          game={game}
          humanColor={seat}
          myTurn={myTurn}
          legal={legal.position === game.position ? legal.moves : []}
          error={error}
          play={play}
          onExit={onExit}
        />
      </Shell>
    )
  }

  if (game.type === 'parcheesi') {
    return (
      <Shell active="parcheesi" onHome={onExit} onPick={onPick}>
        <ParcheesiTable
          game={game}
          humanColor={seat}
          myTurn={myTurn}
          legal={legal.position === game.position ? legal.moves : []}
          error={error}
          play={play}
          onExit={onExit}
        />
      </Shell>
    )
  }

  const ai = game.players.find((p) => p.color !== humanColor) as { color: Color; name: string; isAI: boolean } | undefined // the other side
  // Checkers has forced captures: tell the player instead of ignoring clicks.
  const mustCapture =
    myTurn && legal.position === game.position && legal.moves.length > 0 && legal.moves.every((m) => m.includes('x'))
  const status =
    game.status !== 'ongoing'
      ? statusText[game.status]
      : game.thinking
        ? 'The AI is thinking…'
        : myTurn
          ? mustCapture
            ? 'Your move: you must capture.'
            : 'Your move.'
          : `${(ai?.isAI ? game.turn : ai?.name) ?? game.turn} to move`

  const lastMove = game.moves.at(-1)?.move
  const rows = Array.from({ length: Math.ceil(names.length / 2) }, (_, i) => names.slice(i * 2, i * 2 + 2))
  const myLast = game.moves.at(-1)?.by === humanColor ? lastMove : undefined
  const king = (c?: string) => (c === 'black' ? 'bK' : 'wK')
  const other = (c: Color): Color => (c === 'white' ? 'black' : 'white')
  const tray = (side: Color) => (
    <Taken
      game={game.type}
      taken={taken[side]}
      victim={other(side)}
      lead={points(taken[side]) - points(taken[other(side)])}
    />
  )

  return (
    <Shell active={game.type} onHome={onExit} onPick={onPick}>
      <div className="page">
        <div className="left under">
          <section className="score" aria-label="Scorebook">
            <h2>Scorebook</h2>
            <ol className="hist">
              {rows.map((r, i) => (
                <li key={i} className={i === rows.length - 1 ? 'now' : ''}>
                  <i>{i + 1}.</i>
                  <span>{r[0]}</span>
                  <span>{r[1]}</span>
                </li>
              ))}
              {rows.length === 0 && <li className="empty">No moves yet</li>}
            </ol>
          </section>
          <button className="leave" onClick={onExit}>← Leave the table</button>
          <RulesButton game={game.type} />
        </div>
        <div className="center">
          <div className="banner">
            <p className="say" role="status">
              {game.thinking && <span className="dotp" aria-hidden="true" />}
              {status}
            </p>
          </div>
          <div className="seat"><Piece piece={king(ai?.color)} size={30} /><span className="who">{ai?.isAI ? 'The AI' : ai?.name}</span><span className="side-name">{ai?.color}{game.type === 'chess' && ai?.isAI && ` · ${game.elo ? `${game.elo} Elo` : 'full strength'}`}</span>{ai && tray(ai.color)}</div>
          {error && <p className="error" role="alert">{error}</p>}
          <div className="board-frame">
            {game.type === 'chess' ? (
              <ChessGame key={game.position} fen={game.position} orientation={humanColor} canMove={myTurn} lastMove={lastMove} onMove={play} />
            ) : (
              <CheckersBoard
                key={game.position}
                position={game.position}
                orientation={humanColor}
                legalMoves={legal.position === game.position ? legal.moves : []}
                canMove={myTurn}
                lastMove={lastMove}
                onMove={play}
              />
            )}
          </div>
          <div className="seat"><Piece piece={king(humanColor)} size={30} /><span className="who">{mySeat ? 'You' : game.players.find((p) => p.color === humanColor)?.name}</span><span className="side-name">{humanColor}</span>{tray(humanColor)}</div>
        </div>
        <div className="aside">
          {game.players.filter((p) => !p.isAI).length > 1 ? (
            <p className="note">No recommended moves in a game with friends: they would show your friend’s options too.</p>
          ) : (<>
          <label className="switch">
            <input type="checkbox" role="switch" checked={hints} onChange={(e) => { setHints(e.target.checked); localStorage.setItem('hints', e.target.checked ? 'on' : 'off') }} />
            <span className="track" aria-hidden="true" />
            <span>Recommended moves</span>
          </label>
          {hints && (game.type === 'chess' ? (
          <Shelf update={thinking} position={game.position} myTurn={myTurn} played={myLast} orientation={humanColor} />
        ) : (
          <section className="options" aria-label="Your options">
            <h2>Your options</h2>
            <p className="sub">The shelf shows chess for now. Checkers is coming to it.</p>
          </section>
        ))}
          </>)}
        </div>
      </div>
    </Shell>
  )
}
