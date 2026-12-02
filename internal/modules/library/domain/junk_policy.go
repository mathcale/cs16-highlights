package domain

import "time"

const (
	ReasonNoPlayback          = "no playback frames"
	ReasonTooShort            = "shorter than minimum duration"
	ReasonUnsupportedProtocol = "unsupported protocol"
	ReasonWrongGameDir        = "not a cstrike demo"
)

type JunkPolicy struct {
	MinDuration  time.Duration
	DemoProtocol int32
	NetProtocol  int32
	GameDir      string
}

func DefaultJunkPolicy() JunkPolicy {
	return JunkPolicy{
		MinDuration:  30 * time.Second,
		DemoProtocol: 5,
		NetProtocol:  48,
		GameDir:      "cstrike",
	}
}

// Evaluate returns the first rule the demo breaks. Files that failed to read are never junk:
// the error is the more useful signal.
func (p JunkPolicy) Evaluate(d DemoFile) (bool, string) {
	switch {
	case d.Err != "":
		return false, ""
	case d.DemoProtocol != p.DemoProtocol || d.NetProtocol != p.NetProtocol:
		return true, ReasonUnsupportedProtocol
	case d.GameDir != p.GameDir:
		return true, ReasonWrongGameDir
	case d.PlaybackFrames == 0:
		return true, ReasonNoPlayback
	case d.Duration < p.MinDuration:
		return true, ReasonTooShort
	}
	return false, ""
}

func (p JunkPolicy) Apply(d DemoFile) DemoFile {
	d.Junk, d.JunkReason = p.Evaluate(d)
	return d
}
