package domain

import "time"

type Metadata struct {
	Map            string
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
	Path           string
	Name           string
	Size           int64
	ModTime        time.Time
	Map            string
	Server         string
	GameDir        string
	DemoProtocol   int32
	NetProtocol    int32
	Duration       time.Duration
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

type FileInfo struct {
	Path    string
	Name    string
	Size    int64
	ModTime time.Time
}
