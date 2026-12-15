import type { CSSProperties } from 'react'
import type { Game } from './api'
import { HorseIcon } from './ParcheesiGame'
import { SIDE_NAME } from './connect4'
import { Disc } from './Connect4Game'
import { SEAT_HUE } from './dominoes'
import { Piece } from './Piece'

const cap = (c: string) => c[0].toUpperCase() + c.slice(1)

function Chair({ game, colour }: { game: Game; colour: string }) {
  if (game.type === 'connect4') return <Disc side={colour} size={30} />
  if (game.type === 'dominoes' || game.type === 'estates') return <span className="swatch big" style={{ '--seat': SEAT_HUE[colour] } as CSSProperties} aria-hidden="true" />
  return game.type === 'parcheesi' ? <HorseIcon colour={colour} size={30} /> : <Piece piece={colour === 'black' ? 'bK' : 'wK'} size={30} />
}

/** The table before it is full: invitations are out, and play starts when every friend has accepted. */
export function Waiting({ game, onExit }: { game: Game; onExit: () => void }) {
  const declined = game.players.find((p) => p.declined)
  return (
    <main className="lobby waiting">
      <div className="intro">
        <h1>{declined ? `${declined.name} can’t make it.` : 'Waiting for friends.'}</h1>
        <p>
          {declined
            ? 'Their chair stays empty, so this table will not start. Go back to the lobby and invite someone else.'
            : 'The invitations are out. The game begins as soon as everyone has accepted.'}
        </p>
      </div>
      <ul className="chairs" aria-label="Seats">
        {game.players.map((p) => (
          <li key={p.color} className={p.open || p.declined ? 'empty' : ''}>
            <Chair game={game} colour={p.color} />
            <span className="who">{p.open ? `${p.name}, invited` : p.declined ? `${p.name}, declined` : p.name}</span>
            <span className="side-name">{game.type === 'connect4' ? SIDE_NAME[p.color] : cap(p.color)}{p.isAI ? ' · AI' : ''}</span>
          </li>
        ))}
      </ul>
      <button className="leave" onClick={onExit}>← Back to the lobby</button>
    </main>
  )
}
