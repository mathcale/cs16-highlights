# Detection quality pass

## Method

- Audit: `bin/cs16hl analyze -json -detail` over the 40 most recent demos (822 min of play, 28
  round-based matches, 12 without rounds, 407 player kills). `-detail` is new: it adds rounds,
  every kill and the kill times of each highlight to the JSON.
- Visual check: 18 highlights rendered with `cs16hl render -clips` (1280x720) and inspected at
  each kill time + 0.4 s (kill feed crop, HUD, round text) plus the first and last frame. The
  server's own "Melhor do round: ... Matou N jogadores (M HS)" text was used as a second source
  for kill and headshot counts.
- Data checks over all kills: no kill after its round end, no team kill or suicide counted for
  the player, weapon names map cleanly (`grenade` is HE, `knife`, `awp`; plugin weapons such as
  `camping`, `molotov` appear only for other players).

## Before and after (40 demos)

| Metric | Before | After |
|---|---|---|
| Highlights | 99 | 97 |
| Per minute of play | 0.120 | 0.118 |
| Round-based / not | 96 / 3 | 94 / 3 |
| Triple / quad | 11 / 0 | 14 / 5 |
| Clutch | 4 | 2 |
| Round winning kill alone | 2 | 0 |
| Highlights with 3+ kills | 15 | 21 |
| Score min / median / max | 14 / 25 / 115 | 20 / 25 / 115 |
| Clip length min / median / max | 4.9 / 6.8 / 21.9 s | 4.9 / 6.9 / 24.2 s |
| Clips of 15 s or more | 1 | 5 |
| Overlapping highlights | 0 | 0 |

Kinds before: double 54, grenade 18, triple 11, knife 5, clutch 4, awp_multi 3, round winner 2,
ace 1, 5K 1. After: double 49, grenade 17, triple 14, knife 5, quad 5, awp_multi 3, clutch 2,
ace 1, 5K 1. No headshot streak (3 in a row in a round) exists in these demos: the longest run
is 2 (12 times, all already doubles). Matches with 10 or more kills and no highlight: 0.

## Visual verdicts

Kill count, killer, weapon and headshot icons all matched the data in 18 of 18 clips. Kind and
label were right in 15 of 18 before the changes; the 3 misses are fixed (see below).

| Id | Kind | Expected | Observed | Verdict | Note |
|---|---|---|---|---|---|
| 12d1ff | ace + clutch + knife | 3 kills, 2 HS xm1014, knife | same, server says 3 (2 HS) | pass | 1v3 as last T |
| 78779f | clutch | 1v2, 2 aug kills | 2 kills, server says 2 | pass | alone from 10.9 s |
| 2df076 | clutch 1v2 | 1v2 | 1 kill, a player joined T mid-round | fail, fixed | late joiner counted as an enemy |
| 0b5313 | clutch 1v2 | 1v2 | 1 kill, a CT joined mid-round | fail, fixed | same cause |
| 94d2b7 | knife + round winner | knife icon | knife icon | pass | |
| f0fe41 | grenade | HE icon | HE icon, throw visible 2 s before | pass | pre-roll is enough |
| 4c24c3 | triple (4 kills) | quad | 4 kills in feed | fail, fixed | 4.9 s pause broke the chain |
| 1bca37 | awp multi | 2 AWP kills | 2 AWP icons | pass | |
| 334b8d | 5K | 5 kills, 8v8 | 5 kills | pass | |
| facc20 | double + opening | 2 kills | 2 kills | pass | |
| df8ec9 | double + round winner | 2 kills, 1 HS | 2 kills, HS icon | pass | |
| 58feef | knife (gun game) | knife | knife | pass | no rounds |
| 9a07dc | double (no rounds) | 2 kills | 2 kills | pass | |
| e69b8d | double, de_dust2 | 2 kills | 2 kills 33 ms apart | pass | |
| 9eac6a | quad (new) | 4 kills | 4 kills over 19 s | pass | 24 s clip, not cut |
| f27e2f | quad (new) | 4 kills | 4 kills, 2 HS | pass | |
| 3f88db | triple (new) | 3 kills | 3 kills | pass | |
| 54d13a | clutch | 2 kills, alone | 2 kills, teammate dead first | pass | |

