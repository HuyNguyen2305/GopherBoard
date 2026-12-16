import type { ReactNode } from 'react'
import type { GameType } from './api'
import { FriendsRail } from './Friends'
import { waitingCount } from './presence.ts'
import { useMe } from './meContext'

const games: [GameType, string][] = [['chess', 'Chess'], ['checkers', 'Checkers'], ['parcheesi', 'Parcheesi'], ['dominoes', 'Dominoes'], ['connect4', 'Connect Four'], ['estates', 'Estates']]

/** Sign in, or the friends window with a badge for what is waiting for an answer. */
function Account() {
  const { me, ready, askSignIn, openFriends } = useMe()
  if (!ready) return null
  if (!me) return <button className="acct" onClick={askSignIn}>Sign in</button>
  const waiting = waitingCount(me)
  return (
    <button className="acct" onClick={openFriends} aria-label={`${me.username}, friends and invitations${waiting ? `, ${waiting} waiting` : ''}`}>
      <span>{me.username}</span>
      {waiting > 0 && <span className="badge" aria-hidden="true">{waiting}</span>}
    </button>
  )
}

/** Top of every page: the club's name (back to the lobby) and the games on its shelf. */
export function Shell({ active, onHome, onPick, invite, children }: {
  active?: GameType
  invite?: { picked: string[]; toggle: (id: string) => void } // set in the lobby: the rail can then pick friends for the game being set up
  onHome: () => void
  onPick: (type: GameType) => void
  children: ReactNode
}) {
  const { me } = useMe()
  return (
    <>
      <header className="top">
        <button className="logo" onClick={onHome}>GopherBoard</button>
        <nav aria-label="Games">
          {games.map(([type, label]) => (
            <button key={type} className={`tab${active === type ? ' on' : ''}`} aria-current={active === type ? 'page' : undefined} onClick={() => onPick(type)}>{label}</button>
          ))}
          <span className="tab soon">More games soon</span>
        </nav>
        <Account />
      </header>
      <FriendsRail canInvite={!!invite} invite={invite?.picked ?? []} onInvite={invite?.toggle ?? (() => {})} />
      <div className={me ? 'railed' : undefined}>{children}</div>
    </>
  )
}
