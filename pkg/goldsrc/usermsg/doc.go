// Package usermsg decodes the payload of the Counter-Strike 1.6 (cstrike) user messages that the
// highlight pipeline needs. The framing (message id, length byte, name registration through
// svc_newusermsg) is handled by pkg/goldsrc/svc; every decoder here takes the payload bytes of
// exactly one message and returns a typed value.
//
// Layouts were checked against the server side writers in ReGameDLL_CS (client.cpp registers the
// messages and their sizes, mp_gamerules, player.cpp and util.cpp write them), against the
// KNOWN_WEAPONS table and DeathMsg handling of andreisonfire/goldsrc-demo-parser
// (cs16_killfeed.py, MIT) and against the Half-Life SDK message macros. ReGameDLL_CS is GPL and
// was only read to confirm layouts and strings; no code was copied.
//
// Decoders never panic. A payload that ends early yields ErrTruncated. Bytes after the last
// expected field are ignored, because modified servers (ReHLDS, ReGameDLL, AMX plugins) append
// fields to messages such as DeathMsg. Strings follow MSG_ReadString: zero terminated, and a
// missing terminator at the very end of the payload ends the string.
package usermsg
