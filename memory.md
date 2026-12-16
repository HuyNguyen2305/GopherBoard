# Memory

Decisions, conventions and gotchas for future sessions. Keep entries short and
dated. Build steps and file layout live in CLAUDE.md, not here.

## Decisions

- 2026-12-11: Name is GopherBoard. GitHub repo: HuyNguyen2305/GopherBoard.
- 2026-12-11: Backend framework Gin, not Fiber: Fiber reuses its request
  context, which is risky when handing work to goroutines.
- 2026-12-11: WebSocket library coder/websocket. The socket is server -> client
  only; moves go through POST so validation lives in one place.
- 2026-12-11: Chess AI = Stockfish over UCI in a process pool. BestMove scores
  every legal move in parallel (`searchmoves`), a teaching design; a single
  multi-threaded search would be stronger per CPU second.
- 2026-12-11: Checkers rules and search are hand-written (English draughts).
- 2026-12-11: MongoDB, one document per game (type, players, moves, position).
  No MONGO_URI = in-memory store.
- 2026-12-11: Frontend React + TS + Vite; react-chessboard v5 + chess.js;
  CSS-grid checkers board.

## Working preferences

- Use the user's installed skills for design review and code review after
  every 3 steps (see CLAUDE.md). Code review = `ponytail:ponytail-review`;
  dead-code / dead-file check = `ponytail:ponytail-audit` (report only).
  The user's five design skills are emil-design-eng, design-taste-frontend,
  impeccable, stageshow and ui-ux-pro-max: use ALL of them on every design task
  (not only at review), see CLAUDE.md rule 2. PRODUCT.md holds the product record.
- Work directly in this folder; no zip deliveries.

## Gotchas

