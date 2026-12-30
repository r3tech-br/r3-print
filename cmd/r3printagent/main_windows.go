//go:build windows

package main

import (
	"log"
)

func main() {
	if err := RunMain(); err != nil {
		log.Fatal(err)
	}
}