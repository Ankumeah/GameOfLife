package main

import (
	"fmt"
	"strings"
)

func PrintGame(game *Game) {
	out := strings.Builder{}

	for _, row := range game.Map {
		line := strings.Builder{}

		for _, col := range row {
			char := '.'
			if col.Alive == 1 {
				char = '*'
			}

			line.WriteRune(char)
		}

		out.WriteString(line.String() + "\n\r")
	}

	fmt.Print("\033[2J\033[H")
	fmt.Print(out.String())
	PrintControls()
}

func PrintControls() {
	fmt.Print("Left mouse - Toggle box\n\r")
	fmt.Print("s          - Start / Stop\n\r")
	fmt.Print("n          - Step one loop\n\r")
	fmt.Print("q          - Quit\n\r")
}
