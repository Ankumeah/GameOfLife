package cli

import (
	"time"
)

var Args struct {
	Tick  time.Duration
	Dead  byte
	Alive byte
}
