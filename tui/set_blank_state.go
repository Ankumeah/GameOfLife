package tui

import (
	"fmt"
	"os"

	"github.com/Ankumeah/GameOfLife/game"
	"github.com/Ankumeah/GameOfLife/presets"
	"golang.org/x/term"
)

func SetBlankState() (*game.Game, error) {
	width, hight, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return nil, err
	}

	if hight < MinHeight {
		return nil, fmt.Errorf("Term hight too small")
	} else if width < MinWidth {
		return nil, fmt.Errorf("Term width too small")
	}

	g := &game.Game{}

	for row := range hight - 5 { // Save space for controls
		g.Map = append(g.Map, []*game.Cell{})
		for range width {
			g.Map[row] = append(g.Map[row], &game.Cell{
				Alive:  -1,
				Shares: 0,
			})
		}
	}
	presets.Empty = g.Copy()

	PrintGame(g)

	return g, nil
}
