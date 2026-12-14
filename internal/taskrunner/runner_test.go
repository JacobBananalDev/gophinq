package taskrunner

import (
	"io"
	"testing"
)

func TestRegister(t *testing.T) {
	handler := func([]string) error { return nil }
	valid := Task{
		Name:        "example",
		Description: "Run an example task",
		MinArgs:     1,
		MaxArgs:     -1,
		Run:         handler,
	}

	tests := []struct {
		name    string
		task    Task
		wantErr bool
	}{
		{name: "valid", task: valid},
		{name: "empty name", task: Task{Name: "", Description: valid.Description, Run: handler}, wantErr: true},
		{name: "whitespace in name", task: Task{Name: "not valid", Description: valid.Description, Run: handler}, wantErr: true},
		{name: "control character in name", task: Task{Name: "not\x00valid", Description: valid.Description, Run: handler}, wantErr: true},
		{name: "option-like name", task: Task{Name: "-example", Description: valid.Description, Run: handler}, wantErr: true},
		{name: "empty description", task: Task{Name: "example", Description: " ", Run: handler}, wantErr: true},
		{name: "negative minimum", task: Task{Name: "example", Description: valid.Description, MinArgs: -1, Run: handler}, wantErr: true},
		{name: "invalid maximum", task: Task{Name: "example", Description: valid.Description, MaxArgs: -2, Run: handler}, wantErr: true},
		{name: "maximum below minimum", task: Task{Name: "example", Description: valid.Description, MinArgs: 2, MaxArgs: 1, Run: handler}, wantErr: true},
		{name: "nil handler", task: Task{Name: "example", Description: valid.Description}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner := New(io.Discard)
			err := runner.Register(tt.task)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Register() error = %v, want error %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if len(runner.tasks) != 0 {
					t.Errorf("failed registration changed the registry: %v", runner.tasks)
				}
				return
			}
			if _, ok := runner.tasks[tt.task.Name]; !ok {
				t.Errorf("registered task %q not found", tt.task.Name)
			}
		})
	}
}

func TestRegisterDuplicatePreservesOriginal(t *testing.T) {
	runner := New(io.Discard)
	original := Task{
		Name:        "example",
		Description: "Original task",
		Run:         func([]string) error { return nil },
	}
	if err := runner.Register(original); err != nil {
		t.Fatal(err)
	}

	duplicate := original
	duplicate.Description = "Replacement task"
	if err := runner.Register(duplicate); err == nil {
		t.Fatal("Register() accepted a duplicate name")
	}
	if got := runner.tasks[original.Name].Description; got != original.Description {
		t.Errorf("registered description = %q, want %q", got, original.Description)
	}
}
