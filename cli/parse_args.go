package cli

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func ParseArgs() {
	tickStr := flag.String("t", "0.5s", "Amount of time before next tick. Default 0.5s. Use go's time.ParseDuartion format")
	deadBox := flag.String("d", ".", "Char to use to represent a dead box. Default \".\". must be of len 1")
	aliveBox := flag.String("a", "*", "Char to use to represent an alive box. Default \"*\". must be of len 1")

	flag.Parse()

	tick, err := time.ParseDuration(*tickStr)
	if err != nil {
		fmt.Printf("Error parsing tick: %v\n", err)
		os.Exit(1)
	}

	if len(*deadBox) != 1 {
		fmt.Println("Dead box must be of len 1")
		os.Exit(1)
	}

	if len(*aliveBox) != 1 {
		fmt.Println("Alive box must be of len 1")
		os.Exit(1)
	}

	Args.Tick = tick
	Args.Dead = (*deadBox)[0]
	Args.Alive = (*aliveBox)[0]
}
