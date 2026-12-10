package main

import (
// "fmt"
// "os"
// "strconv"
)

func GetTermSize() (int, int, error) {
	return 20, 10, nil

	// TODO: Use this part when I get click to set alive working

	//widthStr, ok := os.LookupEnv("COLUMNS")
	//if !ok {
	//  return 0, 0, fmt.Errorf("env var COLUMNS unset")
	//}
	//width, err := strconv.ParseUint(widthStr, 10, 32)
	//if err != nil {
	//  return 0, 0, fmt.Errorf("Error parsing COLUMNS as uint32: %w", err)
	//}

	//hight := 10 // TODO: Check which env var sets this cus I forgot

	//return int(width), hight, nil
}
