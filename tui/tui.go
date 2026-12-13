package tui

import (
	"errors"
	"fmt"
	"os"

	"github.com/Ankumeah/GameOfLife/game"
	"golang.org/x/term"
)

const MinHeight = 14
const MinWidth = 37 // Needed to print controls

var ErrQuit = fmt.Errorf("User quit")

func StartTUI() (*game.Game, func(), error) {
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
