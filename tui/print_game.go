package tui

import (
	"fmt"
	"strings"

	"github.com/Ankumeah/GameOfLife/cli"
	"github.com/Ankumeah/GameOfLife/game"
)

func PrintGame(game *game.Game) {
	out := strings.Builder{}

	for _, row := range game.Map {
		line := strings.Builder{}

		for _, col := range row {
			char := cli.Args.Dead
			if col.Alive == 1 {
				char = cli.Args.Alive
			}

			line.WriteByte(char)
		}

		out.WriteString(line.String() + "\n\r")
	}

	fmt.Print("\033[2J\033[H")
	fmt.Print(out.String())
	PrintControls()
}

func PrintControls() {
	fmt.Print("Left mouse - Toggle box\n\r")
	fmt.Print("s - Start / Stop  | n - Step one loop\n\r")
	fmt.Print("n - Step one loop | c - Clear screen\n\r")
	fmt.Print("p - Switch preset | q - Quit\n\r")
}
