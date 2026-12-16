import { createContext, useContext } from 'react'
import type { Me } from './api'

// The context and its hook live apart from the provider component, so Fast Refresh can reload the provider alone.
export interface MeContext {
  me: Me | null
  ready: boolean // the first /api/me answer has arrived
  askSignIn: () => void // opens the sign-in window
  refresh: () => Promise<unknown> // reloads the friends, requests and invitations
  railOpen: boolean // the friends rail is widened; kept here so it survives moving between pages
  setRailOpen: (open: boolean) => void
  openFriends: () => void // opens the friends rail, or the friends window in a narrow one
  signOut: () => Promise<void>
  go: string | null // a game the app should open now (a match was found, an invitation accepted)
  clearGo: () => void
  setGo: (id: string) => void
  reopened: number // counts event-stream (re)connections: a searching lobby joins the queue again on each
  noMatch: number // counts matches the server could not set up
}

export const Ctx = createContext<MeContext | null>(null)
export const useMe = () => {
  const c = useContext(Ctx)
  if (!c) throw new Error('useMe outside MeProvider')
  return c
}

