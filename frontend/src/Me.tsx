import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { social, watchMe, type Me } from './api'

interface MeContext {
  me: Me | null
  ready: boolean // the first /api/me answer has arrived
  askSignIn: () => void // opens the sign-in window
  openFriends: () => void // opens the friends and invitations window
  go: string | null // a game the app should open now (a match was found, an invitation accepted)
  clearGo: () => void
  setGo: (id: string) => void
  reopened: number // counts event-stream (re)connections: a searching lobby joins the queue again on each
  noMatch: number // counts matches the server could not set up
}

const Ctx = createContext<MeContext | null>(null)
export const useMe = () => {
  const c = useContext(Ctx)
  if (!c) throw new Error('useMe outside MeProvider')
  return c
}

/** Holds the signed-in user, keeps them up to date from the server's event stream, and owns the two windows. */
export function MeProvider({ children }: { children: ReactNode }) {
  const [me, setMe] = useState<Me | null>(null)
  const [ready, setReady] = useState(false)
  const [go, setGo] = useState<string | null>(null)
  const [reopened, setReopened] = useState(0)
  const [noMatch, setNoMatch] = useState(0)
  const auth = useRef<HTMLDialogElement>(null)
  const friends = useRef<HTMLDialogElement>(null)

  const refresh = useCallback(() => social.me().then(setMe, () => setMe(null)).finally(() => setReady(true)), [])
  useEffect(() => {
    refresh()
  }, [refresh])

  // While signed in, listen for new requests, invitations and found matches.
  const id = me?.id
  useEffect(() => {
    if (!id) return
    return watchMe(
      (e) => (e.type === 'match' ? setGo(e.gameId) : e.type === 'nomatch' ? setNoMatch((n) => n + 1) : refresh()),
      () => setReopened((n) => n + 1),
    )
  }, [id, refresh])

  const onAuth = (m: Me) => {
    setMe(m)
    auth.current?.close()
  }
  const onGame = (gid: string) => {
    friends.current?.close()
    setGo(gid)
  }
  const onSignOut = () => {
    friends.current?.close()
    setMe(null)
  }

  const value = useMemo<MeContext>(
    () => ({
      me, ready, go, setGo, clearGo: () => setGo(null), reopened, noMatch,
      askSignIn: () => auth.current?.showModal(),
      openFriends: () => friends.current?.showModal(),
    }),
    [me, ready, go, reopened, noMatch],
  )
  return (
    <Ctx.Provider value={value}>
      {children}
      <AuthDialog dialog={auth} onDone={onAuth} />
      <FriendsDialog dialog={friends} me={me} refresh={refresh} onGame={onGame} onSignOut={onSignOut} />
    </Ctx.Provider>
  )
}

function AuthDialog({ dialog, onDone }: { dialog: React.RefObject<HTMLDialogElement | null>; onDone: (m: Me) => void }) {
  const [signUp, setSignUp] = useState(false)
  const [name, setName] = useState('')
  const [pass, setPass] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  const submit = async (e: React.FormEvent) => {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      onDone(await (signUp ? social.register : social.login)(name.trim(), pass))
      setPass('')
    } catch (err) {
      setError((err as Error).message)
    } finally {
      setBusy(false)
    }
  }
  return (
    <dialog ref={dialog} className="rules-sheet auth" aria-labelledby="auth-title" onClick={(e) => e.target === dialog.current && dialog.current?.close()}>
      <h2 id="auth-title">{signUp ? 'Join the club' : 'Welcome back'}</h2>
      <form onSubmit={submit}>
        <label className="field"><span className="caps">Username</span>
          <input value={name} onChange={(e) => setName(e.target.value)} autoComplete="username" maxLength={20} required />
        </label>
        <label className="field"><span className="caps">Password</span>
          <input type="password" value={pass} onChange={(e) => setPass(e.target.value)} autoComplete={signUp ? 'new-password' : 'current-password'} minLength={signUp ? 6 : undefined} required />
        </label>
        {signUp && <p className="hint">3 to 20 letters, digits or underscores. Passwords need 6 characters.</p>}
        {error && <p className="error" role="alert">{error}</p>}
        <button className="deal" disabled={busy}>{signUp ? 'Create my account' : 'Sign in'}</button>
      </form>
      <button className="linkish" onClick={() => { setSignUp(!signUp); setError(null) }}>
        {signUp ? 'I already have an account' : 'New here? Create an account'}
      </button>
    </dialog>
  )
}

