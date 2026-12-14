package taskrunner

import (
	"fmt"
	"io"
	"strings"
	"unicode"
)

// Task describes a development task and its accepted argument count.
// MaxArgs may be -1 to allow any number of arguments above MinArgs.
type Task struct {
	Name        string
	Description string
	MinArgs     int
	MaxArgs     int
	Run         func([]string) error
}

// Runner holds the registered tasks and the destination for help output.
type Runner struct {
	out   io.Writer
	tasks map[string]Task
}

// New creates a runner that writes help output to out.
func New(out io.Writer) *Runner {
	return &Runner{
		out:   out,
		tasks: make(map[string]Task),
	}
}

// Register adds a task to the runner.
func (r *Runner) Register(task Task) error {
	if task.Name == "" || strings.HasPrefix(task.Name, "-") ||
		strings.IndexFunc(task.Name, func(r rune) bool {
			return unicode.IsSpace(r) || unicode.IsControl(r)
		}) >= 0 {
		return fmt.Errorf("invalid task name %q", task.Name)
	}
	if strings.TrimSpace(task.Description) == "" {
		return fmt.Errorf("task %q must have a description", task.Name)
	}
	if task.MinArgs < 0 || task.MaxArgs < -1 ||
		(task.MaxArgs != -1 && task.MaxArgs < task.MinArgs) {
		return fmt.Errorf("task %q has an invalid argument range", task.Name)
	}
	if task.Run == nil {
		return fmt.Errorf("task %q must have a handler", task.Name)
	}
	if _, exists := r.tasks[task.Name]; exists {
		return fmt.Errorf("task %q is already registered", task.Name)
	}

	r.tasks[task.Name] = task
	return nil
}
