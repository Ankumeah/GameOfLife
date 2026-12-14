package cli

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func ParseArgs() {
	tickStr := flag.String("t", "0.5s", "Amount of time before next tick. Use go's time.ParseDuartion format")
	deadBox := flag.String("d", ".", "Char to use to represent a dead box")
	aliveBox := flag.String("a", "*", "Char to use to represent an alive box")

	flag.Parse()

	tick, err := time.ParseDuration(*tickStr)
	if err != nil {
		fmt.Printf("Error parsing tick: %v\n", err)
		os.Exit(1)
	}

	Args.Tick = tick
	Args.Dead = (*deadBox)[0]
	Args.Alive = (*aliveBox)[0]
}
