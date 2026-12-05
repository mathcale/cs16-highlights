package domain

import "time"

// Metadata is what reading a demo yields. It is independent of the junk policy so it can be
// cached while the policy stays configurable.
type Metadata struct {
	Map string
	// Server is the cleaned hostname of the server the demo was recorded on, empty when the
	// demo has none or it could not be read.
	Server         string
	GameDir        string
	DemoProtocol   int32
	NetProtocol    int32
	Duration       time.Duration
	HasDirectory   bool
	Truncated      bool
	PlaybackFrames int
}

type DemoFile struct {
	Path         string
	Name         string
	Size         int64
	ModTime      time.Time
	Map          string
	Server       string
	GameDir      string
	DemoProtocol int32
	NetProtocol  int32
	Duration     time.Duration
	// HasDirectory is false for demos whose recording was not closed cleanly.
	HasDirectory   bool
	Truncated      bool
	PlaybackFrames int
	Junk           bool
	JunkReason     string
	Err            string
}

func NewDemoFile(info FileInfo, m Metadata) DemoFile {
	return DemoFile{
		Path:           info.Path,
		Name:           info.Name,
		Size:           info.Size,
		ModTime:        info.ModTime,
		Map:            m.Map,
		Server:         m.Server,
		GameDir:        m.GameDir,
		DemoProtocol:   m.DemoProtocol,
		NetProtocol:    m.NetProtocol,
		Duration:       m.Duration,
		HasDirectory:   m.HasDirectory,
		Truncated:      m.Truncated,
		PlaybackFrames: m.PlaybackFrames,
	}
}

// FileInfo is what the source knows about a demo without opening it.
type FileInfo struct {
	Path    string
	Name    string
	Size    int64
	ModTime time.Time
}
