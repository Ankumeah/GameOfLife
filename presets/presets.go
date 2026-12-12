package presets

import (
	"github.com/Ankumeah/GameOfLife/game"
)

var Presets []func(hight int, width int) (*game.Game, error)
