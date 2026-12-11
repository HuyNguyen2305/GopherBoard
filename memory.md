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
