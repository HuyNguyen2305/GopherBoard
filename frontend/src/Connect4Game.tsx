import { useEffect, useRef, useState, type CSSProperties } from 'react'
import type { Game, Seat } from './api'
import { COLS, ROWS, SIDE_NAME, boardSummary, landingRow, parsePosition, topDisc, winningLine } from './connect4'
import { RulesButton } from './Rules'

/** One disc, in a side's colour: Red is the side that moves first (white on the server), Yellow the other. */
export function Disc({ side, size = 46 }: { side: string; size?: number }) {
  const red = side === 'white' || side === 'w'
  return <span className={`d4 ${red ? 'red' : 'yel'}`} style={{ width: size, height: size }} aria-hidden="true" />
}

/** Connect Four: an oak board with round holes, discs dropped from the hopper above. */
export function Connect4Table({ game, humanColor, myTurn, error, play, onExit }: {
  game: Game
  humanColor: Seat
  myTurn: boolean
  error: string | null
  play: (move: string) => Promise<void>
  onExit: () => void
}) {
  const pos = parsePosition(game.position)
  const done = game.status !== 'ongoing'
  const line = done ? winningLine(pos.rows) : null
  const inLine = new Set((line ?? []).map(([r, c]) => r * COLS + c))
  const last = game.moves.at(-1)
  const lastCol = last ? +last.move - 1 : -1
  const lastRow = lastCol >= 0 ? topDisc(pos.rows, lastCol) : -1
  const [watching] = useState(game.moves.length) // discs already on the board when this page opened do not drop again

  const name = (side: string) => (side === humanColor ? 'You' : (game.players.find((p) => p.color === side)?.name ?? SIDE_NAME[side]))
  const winner = game.status === 'white_won' ? 'white' : game.status === 'black_won' ? 'black' : null
  const status = done
    ? winner ? (winner === humanColor ? 'You win. Four in a row.' : `${name(winner)} wins with four in a row.`) : 'A draw: the board is full.'
    : myTurn ? 'Your move: pick a column.' : `${name(pos.turn)} ${pos.turn === humanColor ? 'are' : 'is'} playing…`

  const open = (c: number) => myTurn && !done && landingRow(pos.rows, c) >= 0
  const drop = (c: number) => open(c) && void play(String(c + 1))

  // The number keys 1 to 7 drop a disc, for playing without the mouse.
  const key = useRef(drop)
  useEffect(() => {
    key.current = drop // the latest closure, so the key handler never plays on a stale position
  })
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.ctrlKey || e.metaKey || e.altKey || !/^[1-7]$/.test(e.key)) return
      // Not while typing (the friends and sign-in windows have text fields) or while a window is open.
      if ((e.target instanceof HTMLElement && e.target.closest('input, textarea, select, [contenteditable]')) || document.querySelector('dialog[open]')) return
      key.current(+e.key - 1)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])

  return (
    <div className="page c4page">
      <div className="left">
        <section className="score" aria-label="Seats">
          <h2>At the table</h2>
          <ul className="seats">
            {(['white', 'black'] as const).map((s) => (
              <li key={s} className={s === pos.turn && !done ? 'turn' : ''}>
                <Disc side={s} size={18} />
                <span className="who">{name(s)}</span>
                <span className="home">{SIDE_NAME[s]}</span>
              </li>
            ))}
          </ul>
        </section>
        <section className="score" aria-label="Moves">
          <h2>Moves</h2>
          <ol className="plog">
            {game.moves.map((m, i) => ({ m, i })).reverse().slice(0, 14).map(({ m, i }) => (
              <li key={i}>
                <Disc side={m.by} size={16} />
                column {m.move}
              </li>
            ))}
            {game.moves.length === 0 && <li className="empty">No moves yet</li>}
          </ol>
        </section>
        <button className="leave" onClick={onExit}>← Leave the table</button>
        <RulesButton game="connect4" />
      </div>
      <div className="center">
        <div className="banner">
          <p className="say" role="status">
            {game.thinking && <span className="dotp" aria-hidden="true" />}
            {status}
          </p>
        </div>
        {error && <p className="error" role="alert">{error}</p>}
        <div className="board-frame c4frame">
          <div className={`c4${line ? ' over' : ''}`}>
            <div className="c4-back" />
            {/* The label sits on the discs only: an element with role img hides the buttons inside it. */}
            <div className="c4-discs" role="img" aria-label={boardSummary(pos.rows)}>
              {pos.rows.map((row, r) =>
                row.map((ch, c) => (
                  <span className="cell" key={r * COLS + c}>
                    {ch !== '.' && (
                      <span
                        className={`d4 ${ch === 'w' ? 'red' : 'yel'}${inLine.has(r * COLS + c) ? ' win' : ''}${r === lastRow && c === lastCol ? ' last' : ''}${r === lastRow && c === lastCol && game.moves.length > watching ? ' fall' : ''}`}
                        style={{ '--drop': r + 1 } as CSSProperties}
                      />
                    )}
                  </span>
                )),
              )}
            </div>
            <div className="c4-face" aria-hidden="true" />
            <div className="c4-rim" aria-hidden="true" />
            <div className="c4-cols" role="group" aria-label="Columns">
              {Array.from({ length: COLS }, (_, c) => {
                const free = landingRow(pos.rows, c) + 1 // rows still open in this column
                return (
                  <button
                    key={c}
                    className={`c4-col${open(c) ? ' on' : ''}`}
                    aria-disabled={!open(c)}
                    aria-label={`Column ${c + 1}${free === 0 ? ', full' : `, ${free} free`}`}
                    onClick={() => drop(c)}
                  >
                    <span className={`d4 ghost ${humanColor === 'white' ? 'red' : 'yel'}`} />
                  </button>
                )
              })}
            </div>
          </div>
        </div>
        <p className="note c4keys">Keys 1 to {COLS} drop a disc.</p>
      </div>
      <aside className="tray" aria-label="Turn">
        <h2 className="turnline">
          <Disc side={done ? (winner ?? pos.turn) : pos.turn} size={34} />
          <span>{done ? (winner ? `${SIDE_NAME[winner]} won` : 'A draw') : pos.turn === humanColor ? 'Your turn' : `${name(pos.turn)}’s turn`}</span>
        </h2>
        <p className="yardnote">Line up four discs: across, up, or on a diagonal.</p>
        <p className="yardnote">{ROWS * COLS - game.moves.length} places left on the board.</p>
      </aside>
    </div>
  )
}
