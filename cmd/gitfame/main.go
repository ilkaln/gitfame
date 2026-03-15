//go:build !solution

package main

import (
	"fmt"
	"os"

	"github.com/ilkaln/gitfame/cmd/internal"
)

func Run() error {
	cnf, err := ParseArgs()
	if err != nil {
		return err
	}

	return internal.Processing(cnf)
}

func main() {
	fmt.Fprintf(os.Stderr, "Running...\n")

	err := Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "Successful run\n")
}
