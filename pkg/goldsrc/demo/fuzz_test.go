package demo

import (
	"bytes"
	"testing"
)

func FuzzFrameReader(f *testing.F) {
	data, _ := demoFile(true)
	f.Add(data[HeaderSize:])

	var b builder
	b.netFrame(FrameNetMessage, 1, 1, NetFrame{Msg: []byte{1, 2, 3, 4}})
	b.console(2, 2, "say hi")
	b.clientData(3, 3, ClientData{FOV: 90})
	b.event(4, 4, Event{Index: 1})
	b.weaponAnim(5, 5, WeaponAnim{Anim: 1})
	b.sound(6, 6, Sound{Sample: "a.wav"})
	b.buffer(7, 7, []byte{1, 2})
	b.simple(FrameNextSection, 8, 8)
	f.Add(b.Bytes())
	f.Add(b.Bytes()[:len(b.Bytes())-5])
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, body []byte) {
		fr := newFrameReader(bytes.NewReader(body), Header{DirectoryOffset: 600}, 1<<17)

		var consumed int64 = HeaderSize

		for fr.Next() {
			fm := fr.Frame()
			if fm.Offset < consumed {
				t.Fatalf("offset went backwards: %d < %d", fm.Offset, consumed)
			}

			consumed = fm.Offset
			if fm.Net != nil && len(fm.Net.Msg) > MaxMessageLength {
				t.Fatalf("message too long: %d", len(fm.Net.Msg))
			}
		}

		if fr.Truncated() && fr.Err() != nil {
			t.Fatalf("truncated with error: %v", fr.Err())
		}
	})
}

func BenchmarkFrameReaderMemory(b *testing.B) {
	var w builder
	for i := range 2000 {
		w.netFrame(FrameNetMessage, float32(i), int32(i), NetFrame{Msg: make([]byte, 400)})
		w.clientData(float32(i), int32(i), ClientData{})
	}

	data := w.Bytes()
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()

	for b.Loop() {
		fr := NewFrameReader(bytes.NewReader(data), Header{})
		for fr.Next() {
		}
	}
}
