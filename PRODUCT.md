# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

One person, the author, making videos of their own Counter-Strike 1.6 matches on a Linux desktop.
Personal use: no distribution is planned.

## Product Purpose

Reads GoldSrc demos (`.dem`), finds a player's best moments, lets the user pick and trim them with
a live preview, and renders one shareable mp4. Success is going from a demo to a video worth
sharing without watching the whole match.

## Positioning

The preview is the real game engine playing the real demo, so a highlight can be judged and cut
before anything is recorded.

## Operating Context

- Flow: open a demo (or resume its project), judge the detected highlights, add and trim clips,
  order them and choose transitions, export, open the video.
- A desktop window (Wails v3 on WebKitGTK 6.0), used with mouse and keyboard.
- Demos come from the user's Counter-Strike folder and are read only.

## Capabilities and Constraints

- One saved project per demo. A demo can hold several matches and any player can be chosen.
- Highlight kinds: ace, 5K, 4K, 3K, 2K, clutch, headshot streak, knife, grenade, AWP multi,
  opening kill, round winning kill. Each has a round, time range, score, kills and weapons.
- The timeline carries rounds with winners, kills with headshots, highlights and clips. A second
  track shows the resulting video with the transitions between clips.
- Matches range from a few minutes to over an hour, and some are not round based.
- The preview is a WebGL canvas owned by a WASM engine. It must stay mounted while editing and must
  not lose frames to the interface around it.
- Voice chat is muted in preview and exports.
- Export blocks the app: it shows progress, then the result or the failure.
- UI stack decided by the user: latest MUI and MUI X with a custom theme, optimized for production.
- Terminology: Match, Round, Kill, Player, Team, Highlight, Clip, Project, Demo.

## Evidence on Hand

- Real demos in the user's `cstrike` folder, readable with `bin/cs16hl analyze`.
- No logo, screenshots or thumbnails of highlights exist. The interface must not pretend they do.

## Product Principles

1. Judging a highlight must be faster than watching it.
2. Trimming is precise and forgiving, at the scale of one clip and not of the whole match.
3. The preview leads and the interface serves it.
4. The match and the video are two different timelines and never look like one.
5. Familiar editor conventions win over invention.
