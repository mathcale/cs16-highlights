// Throwaway: print the kill times of the recorder of a demo (seconds of demo time).
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/mathcale/cs16-highlights/internal/modules/match"
	musecases "github.com/mathcale/cs16-highlights/internal/modules/match/usecases"
)

func main() {
	out, err := match.New(match.Deps{}).AnalyzeDemo.Execute(context.Background(), musecases.AnalyzeInput{Path: os.Args[1]})
	if err != nil {
		panic(err)
	}
	for _, m := range out.Matches {
		for _, k := range m.Kills {
			if k.Killer == m.Recorder {
				fmt.Printf("%.3f round %d killer=%d victim=%d %s hs=%v\n", k.Time.Seconds(), k.Round, k.Killer, k.Victim, k.Weapon, k.Headshot)
			}
		}
	}
}
