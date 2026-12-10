package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

type Args struct {
	Tick time.Duration
}

func ParseArgs() Args {
	tickStr := flag.String("t", "0.5s", "Amount of time before next tick. Default 0.5s. Use go's time.ParseDuartion format")

	flag.Parse()

	tick, err := time.ParseDuration(*tickStr)
	if err != nil {
		fmt.Printf("Error parsing tick: %v\n", err)
		os.Exit(1)
	}

	return Args{
		Tick: tick,
	}
}
