package domain

type Stage string

const (
	StageCapture Stage = "capture"
	StageJoin    Stage = "join"
	StageDone    Stage = "done"
)

type Progress struct {
	Stage  Stage
	Clip   int
	Clips  int
	Frame  int
	Frames int
}
