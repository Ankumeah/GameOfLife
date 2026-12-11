package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	args := ParseArgs()

	game, restoreFunc, err := StartTUI()
	if errors.Is(err, ErrQuit) {
		restoreFunc()
		return
	} else if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	defer restoreFunc()

	RunGameLoop(game, args)
}
