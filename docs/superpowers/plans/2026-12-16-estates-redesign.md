# Estates Redesign Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make Estates turns followable (events played one at a time), money traceable (a ledger), add a 16-card Fortune deck, and give the board, pieces, dice tray and deeds a new look.

**Architecture:** The Go engine records every state change as an `Event` in the position (`Log`, last 40, with a `Seq`). A browser "director" replays events onto a presented copy of the state at a readable pace and snaps to the server state when the queue is empty. A seeded `Deck` supplies Fortune cards; `View` hides it like `Rng`.

**Tech Stack:** Go 1.26 (`backend/internal/engine/estates`), React + TypeScript + Vite (`frontend/src`), `node --test` for TS tests.

**Spec:** `docs/superpowers/specs/2026-12-16-estates-redesign-design.md`

## Global Constraints

- Project rules (`CLAUDE.md`): every 3 tasks run the review (`/review-checkpoint`: design skills for `frontend/` changes, `ponytail:ponytail-review`, `ponytail:ponytail-audit`); update `progress.md` and `memory.md`; run `go vet ./...` and `go test ./...` (`-race` if gcc exists) before calling backend work done; `npm run lint`, `npm run build`, `npm test` for the frontend.
- Design work (any `frontend/` look, layout, copy, motion) invokes all five skills: `impeccable` (context, concept-seed), `ui-ux-pro-max` (search), `emil-design-eng`, `design-taste-frontend`, `stageshow`. No everything-in-panels, cards and plain buttons.
- Own names only: "Monopoly" and its streets are trademarks; card text is Estates' own wording.
- `Apply` stays pure: dice and deck come from the seed in the position. `View` zeroes `Rng` and `Deck`.
- Pass state by value across goroutines; no new shared mutable state.
- Board data lives in `board.go` and `estates.ts`; keep in step.
- Left out this round: auctions, trading, manual raise-money screen, Get-Out-of-Jail-Free card, house supply limit, 3D.
- Dev servers: frontend `:2305`, backend `:2306` (`API_URL=http://localhost:2306`; 8080 is blocked on this machine).

## Review Focus

- A game stored before this change (position with no `Log`/`Deck`) must still load and play. (Task 1)
- Two or more moves arriving in one update (AI right after the human) play in order with none lost. (Task 3)
- A player bankrupted by a card or by rent: the ledger shows the partial payment, then the transfer. (Tasks 1, 2)
- A back-three-squares card landing on another Fortune square, on Go To Jail, or on a tax square must resolve and terminate. (Task 2)
- Page reload mid-turn or a second browser: no replay of old events, just the server state. (Task 3)

---

### Task 1: Engine event log

**Files:**
- Create: `backend/internal/engine/estates/events.go`, `backend/internal/engine/estates/events_test.go`
- Modify: `backend/internal/engine/estates/state.go` (add `Log`, `Seq`), `backend/internal/engine/estates/rules.go` (emit at every change)

