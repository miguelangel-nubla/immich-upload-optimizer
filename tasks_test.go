package main

import (
	"os"
	"path/filepath"
	"testing"
	"text/template"
)

func mustTask(t *testing.T, name, command string) Task {
	t.Helper()
	tmpl, err := template.New("command").Parse(command)
	if err != nil {
		t.Fatal(err)
	}
	return Task{Name: name, Extensions: []string{"jpg"}, Command: command, CommandTemplate: tmpl}
}

// A later task that succeeds must make Process succeed even when an earlier
// task for the same extension failed.
func TestProcessFallbackTaskSucceedsAfterFailure(t *testing.T) {
	input := filepath.Join(t.TempDir(), "photo.jpg")
	if err := os.WriteFile(input, []byte("original content"), 0o600); err != nil {
		t.Fatal(err)
	}

	tp, err := NewTaskProcessor(input)
	if err != nil {
		t.Fatal(err)
	}
	defer tp.Close()

	tasks := []Task{
		mustTask(t, "failing", "exit 1"),
		mustTask(t, "working", "mv {{.folder}}/{{.name}}.{{.extension}} {{.folder}}/{{.name}}.webp"),
	}

	if err := tp.Process(tasks); err != nil {
		t.Fatalf("Process returned an error although the second task succeeded: %v", err)
	}
	if tp.ProcessedExtension != ".webp" {
		t.Fatalf("ProcessedExtension = %q, want .webp", tp.ProcessedExtension)
	}
}
