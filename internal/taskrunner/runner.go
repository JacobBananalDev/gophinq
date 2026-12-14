package taskrunner

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"
)

// ErrUsage indicates an unknown task or invalid task arguments.
var ErrUsage = errors.New("invalid usage")

// Task describes a development task and its accepted argument count.
// MaxArgs may be -1 to allow any number of arguments above MinArgs.
// Usage and Details optionally describe task-specific help.
type Task struct {
	Name        string
	Description string
	Usage       string
	Details     string
	MinArgs     int
	MaxArgs     int
	Run         func([]string) error
}

// Runner holds the registered tasks and the destination for help output.
type Runner struct {
	out   io.Writer
	tasks map[string]Task
	color bool
}

// New creates a runner that writes help output to out.
func New(out io.Writer) *Runner {
	r := &Runner{
		out:   out,
		tasks: make(map[string]Task),
		color: supportsColor(out),
	}
	r.tasks["help"] = Task{
		Name:        "help",
		Description: "Show available tasks or help for one task",
		Usage:       "help [task]",
		MaxArgs:     1,
		Run: func(args []string) error {
			if len(args) == 1 {
				return r.taskHelp(args[0])
			}
			return r.help()
		},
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
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		args = []string{"help"}
	}

	task, ok := r.tasks[args[0]]
	if !ok {
		return fmt.Errorf("%w: unknown task %q; run help to list available tasks", ErrUsage, args[0])
	}
	taskArgs := args[1:]
	if len(taskArgs) == 1 && (taskArgs[0] == "-h" || taskArgs[0] == "--help") {
		return r.taskHelp(task.Name)
	}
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
	names := make([]string, 0, len(r.tasks))
	width := 0
	for name := range r.tasks {
		if name == "help" {
			continue
		}
		names = append(names, name)
		if len(name) > width {
			width = len(name)
		}
	}
	slices.Sort(names)

	var output strings.Builder
	fmt.Fprintf(&output, "  %s\n\n", r.styled("1;36", "GOPHINQ / DEVELOPMENT TASKS"))
	r.appendUsage(&output, "<task> [arguments]")
	output.WriteByte('\n')
	fmt.Fprintf(&output, "  %s\n", r.styled("1", "Available tasks:"))
	for _, name := range names {
		fmt.Fprintf(&output, "    %s%s  %s\n", r.styled("32", name), strings.Repeat(" ", width-len(name)), r.tasks[name].Description)
	}
	fmt.Fprintf(&output, "\n  %s ./run.ysh <task> --help\n", r.styled("36", "Task help:"))
	return r.writeHelp(output.String())
}

func (r *Runner) taskHelp(name string) error {
	task, ok := r.tasks[name]
	if !ok {
		return fmt.Errorf("%w: unknown task %q; run help to list available tasks", ErrUsage, name)
	}
	usage := task.Usage
	if usage == "" {
		usage = task.Name
		if task.MaxArgs != 0 {
			usage += " [arguments...]"
		}
	}
	var output strings.Builder
	fmt.Fprintf(&output, "  %s\n\n", r.styled("1;36", "GOPHINQ / "+strings.ToUpper(task.Name)))
	r.appendUsage(&output, usage)
	output.WriteByte('\n')
	fmt.Fprintf(&output, "  %s\n", task.Description)
	if task.Details != "" {
		fmt.Fprintf(&output, "\n  %s\n", strings.ReplaceAll(task.Details, "\n", "\n  "))
	}
	fmt.Fprintf(&output, "\n  %s go run ./cmd/task help\n", r.styled("36", "All tasks:"))
	return r.writeHelp(output.String())
}

func (r *Runner) appendUsage(output *strings.Builder, usage string) {
	fmt.Fprintf(output, "  %s\n", r.styled("1", "Usage:"))
	for _, entry := range []string{"./run.ysh", "./run.sh", `.\run.ps1`, "go run ./cmd/task"} {
		fmt.Fprintf(output, "    %s %s\n", entry, usage)
	}
}

func (r *Runner) writeHelp(text string) error {
	if r.out == nil {
		return errors.New("help output writer is nil")
	}
	n, err := io.WriteString(r.out, text)
	if err != nil {
		return fmt.Errorf("write help: %w", err)
	}
	if n != len(text) {
		return fmt.Errorf("write help: %w", io.ErrShortWrite)
	}
	return nil
}

func (r *Runner) styled(code, text string) string {
	if !r.color {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

func supportsColor(out io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	file, ok := out.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
