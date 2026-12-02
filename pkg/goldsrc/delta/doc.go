// Package delta decodes GoldSrc delta-compressed structures: the field tables the server
// describes with svc_deltadescription and the bit-packed deltas (entity_state_t, clientdata_t,
// weapon_data_t, event_t, ...) that are encoded against them.
//
// A Description is an ordered list of Fields. A delta starts with a 3 bit count of mask bytes,
// then that many 8 bit mask bytes (field i is present when bit i of the mask is set), then the
// value of every present field in order: numeric fields take their bit count, signed fields
// carry a sign bit plus bits-1 magnitude bits, angles are an unsigned fraction of 360 degrees,
// time windows are signed offsets from a time base, strings are zero terminated 8 bit chars.
//
// Decoding is allocation free: a Values holds one float64 per field (and a string slot for
// the string fields), and Skip consumes a delta without storing anything, which is all the
// svc decoder needs to find where an entity update ends.
//
// The wire format was ported from skyrim/hlviewer.js (MIT, src/Replay/readDelta.ts) and
// cross-checked against the behaviour of the FWGS/xash3d-fwgs client (read for understanding
// only, no code was copied). The built-in meta description (Meta) is the one every GoldSrc
// client has before the first svc_deltadescription arrives.
package delta
