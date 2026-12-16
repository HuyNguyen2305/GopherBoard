import { useRef } from 'react'
import type { GameType } from './api'

const rules: Record<GameType, { title: string; how: string[]; rules: string[] }> = {
  chess: {
    title: 'Chess',
    how: [
      'Click one of your pieces: dots show where it can go, rings show captures. Click the square to move. You can also drag.',
      'The four small boards beside the board are your best moves, scored live. Switch them off with the Recommended moves toggle.',
    ],
    rules: [
      'White moves first. Win by checkmate: the enemy king is attacked and has no escape.',
      'Bishops go diagonally, rooks in straight lines, queens both. Knights jump in an L. Kings step one square.',
      'Pawns step forward one square (two from their start) and capture diagonally. A pawn reaching the last row becomes a queen here.',
      'Castling and en passant are allowed. Threefold repetition is not detected here.',
    ],
  },
  checkers: {
    title: 'Checkers',
    how: [
      'Click a piece, then a highlighted square. When a capture is available you must take it, and the board will say so.',
      'A jump over several pieces is played as one move.',
    ],
    rules: [
      'English draughts on an 8×8 board. Black is on top and moves first.',
      'Men move one square diagonally forward onto an empty dark square.',
      'Jump over an enemy piece next to you onto the empty square behind it to capture it. Captures are compulsory, and you keep jumping if you can.',
      'A man that reaches the far row becomes a king (its move ends there). Kings move and capture both ways, one square at a time.',
      'You win when the enemy has no pieces or no legal move.',
    ],
  },
  connect4: {
    title: 'Connect Four',
    how: [
      'Click a column, or press its number key (1 to 7), to drop a disc. Hover a column to see where your disc will start.',
      'The disc falls to the lowest free place. Four lit discs in a row show the winning line.',
    ],
    rules: [
      'Seven columns, six rows. Red moves first, then you take turns dropping one disc.',
      'The first to line up four of their own discs wins: across, up and down, or on either diagonal.',
      'If the board fills with no line of four, the game is a draw.',
    ],
  },
  estates: {
    title: 'Estates',
    how: [
      'Roll the dice from the middle of the board. When you land on a street, station or utility nobody owns, buy it or pass. If you pass, or cannot pay, it goes to auction.',
      'Click any property on the board, or in your list of deeds, to read its rents. On your turn, its deed also lets you build, sell back, mortgage and lift a mortgage.',
    ],
    rules: [
      'Everyone starts with $1,500 and collects $200 each time they pass Go. Moving is by the two dice; doubles roll again, and a third double in a row sends you to jail.',
      'Landing on a property someone else owns means paying them rent. Owning every street of one colour doubles the rent on its bare streets, and lets you build houses (up to four, then a hotel). Build evenly: the street with the fewest houses comes first.',
      'Stations pay more for each one their owner has, and utilities pay a multiple of the dice. Income Tax and Luxury Tax pay the bank.',
      'In jail you may pay $50, use a Get Out of Jail Free card, roll for doubles, or roll a failed third time and pay then.',
      'A Fortune square draws the top card of a deck of 16: money from or to the bank or the other players, a move (to Go, to a street, back three squares, or to jail), repairs on your houses, or a Get Out of Jail Free card you keep until you use it.',
      'In an auction every player still in bids in turn, starting after the one who landed. A bid is a multiple of $10 that beats the last one and is no more than your cash; you can fold at any time. The last bidder left pays their bid and takes the property; if everyone folds, nobody gets it.',,
      'A mortgage pays you half the price and stops the rent; lifting it costs the loan plus a tenth. You cannot mortgage a colour while any of its streets has houses.',
      'When you owe more than you hold, buildings are sold back and properties mortgaged for you. If that is still not enough, you are bankrupt and everything goes to whoever you owed.',
      'The last player standing wins. After 100 rounds the player with the most wealth (cash, properties and buildings) wins.',
      'The ledger, standings and money flow on the sides show who earned and lost what. Left out for now: trading.',
    ],
  },
  dominoes: {
    title: 'Dominoes',
    how: [
      'Click one of your tiles on the rack: it lifts, and the ends of the line where it fits light up. Click an end to play it.',
      'When no tile fits, draw from the boneyard (the button beside the table) until one does. With the boneyard empty you pass.',
    ],
    rules: [
      'Draw dominoes with the double-six set of 28 tiles. Two players get seven tiles each; three or four players get five.',
      'Whoever is picked at random opens with any tile. After that, a tile may go on either end of the line if one of its halves matches the number on that end.',
      'You must play when you can. If you cannot, draw from the boneyard until you can play, or until it is empty and you pass.',
      'The first player with no tiles left wins.',
      'If everyone has to pass, the game is blocked: the player with the fewest pips left wins, and equal counts are a draw.',
    ],
  },
  parcheesi: {
    title: 'Parcheesi',
    how: [
      'On your turn press Roll the dice. Pick a die (when there is more than one), then click a glowing horse to move it.',
      'The first horse out of the ranch comes out by itself. A roll with no move passes by itself.',
    ],
    rules: [
      'Bring all four horses round the board and into the middle. Each die is played on its own, one horse per die.',
      'A 5, or two dice that add up to 5, brings a horse out of the ranch onto your coloured entry square.',
      'Land exactly on a lone horse of another colour and it goes back to its ranch. You get a free 20 to play.',
      'Horseshoe squares are safe: you cannot send a horse home there. Two of your horses on one square make a blockade that nobody can pass.',
      'Getting home needs an exact count and pays a free 10. Doubles let you roll again (with every horse out, play the tops and the bottoms of the dice). A third double in a row sends your furthest horse back.',
      'The first player with all four horses home wins.',
    ],
  },
}

/** A button that opens the rules of one game in a modal window. */
export function RulesButton({ game }: { game: GameType }) {
  const ref = useRef<HTMLDialogElement>(null)
  const r = rules[game]
  return (
    <>
      <button className="howto" onClick={() => ref.current?.showModal()}>How to play</button>
      <dialog
        ref={ref}
        className="rules-sheet"
        aria-labelledby="rules-title"
        onClick={(e) => e.target === ref.current && ref.current.close()} // a click on the backdrop
      >
        <h2 id="rules-title">{r.title}</h2>
        <h3 className="caps">Playing it here</h3>
        <ul>{r.how.map((t) => <li key={t}>{t}</li>)}</ul>
        <h3 className="caps">The rules</h3>
        <ul>{r.rules.map((t) => <li key={t}>{t}</li>)}</ul>
        <form method="dialog"><button className="deal" autoFocus>Got it</button></form>
      </dialog>
    </>
  )
}
