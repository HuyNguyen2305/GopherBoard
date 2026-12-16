import { useState } from 'react'
import { social } from './api'
import { byPresence, waitingCount } from './presence.ts'
import { useMe } from './meContext'

/**
 * A rail down the left edge for signed-in players: friend tokens with a presence dot, always visible.
 * The toggle widens it over the page (it never moves the page); invitations and requests are answered here.
 * `canInvite` is true in the lobby, where `invite` holds the friends picked for the game being set up.
 */
export function FriendsRail({ canInvite, invite, onInvite }: { canInvite: boolean; invite: string[]; onInvite: (id: string) => void }) {
  const { me, refresh, setGo, openFriends } = useMe()
  const [open, setOpen] = useState(false)
  const [note, setNote] = useState<string | null>(null)
  if (!me) return null

  const run = (f: () => Promise<unknown>) => async () => {
    try {
      await f()
      setNote(null)
    } catch (err) {
      setNote((err as Error).message)
    }
    refresh()
  }
  const accept = (gameId: string) => async () => {
    try {
      const g = await social.respondInvite(gameId, true)
      if (g) setGo(g.id)
    } catch (err) {
      setNote((err as Error).message)
      refresh()
    }
  }
  const friends = byPresence(me.friends)
  const online = friends.filter((f) => f.online).length
  const waiting = waitingCount(me)

  return (
    <aside className={`frail${open ? ' open' : ''}`} aria-label="Friends">
      <button className="frail-toggle" aria-expanded={open} onClick={() => setOpen(!open)} aria-label={open ? 'Collapse friends' : `Show friends${waiting ? `, ${waiting} waiting` : ''}`}>
        <span aria-hidden="true">{open ? '‹' : '›'}</span>
        {!open && waiting > 0 && <span className="badge" aria-hidden="true">{waiting}</span>}
      </button>

      <div className="frail-body">
        <p className="frail-title caps" inert={!open}>Friends <span>{online} online</span></p>

        {me.invites.map((i) => (
          <div className="frail-ask" key={i.gameId}>
            <span className="token ask" aria-hidden="true">!</span>
            <div className="rest" inert={!open}>
              <p><b>{i.fromName}</b> invites you to {i.type}</p>
              <div className="acts">
                <button className="fbtn on" onClick={accept(i.gameId)}>Accept</button>
                <button className="fbtn" onClick={run(() => social.respondInvite(i.gameId, false))}>Decline</button>
              </div>
            </div>
          </div>
        ))}
        {me.requests.map((p) => (
          <div className="frail-ask" key={p.id}>
            <span className="token ask" aria-hidden="true">{p.username[0]}</span>
            <div className="rest" inert={!open}>
              <p><b>{p.username}</b> wants to be friends</p>
              <div className="acts">
                <button className="fbtn on" onClick={run(() => social.respondFriend(p.id, true))}>Accept</button>
                <button className="fbtn" onClick={run(() => social.respondFriend(p.id, false))}>Decline</button>
              </div>
            </div>
          </div>
        ))}

        <ul className="frail-list">
          {friends.map((f) => (
            <li key={f.id} className={f.online ? 'on' : undefined}>
              <span className="token" title={`${f.username}, ${f.online ? 'online' : 'offline'}`} role="img" aria-label={`${f.username}, ${f.online ? 'online' : 'offline'}`}>
                {f.username[0]}
                <i className={`dot${f.online ? ' on' : ''}`} aria-hidden="true" />
              </span>
              <span className="rest" inert={!open}>
                <b>{f.username}</b>
                {canInvite && (
                  <button className={`fbtn${invite.includes(f.id) ? ' on' : ''}`} aria-pressed={invite.includes(f.id)} onClick={() => onInvite(f.id)}>
                    {invite.includes(f.id) ? 'Invited' : 'Invite'}
                  </button>
                )}
              </span>
            </li>
          ))}
          {friends.length === 0 && <li className="empty" inert={!open}>No friends yet.</li>}
        </ul>

        {note && <p className="hint" role="status" inert={!open}>{note}</p>}
        <button className="linkish frail-manage" inert={!open} onClick={openFriends}>Add, remove, sign out</button>
      </div>
    </aside>
  )
}
