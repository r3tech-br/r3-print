//go:build !windows

package main

import (
	"log"

	"github.com/r3tech-br/r3-print/internal/localui"
)

func main() {
	if err := localui.Run(); err != nil {
		log.Fatal(err)
	}
}