package domain

type Stage string

const (
	StageCapture Stage = "capture"
	StageJoin    Stage = "join"
	StageDone    Stage = "done"
)

// Progress reports where a render is. Clip counts from 1; Frame and Frames only mean something
// while capturing.
type Progress struct {
	Stage  Stage
	Clip   int
	Clips  int
	Frame  int
	Frames int
}
