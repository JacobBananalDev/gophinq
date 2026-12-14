package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/JacobBananalDev/gophinq/internal/taskrunner"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	runner := taskrunner.New(stdout)
	err := taskrunner.RegisterDevelopmentTasks(runner, stderr)
	if err == nil {
		err = runner.Run(args)
	}
	if err == nil {
		return 0
	}

	fmt.Fprintln(stderr, err)
	return exitCode(err)
}

func exitCode(err error) int {
	if errors.Is(err, taskrunner.ErrUsage) {
		return 2
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		if code := exitErr.ExitCode(); code > 0 && code <= 255 {
			return code
		}
	}
	return 1
}
