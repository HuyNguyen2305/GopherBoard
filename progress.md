# Progress

Log each step as it starts and finishes. Every 3 finished steps, run the
design review and code review skills and log the result under "Reviews".

## Steps

| # | Date | Step | Status |
| --- | --- | --- | --- |
| 1 | 2026-12-11 | Scaffold Go backend: Engine interface, Gin API, WebSocket hub | Done |
| 2 | 2026-12-11 | Stockfish UCI process + worker pool; checkers rules + concurrent alpha-beta | Done |
| 3 | 2026-12-11 | MongoDB/in-memory store, React + Vite frontend, CLAUDE.md/progress.md/memory.md, .claude/ | Done |
| 4 | 2026-12-11 | First review round: code review + dead-code audit (ponytail); design review skipped, no skill assigned | Done |
| 5 | 2026-12-11 | Clubhouse redesign: burgundy theme, 3-column game page (history, board, thinking shelf), click-to-select chess with legal-move dots, lobby, bundled fonts | Done |
| 6 | 2026-12-11 | Thinking shelf stream: `engine.WithProgress`/`ReportProgress`, `Hub.PublishThinking`, Stockfish reports each scored reply, shelf shows best six in two layers | Done |
| 10 | 2026-12-14 | Shelf toggle for recommended moves (saved in localStorage); working top bar (logo to lobby, game tabs); Parcheesi for 2-4 seats (1 human + 1-3 AIs, one colour each): `engine/parcheesi` (rules after the Northwestern spec, dice carried in the position), multi-seat service (`IsAITurn`, AI chains), SVG board, dice, lobby colour and opponent pickers | Done. `go vet` + `go test ./...` pass (no `-race`: no gcc here); lint and build pass; board checked in headless Chrome at 1440 and 390. Redesign pass: horse pieces, ranch/fence/horseshoe board, right column is now a dice tray with Roll button and whose turn, first move out of the ranch automatic, no-move rolls pass themselves; roll, auto-entry and second-move pick driven in real Chrome over CDP. Winning screen not exercised. Design skills loaded; no formal review round yet. |
| 11 | 2026-12-14 | Multiplayer v2: accounts (username + password), friend requests, invitations in the header, per-user WebSocket events, stranger matchmaking for chess/checkers (goroutine + channels), per-seat move authority by token or account, "How to play" popups | Done. `go vet` + `go test ./...` pass (no `-race`: no gcc); two real Chrome profiles did sign-up, friend request, accept, invite, accept, a played move, and matchmaking of two strangers. Not done: login rate limiting, password reset, rematch, spectators list, Parcheesi matchmaking, reconnect UX, `-race`. Review checkpoint still owed (two steps behind). |
| 12 | 2026-12-15 | Dominoes engine (`engine/dominoes`): draw dominoes, 2-4 seats, position string, `draw`/`pass`/`3-4@L` moves, own-hand-only AI heuristic | Done. Tests: 28 tiles conserved over 600 random games, legal/draw/pass/blocked/win. |
| 13 | 2026-12-15 | Privacy plumbing: `engine.Private.View`, `Service.Seat/ViewFor`, redaction in GET game, move, create, invite-accept and the WebSocket (`?token=`); `legal-moves` only for the seat to move | Done. Leak tests in `dominoes_test.go` and `api_test.go`. Shortcut: the WS token shows in the access log. |
| 14 | 2026-12-15 | Register dominoes in `main.go` and the create route, README; backend only | Done. `go vet` + `go test ./...` pass (no `-race`: no gcc). Review checkpoint now owed (steps 12-14); frontend (steps 15-17) not started: the WS URL must add `?token=`. |

## Reviews

