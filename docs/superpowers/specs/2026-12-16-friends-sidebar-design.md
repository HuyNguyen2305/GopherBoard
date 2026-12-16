# Friends sidebar — design (approved "ok", 2026-12-16)

**Why:** friends play on accounts, but friends, requests and invitations hide in a modal. A rail that stays on screen shows who is online and lets you answer invitations mid-session.

**Goals:** persistent rail for signed-in users; online first; invitations and requests answered in place; "Invite" a friend to the game being set up in the lobby.
**Non-goals:** starting a game from the sidebar (backend takes invitations only at game creation), chat, new backend endpoints.
**Approaches:** (a) docked rail that resizes the page, (b) overlay rail, (c) drawer only. Chose a hybrid: docked 52px token rail at >=1400px that expands as an overlay (page layout never changes when it opens); below 1400px the existing dialog stays, because narrowing Estates' board below 560px hides its square names.
**Parts:** `friends.ts` (pure: presence order, waiting count, tested), `Friends.tsx` (rail, rendered by `Shell`), `refresh` added to the Me context, CSS in `index.css`. Add-friend, remove and sign out stay in the dialog ("Manage").
**Tasks:** 1 pure helpers + tests; 2 rail + context + Shell/App wiring; 3 CSS; 4 verify in Chrome (1440, 1330, 1200), lint, build, tests.