Pre-roll (3 s) shows the target or the throw before the first kill, and the last frame (about
1.5 s after the last kill) never cuts mid-action, so PreRoll and PostRoll are unchanged.

## Changes and reasons

1. `MultiKillLongWindow` (new setting, 10 s, round-based matches only). A chain of 3 or more
   kills may pause up to 10 s between kills; a double still needs 4 s. Evidence: 28 of 142
   consecutive kill pairs are 4 to 6 s apart and 3 rounds with 3 to 4 kills (one is a 4K with
   gaps of 4.9 s) were invisible or mislabelled. Result: 5 quads and 3 more triples, doubles
   unchanged. Not applied without rounds, where nothing bounds a chain (gun game).
2. Clutch enemy count is capped by the enemies that died after the player was alone, when the
   player's team won by elimination. Evidence: 2 of 4 clutches were false (see match bug below).
   It only ever lowers the count, so an incomplete kill list can hide a clutch but never
   invent one.
3. A merged clip needs at least one candidate that passes `MinScore` by itself (`clip.base`).
   Evidence: two "round winning kill + opening kill" clips (score 14) were two plain kills
   several seconds apart. The merge bonus now only rewards a real highlight.

## Known gaps

- Ace stays "every enemy of a 3 to 5 player team". With 3 enemies it is a triple that also
  ended the round (one such case, 100 plus bonuses). Not changed: no user decision.
- No headshot streak occurred, so HeadshotStreakMin 3 and the fast-headshot ideas from the
  reference parser are untested against real data.
- A round with 4 kills spaced more than 10 s (one case) still has no highlight.
- Clutch detection depends on the roster. Mid-round joiners are now kept off it (commit
  32e0b54), so a late joiner on the player's own team no longer stops `LastAlive` from firing.
  A player who leaves or moves to spectators during the round emits no death, so the roster
  still lists them: the clutch cap (change 2) stays for that case. It only shrinks a clutch, so
  a 1v2 where one enemy disconnects after the player is alone is dropped, never invented.
- Kill counts versus scoreboard frags were not re-traced (known data gap from the handoff).

## Match module bugs

- Fixed in 32e0b54: `Round.Roster` used to include players who joined a team during the
  round. They spawn dead and stay dead until the next round, so the roster counted an enemy
  that was never alive (STG_20261114_003730_8107 round 4, STG_20261123_235121_12672 round 2).
  The roster now holds the players on a team at the round start broadcast; a joiner appears in
  the next round. Unexplained survivors of a losing team in rounds won by elimination went
  from 8% to about 2.5% of those rounds (`TestEliminationRosters`).
- Fixed after 32e0b54: a player joining mid round makes the server resend ResetHUD and a
  stale `RoundTimer` (35 or 70 s while the clock showed 22 or 28 s). The builder read the jump
  as a new round without an announcement and cut the real round in two, leaving a round of
  half a second or a few seconds whose roster was the whole server (BroThers de_c4 round 7,
  de_cbble round 5, de_dust2 rounds 15 and 19: 10 to 14 survivors). A real round start sends
  a `RoundTimer` of 0 right before the full time; a jump without that zero is now ignored.
  These were the only 4 rounds with 5 or more unexplained survivors, now 0.
- Observation, not proven: cut rounds (`Reason` 0 or 7) show rosters such as 16v15 and 16v14 on
  BroThers and naPegada, so the roster looks like every slot on a team, not who spawned.

## Follow-ups from the QA pass

- A chain of 5 or more kills in a round-based match that is not an ace or a 5K (a victim
  killed twice, a short roster) was dropped whole by `MultiKillRule`, losing the 4K inside it.
  It now yields its first four kills as a 4K (the highest kind below an ace, earliest on a tie).
- A long-chain 4K whose padded clip exceeds `MaxClip` is trimmed from the pre-roll first and
  keeps every kill (tested with a 28 s span).
- The 10 s long window is inclusive: kills exactly 10 s apart chain, 10.1 s break the chain.
- Audit rerun on the same 40 demos: 97 highlights, unchanged.
