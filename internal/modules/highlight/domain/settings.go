package domain

import "time"

// Settings tunes the rules. The zero value is not valid; use DefaultSettings.
type Settings struct {
	PreRoll         time.Duration
	PostRoll        time.Duration
	MultiKillWindow time.Duration
	// MultiKillLongWindow is the longest pause between two kills of a chain of three or more
	// (a double still needs MultiKillWindow). It must not be shorter than MultiKillWindow.
	MultiKillLongWindow time.Duration
	AWPKillWindow       time.Duration
	MergeGap            time.Duration
	MinScore            float64
	MergeBonus          float64
	HeadshotStreakMin   int
	ClutchMinEnemies    int
	// HeadshotStreakGap is the longest pause between two headshots of a streak in a match
	// without rounds.
	HeadshotStreakGap time.Duration
	// MaxClip is the longest clip a time-windowed rule may produce.
	MaxClip time.Duration
}

func DefaultSettings() Settings {
	return Settings{
		PreRoll:             3 * time.Second,
		PostRoll:            2 * time.Second,
		MultiKillWindow:     4 * time.Second,
		MultiKillLongWindow: 10 * time.Second,
		AWPKillWindow:       3 * time.Second,
		MergeGap:            2 * time.Second,
		MinScore:            10,
		MergeBonus:          5,
		HeadshotStreakMin:   3,
		ClutchMinEnemies:    2,
		HeadshotStreakGap:   10 * time.Second,
		MaxClip:             30 * time.Second,
	}
}

func (s Settings) Validate() error {
	switch {
	case s.PreRoll < 0, s.PostRoll < 0, s.MultiKillWindow < 0, s.AWPKillWindow < 0,
		s.MergeGap < 0, s.HeadshotStreakGap < 0:
		return ErrInvalidSettings
	case s.MultiKillLongWindow < s.MultiKillWindow:
		return ErrInvalidSettings
	case s.MaxClip <= 0:
		return ErrInvalidSettings
	case s.MinScore < 0, s.MergeBonus < 0:
		return ErrInvalidSettings
	case s.HeadshotStreakMin < 2, s.ClutchMinEnemies < 2:
		return ErrInvalidSettings
	}
	return nil
}
