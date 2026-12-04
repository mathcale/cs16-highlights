package main

import (
	"context"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/cliplist"
	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/domain"
	"github.com/mathcale/cs16-highlights/internal/modules/cliplist/usecases"
)

// ClipService persists the clip list the user builds for each match of a demo.
// Match is the index of the match in the demo's analysis; 0 is the first.
type ClipService struct {
	load *usecases.LoadClipListUseCase
	save *usecases.SaveClipListUseCase
}

func NewClipService(mod *cliplist.Module) *ClipService {
	return &ClipService{load: mod.LoadClipList, save: mod.SaveClipList}
}

type ClipList struct {
	Clips []ClipDTO `json:"clips"`
}

// ClipDTO times are demo seconds. Source is a highlight id or "manual". Transition names the
// join to the next clip; TransitionDuration is in seconds.
type ClipDTO struct {
	ID                 string  `json:"id"`
	Start              float64 `json:"start"`
	End                float64 `json:"end"`
	Label              string  `json:"label"`
	Source             string  `json:"source"`
	Transition         string  `json:"transition"`
	TransitionDuration float64 `json:"transitionDuration"`
}

// Load returns the saved clip list of a demo match, empty when there is none.
func (s *ClipService) Load(demoPath string, match int) (ClipList, error) {
	in := usecases.LoadInput{DemoPath: demoPath, Match: match}
	list, err := s.load.Execute(context.Background(), in)
	if err != nil {
		return ClipList{}, err
	}
	out := ClipList{Clips: make([]ClipDTO, len(list.Clips))}
	for i, c := range list.Clips {
		out.Clips[i] = ClipDTO{
			ID: c.ID, Start: c.Start.Seconds(), End: c.End.Seconds(), Label: c.Label,
			Source: c.Source, Transition: c.Transition.Name,
			TransitionDuration: c.Transition.Duration.Seconds(),
		}
	}
	return out, nil
}

// Save replaces the clip list of a demo match.
func (s *ClipService) Save(demoPath string, match int, list ClipList) error {
	clips := domain.ClipList{Clips: make([]domain.Clip, len(list.Clips))}
	for i, c := range list.Clips {
		clips.Clips[i] = domain.Clip{
			ID: c.ID, Start: duration(c.Start), End: duration(c.End), Label: c.Label,
			Source: c.Source,
			Transition: domain.Transition{
				Name: c.Transition, Duration: duration(c.TransitionDuration),
			},
		}
	}
	in := usecases.SaveInput{DemoPath: demoPath, Match: match, List: clips}
	return s.save.Execute(context.Background(), in)
}

func duration(seconds float64) time.Duration {
	return time.Duration(seconds * float64(time.Second)).Round(time.Millisecond)
}
