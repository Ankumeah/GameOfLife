package tui

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/Ankumeah/GameOfLife/game"
	"github.com/Ankumeah/GameOfLife/presets"
)

var presetIndex = 0

// WARNING: This func contains mostly AI generated
// code but has been reviewed and edited
func GetInitalState(game *game.Game) error {
	fmt.Print("\x1b[?1000h")
	defer fmt.Print("\x1b[?1000l")

	pending := []byte{}
	chunk := make([]byte, 64)
	done := false

	for !done {
		n, err := os.Stdin.Read(chunk)
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
		pending = append(pending, chunk[:n]...)

		for len(pending) > 0 {
			// legacy mouse report format: ESC [ M button column row
			if pending[0] == 0x1b {
				if len(pending) < 3 {
					break // wait for more bytes
				}

				if pending[1] == '[' && pending[2] == 'M' {
					if len(pending) < 6 {
						break // wait for the three report bytes
					}

					button := int(pending[3]) - 32
					column := int(pending[4]) - 32
					row := int(pending[5]) - 32

					if button == 0 && row <= len(game.Map) { // click can happen at control area so check before we crash
						game.Map[row-1][column-1].Alive *= -1

						PrintGame(game)
					}

					pending = pending[6:]
					continue
				}

				// ignore an escape sequence we dont handle
				pending = pending[1:]
				continue
			}

			key := pending[0]
			pending = pending[1:]

			switch key {
			case 's':
				done = true
				break
			case 'q':
				return ErrQuit
			case 'c':
				*game = *presets.Empty.Copy()
				game.Update()
				PrintGame(game)
			case 'p':
				switchPreset(game)
				PrintGame(game)
			}
		}
	}
	game.CalcShares(game.Map)

	return nil
}

func switchPreset(game *game.Game) {
	presetIndex++
	if presetIndex >= len(presets.Presets) {
		presetIndex = 0
	}

	newGame, err := presets.Presets[presetIndex](len(game.Map), len(game.Map[0]))
	if errors.Is(err, presets.ErrTermTooSmall) {
		// TODO: Log to somewhere but idfk where
		switchPreset(game)
		return
	}

	*game = *newGame
}
