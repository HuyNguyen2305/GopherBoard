# Estates redesign: readable turns, a money ledger, Fortune cards

Status: waiting for approval. Size: a project (about 6 steps, reviews every 3).

## Why

The user plays Estates (our Monopoly-style game) and says: the board looks
sceptical and isn't fun; every pawn is the same; the game moves too fast for
them to notice anything; the property panel is plain; the dice area is
unappealing; they can't follow how money is made and lost; and they want the
Fortune cards. Cause of the last three: the server answers instantly (only
`roll` waits), and the browser guesses what happened by comparing two positions
(`describeMove`), dropping a line when two moves arrive in one update.

## Goals

1. **A turn you can follow.** Every change (roll, move, rent, tax, buy, build,
   card, jail, bankruptcy) is shown, one at a time, at a readable pace, before
   you can act again.
2. **Money you can trace.** A ledger: who paid whom, how much, why, with a
   running balance per player. Cash numbers tick up and down when the event plays.
3. **Fortune cards.** A 16-card deck on the six Fortune squares; the draw is
   visible (card turns over, effect then plays).
4. **A new look and feel** for the board, pieces, dice tray and deeds, chosen by
   running the five design skills (see Look).
5. Distinct pieces per seat (shape, not only colour).

## Non-goals (this round)

Auctions, player-to-player trading, a manual "raise money" screen (debts stay
automatic), a Get-Out-of-Jail-Free card, a house supply limit, 3D, changes to
other games.

## Anti-goals

Everything in panels, cards and plain buttons (user's standing rule). Animation
that hides information or delays you when you could act. A client that can
disagree with the server for more than a moment.

## Approaches considered

- **A. Restyle plus a card deck.** Smallest; leaves the guess-from-diff log and
  the speed problem. Rejected: does not fix pacing or money tracing.
- **B. Events from the engine, played by a client "director", with the new look
  on top.** Chosen by the user.
- **C. Full tabletop rebuild.** Largest, riskiest. Rejected.

## Design (B)

### Engine (Go, `backend/internal/engine/estates`)

- **Event log in the position.** `State` gains `Log []Event` (the last 40) and
  `Seq int`. Every state change appends an `Event{Seq, Kind, P, To, Sq, Amount,
  Why, Dice, Card}` through one helper, so rules code cannot change money
  without recording it. Kinds: `roll`, `move`, `pay` (From to To, `-1` = bank),
  `collect`, `buy`, `build`, `sell`, `mortgage`, `unmortgage`, `card`, `jail`,
  `free`, `bankrupt`, `turn`, `win`. The client plays events with `Seq` greater
  than the last one it saw, so a burst of moves loses nothing.
- **Fortune deck.** `Deck []int` (a seeded shuffle of 16 card numbers, made in
  `newState`) and `Drawn int`. Landing on a Fortune square draws
  `Deck[Drawn%16]`, then `Drawn++`, applies the effect, records a `card` event.
  `View` zeroes `Rng` and `Deck` (the next card must stay hidden, like the dice).
  Cards (all effects reuse existing money and move paths): collect from the
  bank (3), pay the bank (3), advance to Go, advance to a named street, back
  three squares (lands normally; may draw again, which terminates because the
  deck advances), go to jail, collect from each player, pay each player,
  repairs ($25 per house, $100 per hotel). Card text is Estates' own wording.
- **Old positions:** `parse` accepts a position with no `Log`/`Deck` (an old
  stored game): it gets an empty log and a deck seeded from `Rng`.
- **Pacing:** the engine stays instant. `Brisk` is unchanged; pacing belongs
  to the client, which knows how long each animation takes.

### Frontend (`frontend/src`)

- **Director.** A small reducer (`estatesDirector.ts`) applies events to a
  "presented" copy of {pos, cash, owner, houses, mort, jail, turn, dice}. A
  queue plays one event per beat (roll about 1.4 s with the dice tumbling;
  move one hop per square; money 0.9 s; card 1.8 s). Controls stay disabled
  until the queue is empty and presented state equals the server's. When it
  drains the client snaps to the server state, so a reducer slip cannot
  persist. Reduced motion shortens beats but keeps the order.
- **Ledger** replaces the guessed log: one line per money event, "Mia pays Sam
  $50 rent, Pointer Lane", with each seat's balance beside it, newest on top,
  and the figure flying from payer to payee on the board.
- **Pieces:** four distinct figures (hat, car, boat, dog), each with its own
  hop and idle.
- **Dice tray:** a felt-lined tray the dice are thrown into, a roll button
  that is the tray's lid, doubles called out.
- **Deeds:** property deeds drawn like printed title cards (colour band,
  rent table with the current row lit, owner, houses), shown on hover or
  select and when you land.
- **Fortune cards:** a card flips over the centre of the board, text and
  effect shown, then the money or move event plays.
- **Look:** decided by running, in order, `impeccable` (context, then its
  concept-seed flow), `ui-ux-pro-max` (search), `emil-design-eng`,
  `design-taste-frontend`, `stageshow` (for the product-UI imagery). A
  checkpoint: after the first rendered board and tray, I show it in the
  browser on :2305 and the user approves or redirects before the rest is
  built. The look stays within the existing game-box world of the other games
  unless the user says otherwise.

### Tests

- Go: every event matches the state change (replay events onto the start
  state, compare to the final state, over seeded random games with
  `checkRules`); the deck holds 16 distinct cards; `View` hides `Deck`/`Rng`;
  each card effect; an old position without `Log` parses.
- TS: the director reducer, applied to events from a seeded Go game
  (fixture), ends equal to the server state; a burst of events plays in order.
- Browser: play a full turn at 1440 and 390 on :2305.

## Steps (review after every 3)

1. Engine: event log + helper, tests. 2. Engine: Fortune deck and cards,
tests. 3. Frontend: types, director, ledger (plain look), tests. *(review)*
4. Look: board, pieces, dice tray (show the user first). 5. Deeds and the
card reveal. 6. Polish, responsive check, docs (`memory.md`, `progress.md`).
*(review)*

## Left to the builder

Exact card list and amounts (balance against $1500 start), beat timings,
piece artwork, the visual direction inside the stated constraints.

## Risks

Position JSON grows by about 3 KB (the log); the `Log` cap bounds it. The
client reducer duplicates a little engine logic; the snap-to-server check
contains it.
