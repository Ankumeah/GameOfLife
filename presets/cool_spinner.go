package presets

// NOTE
//
// Found this one myself. Its not too complex
// so its probably alreday found by someone else
// but hey, I found it too by just randomly
// messging around

import (
	"github.com/Ankumeah/GameOfLife/game"
)

var coolSpinner *game.Game

func init() {
	Presets = append(Presets, CoolSpinner)
}

func CoolSpinner(hight int, width int) (*game.Game, error) {
	if hight < 9 || width < 9 {
		return nil, ErrTermTooSmall
	} else if coolSpinner != nil {
		return coolSpinner.Copy(), nil
	}

	game := Empty.Copy()

	vMid := 0
	hMid := 0

	if len(game.Map)%2 == 0 {
		vMid = (len(game.Map) - 1) / 2
	} else {
		vMid = len(game.Map) / 2
	}

	if len(game.Map)%2 == 0 {
		hMid = (len(game.Map[0]) - 1) / 2
	} else {
		hMid = len(game.Map[0]) / 2
	}

	game.Map[vMid-2][hMid].Alive = 1
	game.Map[vMid-1][hMid].Alive = 1
	game.Map[vMid][hMid].Alive = 1
	game.Map[vMid+1][hMid].Alive = 1
	game.Map[vMid+2][hMid].Alive = 1
	coolSpinner = game

	return coolSpinner.Copy(), nil
}
