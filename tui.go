package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

const MinHeight = 14
const MinWidth = 20

var ErrQuit = fmt.Errorf("User quit")

func StartTUI() (*Game, func(), error) {
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return nil, func() {}, err
	}

	restoreFunc := func() { term.Restore(fd, oldState) }

	game, err := SetBlankState()
	if err != nil {
		return nil, func() {}, err
	}

	if err := GetInitalState(game); err != nil {
		if errors.Is(err, ErrQuit) {
			return nil, restoreFunc, err
		}
		return nil, func() {}, err
	}

	return game, restoreFunc, nil
}

func SetBlankState() (*Game, error) {
	width, hight, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return nil, err
	}

	if hight < MinHeight {
		return nil, fmt.Errorf("Term hight too small")
	} else if width < MinWidth {
		return nil, fmt.Errorf("Term width too small")
	}

	game := &Game{}

	for range hight - 5 {
		game.Map = append(game.Map, []*Cell{})
	}
	for range width {
		for i := range hight - 5 { // Save space for controls
			game.Map[i] = append(game.Map[i], &Cell{
				Alive:  -1,
				Shares: 0,
			})
		}
	}

	PrintGame(game)

	return game, nil
}

// WARNING: This func contains mostly AI generated
// code but has been reviewed and edited
func GetInitalState(game *Game) error {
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
			// Legacy mouse report: ESC [ M button column row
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

					if button == 0 {
						game.Map[row-1][column-1].Alive *= -1

						PrintGame(game)
					}

					pending = pending[6:]
					continue
				}

				// Ignore an escape sequence we don't handle.
				pending = pending[1:]
				continue
			}

			key := pending[0]
			pending = pending[1:]

			if key == 's' {
				done = true
				break
			} else if key == 'q' {
				return ErrQuit
			}
		}
	}

	game.CalcShares(game.Map)

	return nil
}
