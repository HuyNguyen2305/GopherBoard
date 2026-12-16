import { useEffect, useRef, useState } from 'react'
import { social } from './api'
import { byPresence, waitingCount } from './presence.ts'
import { useMe } from './meContext'

/**
 * A rail down the left edge for signed-in players: friend tokens with a presence dot, always visible.
 * The toggle (or the name in the header) widens it over the page, Esc or a click elsewhere narrows it again.
 * Invitations and requests are answered here, and friends are added, removed and signed out from here.
 * In the lobby `invite` is set: it holds the friends picked for the game being set up.
 */
export function FriendsRail({ invite }: { invite?: { picked: string[]; toggle: (id: string) => void } }) {
  const { me, refresh, setGo, signOut, railOpen: open, setRailOpen: setOpen } = useMe()
  const [note, setNote] = useState<string | null>(null)
  const [who, setWho] = useState('')
  const rail = useRef<HTMLElement>(null)

  useEffect(() => {
    if (!open) return
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && setOpen(false)
    const onDown = (e: PointerEvent) => {
      // The header's name button opens the rail, so a press there must not close it first.
      if (!rail.current?.contains(e.target as Node) && !(e.target as Element).closest('.acct')) setOpen(false)
    }
    addEventListener('keydown', onKey)
    addEventListener('pointerdown', onDown)
    return () => {
      removeEventListener('keydown', onKey)
      removeEventListener('pointerdown', onDown)
    }
  }, [open, setOpen])

  if (!me) return null

  // Runs an action, shows its failure (or `ok`), reloads the lists, and says whether it worked.
  const run = (f: () => Promise<unknown>, ok?: string) => async () => {
    let worked = true
    try {
      await f()
      setNote(ok ?? null)
    } catch (err) {
      worked = false
      setNote((err as Error).message)
    }
    refresh()
    return worked
  }
  const accept = (gameId: string) => async () => {
    // Accepting opens that game, so ask first when a game is open (its address carries ?game=).
    if (new URLSearchParams(location.search).has('game') && !confirm('Accepting leaves the game you are in. You can come back to it from its address. Leave it?')) return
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
    <aside ref={rail} className={`frail${open ? ' open' : ''}`} aria-label="Friends">
      <button className="frail-toggle" aria-expanded={open} onClick={() => setOpen(!open)} aria-label={open ? 'Collapse friends' : `Show friends${waiting ? `, ${waiting} waiting` : ''}`}>
        <span aria-hidden="true">{open ? '‹' : '›'}</span>
        {!open && (
          <span className="frail-tag" aria-hidden="true">
            Friends{online > 0 && <b> · {online} online</b>}
          </span>
        )}
        {!open && waiting > 0 && <span className="badge" aria-hidden="true">{waiting}</span>}
      </button>

      <div className="frail-body">
        <p className="frail-title caps" inert={!open}>Friends {online > 0 && <span>{online} online</span>}</p>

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
            <span className="token ask" aria-hidden="true">+</span>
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
                {invite && (
                  <button className={`fbtn${invite.picked.includes(f.id) ? ' on' : ''}`} aria-pressed={invite.picked.includes(f.id)} onClick={() => invite.toggle(f.id)}>
                    {invite.picked.includes(f.id) ? 'Invited' : 'Invite'}
                  </button>
                )}
                <button className="fbtn x" aria-label={`Remove ${f.username}`} onClick={() => confirm(`Remove ${f.username} from your friends?`) && run(() => social.unfriend(f.id))()}>×</button>
              </span>
            </li>
          ))}
          {friends.length === 0 && <li className="empty" inert={!open}>No friends yet. Add one below.</li>}
        </ul>

        <form className="frail-add" inert={!open} onSubmit={(e) => { e.preventDefault(); const n = who.trim(); run(() => social.requestFriend(n), `Request sent to ${n}.`)().then((worked) => worked && setWho('')) }}>
          <input value={who} onChange={(e) => setWho(e.target.value)} maxLength={20} placeholder="Add by username" aria-label="Add a friend by username" required />
          <button className="fbtn on">Add</button>
        </form>
        {note && <p className="hint" role="status" inert={!open}>{note}</p>}

        <p className="frail-me" inert={!open}>
          <span>Signed in as <b>{me.username}</b></span>
          <button className="linkish" onClick={signOut}>Sign out</button>
        </p>
      </div>
    </aside>
  )
}
