package adapter

import (
	"io"
	"strings"
	"unicode"

	"github.com/mathcale/cs16-highlights/pkg/goldsrc/demo"
	"github.com/mathcale/cs16-highlights/pkg/goldsrc/svc"
)

const (
	// serverNameWindow bounds how much of the file is read to find svc_serverinfo. It is the
	// first message of the first network frame, so a few kilobytes are enough in practice.
	serverNameWindow = 256 << 10
	// serverNameFrames bounds how many frames are looked at before giving up.
	serverNameFrames = 8
	// supportedNetProtocol is the only protocol the svc parser decodes.
	supportedNetProtocol = 48
)

// readServerName returns the hostname of the first svc_serverinfo in the loading segment, or
// an empty string when it cannot be found. It reads only the start of the file and never
// fails the metadata read: the server name is a nicety.
func readServerName(src io.ReadSeeker, h demo.Header) string {
	if h.NetProtocol != supportedNetProtocol {
		return ""
	}
	if _, err := src.Seek(demo.HeaderSize, io.SeekStart); err != nil {
		return ""
	}
	var (
		host  string
		found bool
	)
	parser := svc.NewParser(svc.Hooks{
		ServerInfo: func(si svc.ServerInfo) {
			if !found {
				host, found = si.Hostname, true
			}
		},
		WantUserMessage: func(string) bool { return false },
	})
	fr := demo.NewFrameReader(io.LimitReader(src, serverNameWindow), h)
	for n := 0; n < serverNameFrames && !found && fr.Next(); n++ {
		f := fr.Frame()
		if f.Segment != 0 {
			break
		}
		if f.Net == nil {
			continue
		}
		// An error in a later message of the frame does not matter once the hook fired.
		_ = parser.Parse(f.Net.Msg)
	}
	return CleanServerName(host)
}

// CleanServerName drops what the engine console would render as colour or control: control
// characters, invalid UTF-8 and ^N colour codes, and collapses runs of spaces.
func CleanServerName(s string) string {
	s = strings.ToValidUTF8(s, "")
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '^' && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9' {
			i++
			continue
		}
		b.WriteByte(s[i])
	}
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == unicode.ReplacementChar {
			return -1
		}
		return r
	}, b.String())
	return strings.Join(strings.Fields(cleaned), " ")
}
