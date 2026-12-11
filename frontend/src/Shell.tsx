import type { ReactNode } from 'react'
import type { GameType } from './api'

/** Top of every page: the club's name and the games on its shelf. */
export function Shell({ active, children }: { active?: GameType; children: ReactNode }) {
  return (
    <>
      <header className="top">
        <span className="logo">GopherBoard</span>
        <nav aria-label="Games">
          <span className={`tab${active === 'chess' ? ' on' : ''}`}>Chess</span>
          <span className={`tab${active === 'checkers' ? ' on' : ''}`}>Checkers</span>
          <span className="tab soon">More games soon</span>
        </nav>
      </header>
      {children}
    </>
  )
}
