package main

import (
	"fmt"
	"strconv"
	"strings"
)

const Map = `
....................
....................
....................
....................
........*...........
.........*..........
.......***..........
....................
....................
....................
....................
`

func buildGame() *Game {
	lines := strings.Split(strings.TrimSpace(Map), "\n")
	game := &Game{
		Map: make([][]*Cell, len(lines)),
	}

	for r, line := range lines {
		line = strings.TrimSpace(line)
		game.Map[r] = make([]*Cell, len(line))

		for c, ch := range line {
			if ch == '*' {
				game.Map[r][c] = &Cell{
					Alive:  1,
					Shares: 0,
				}
			} else {
				game.Map[r][c] = &Cell{
					Alive:  -1,
					Shares: 0,
				}
			}
		}
	}

	game.CalcShares(game.Map)

	return game
}

func printGame(game *Game) string {
	str := strings.Builder{}

	for _, row := range game.Map {
		for _, col := range row {
			char := '.'

			if col.Alive == 1 {
				char = '*'
			}

			str.WriteRune(char)
		}
		str.WriteRune('\n')
	}

	return str.String()
}

func printShares(game *Game) string {
	str := strings.Builder{}

	for _, row := range game.Map {
		for _, col := range row {
			str.WriteString(strconv.Itoa(col.Shares))
		}
		str.WriteRune('\n')
	}

	return str.String()
}

func printGameState(game *Game, i int) {
	fmt.Print("\033[2J\033[H")
	fmt.Printf("Loop %d\n\n", i)
	fmt.Println(printGame(game))
	fmt.Println("Press <Ctrl-C> to exit")
}
