package main

import (
	"sync"
	"time"
)

func main() {
	args := ParseArgs()
	game := buildGame() // TODO: Read from terminal

	wg := sync.WaitGroup{}
	for loop := 0; ; loop++ {
		printGameState(game, loop)

		wg.Go(func() { game.Update() })
		wg.Go(func() { time.Sleep(args.Tick) })
		wg.Wait()
	}
}