function FriendsDialog({ dialog, me, refresh, onGame, onSignOut }: {
  dialog: React.RefObject<HTMLDialogElement | null>
  me: Me | null
  refresh: () => void
  onGame: (id: string) => void
  onSignOut: () => void
}) {
  const [who, setWho] = useState('')
  const [note, setNote] = useState<string | null>(null)
  // Run an action, then show its failure (or nothing) and reload the lists.
  const run = (f: () => Promise<unknown>, ok?: string) => async () => {
    try {
      await f()
      setNote(ok ?? null)
      refresh()
    } catch (err) {
      setNote((err as Error).message)
    }
  }
  if (!me) return <dialog ref={dialog} className="rules-sheet" onClick={(e) => e.target === dialog.current && dialog.current?.close()} />
  return (
    <dialog ref={dialog} className="rules-sheet friends" aria-labelledby="friends-title" onClick={(e) => e.target === dialog.current && dialog.current?.close()}>
      <h2 id="friends-title">Friends</h2>

      {me.invites.length > 0 && (
        <section aria-label="Game invitations">
          <h3 className="caps">Invitations</h3>
          <ul className="people">
            {me.invites.map((i) => (
              <li key={i.gameId}>
                <span><b>{i.fromName}</b> invites you to {i.type}</span>
                <button className="mini on" onClick={async () => { try { const g = await social.respondInvite(i.gameId, true); if (g) onGame(g.id) } catch (e) { setNote((e as Error).message); refresh() } }}>Accept</button>
                <button className="mini" onClick={run(() => social.respondInvite(i.gameId, false))}>Decline</button>
              </li>
            ))}
          </ul>
        </section>
      )}
      {me.requests.length > 0 && (
        <section aria-label="Friend requests">
          <h3 className="caps">Friend requests</h3>
          <ul className="people">
            {me.requests.map((p) => (
              <li key={p.id}>
                <span><b>{p.username}</b> wants to be friends</span>
                <button className="mini on" onClick={run(() => social.respondFriend(p.id, true))}>Accept</button>
                <button className="mini" onClick={run(() => social.respondFriend(p.id, false))}>Decline</button>
              </li>
            ))}
          </ul>
        </section>
      )}

      <h3 className="caps">Your friends</h3>
      <ul className="people">
        {me.friends.map((p) => (
          <li key={p.id}>
            <span className={`dot${p.online ? ' on' : ''}`} role="img" aria-label={p.online ? 'online' : 'offline'} />
            <span><b>{p.username}</b></span>
            <button className="mini" onClick={run(() => social.unfriend(p.id))}>Remove</button>
          </li>
        ))}
        {me.friends.length === 0 && <li className="empty">No friends yet. Add one below.</li>}
      </ul>

      <form className="addfriend" onSubmit={(e) => { e.preventDefault(); run(() => social.requestFriend(who.trim()), `Request sent to ${who.trim()}.`)().then(() => setWho('')) }}>
        <label className="field"><span className="caps">Add a friend by username</span>
          <input value={who} onChange={(e) => setWho(e.target.value)} maxLength={20} placeholder="username" required />
        </label>
        <button className="mini on">Send request</button>
      </form>
      {note && <p className="hint" role="status">{note}</p>}

      <div className="foot">
        <span>Signed in as <b>{me.username}</b></span>
        <button className="linkish" onClick={async () => { await social.logout().catch(() => {}); onSignOut() }}>Sign out</button>
        <form method="dialog"><button className="deal">Done</button></form>
      </div>
    </dialog>
  )
}
