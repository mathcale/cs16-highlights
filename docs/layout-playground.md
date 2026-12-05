# Layout playground

A throwaway page to try other UI layouts with mock data. It does not touch the real components,
the store or the preview engine: `frontend/src/playground/` has its own state, mock data
(a 2h demo with 400 rounds, 25 kills, 6 highlights, plus a 30 demo library) and CSS. It only
reads `format.ts` and the tokens of `styles.css`.

## Opening it

- Dev (`make app-dev` or `npx vite`): a faint "layout playground" link sits in the bottom right
  corner of the app, or open `/playground.html`.
- Any build: press `Ctrl+Shift+P` in the app, add `?playground` to the app URL, or open `/playground.html` (it is a second Vite
  input, so it is in the built bundle too). The production UI shows no link.
- Keys: `1` to `5` switch concept, `Ctrl+K` opens the library palette. The concept is kept in the
  URL hash (`/playground.html#focus`). Selection, enabled clips, trims and the playhead are shared
  by all concepts, so you can compare the same state.

## Concepts

1. **Editor** (`#editor`). NLE style: preview in the middle, highlight list and render on the
   right, optional library sidebar on the left, and a full-width timeline with rounds, kills and
   clips tracks (zoom with the buttons or Ctrl+wheel, scrub by dragging, trim handles on the
   selected clip, double click a clip to toggle it). Best for precise trimming and for seeing
   where highlights sit in a long demo. Costs the most screen space; at narrow widths the
   preview and list stack and the timeline sticks to the bottom.
2. **Reel** (`#reel`). A grid of highlight cards (kind, score, kill pips, duration), a focused
   preview with trim bar and kill list on click, and a sticky reel tray at the bottom with drag
   to reorder (or Alt+Arrow) and Render. Best for "pick the good ones and render". Weak at fine
   timeline work and at seeing time context.
3. **Rounds** (`#rounds`). A list of all rounds (side, result, kill pips, highlight badge) or a
   heatmap grid, with filters; the detail pane shows the preview and the round's kills and can
   make a clip out of any round. Best for finding non-detected moments and scanning a long demo.
   The list is long for 400 rounds, the filters carry it.
4. **Focus** (`#focus`). The preview fills the window; a bottom overlay has highlight chips, a
   whole-demo mini timeline and transport; a right sheet (button or `C`) manages the clips and
   render; the library is the `Ctrl+K` palette. Overlays fade while playing. Best for watching
   and quick decisions on small or tiled windows. Hides structure until you ask for it.
5. **Dashboard** (`#dashboard`). K/D, HS%, multi-kills over time across the library, per map
   table, best highlights grouped by map, and a sortable demo table that opens a demo in Reel.
   Best for browsing many demos and finding which one to open. It is a browse view, not an
   editing view, so it would sit in front of one of the others.

## Notes and limits

- The preview is a placeholder (gradient, fake HUD, kill feed from the mock kills). Render is a
  fake progress bar.
- Only the generated data changes per demo; the library picks a seeded demo each.
- A 400 round, 2h demo is deliberately extreme to stress the timeline and list; real demos have
  fewer rounds.
- To try a concept in the real app, port it to `components/` and the store; nothing here is
  imported by the app.
