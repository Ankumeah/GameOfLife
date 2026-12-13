package main

// NOTE
//
// This project is really cool and I think
// it turned out pretty well, def a nice refresh after
// whatever else I was making.
// Not much else to say, I just kinda felt like leaving
// this note here for some reason =]

import (
	"errors"
	"fmt"
	"os"

	"github.com/Ankumeah/GameOfLife/cli"
	"github.com/Ankumeah/GameOfLife/tui"
)

func main() {
	cli.ParseArgs()

	game, restoreFunc, err := tui.StartTUI()
	if errors.Is(err, tui.ErrQuit) {
		restoreFunc()
		return
	} else if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	defer restoreFunc()

	tui.RunGameLoop(game)
}
