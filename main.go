package main

import (
	"time"
)

func main() {
	// TODO: Read from terminal

	game := buildGame()

	printGameState(game, 0)

	for loop := 0; ; loop++ {
		time.Sleep(time.Second / 2)

		game.Update()

		printGameState(game, 0)
	}
}
