import { Die } from './ParcheesiGame'

/**
 * The dice lie in a felt tray with a walnut rim. A roll throws them in; doubles are called out on a ribbon.
 * On a wide board the brass roll button sits under the dice, whatever else is open beside them. On a narrow one the tray is too small
 * for it, so the same button is with the other actions under the board (EstatesGame; CSS shows one of the two).
 */
export function DiceTray({ dice, rolling, doubles, canRoll, again, onRoll }: {
  dice: [number, number]
  rolling: boolean
  doubles: boolean
  canRoll: boolean
  again: boolean
  onRoll: () => void
}) {
  return (
    <div className={`dtray${rolling ? ' throwing' : ''}`}>
      <div className="dfelt">
        <Die n={dice[0]} rolling={rolling} />
        <Die n={dice[1]} rolling={rolling} />
      </div>
      {doubles && !rolling && <p className="dribbon">Doubles</p>}
      {canRoll && <button className="deal roll roll-tray" onClick={onRoll}>{again ? 'Roll again' : 'Roll the dice'}</button>}
    </div>
  )
}
