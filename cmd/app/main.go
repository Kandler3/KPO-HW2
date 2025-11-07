package main

import (
	"fmt"
	"os"

	"kpohw2/internal/application"
)

func main() {
	app := application.New(os.Stdin, os.Stdout, os.Stderr)
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
