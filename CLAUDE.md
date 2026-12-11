# CLAUDE.md — GopherBoard

GopherBoard is a web app for playing chess and checkers against an AI. The
backend is Go and the main goal of the project is **learning Go concurrency**
(goroutines, channels, worker pools, `context` deadlines, the race detector).
Prefer clear, well-commented concurrent code over clever code.

## Working rules (read first)

1. **Every 3 steps, review.** After every 3 completed steps of work, stop and
   run the user's installed skills:
   - a **design review** skill on any UI or architecture you changed, and
   - a **code review** skill on the diff since the last review.
   Fix what they find before starting the next 3 steps. Use the skills the
   user has installed; skill names are listed below once installed. The
   `/review-checkpoint` command runs this review.
   - Design review skills (run for any `frontend/` change): all five from
     rule 2: `impeccable` (critique/audit), `ui-ux-pro-max`, `emil-design-eng`
     (interaction polish), `design-taste-frontend` (anti-generic look) and
     `stageshow` (framing and craft of product-UI imagery).
   - Code review skill: `ponytail:ponytail-review` (the diff since the last review)
   - Dead-code / dead-file check: `ponytail:ponytail-audit` (run at every
     review; it reports what to delete, nothing is deleted without approval)
2. **Design work always uses the user's five design skills, every time.**
   They are: Emil Kowalski (`emil-design-eng`), the taste skills
   (`design-taste-frontend`), `impeccable`, `stageshow` and ui/ux pro max
   (`ui-ux-pro-max`). Before designing or changing anything in `frontend/`
   (layout, look, interaction, copy, motion), invoke all five and follow them
   while building, not only at review: run impeccable's `context` (and its
   `concept-seed` flow for a new look), ui-ux-pro-max's search tool, and apply
   stageshow's framing and craft rules to any product-UI imagery such as the
   thinking-shelf boards. The user dislikes basic design (everything in
   panels, cards or plain buttons): use real composition, typography and
   material from the product's world instead.
3. **Keep `progress.md` current.** Update it when a step starts or finishes,
   and log each review (date, skill, findings, fixes).
4. **Keep `memory.md` current.** Record decisions, conventions and gotchas a
   future session would otherwise have to rediscover. Don't duplicate this file.
5. Run `go test -race ./...` before saying backend work is done.
6. Never share mutable state between goroutines without a channel, mutex or
   atomic. Pass boards/positions by value.

## Build and run

Prerequisites: Go 1.26+, Node 20+, Stockfish on `PATH` (or set
`STOCKFISH_PATH`), Docker only if you want MongoDB.

```powershell
# MongoDB (optional; without MONGO_URI the backend uses an in-memory store)
docker compose up -d mongo

# Backend: http://localhost:8080
cd backend
$env:MONGO_URI = "mongodb://localhost:27017"   # optional
$env:STOCKFISH_PATH = "C:\path\to\stockfish.exe" # if not on PATH
go run ./cmd/server

# Frontend: http://localhost:5173 (proxies /api and the WebSocket to :8080)
cd frontend
npm install
npm run dev
```

First run after cloning: `cd backend; go mod tidy` (creates `go.sum`) and
`cd frontend; npm install` (creates `package-lock.json`).

### Checks

```powershell
cd backend;  go vet ./... ; go test -race ./...
cd frontend; npm run lint ; npm run build
```

The race detector needs cgo (a C compiler such as gcc from MSYS2 on Windows).
If it's missing, run `go test ./...` and note it in `progress.md`.

## Conventions

- Positions are strings: FEN for chess; `"<b|w>:<32 chars of . b B w W>"` for
  checkers (Black on top, moves first). Moves: UCI for chess (`e2e4`),
  1-based square numbers for checkers (`9-13`, `9x18x27`).
- The server is the authority on legality; the frontend only pre-checks.
- New games implement `engine.Engine` and are registered in `cmd/server/main.go`.
- Config is environment variables only (see README).

## graphify

This project has a knowledge graph at graphify-out/ with god nodes, community structure, and cross-file relationships.

Rules:
- When graphify-out/graph.json exists, run `python -m graphify query "<question>"` before your first grep, search or source-file read for a codebase question, and put this rule in every subagent prompt that explores code. Read raw files only for lines the graph or an earlier read already located. Use `python -m graphify path "<A>" "<B>"` for relationships and `python -m graphify explain "<concept>"` for focused concepts. When the answer is under a Markdown heading, `python -m graphify section "<heading>"` prints that section's text, so the .md need not be opened. These return a scoped subgraph, usually much smaller than GRAPH_REPORT.md or raw grep output.
- If graphify-out/wiki/index.md exists, use it for broad navigation instead of raw source browsing.
- Read graphify-out/GRAPH_REPORT.md only for broad architecture review or when query/path/explain do not surface enough context.
- After modifying code, run `python -m graphify update .` to keep the graph current (AST-only, no API cost).
- A committed graphify-out/graph.json is rewritten whole on every build, so a large diff to it in a pull request is expected. Do not flag it as churn or suggest skipping the graph rebuild or its hooks.
