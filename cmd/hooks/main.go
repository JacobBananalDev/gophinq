package main

import (
	"fmt"
	"os"

	"github.com/JacobBananalDev/gophinq/internal/taskrunner"
)

func main() {
	if err := taskrunner.RunHooks(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
