package presets

import (
	"github.com/Ankumeah/GameOfLife/game"
)

var glider *game.Game

func init() {
	Presets = append(Presets, Glider)
}

func Glider(hight int, width int) (*game.Game, error) {
	if hight < 3 || width < 3 {
		return nil, ErrTermTooSmall
	} else if glider != nil {
		return glider.Copy(), nil
	}

	game := Empty.Copy()
	game.Map[0][1].Alive = 1
	game.Map[1][2].Alive = 1
	game.Map[2][0].Alive = 1
	game.Map[2][1].Alive = 1
	game.Map[2][2].Alive = 1
	glider = game

	return glider.Copy(), nil
}
