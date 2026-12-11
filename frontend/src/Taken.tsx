import type { Color, GameType } from './api'
import { type Captured, points, VALUE } from './material'
import { Piece } from './Piece'

const NAME: Record<string, string> = { q: 'queen', r: 'rook', b: 'bishop', n: 'knight', p: 'pawn', m: 'piece' }
const ORDER = ['q', 'r', 'b', 'n', 'p', 'm']

/** What one side has taken: each kind of piece fanned out with its points
 * underneath, then the side's total, and the lead if it is ahead. */
export function Taken({ game, taken, victim, lead }: {
  game: GameType
  taken: Captured
  victim: Color // the colour of the pieces taken
  lead: number // this side's points minus the other's
}) {
  const total = points(taken)
  const groups = ORDER.filter((k) => taken[k] > 0)
  const icon = (k: string) =>
    game === 'chess' ? (
      <Piece piece={(victim === 'white' ? 'w' : 'b') + k.toUpperCase()} size={24} />
    ) : (
      <span className={`tdisc ${victim === 'white' ? 'w' : 'b'}`} />
    )
  return (
    <ul className="taken" aria-label={`Taken: ${total} points`}>
      {groups.length === 0 && <li className="none">nothing taken yet</li>}
      {groups.map((k) => {
        const pts = taken[k] * (VALUE[k] ?? 1)
        return (
          <li key={k} className="grp" aria-label={`${taken[k]} ${NAME[k]}${taken[k] > 1 ? 's' : ''}, ${pts} points`}>
            <span className="stack" aria-hidden="true">
              {Array.from({ length: taken[k] }, (_, i) => <span key={i} className="pc">{icon(k)}</span>)}
            </span>
            <b aria-hidden="true">{pts}</b>
          </li>
        )
      })}
      {total > 0 && (
        <li className="sum" aria-hidden="true">
          {total}<small>pts</small>
          {lead > 0 && <em>+{lead}</em>}
        </li>
      )}
    </ul>
  )
}