- Server listens on `localhost` by default (`BIND_ADDR`); there is no login.
- A timed-out chess/checkers AI search plays the first legal move instead of leaving the game stuck; `Service.Resume` restarts AI for games saved mid-search.
- `Pool.Search` replaces a Stockfish process on ANY error (a stale `bestmove` would corrupt the next search).
- Port 8080 is used by another program on this machine: run the backend with `PORT=2305` and the frontend with `API_URL=http://localhost:2305`.
- Stockfish (official sf_19 universal build) lives in `tools/stockfish/stockfish.exe`, git-ignored; set `STOCKFISH_PATH` to it (the Makefile does).
- Design: cream page, oak board, burgundy `#6b1f2a`, DM Serif Display + Lora (bundled via @fontsource). No Viking theme (dropped on purpose); room for more games and for the thinking shelf.
- Thinking shelf: a Stockfish search reports each scored reply through `engine.ReportProgress` (context callback, called from the single collector goroutine); `Hub.PublishThinking` sends `{position,total,candidates}` on the same WebSocket as the game state. The client tells them apart by the `candidates` key.
- The shelf shows the HUMAN's options: `Service.EnsureAdvice` scores every legal move of the human's position in parallel (cancelled when they move, replayed to late WebSocket clients via `LatestThinking`). The AI search budget is 1s and it answers 1s after the human (`AI_TIMEOUT_MS`, `AI_DELAY_MS`).
- Look v2: "game box" world (impeccable concept-seed direction 4): burgundy felt, gilt double rules, oak board, paper scorebook; leader option largest on the shelf. Do not go back to panels and plain buttons.
- AI strength: chess games carry `Game.Elo` (0 = full). Elo > 0 makes `BestMove` run ONE Stockfish search with `UCI_LimitStrength`/`UCI_Elo` (carried by `engine.WithElo` on the ctx); full strength keeps the parallel per-move scoring. Every `Process.Search` sets its own strength, because pool processes are shared with the human's shelf scoring. Stockfish's Elo scale is its own, not a human rating.
- Elo below 1320 (Stockfish's floor, down to 800): weakest setting plus a random legal move with chance `blunderChance` (0 at 1320, 0.6 at 800), a straight-line guess, not calibrated.
- Shelf boards: each slot turns 360° (WAAPI) to the newer board; the old list stays, dimmed, until the new one is fully scored. Don't go back to remounting boards.
- Captured pieces come from replaying the moves with chess.js (`mv.captured`), never from counting pieces in the FEN: a promotion would look like a capture. Values P1 N3 B3 R5 Q9; checkers counts jumps (`x` in the move) at 1 point, men and kings not told apart.
- Game page columns are `1fr | 640px | 1fr` so the board stays on the centre line; the scorebook hugs it from the left, the shelf from the right.
- Vite's file watcher on this machine sometimes misses edits: if the page shows old UI, `touch` the file.
- Python edits on Windows: open with `newline=''` (frontend files are CRLF) and run `gofmt -w` after writing Go files.
- This machine has no gcc, so `go test -race` can't run here.

- react-chessboard v5 takes a single `options` prop (older docs show flat props).
- Vite proxy rewrites Host, so the backend's WebSocket origin check needs
  `ALLOWED_ORIGINS=localhost:5173` (the default).
- notnil/chess only sees the FEN, so threefold repetition isn't detected.

- Parcheesi (`engine/parcheesi`): Parcheesi has dice and 2-4 seats, so the engine contract is extended, not replaced. Dice are part of the position string (`turn|colours|pawns|pending|roll|dbl|dcount|rng`, a splitmix64 state inside), so `Apply` is pure and games replay. A turn is many `Apply` calls: one per die/bonus ("pawn/value", "pawn/a+b" to enter with two dice, "pass" when nothing is playable). `engine.MultiSeat` (`Seats`, `StartPositionFor`) lets the service seat 1 human + 1-3 AIs; `Game.IsAITurn()` replaced `AIColor()` so AIs chain (`playAI` restarts itself while an AI is next). Status for a win is `<colour>_won`.
- Parcheesi board: 68 ring squares, 17 per arm, arm i = colour i (red bottom, then blue, yellow, green counter-clockwise); entry = 17*arm+13; safe = entry+0/7/12; progress p: -1 nest, 0..63 ring, 64..70 home row, 71 home. The frontend rebuilds the same geometry in `parcheesi.ts` (bottom arm rotated); keep both in step.
- Frontend `Color` is white/black only; `Seat` adds the four Parcheesi colours. GameView's captured-pieces memo must skip Parcheesi (it indexes by white/black).
- Dev ports on this machine: frontend 2305 (`npm run dev -- --port 2305 --strictPort`), backend 2306 with `ALLOWED_ORIGINS=localhost:2305`; first Stockfish start can time out (10s), restart once.
- Parcheesi UI: pieces are horse heads (`HEAD`/`MANE` paths in `ParcheesiGame.tsx`), the nest is the "ranch" (hay paddock + fence), safe squares are horseshoes. The right column is a dice tray: whose turn on top, a baize well, a Roll button. The dice are already in the position; the Roll button only reveals them client-side (`rolledFor` = the position's rng). With every horse in the ranch a lone legal move (entering) plays itself after 0.9s, and a roll with no move passes itself after 1.6s; from the second move on the player chooses. Don't put the rules back on the page: the user said everyone knows them.
- Multiplayer v2 (replaced the invite-link flow): accounts live in `internal/social` (User doc holds friends, incoming `Requests` and `Invites`; PBKDF2 passwords via stdlib `crypto/pbkdf2`; stateless HMAC session cookie `gb_session`; one mutex serialises social writes, so it is single-process only). `Subscribe/Notify` is the per-user event stream behind `/api/me/ws`; `Online()` = has an open stream. Game seats: `store.Player{UserID, Open, Invited, Declined, Token}`; `Create(CreateOpts{... Invite []Guest})`, `Accept/Decline`, `CreateMatched`; `Move(ctx,id,token,userID,move)` accepts the seat token OR the owning account. Matchmaker (`internal/matchmaker`): one goroutine, channels, skips users who are no longer online; `api.OnMatch` creates the game and emits `match` events. The lobby has three modes: Against the AI / With friends / Find a match (chess and checkers). Parcheesi friends can mix with AIs in the backend; the UI offers all-AI or all-friends. Seat-less visitors only watch.
- Dominoes (hidden hands): the position sent to browsers is redacted per seat by `engine.Private.View` (other hands and the boneyard become `#N`); every route that returns a game must go through `Service.ViewFor`, and a redacted position does not parse. New routes that return a game need the same. The AI reads only its own hand. Matchmaking stays chess/checkers only (it hard-codes white/black seats).
- Dominoes UI: the line is a CSS grid of `COLS` (7) columns that snakes (`dominoes.ts` `cellAt`); a tile's cell comes from how many tiles were played on the left end (`leftPlays`), so it never moves when the line grows. The seat token must go on every request that returns a game (`seatHeaders`, WebSocket `?token=`), or the server shows that browser no hand and a stale HTTP reply could blank the rack. Seat colours for the swatches are `SEAT_HUE`. Dev ports: Chrome is driven by a small CDP script (not in the repo).
- Dominoes placing (no dragging; it was tried and dropped): `send()` records the rack tile's rect in `flight`; when the played tile mounts on the line, `land()` animates it from that rect (FLIP: translate, rotate -90 or 90 by the tile's face, scale) with the Web Animations API. The rack slides together with the same technique in a `useLayoutEffect`, keyed by `rackItems`. A tile that fits one end plays on one click. `dominoes.ts` declares its own `Seat` type because `node --test` type-checks it without the browser types that `api.ts` needs.
- Connect Four: the server's white/black are Red (moves first) and Yellow in the UI (`SIDE_NAME`). The wood is the `--grain` CSS variable (a data-URI SVG with `feTurbulence`, colour-mapped to brown; tune the `feColorMatrix` numbers to change the tone). The board is three stacked layers: a dark recess, the discs, and an oak face with round holes cut by a CSS `mask`; anything a disc draws outside its hole (a ring, a glow) is hidden by the face, so highlights go inside the disc. The position has no hidden information, so no legal-moves fetch: the client reads open columns from the grid. The AI is deliberately capped (`CONNECT4_MAX_DEPTH`=8) because Connect Four is a first-player win and depth 12 in a second is hard for a person to beat.

## Database plan (decided 2026-12-14)

The data is small and mostly about users, so a plain document store is enough. **The project will be connected to MongoDB later.** Until then it runs on the in-memory stores (no `MONGO_URI`), and a restart loses games and accounts.

- Collections: `users` (one document per account: username, salt, hash, `friends`, incoming `requests` and game `invites` embedded) and `games` (one document per game, seats carry `userId`).
- Already written but **never run against a live MongoDB**: `store.MongoStore` (games) and `social.MongoStore` (users, unique index on `key`). First job when connecting: `docker compose up -d mongo`, set `MONGO_URI`, play through sign-up, friends, an invitation and a match, and check the indexes.
- Things to revisit at that point: friend and invite changes are `read-modify-write` guarded by one process-wide mutex in `social.Service`, so with more than one server instance they need Mongo atomic updates (`$addToSet`, `$pull`) or transactions; the matchmaking queue and the event streams are in memory (single instance); sessions are stateless, so they need only a fixed `SESSION_SECRET`; abandoned "waiting for friends" games could get a TTL index.

## Estates (the Monopoly-style game)
- Own board and names on purpose: "Monopoly" and its streets are trademarks. Board data is `engine/estates/board.go`; the frontend will need a copy (`frontend/src/estates.ts`), keep both in step.
- The position is JSON (`State`). Dice come from splitmix64 seeded in the position (`rng`), so `Apply` is pure and a game replays exactly. `View` zeroes `rng`: the browser must never see the next roll.
- Debts are settled automatically (houses sold at half, then properties mortgaged, then bankruptcy to the creditor or the bank). There is no "raise money" screen in version 1.
- Left out on purpose: trading, auctions, a Get-Out-of-Jail-Free card, a house supply limit, the 10% fee when a bankrupt player's mortgaged streets change hands. Fortune cards exist (see below).
- `engine.Brisk` lets an engine say which AI moves need no thinking pause (estates: everything but `roll`; dominoes: `draw`).
- Estates UI: the board is a CSS grid (`GRID` in `estates.ts`, corners 1.55 wide) sized in `cqw` (the board is a size container), so text scales with it. Under 560 px of board the names and prices are hidden and only bands, glyphs and tokens remain; the deed then appears under the board (`.estage-below`), not in the middle (`.estage-in`). The same `stage` element is rendered in both places and CSS hides one.
- A `<button>` defaults to `align-items: flex-start` in Chrome, which collapsed the flex children of a square to zero width. `.sq` sets `align-items: stretch`.
- Events (redesign, 2026-12-16): every change goes through `State.emit` (`events.go`); the position carries the last 40 as `Log` with a `Seq`. Integers are never omitted in `Event` JSON (0 is a real seat and square). `TestEventsReplayToTheSameState` replays events over whole AI games, so a change that forgets `emit` fails it. `pay` carries the amount that actually moved (all they had, for a bankrupt payer) and is followed by `bankrupt`.
- Fortune deck: `Deck` (seeded shuffle, own generator so dice are not disturbed) and `Drawn`; cards in `cards.go`, text travels in the `card` event's `why`. `View` nils `Deck` and zeroes `Rng`. An old stored position with no deck gets one seeded from its `Rng` (the same every parse). The deck repeats every 16 draws, so players can learn the order, as in the real game.
- Browser pacing: `useDirector` (hook) plays events one at a time (`beatMs`), `estatesDirector.ts` is the pure part (`applyEvent`, `planUpdate`, `describeEvent`), tested against a game recorded by Go: `ESTATES_FIXTURE=$PWD/../frontend/src/estates.fixture.json go test ./internal/engine/estates -run WriteFixture` (run from backend/; regenerate after changing event kinds). `busy` is true while the server `seq` is ahead of the table; every click-enabling check must use it, or the page renders a new server position over an old table.
- Money flow and standings: `State.Flow` (per seat, in/out by 7 categories) is updated inside `emit` (`stats.go`), so it cannot drift: `TestFlowAddsUp` checks cash = 1500 + in - out over whole games. `State.Worth` is each seat's net worth at the start of every round (chart data). The browser keeps the same books in `applyEvent` (director), so numbers do not run ahead of the animation.
- Get Out of Jail Free: card 7. `JailCards` per seat; `draw` skips it while any seat holds it (so it returns to the cycle once used or on bankruptcy). Events `keepcard`, and `free` with why "card".
- Auctions: a pass, or landing where you cannot pay, starts one (`auction.go`). Phase `auction`; `Auction.Turn` is the bidder and `SideToMove` returns that seat (`mover()`). `legal()` lists only `fold` and the minimum bid; `apply` accepts any multiple of $10 from min to the bidder's cash (the service leaves validation to the engine). Bidders who cannot raise are folded automatically. Events `auction`, `bidder`, `bid`, `fold`, `auctionend`, then `buy` with why "auction". AI: raises by a tenth of the price up to a valuation (price, +30% if it completes or blocks a set, capped by cash minus the reserve).
- Restart the backend after any engine change when checking the page in a browser: a running server keeps the old code (the first card reveal showed blank text for this reason).
- Files written from Python on this Windows machine get CRLF; Go files then need `gofmt -w`, and exact-match edits must read in text mode.
- Jail: on the third failed roll a held Get Out of Jail Free card is spent before the $50 fine is paid (the AI used it first anyway; this makes it the same for a human).
- Estates tests: `TestAIGames` is the one loop that plays whole AI games and checks rules, replay of moves, replay of events and the money books together; add new whole-game checks there instead of a new loop. Shared pure UI maths (bid check, chart range, label spread) lives in `estates.ts` so it can be unit tested.
- Me context and hook live in `meContext.ts` (not `Me.tsx`) so the provider can hot-reload; `Dice.tsx` holds the shared `Die`.
- Local ports on this machine: Windows blocks 8080. Run the backend with `PORT=2306 ALLOWED_ORIGINS=localhost:2305` and the frontend with `API_URL=http://localhost:2306 npx vite --port 2305` (the WebSocket origin check rejects any other origin with a 403 and the page then never updates).
- Headless Chrome driver for checking the page: a CDP script over `--remote-debugging-port` (node 26 has `WebSocket`); anonymous games work: POST /api/games, then put `{color, token}` in `localStorage['gb:seat:<id>']`.

- Friends rail (`Friends.tsx`, rendered by `Shell`): docked 52px token strip at >=1400px only, expands as an overlay (never moves the page); below that the old friends dialog is the only UI. Why 1400: at 1321 Estates' left column shrinks to ~207px and seat names wrap. `.mini` is the shelf-board class, so rail buttons use `.fbtn`. File names must not differ only by case on Windows (`Friends.tsx` vs `friends.ts` broke tsc): pure helpers are in `presence.ts`.

- MongoDB: live-tested on Atlas 2026-12-16. Found and fixed two bugs in main.go (cancelled ctx before the users store; startup log printed the full URI with the password). Keep MONGO_URI in the shell environment, never in a file that is committed.

- Friends rail owns friend actions at >=1400px (add, remove with confirm, sign out, accept/decline); the header name opens it (`openFriends` checks the viewport) and the dialog remains for narrower windows. Esc / outside click close it. Header badge hidden >=1400 (rail carries it).

- Login is rate limited ("too many attempts, wait a minute"): headless test drivers that sign in repeatedly get flaky; wait 70s between runs.
