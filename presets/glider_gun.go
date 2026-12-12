package presets

import (
	"github.com/Ankumeah/GameOfLife/game"
)

var gliderGun *game.Game

func init() {
	Presets = append(Presets, GliderGun)
}

func GliderGun(hight int, width int) (*game.Game, error) {
	if hight < 10 || width < 36 {
		return nil, ErrTermTooSmall
	} else if gliderGun != nil {
		return gliderGun.Copy(), nil
	}

	game := Empty.Copy()
	game.Map[4][0].Alive = 1
	game.Map[4][1].Alive = 1
	game.Map[5][0].Alive = 1
	game.Map[5][1].Alive = 1
	game.Map[4][10].Alive = 1
	game.Map[5][10].Alive = 1
	game.Map[6][10].Alive = 1
	game.Map[3][11].Alive = 1
	game.Map[7][11].Alive = 1
	game.Map[2][12].Alive = 1
	game.Map[8][12].Alive = 1
	game.Map[2][13].Alive = 1
	game.Map[8][13].Alive = 1
	game.Map[5][14].Alive = 1
	game.Map[3][15].Alive = 1
	game.Map[7][15].Alive = 1
	game.Map[4][16].Alive = 1
	game.Map[5][16].Alive = 1
	game.Map[6][16].Alive = 1
	game.Map[5][17].Alive = 1
	game.Map[2][20].Alive = 1
	game.Map[3][20].Alive = 1
	game.Map[4][20].Alive = 1
	game.Map[2][21].Alive = 1
	game.Map[3][21].Alive = 1
	game.Map[4][21].Alive = 1
	game.Map[1][22].Alive = 1
	game.Map[5][22].Alive = 1
	game.Map[0][24].Alive = 1
	game.Map[1][24].Alive = 1
	game.Map[5][24].Alive = 1
	game.Map[6][24].Alive = 1
	game.Map[2][34].Alive = 1
	game.Map[3][34].Alive = 1
	game.Map[2][35].Alive = 1
	game.Map[3][35].Alive = 1
	gliderGun = game

	return gliderGun.Copy(), nil
}
