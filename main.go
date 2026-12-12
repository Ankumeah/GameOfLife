package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/Ankumeah/GameOfLife/cli"
	"github.com/Ankumeah/GameOfLife/tui"
)

func main() {
	args := cli.ParseArgs()

	game, restoreFunc, err := tui.StartTUI()
	if errors.Is(err, tui.ErrQuit) {
		restoreFunc()
		return
	} else if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	defer restoreFunc()

	tui.RunGameLoop(game, args)
}