**Interfaces:**
- Produces: `type Event struct { Seq int; Kind string; P, To, Sq, Amount, Card int; Why string; Dice [2]int }` (JSON tags `seq,kind,p,to,sq,amount,card,why,dice`, zero values omitted except `seq`,`kind`,`p`); `func (s *State) emit(e Event)` (assigns `Seq = s.Seq+1`, appends, trims `Log` to the last 40); `State.Log []Event`, `State.Seq int`. Event kinds and meaning (`To == -1` is the bank):
  `roll{P,Dice}`, `move{P,Sq(from),To(to)}`, `collect{P,Amount,Why}` (bank pays P), `pay{P,To,Amount,Why}` (actual amount moved, may be less than owed), `buy{P,Sq,Amount}`, `build{P,Sq,Amount}`, `sell{P,Sq,Amount}`, `mortgage{P,Sq,Amount}`, `unmortgage{P,Sq,Amount}`, `jail{P}` (to square 10, try 1), `jailtry{P}` (failed roll, try +1), `free{P}`, `bankrupt{P,To}` (all P's squares to `To`, or to the bank with mortgages cleared), `turn{P}`, `win{P}` (P = -1 for a tie).
- Consumes: existing `State`, `pay`, `raise`, `move`, `land`, `roll`, `apply`, `endTurn`.

- [ ] **Step 1: Write the failing tests** in `events_test.go`: `TestEventsReplayToTheSameState` plays 200 seeded AI games (reuse the loop shape of `TestAIGamesFinishAndKeepTheRules`), and for each move replays `s.Log` events with `Seq` above the previous `Seq` onto a copy of the previous state using a test-only `replay(prev State, evs []Event) State` that applies each kind as defined above (tracking `Pos`, `Cash`, `Owner`, `Houses`, `Mort`, `Jail`, `Turn`, `Dice`), then asserts `reflect.DeepEqual` on those fields with the new state. `TestLogIsCappedAt40` (play until `Seq > 60`, assert `len(Log) == 40` and `Log[39].Seq == Seq`). `TestOldPositionWithoutLogLoads` (JSON of a fresh state with `log`/`seq` keys deleted parses, `Seq == 0`).
- [ ] **Step 2: Run** `cd backend; go test ./internal/engine/estates -run "Events|Log|OldPosition"` — expect FAIL (undefined `Event`).
- [ ] **Step 3: Implement** `Event`, `emit`, the two `State` fields in `events.go`/`state.go`. Add `emit` calls: `roll` in `roll()`; `move` plus `collect "Go"` in `move()`; `pay` in `pay()` (actual amount, `Why` passed in as a new parameter `why string`; update all callers: `"rent: "+name`, `"tax"`, `"jail fine"`), `sell`/`mortgage` with `Why`-less events inside `raise()`; `bankrupt` at the end of the bankrupt branch of `pay()`; `buy`/`build`/`sell`/`mortgage`/`unmortgage`/`jail-pay` (`pay` to bank) in `apply`; `jail` in `sendToJail`; `jailtry`/`free` in `roll`; `turn` in `endTurn` after `Turn` is set (skip when `over()`); `win` once when `result()` first reports over, emitted at the end of `apply`. Keep `parse` unchanged (missing fields decode as empty).
- [ ] **Step 4: Run** `go vet ./... ; go test ./internal/engine/estates` — expect PASS (existing tests included; fix any caller of `pay` whose signature changed).
- [ ] **Step 5: Commit** `git add backend docs/superpowers && git commit -m "estates: record every change as an event in the position"`

---

### Task 2: Fortune deck and cards

**Files:**
- Create: `backend/internal/engine/estates/cards.go`, `backend/internal/engine/estates/cards_test.go`
- Modify: `state.go` (add `Deck []int`, `Drawn int`; seed the shuffle in `newState`; parse accepts empty `Deck` by seeding from `Rng`), `rules.go` (`land()` on `KFortune`), `engine.go` (`View` also sets `Deck = nil`), `board.go` doc comment (Fortune squares are live)

**Interfaces:**
- Consumes: Task 1 `emit`, `pay`, `move`, `land`, `sendToJail`.
- Produces: `type card struct { Text string; Kind string; Amount int; Sq int }`; `var cards [16]card`; `func (s *State) draw()` (takes `Deck[Drawn%16]`, `Drawn++`, emits `card{P,Card}` with the card index in `Card`, applies the effect). Effects by `Kind`: `collect` (bank pays), `fine` (pay bank), `goto` (advance to `Sq`, collecting Go if passing, then `land()`), `back` (move back `Amount` squares, then `land()`), `jail`, `each-collect` (every active other player pays P `Amount`), `each-pay` (P pays each active other player `Amount`), `repairs` (pay bank `Amount` per house, `4*Amount` per hotel; hotel is `Houses==5`). The 16 cards: 3 `collect` (50, 100, 150), 3 `fine` (30, 50, 100), goto Go, goto Gopher Gardens (square 11), goto Channel Station (5), back 3, jail, each-collect 25, each-pay 25, repairs 25, one more `collect` 20, one more `fine` 20. Card text is original wording, one line, naming the amount.

- [ ] **Step 1: Write the failing tests** in `cards_test.go`: `TestDeckHasSixteenDistinctCards`; `TestFortuneSquareDrawsAndRecordsTheCard` (place player 0 two squares before square 2, roll fixed dice, assert a `card` event, `Drawn == 1`); one table test `TestCardEffects` with a case per `Kind` setting `Deck[0]` to that card then landing (assert cash, position, jail); `TestBackThreeCanLandOnFortune` (player at 36 draws back-3, lands on 33 Fortune, draws again, ends in a settled phase, no panic); `TestCardBankruptcy` (cash 10, `each-pay`, ends `Out` with a `bankrupt` event); `TestViewHidesTheDeck` (`View` JSON has no `deck` entries and `rng` 0); `TestOldPositionGetsADeck` (position JSON without `deck` parses, `len(Deck)==16`); extend Task 1's replay test to still pass over games that draw cards.
- [ ] **Step 2: Run** `go test ./internal/engine/estates -run "Deck|Fortune|Card|View"` — expect FAIL.
- [ ] **Step 3: Implement** `cards`, `draw`, the seeded shuffle (Fisher–Yates using `s.next()` in `newState`; for an old position, shuffle from a copy of the generator so `Rng` is not advanced), and hook `KFortune` into `land()` before `settle()`. Guard recursion: `back` landing on Fortune just draws again (the deck advances, so it ends).
- [ ] **Step 4: Run** `go vet ./... ; go test ./...` (add `-race` if gcc exists) — expect PASS, including the old AI-games rule checks.
- [ ] **Step 5: Commit** `git add backend && git commit -m "estates: Fortune deck with 16 cards, hidden from the browser"`

---

### Task 3: Frontend types, director, ledger (plain look)

**Files:**
- Create: `frontend/src/estatesDirector.ts`, `frontend/src/estatesDirector.test.ts`, `frontend/src/Ledger.tsx`
- Modify: `frontend/src/estates.ts` (`EstatesPosition` gains `log: EstateEvent[]`, `seq: number`, `drawn: number`; export `EstateEvent` and `CARD_TEXT: string[]` mirroring `cards.go`), `frontend/src/EstatesGame.tsx` (drop `describeMove`-based log, use the director), `frontend/src/index.css` (ledger rules only; real look comes in Task 4)

**Interfaces:**
- Consumes: Task 1 and 2 event shapes (JSON keys `seq,kind,p,to,sq,amount,card,why,dice`).
- Produces: `type Presented = { pos: number[]; cash: number[]; owner: number[]; houses: number[]; mort: boolean[]; jail: number[]; turn: number; dice: [number, number] }`; `function applyEvent(s: Presented, e: EstateEvent): Presented` (pure, mirrors Task 1's kind table); `function presentedOf(p: EstatesPosition): Presented`; `function beatMs(e: EstateEvent, reduced: boolean): number` (roll 1400, move 220 per square travelled, money and property 900, card 1800, turn 400; 40% of that when `reduced`); `function useDirector(pos: EstatesPosition | null): { shown: Presented; playing: EstateEvent | null; busy: boolean; ledger: LedgerLine[] }` (queue of events with `seq` above the last seen; first position seen is shown as is with no replay; when the queue empties `shown` snaps to `presentedOf(pos)`); `type LedgerLine = { seq: number; text: string; delta: Record<number, number>; balance: number[] }`; `function describeEvent(e: EstateEvent, names: string[], seats: Seat[]): string` (text such as "Mia pays Sam $50 rent, Pointer Lane").

- [ ] **Step 1: Write the failing tests** in `estatesDirector.test.ts` (node test): `applyEvent` per kind (pay with `to=-1`, pay to a player, `bankrupt` handing squares to a player and to the bank, `buy`, `build`, `move`, `jail`); `replaying a recorded game ends equal to the server state` using a fixture `frontend/src/estates.fixture.json` generated once from the Go test helper (add a tiny Go test `TestWriteFixture`, skipped unless `ESTATES_FIXTURE=path` is set, that writes the start state and the events of one seeded 30-move game); `beatMs` values; `describeEvent` for rent, card, bankrupt.
- [ ] **Step 2: Run** `cd frontend; npm test` — expect FAIL (module missing).
- [ ] **Step 3: Implement** the director module (pure functions in `estatesDirector.ts`; the hook in the same file), `Ledger.tsx` (an ordered list, newest on top, each line text plus each seat's balance beside it, plain styling), and wire `EstatesGame.tsx`: pieces, cash and houses read from `shown`, actions disabled while `busy`, `describeMove` and the old log removed (delete dead code). `prefers-reduced-motion` feeds `reduced`.
- [ ] **Step 4: Run** `npm test ; npm run lint ; npm run build` — expect pass (3 old lint warnings are known). Then open `http://localhost:2305`, start an Estates game, and watch one full round: events appear one by one, buttons stay disabled until the queue empties, ledger lines match cash changes.
- [ ] **Step 5: Commit** `git add frontend backend && git commit -m "estates: director plays events one at a time, with a money ledger"`
- [ ] **Step 6: Review checkpoint** (tasks 1–3): run `/review-checkpoint`; fix findings; log in `progress.md`; add the event log, deck and director notes to `memory.md` (also replace the "Left out on purpose" line about cards).

---

### Task 4: The look: board, pieces, dice tray (stop for the user)

**Files:**
- Modify: `frontend/src/EstatesGame.tsx`, `frontend/src/index.css`
- Create: `frontend/src/Pieces.tsx` (four figures), `frontend/src/DiceTray.tsx`

**Interfaces:**
- Consumes: `useDirector` (`shown`, `playing`, `busy`), `Presented`.
- Produces: `<Piece seat={Seat} />` (hat, car, boat, dog; each with its own hop keyframes and an idle); `<DiceTray dice={[number,number]} rolling={boolean} doubles={boolean} canRoll={boolean} onRoll={() => void} />` (the roll button is the tray's lid; doubles called out).

- [ ] **Step 1: Invoke the five design skills** in this order and record what each decided in `progress.md`: `impeccable` (context, then concept-seed for the board and tray), `ui-ux-pro-max` (search for board-game and tabletop styles, type pairings), `emil-design-eng`, `design-taste-frontend`, `stageshow`. The look stays in the game-box world of the other games unless the user says otherwise.
- [ ] **Step 2: Build** the new board surface and bands, the four pieces, the dice tray with the tumble synced to the `roll` beat, and the dice-area layout (tray beside the player to move, not a panel).
- [ ] **Step 3: Verify** `npm run lint ; npm run build ; npm test`; look at 1440 and 390 wide at `http://localhost:2305` in a real browser (screenshot both).
- [ ] **Step 4: Stop and show the user** the screenshots and the live page; wait for approval or redirection before Task 5. Do not start Task 5 without it.
- [ ] **Step 5: Commit** `git add frontend && git commit -m "estates: new board, pieces and dice tray"`

---

### Task 5: Deeds and the Fortune card reveal

**Files:**
- Create: `frontend/src/Deed.tsx`, `frontend/src/FortuneCard.tsx`
- Modify: `frontend/src/EstatesGame.tsx`, `frontend/src/index.css`

**Interfaces:**
- Consumes: `BOARD`, `rentNow`, `shown`, `playing`, `CARD_TEXT`.
- Produces: `<Deed sq={number} owner={number|-1} houses={number} mortgaged={boolean} />` (a printed title card: colour band, rent table with the current row lit, owner, houses; shown on hover or select and on landing; stations and utilities have their own layouts); `<FortuneCard card={number|null} />` (flips over the board centre while a `card` event is `playing`, shows `CARD_TEXT[card]`, then leaves as the effect events play).

- [ ] **Step 1: Re-run the design skills' relevant parts** (`impeccable` critique on the Task 4 result, `emil-design-eng` for the flip, `stageshow` for card and deed craft) and note the decisions in `progress.md`.
- [ ] **Step 2: Build** `Deed` and `FortuneCard`; the card event beat (1800 ms) covers flip, read, leave. Keyboard: deeds reachable by focus; Escape closes the pinned deed.
- [ ] **Step 3: Verify** by playing in the browser until a Fortune card is drawn and a property is bought; check tab focus, 390 px, reduced motion (card appears without the flip, order unchanged). `npm run lint ; npm run build ; npm test` pass.
- [ ] **Step 4: Commit** `git add frontend && git commit -m "estates: title-card deeds and Fortune card reveal"`

---

### Task 6: Money flow and standings data (engine)

**Files:** Create `backend/internal/engine/estates/stats.go`, `stats_test.go`. Modify `state.go` (`Flow`, `Worth`), `events.go` (`emit` calls `s.track(e)`), `rules.go` (`endTurn` records `Worth` when `Round` rises; `newState` records round 1).

**Interfaces:**
- Produces: `type Flow struct { In, Out [7]int }` (JSON `in`, `out`); `State.Flow []Flow` (per seat); `State.Worth [][]int` (per round, per seat); `var flowCats = [7]string{"salary","rent","cards","sales","tax","property","buildings"}` (index = position in the arrays); `func (s *State) track(e Event)`. `parse` gives old positions zeroed `Flow` and `Worth` seeded with the current net worth.

- [ ] **Step 1: Failing tests:** `TestFlowAddsUp` (60 seeded AI games: after every move, for every seat, `Cash == 1500 + sum(In) - sum(Out)`; this is the invariant); `TestFlowCategories` (rent paid shows in the payer's `Out[rent]` and the owner's `In[rent]`; Go salary in `In[salary]`; tax in `Out[tax]`; buy in `Out[property]`; build in `Out[buildings]`; selling a house in `In[sales]`); `TestWorthGrowsByRound` (`len(Worth) == Round` after play, each row has one entry per seat, row 0 is 1500 each); `TestOldPositionGetsFlow`.
- [ ] **Step 2: Run** `go test ./internal/engine/estates -run "Flow|Worth"` — expect FAIL.
- [ ] **Step 3: Implement** `track` (map each money event to its category and side: `collect` why "passing Go" salary else cards; `pay` to a seat rent (payer out, payee in), to the bank by why: tax names and "jail fine" tax, "Fortune..." cards; `buy` property; `build` and `unmortgage` buildings; `sell` and `mortgage` sales); `Worth` appended using `netWorth`.
- [ ] **Step 4: Run** `go vet ./... ; go test ./...` — expect PASS (the Task 1 replay test is unaffected).
- [ ] **Step 5: Commit** `git add backend && git commit -m "estates: money flow and net worth by round"`

---

### Task 7: Standings and money-flow panels (UI)

**Files:** Create `frontend/src/Standings.tsx`, `frontend/src/MoneyFlow.tsx`. Modify `estates.ts` (`flow`, `worth` in `EstatesPosition`, `FLOW_CATS`), `EstatesGame.tsx`, `index.css`; fixture and tests as needed.

**Interfaces:** `<Standings pos seatNames />` (net-worth bars with the leader marked, and a line chart of `worth` by round, direct labels at the line ends, piece icon per line); `<MoneyFlow pos name />` (per player: in-bars to the left, out-bars to the right by category, net figure). Both read the director-shown cash so numbers match what the table shows.

- [ ] **Step 1:** Load the `dataviz` skill and the five design skills; write down the choices in `progress.md`.
- [ ] **Step 2:** Build both panels (left column under the ledger; right column under your deeds); a test for the net-worth helper `worthOf(pos, seat)` in `estates.ts` (equals the Go `netWorth`) and one for the chart's point list.
- [ ] **Step 3:** Verify in Chrome at 1440 and 390 after several rounds; `npm run lint ; npm run build ; npm test` pass.
- [ ] **Step 4: Commit** `git add frontend && git commit -m "estates: standings and money-flow panels"`
- [ ] **Step 5: Review checkpoint** (tasks 5-7): `/review-checkpoint`; fix; log.

---

### Task 8: Get-Out-of-Jail-Free card (engine, then UI)

**Files:** Modify `cards.go` (card 7 becomes `{"jailfree", 0, 0, "Get Out of Jail Free. Keep this card until you need it."}`; `draw` skips a held jail-free card and keeps one drawn), `state.go` (`JailCards []int` per seat), `rules.go` (move `jail-card`, legal when `Jail[p] > 0 && JailCards[p] > 0`; emits `free` with `why: "card"`), `cards_test.go`, frontend `estates.ts`, `estatesDirector.ts` (`free` with why "card" frees without a fine), `EstatesGame.tsx` (a "Use your card" action; a small card shown under your name while you hold one).

- [ ] **Step 1: Failing tests:** `TestJailFreeCardIsKeptAndUsed` (draw it, `JailCards[p] == 1`; in jail the move is legal and frees without paying; the count returns to 0), `TestHeldCardIsSkipped` (while held, the next draw is the following card), `TestCardReturnsToTheCycleOnceUsed`, and the replay test still passes.
- [ ] **Step 2:** Run, expect FAIL. **Step 3:** Implement. **Step 4:** `go vet ./... ; go test ./...` and `npm test`, `npm run build`, a browser check of drawing and using it. **Step 5:** Commit `git commit -m "estates: Get Out of Jail Free card"`.

---

### Task 9: Auctions (engine and AI)

**Files:** Create `backend/internal/engine/estates/auction.go`, `auction_test.go`. Modify `state.go` (`Auction *Auction`, phase `auction`), `rules.go` (`land` and `pass` start an auction; `legal` and `apply` handle `bid:N`, `fold`), `ai.go` (bidding), `events.go` (kinds `auction`, `bid`, `fold`).

**Interfaces:** `type Auction struct { Sq, Bid, Leader, Turn int; In []bool }` (JSON lower case); moves `bid:<n>` and `fold`; `func (s *State) startAuction(sq int)`; `func (s *State) valuation(p, sq int) int` (price; +30% if it completes p's colour set; +20% if it stops an opponent one short; capped at `Cash[p] - reserve`). Rules: bidders act in seat order starting after the roller; a bid is at least `Bid + 10` and at most your cash; a player who cannot raise is folded automatically; ends when one bidder is left (they pay `Bid`, or nobody bids: no sale) or everyone has folded; the roller's turn then continues as if they had passed. `Turn` is the bidder to act, so `SideToMove` returns that seat while `phase == auction`.

- [ ] **Step 1: Failing tests:** `TestPassStartsAnAuction`, `TestHighestBidderWins` (two AIs and a human, the winner pays and owns, events `auction`, `bid`, `buy` in order), `TestNobodyBidsLeavesTheSquareWithTheBank`, `TestBidLimits` (below minimum or above cash refused), `TestBrokeBidderIsFolded`, `TestAuctionTurnOrder` (`SideToMove` follows `Turn`), `TestAIAuctionsTerminate` (AI games with auctions still end and keep `checkRules`), and the Task 1 replay test extended with `auction`, `bid`, `fold`.
- [ ] **Step 2:** Run, expect FAIL. **Step 3:** Implement. **Step 4:** `go vet ./... ; go test ./...`. **Step 5:** Commit `git commit -m "estates: auctions"`.

---

### Task 10: Auction UI

**Files:** Create `frontend/src/AuctionBlock.tsx`. Modify `estates.ts` (`auction` in `EstatesPosition`, `phase` union gains `'auction'`), `estatesDirector.ts` (kinds `auction`, `bid`, `fold`; beat times 900 / 700 / 500), `EstatesGame.tsx`, `index.css`.

**Interfaces:** `<AuctionBlock auction pos name canAct onBid onFold />`: the deed of the square on the block, the current bid and leader, bidders still in, quick-bid buttons (+10, +50, +100, a custom amount field with a visible label) and Fold; keyboard operable; the status line says whose turn it is. The AI's bids play through the director one at a time.

- [ ] **Step 1:** Re-run the design skills' relevant parts; note decisions in `progress.md`.
- [ ] **Step 2:** Build; extend the fixture (`TestWriteFixture`) so the director test replays an auction.
- [ ] **Step 3:** Verify in Chrome: decline a property and play an auction through against two AIs; `npm run lint ; npm run build ; npm test`.
- [ ] **Step 4: Commit** `git add frontend backend && git commit -m "estates: auction block"`

---

### Task 11: Polish, responsive check, docs, final review

**Files:**
- Modify: `frontend/src/EstatesGame.tsx`, `frontend/src/index.css`, `README.md` (Estates rules: Fortune cards), `memory.md`, `progress.md`, `frontend/src/Rules.tsx` (Estates rules text mentions the Fortune deck)

- [ ] **Step 1: Pacing pass:** play three full games against 1 and 3 AIs; adjust `beatMs` so nothing is missed and nothing drags; add a "skip to latest" key (Space) that finishes the queue instantly.
- [ ] **Step 2: Edge checks** from Review Focus: reload mid-turn (no replay), two browsers on one friends game, a bankruptcy by card, end screens (win, tie, bankrupt), 390 px and 1024 px layouts.
- [ ] **Step 3: Docs:** update `Rules.tsx`, `README.md`, `memory.md`, `progress.md`.
- [ ] **Step 4: Verify** `cd backend; go vet ./... ; go test ./...` and `cd frontend; npm run lint ; npm run build ; npm test`.
- [ ] **Step 5: Final review:** `/review-checkpoint` (tasks 4–6, all five design skills on the diff), fix findings, log them.
- [ ] **Step 6: Commit** `git add -A && git commit -m "estates: pacing, edge cases, docs"`

---

## Self-review

- **Coverage:** events and ledger (1, 3); pacing and director (3, 6); deck and cards (2, 5); distinct pieces and dice tray (4); deeds (5); look checkpoint with the user (4); docs and reviews (3, 6).
- **Names** match across tasks: `Event`, `emit`, `Log`, `Seq`, `Deck`, `Drawn`, `draw`, `applyEvent`, `presentedOf`, `beatMs`, `useDirector`, `Presented`, `LedgerLine`.
- **Proportion:** bodies left to the implementer; only signatures, event tables and values appear.