| After step | Date | Skill | Findings | Fixed |
| --- | --- | --- | --- | --- |
| 3 | 2026-12-11 | ponytail:ponytail-review, ponytail:ponytail-audit | 11 review + 7 audit findings. Must fix: half-stopped Stockfish returned to pool; game stuck after AI timeout / restart. | All fixed except: per-game lock map and memory store still grow (tiny); `ScoreMoves` kept exported. Design review NOT run (no skill assigned). |
| 3 | 2026-12-11 | impeccable (critique, source only) | 12 findings, score 19/40: F1 keyboard access, F2 last-move highlight, F3 forced-capture signal, F4 dead-link hang (all P1); 4 P2/P3 groups. | F1-F4 fixed, plus F7 (num contrast, target shape) and F8 (aria-live). Not fixed: F5, F6, F9-F12. No browser check. |
| 7 | 2026-12-11 | Redesign v2 (user rejected panels and plain buttons): game-box look from impeccable concept-seed (burgundy felt, gilt double rules, oak board, paper scorebook, shelf of game boxes); shelf now scores the HUMAN's moves (`engine.Advisor`, `Service.EnsureAdvice`); AI answers 1s after the human (`AI_DELAY_MS`) | Done |
| 11 | 2026-12-14 | ponytail-review + dead-code check of accounts, friends, matchmaking (design skills not run) | 1 must-fix (a failed match left both players on "Searching…"), 7 should-fix (queue dropped on socket blip, extra invites on 2-seat games, invite lost before the seat was taken, unthrottled sign-in, public `GET /api/games`, no API tests, dead `AIColor`), 3 nice-to-have (cookie `Secure`, per-game maps growing, README field / `You` colour / duplicate CSS) | All fixed: `nomatch` event, rejoin on stream reconnect, `ErrTooManyGuests`, seat taken before invite removed, per-IP limiter (`api/limit.go`), route + `AIColor` + `Service.List` deleted, `api/api_test.go`, Secure cookie, `forgetIfOver`. `go vet`/`go test` pass (no `-race`: no gcc). Checked in two real browsers. |
| 12-14 | 2026-12-15 | ponytail-review of the dominoes backend (design review n/a: no frontend change) | 1 must-fix (AI move score leaked how many tiles in its hand still fit), 2 should-fix (no test for the WebSocket and invite-accept redaction; a test assertion that could never fail), 2 nice-to-have (1 s wait on every AI draw; `Thinking` carries the raw position) | All fixed: score is 0, WS and invite-accept tests (WS test fails if `ViewFor` is removed from the update loop), draws skip `AI_DELAY_MS`, comment on `Thinking`. `go vet` + `go test ./...` pass (no `-race`: no gcc). `ponytail-audit` not run. |
| 9 | 2026-12-11 | Board on the page centre line (equal side columns); leader option fills the shelf column; each side shows what it has taken, per-piece points, total and lead (`Taken.tsx`, `material.ts`; chess from replayed moves, checkers counts jumps); status moved into the banner so both trays fit above the fold; shelf cut to four boards (one screen, no scroll); Elo ruler now starts at 800 (below 1320: weakest Stockfish + random slips, `blunderChance`) | Done. Checked at 1440x900 and 390 wide in headless Chrome. Not yet reviewed with the skills. |
| 8 | 2026-12-11 | ponytail-review + ponytail-audit of step 8 | 1 bug (error-screen button used a `btn primary` class with no CSS). Dead: CSS `.sr`, `.discs`; `Candidate.depth` unused by the UI; `.superpowers/` mockups (git-ignored, Viking one is obsolete). No dead Go code, no dead tracked files. | Fixed the button (now `deal`). Dead items then removed on request (CSS, TS `depth`, `.superpowers/`). |
| 8 | 2026-12-11 | Bigger boards (page columns 190 / 680 / 480); shelf boards now turn a full 360° to the newer board (WAAPI on each slot, face swapped edge-on, 70ms ripple) and keep the old list dimmed until the new one is fully scored (2.5s cap); lobby "Your opponent" Elo ruler (Stockfish `UCI_LimitStrength` + `UCI_Elo` 1320-3190, top = full strength) | Done. Backend: `engine.WithElo`, `Game.Elo`, `TestEloReachesTheEngine`. Not re-reviewed with ponytail/impeccable critique yet. |
| 6 | 2026-12-11 | design skills (impeccable detect, ui-ux-pro-max, emil-design-eng, design-taste-frontend) + ponytail review of steps 5-6 | detect: 0 findings. Review: chess squares are not keyboard-focusable (pre-existing; checkers is); shelf is empty after a page reload mid-search; promotion is always a queen. | Not fixed (listed in Next up). Click-select, live shelf, checkers and 390px layout checked in headless Chrome. |

## Verified so far

- `go test -race ./...` passes (in the cloud sandbox, with Stockfish 16).
- 2026-12-11 on Windows: `go vet` clean, `go test ./...` passes (no gcc here, so no `-race`); `npm run lint` and `npm run build` pass.
- Frontend `npm run lint` and `npm run build` pass.
- Played moves of both games through the UI and API; AI replies arrive over WebSocket.
- Not yet verified: MongoDB store against a live database; build on this Windows machine.
- `go.sum` and `package-lock.json` were not copied; run `go mod tidy` and `npm install` once.

## Next up

- Keyboard play for the chess board (react-chessboard squares are not focusable).
- Promotion picker; checkers candidates on the shelf; resend the latest shelf to a late WebSocket subscriber.
- Parcheesi: shelf of options for the human, a stronger AI (it is a 1-move heuristic), pawn click path and win screen checked in a browser, `-race` run.
- Friends vs friends (seats and names) and more games on the shelf of games.
- Run the first review round once the skills are installed.
- Connect MongoDB (planned, see the Database plan in memory.md): run the existing Mongo stores for games and users against a live database, then make the social writes atomic.
- Known gaps (see README): chess threefold repetition, checkers draw rule,
  promotion picker, checkers transposition table / move ordering.
