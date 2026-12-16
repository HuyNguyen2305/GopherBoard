import { Die } from './ParcheesiGame'

/**
 * The dice lie in a felt tray with a walnut rim. A roll throws them in; doubles are called out on a ribbon.
 * The roll button itself stays with the other actions (it must be reachable under the board on a phone).
 */
export function DiceTray({ dice, rolling, doubles }: { dice: [number, number]; rolling: boolean; doubles: boolean }) {
  return (
    <div className={`dtray${rolling ? ' throwing' : ''}`}>
      <div className="dfelt">
        <Die n={dice[0]} rolling={rolling} />
        <Die n={dice[1]} rolling={rolling} />
      </div>
      {doubles && !rolling && <p className="dribbon">Doubles</p>}
    </div>
  )
}
