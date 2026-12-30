//go:build windows

package main

import (
	"os"
)

func main() {
	if err := RunMain(); err != nil {
		ShowStartupError(err.Error())
		os.Exit(1)
	}
}