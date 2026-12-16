const PIPS: Record<number, number[]> = {
  0: [], 1: [4], 2: [0, 8], 3: [0, 4, 8], 4: [0, 2, 6, 8], 5: [0, 2, 4, 6, 8], 6: [0, 2, 3, 5, 6, 8],
}

/** One die face (0 shows a blank die), shared by Parcheesi and the Estates dice tray. */
export function Die({ n, spent, rolling }: { n: number; spent?: boolean; rolling?: boolean }) {
  return (
    <span className={`die${spent ? ' spent' : ''}${rolling ? ' rolling' : ''}`} role="img" aria-label={n ? `${n}${spent ? ', played' : ''}` : 'not rolled yet'}>
      {Array.from({ length: 9 }, (_, i) => <i key={i} className={PIPS[n].includes(i) ? 'on' : ''} />)}
    </span>
  )
}
