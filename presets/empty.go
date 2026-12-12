package presets

import (
	"github.com/Ankumeah/GameOfLife/game"
)

var Empty *game.Game

func init() {
	Presets = append(Presets, func(hight, width int) (*game.Game, error) { return Empty.Copy(), nil })
}
