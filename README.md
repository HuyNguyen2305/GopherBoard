# GopherBoard

Play chess, checkers, Parcheesi, dominoes, Connect Four and Estates (a property-trading game with Fortune cards and auctions) against an AI in the browser. The backend is Go, and
the point of the project is practising Go concurrency: goroutines, channels,
worker pools, `context` deadlines and the race detector.

| Part | Tech |
| --- | --- |
| HTTP API | Go + [Gin](https://github.com/gin-gonic/gin) |
| Live updates | WebSocket via [coder/websocket](https://github.com/coder/websocket) |
| Chess rules | [notnil/chess](https://github.com/notnil/chess) |
| Chess AI | Stockfish over UCI, pool of processes started with `os/exec` |
| Checkers | Rules and alpha-beta search written by hand in Go |
| Storage | MongoDB (one document per game), or in-memory if `MONGO_URI` is unset |
| Frontend | React + TypeScript + Vite, react-chessboard + chess.js, CSS-grid checkers board |

## Run it

You need Go 1.26+, Node 20+, and Stockfish (`brew install stockfish`,
`sudo apt install stockfish`, or a binary from stockfishchess.org). Docker is
only needed for MongoDB.

```sh
make mongo       # optional: MongoDB in Docker. Skip it to use the in-memory store
make backend     # Go API on :8080
make frontend    # Vite on http://localhost:5173 (proxies /api to :8080)
```

Without MongoDB, run the backend with `cd backend && go run ./cmd/server`.
If Stockfish is not on your `PATH`, set `STOCKFISH_PATH=/path/to/stockfish`.
`make backend` also picks up `tools/stockfish/stockfish.exe` (git-ignored) when it exists.
If port 8080 is taken, run the backend with `PORT=2305` and the frontend with
`API_URL=http://localhost:2305 npm run dev`.
Without Stockfish the server still starts; checkers works and the chess AI
reports an error.

### Settings (environment variables)

| Variable | Default | Meaning |
| --- | --- | --- |
| `PORT` | `8080` | HTTP port |
| `BIND_ADDR` | `localhost` | Listen address (there is no login; set `0.0.0.0` only on a trusted network) |
| `MONGO_URI` | empty | e.g. `mongodb://localhost:27017`. Empty = in-memory store |
| `MONGO_DB` | `gopherboard` | Database name |
| `STOCKFISH_PATH` | `stockfish` | Stockfish binary |
| `STOCKFISH_POOL` | CPUs / 2 | Number of Stockfish processes |
| `STOCKFISH_DEPTH` | `10` | Depth of each candidate-move search |
| `STOCKFISH_HASH_MB` | `32` | Memory in MB for each Stockfish process |
| `SESSION_SECRET` | random each start | Signs the sign-in cookies. Set it, or everyone is signed out whenever the server restarts |
| `CHECKERS_MAX_DEPTH` | `14` | Max iterative-deepening depth for checkers |
| `CONNECT4_MAX_DEPTH` | `8` | Max iterative-deepening depth for Connect Four (the AI timeout usually stops it first; raise it for a harder opponent) |
| `AI_TIMEOUT_MS` | `1000` | Time the AI gets per move |
| `AI_DELAY_MS` | `1000` | The AI never answers sooner than this after your move |
| `MAX_CONCURRENT_AI` | CPUs | How many games can run an AI search at once |
| `ALLOWED_ORIGINS` | `localhost:5173` | WebSocket origins (comma separated) |

## API

| Method | Path | Body | Notes |
| --- | --- | --- | --- |
| `POST` | `/api/games` | `{"type":"chess"\|"checkers"\|"parcheesi"\|"dominoes"\|"connect4"\|"estates","humanColor":"white"\|"black"\|"red"\|"blue"\|"yellow"\|"green","elo":1320-3190,"opponents":1-3,"invite":["friend id", ...],"name":"..."}` | Creates a game vs the AI. `elo` is optional (chess only): 800-3190, where 1320-3190 is Stockfish's own `UCI_Elo` scale and 800-1319 is its weakest setting plus random slips; `0`, absent or `3190` means full strength |
| `GET` | `/api/games` | | Latest 50 games |
| `GET` | `/api/games/:id` | | One game |
| `GET` | `/api/games/:id/legal-moves` | | Chess: UCI (`e2e4`). Checkers: `9-13`, `9x18x27` |
| `POST` | `/api/games/:id/moves` | `{"move":"e2e4"}` | Human move. The AI replies in the background |
| `GET` | `/api/games/:id/ws` | | WebSocket: full game state on every change |

## Where the concurrency lives

Read these in order:

1. **`backend/internal/engine/engine.go`**: the `Engine` interface. Positions
   are strings and boards are values, so engines are safe to call from many
   goroutines without locks.
2. **`backend/internal/engine/checkers/search.go`**: iterative deepening. At
   each depth, one goroutine per root move, each with its *own copy* of the
   board (`Board` is an array, so assignment copies it). Results come back over
   a buffered channel. A shared `atomic.Int64` counts nodes. When the
   `context` deadline hits, the half-finished depth is discarded and the last
   complete answer is used.
3. **`backend/internal/engine/stockfish/uci.go`**: one Stockfish process, one
   reader goroutine turning stdout into a channel of lines, and `select` on that
   channel plus `ctx.Done()`. On timeout it sends `stop` and drains to
   `bestmove` so the process stays usable.
4. **`backend/internal/engine/stockfish/pool.go`**: the worker pool is just a
   buffered channel of `*Process`. Receive = borrow, send = return. Broken
   processes are replaced.
5. **`backend/internal/engine/stockfish/engine.go`**: fan-out/fan-in. One
   goroutine per legal move asks the pool for `go depth N searchmoves <move>`;
   the pool size caps real parallelism.
6. **`backend/internal/game/service.go`**: a per-game mutex (`sync.Map` of
   `*sync.Mutex`), a semaphore channel that caps concurrent AI searches across
   all games, a `sync.WaitGroup` for graceful shutdown, and the "search without
   the lock, re-check under the lock" pattern.
7. **`backend/internal/game/hub.go`**: WebSocket fan-out where `Publish` never
   blocks (slow clients just miss an intermediate state).

Run `make race` often. `TestManyGamesConcurrently` starts 20 games at once.

## Known gaps / next steps

- Chess threefold repetition is not detected (only the FEN is stored). Replay
  the `moves` array through notnil/chess to add it.
- Checkers has no draw rule yet (e.g. 40 moves without a capture or a man move).
- Promotion in the chess UI is always to a queen.
- Human vs human games: the `players` array already supports it; the service
  and UI only create human vs AI.
- A single multi-threaded Stockfish search is stronger per CPU second than the
  per-move fan-out. Try both and measure; it's a good exercise.
- Transposition table and move ordering for the checkers search.

## Tests

```sh
cd backend
go test -race ./...
STOCKFISH_PATH=$(which stockfish) go test -race ./internal/engine/stockfish/   # uses real Stockfish
```

## Credits

Parcheesi rules follow the Northwestern University *Software Construction* Parcheesi spec (users.cs.northwestern.edu/~robby/courses/395-2017-spring/parcheesi.html); the board layout is the standard one and the Go engine is written from scratch (no open-source Go Parcheesi engine was found).

## Accounts, friends and matchmaking

Players sign up with a username and password (PBKDF2-SHA256 with a random salt; the session is an HMAC-signed `gb_session` cookie, signed with `SESSION_SECRET`: set it, or everyone is signed out on each restart). Nothing else is needed for playing the AI as a guest.

| Method | Path | Notes |
| --- | --- | --- |
| `POST` | `/api/auth/register`, `/api/auth/login`, `/api/auth/logout` | `{"username","password"}`; sets the cookie |
| `GET` | `/api/me` | you, your friends (with `online`), friend requests, game invitations |
| `GET` | `/api/me/ws` | WebSocket of your events: `{"type":"changed"}` (reload `/api/me`) and `{"type":"match","gameId"}` |
| `POST` | `/api/friends/request`, `/api/friends/respond` | ask by username; `{"userId","accept"}` to answer. Two requests that cross make friends |
| `DELETE` | `/api/friends/:id` | remove a friend |
| `POST` | `/api/games` | add `"invite":[friend ids]` to keep chairs for friends (signed in; friends only). Each friend gets an invitation |
| `POST` | `/api/invites/:gameId/respond` | `{"accept":true}` seats you; the game starts when every chair is taken. Declining stops that table |
| `POST` / `DELETE` | `/api/queue` | `{"game":"chess"\|"checkers"}`: join or leave the matchmaking queue; a `match` event arrives on `/api/me/ws` |

A move is accepted from the browser that holds the seat's secret (`X-Player-Token`, guests) or from the signed-in account that owns the seat; otherwise 403. Moves before every chair is taken get 409. The recommended-moves shelf is off when more than one human plays.

Matchmaking is a single goroutine (`internal/matchmaker`) that owns one queue per game and is fed over channels, so the queues need no lock. People who closed the page while queued are skipped.

## Storage

Without `MONGO_URI` games and accounts live in memory and are lost on restart. Set `MONGO_URI` (an Atlas `mongodb+srv://` string works; allow your IP in Atlas Network Access) and games and accounts persist in the `games` and `users` collections of `MONGO_DB` (default `gopherboard`). Checked against Atlas: an account and a game survive a restart. The startup log prints only the host, never the password.
