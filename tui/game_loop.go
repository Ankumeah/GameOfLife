package tui

import (
	"os"
	"sync"
	"time"

	"github.com/Ankumeah/GameOfLife/cli"
	"github.com/Ankumeah/GameOfLife/game"
)

func RunGameLoop(game *game.Game, args cli.Args) {
	wg := sync.WaitGroup{}

	keys := CheckKeypress()

	stopped := false
	for i := 0; ; {
		select {
		case key, ok := <-keys:
			if !ok {
				return
			}

			if key == ControlToggle {
				stopped = !stopped
			} else if key == ControlQuit {
				return
			} else if key == ControlStepForward {
				PrintGame(game)
				game.Update()
			}
		default:
			if stopped {
				continue
			}

			PrintGame(game)

			wg.Go(func() { game.Update() })
			wg.Go(func() { time.Sleep(args.Tick) })
			wg.Wait()
			i++
		}
	}
}

func CheckKeypress() chan int {
	c := make(chan int)

	input := make([]byte, 1)
	go func() {
		for {
			if _, err := os.Stdin.Read(input); err != nil {
				// TODO: Log somewhere idk where tho
				continue
			}

			switch input[0] {
			case 's':
				c <- ControlToggle
			case 'q':
				c <- ControlQuit
			case 'n':
				c <- ControlStepForward
			}
		}
	}()

	return c
}
