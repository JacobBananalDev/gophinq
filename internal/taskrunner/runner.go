package taskrunner

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"
)

// ErrUsage indicates an unknown task or invalid task arguments.
var ErrUsage = errors.New("invalid usage")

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
	r := &Runner{
		out:   out,
		tasks: make(map[string]Task),
	}
	r.tasks["help"] = Task{
		Name:        "help",
		Description: "Show available tasks",
		Run:         func([]string) error { return r.help() },
	}
	return r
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

// Run validates and executes a task, or shows help when args is empty.
func (r *Runner) Run(args []string) error {
	if len(args) == 0 {
		args = []string{"help"}
	}

	task, ok := r.tasks[args[0]]
	if !ok {
		return fmt.Errorf("%w: unknown task %q; run help to list available tasks", ErrUsage, args[0])
	}
	taskArgs := args[1:]
	if len(taskArgs) < task.MinArgs || (task.MaxArgs != -1 && len(taskArgs) > task.MaxArgs) {
		return fmt.Errorf("%w: task %q received %d arguments; expected %s",
			ErrUsage, task.Name, len(taskArgs), argumentRange(task.MinArgs, task.MaxArgs))
	}
	if err := task.Run(taskArgs); err != nil {
		return fmt.Errorf("task %q: %w", task.Name, err)
	}
	return nil
}

func argumentRange(min, max int) string {
	switch {
	case max == -1:
		return fmt.Sprintf("at least %d", min)
	case min == max:
		return fmt.Sprintf("%d", min)
	default:
		return fmt.Sprintf("%d to %d", min, max)
	}
}

func (r *Runner) help() error {
	if r.out == nil {
		return errors.New("help output writer is nil")
	}

	names := make([]string, 0, len(r.tasks))
	for name := range r.tasks {
		names = append(names, name)
	}
	slices.Sort(names)

	var output strings.Builder
	output.WriteString("Usage: task <task> [args...]\n\nAvailable tasks:\n")
	for _, name := range names {
		fmt.Fprintf(&output, "  %s\t%s\n", name, r.tasks[name].Description)
	}
	text := output.String()
	n, err := io.WriteString(r.out, text)
	if err != nil {
		return fmt.Errorf("write help: %w", err)
	}
	if n != len(text) {
		return fmt.Errorf("write help: %w", io.ErrShortWrite)
	}
	return nil
}
