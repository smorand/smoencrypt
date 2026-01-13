package main

import (
	"os"

	"github.com/seb-music/smoencrypt/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
