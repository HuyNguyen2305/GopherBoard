import type { ReactNode } from 'react'
import type { GameType } from './api'
import { useMe } from './meContext'

const games: [GameType, string][] = [['chess', 'Chess'], ['checkers', 'Checkers'], ['parcheesi', 'Parcheesi'], ['dominoes', 'Dominoes'], ['connect4', 'Connect Four'], ['estates', 'Estates']]

/** Sign in, or the friends window with a badge for what is waiting for an answer. */
function Account() {
  const { me, ready, askSignIn, openFriends } = useMe()
  if (!ready) return null
  if (!me) return <button className="acct" onClick={askSignIn}>Sign in</button>
  const waiting = me.requests.length + me.invites.length
  return (
    <button className="acct" onClick={openFriends} aria-label={`${me.username}, friends and invitations${waiting ? `, ${waiting} waiting` : ''}`}>
      <span>{me.username}</span>
      {waiting > 0 && <span className="badge" aria-hidden="true">{waiting}</span>}
    </button>
  )
}

/** Top of every page: the club's name (back to the lobby) and the games on its shelf. */
export function Shell({ active, onHome, onPick, children }: {
  active?: GameType
  onHome: () => void
  onPick: (type: GameType) => void
  children: ReactNode
}) {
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
      {children}
    </>
  )
}
