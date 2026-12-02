# GoldSrc Demo Format

The facts below are a map, not a spec. **Verify every size and field order against the
references before relying on it**, and prove it on the real demos (a decoder that is off by one
byte desynchronises the stream within a few frames, so "every demo parses to the end with no
unknown message id" is the acceptance test).

## References and license rules

Read these through the web (raw.githubusercontent.com URLs). Do not clone or download repos.

| Project | License | Use |
|---|---|---|
| skyrim/hlviewer.js (`src/Replay/...`) | MIT | Port freely, credit in the package doc |
| andreisonfire/goldsrc-demo-parser (`cs16_killfeed.py`) | MIT | Port freely, credit in the package doc |
| YaLTeR/hldemo-rs | MIT or Apache-2.0 (check) | Frame layout reference |
| FWGS/xash3d-fwgs (engine/common/net_buffer.c, delta.c, cl_parse.c) | GPL-3.0 | Read to understand only, **never copy code** |
| khanghugo/dem | LGPL-3.0 | Read to understand only, **never copy code** |
| jonathan-up/DemoScope, programmer1o1/demoscope | no license | Read to understand only, **never copy code** |
| Half-Life SDK (`common/`, `engine/`, `dlls/`, `cl_dll/`) | Valve SDK license | Read for struct layouts and message formats |

## The user's demos

All observed demos: magic `HLDEMO\0\0`, demo protocol **5**, network protocol **48**, game dir
`cstrike`. Mostly POV (client-recorded) demos at ~76 frames per second. Some have **no
directory** (recording not closed cleanly) and must be read sequentially from offset 544.

## Container

- Header, 544 bytes: magic[8], demoProtocol int32, netProtocol int32, mapName[260],
  gameDir[260], mapChecksum uint32, directoryOffset int32. All little endian.
- Directory at directoryOffset: count int32, then count entries of 92 bytes: type int32,
  description[64], flags int32, cdTrack int32, trackTime float32, frameCount int32,
  offset int32, fileLength int32. Usually two entries: `LOADING` (type 0) and `Playback`.
- Each segment is a sequence of frames. Frame header: type uint8, time float32, frame int32.
  Frame types (verify sizes):
  - 0, 1: network message. Demo info block (timestamp, ref_params, usercmd, movevars, view,
    viewmodel), then 7 int32 sequence numbers, then msgLength int32 and msgLength bytes.
  - 2: demo start (no payload)
  - 3: console command (64 bytes)
  - 4: client data (origin, viewangles, weaponBits, fov)
  - 5: next section (end of segment)
  - 6: event (flags, index, delay, event_args)
  - 7: weapon anim (anim int32, body int32)
  - 8: sound (channel int32, length int32, sample[length], attenuation, volume, flags, pitch)
  - 9: demo buffer (length int32, data[length])
- A sane message length is 0..65536. Anything else means the frame layout is wrong.

## Network messages (protocol 48)

A network message frame holds a sequence of engine messages, each starting with a uint8 id.

- Ids 0..58 are engine messages (`svc_bad` 0 ... `svc_sendcvarvalue2` 58). Several use the
  bit reader (`svc_event`, `svc_sound`, `svc_clientdata`, `svc_spawnbaseline`,
  `svc_packetentities`, `svc_deltapacketentities`, `svc_event_reliable`, `svc_pings`,
  `svc_resourcelist`, `svc_deltadescription`), and `svc_temp_entity` has a per-type size.
  Every one of them must be decodable or skippable exactly, because there is no length prefix.
- Ids 64..255 are user messages registered by `svc_newusermsg` (index, size, name[16]).
  Size 255 means variable: the next byte is the length.
- Delta compression: `svc_deltadescription` defines named field tables (`entity_state_t`,
  `entity_state_player_t`, `custom_entity_state_t`, `clientdata_t`, `weapon_data_t`,
  `event_t`, `usercmd_t`, `movevars_t`, ...). The LOADING segment carries them; some are
  built in (the `delta_description_t` meta-description). Field types include byte, short,
  float, integer, angle, timewindow_8, timewindow_big and string, with a signed flag,
  bit count, multiplier and post-multiplier.

## cstrike user messages used for highlights

| Message | Payload (verify) | Use |
|---|---|---|
| DeathMsg | killer byte, victim byte, headshot byte, weapon string | Kills |
| TeamInfo | slot byte, team string (TERRORIST, CT, SPECTATOR, UNASSIGNED) | Teams |
| ScoreInfo | slot, frags, deaths, class, team (shorts) | Scoreboard cross-check |
| TextMsg | dest byte, then 1..5 strings (`#CTs_Win`, `#Terrorists_Win`, `#Target_Bombed`, ...) | Round end, reason |
| SendAudio | sender byte, code string (`%!MRAD_terwin`, `%!MRAD_ctwin`, `%!MRAD_rounddraw`), pitch short | Round end |
| RoundTime | seconds short | Round (freeze time) start |
| ResetHUD | none | New round / respawn |

Player identity comes from `svc_updateuserinfo` (slot, user id, info string with `\name\...`,
CD key hash). The recorder's slot comes from `svc_serverinfo` (player number) or the ref_params
`playernum` in the demo info block.

## Time

Use **demo time** (the frame header time) for everything the user sees and seeks to. Keep
server time (`svc_time`) alongside when available. A highlight's window is
[firstKill - preRoll, lastKill + postRoll] in demo time.
