// Package svc decodes the payload of a GoldSrc (network protocol 48, Counter-Strike 1.6)
// network message frame. The payload is a sequence of engine messages (svc_* ids 0..58) and
// user messages (ids registered by svc_newusermsg, 64..255), each starting with a one byte id.
// There is no length prefix, so every engine message is either decoded or skipped exactly,
// including the bit-packed and delta-compressed ones.
//
// A Parser keeps what later frames depend on: the delta descriptions (svc_deltadescription),
// the user message registry (svc_newusermsg), the client count and the instanced baseline
// count (they change how entity headers are laid out). Feed it the frames of one demo in
// order with Parse. Unknown message ids and malformed messages are errors, since they mean
// the stream is out of sync; the error names the message id, its name and the byte offset.
//
// The caller chooses what to decode through Hooks. Engine messages nobody subscribed to are
// skipped as cheaply as the protocol allows (packet entities still need the delta decoder to
// find their end, but their values are not stored). User messages are only delivered when
// Hooks.WantUserMessage said yes to the message name at registration time.
//
// Message layouts were ported from skyrim/hlviewer.js (MIT, src/Replay/FrameDataReader.ts)
// and verified against the Half-Life SDK headers and, for understanding only (nothing was
// copied), the FWGS/xash3d-fwgs client message parsers. Where they disagree the behaviour
// that keeps every real demo in sync was kept, and is noted on the decoder.
package svc
