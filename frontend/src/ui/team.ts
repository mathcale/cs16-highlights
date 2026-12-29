/** The palette colour of a round's winner. */
export function winnerColor(winner: string): 'team.ct' | 'team.t' | 'text.disabled' {
  const w = winner.toUpperCase();

  if (w === 'CT' || w.startsWith('COUNTER')) {
    return 'team.ct';
  }

  return w.startsWith('T') ? 'team.t' : 'text.disabled';
}
