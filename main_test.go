package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func useTempHome(t *testing.T) string {
	home := t.TempDir()
	t.Setenv("HOME", home)
	return home
}

func TestRunLessonSession(t *testing.T) {
	useTempHome(t)

	steps := []struct {
		args []string
		want string
	}{
		{[]string{"add", "Learn slices"}, "Added task 1\n"},
		{[]string{"add", "Finish Lab 8"}, "Added task 2\n"},
		{[]string{"list"}, "1 [ ] Learn slices\n2 [ ] Finish Lab 8\n"},
		{[]string{"complete", "1"}, "Completed task 1\n"},
		{[]string{"list", "--filter=pending"}, "2 [ ] Finish Lab 8\n"},
		{[]string{"delete", "2"}, "Deleted task 2\n"},
		{[]string{"list", "--filter=done"}, "1 [x] Learn slices\n"},
	}

	for _, s := range steps {
		var out bytes.Buffer
		if err := run(s.args, &out); err != nil {
			t.Fatalf("run %v: unexpected error %v", s.args, err)
		}
		if out.String() != s.want {
			t.Errorf("run %v:\n got %q\nwant %q", s.args, out.String(), s.want)
		}
	}
}

func TestRunOurDecisions(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"unquoted title is joined", []string{"add", "buy", "milk"}, "Added task 1\n"},
		{"list with no tasks prints nothing", []string{"list"}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useTempHome(t)
			var out bytes.Buffer
			if err := run(tt.args, &out); err != nil {
				t.Fatalf("unexpected error %v", err)
			}
			if out.String() != tt.want {
				t.Errorf("got %q, want %q", out.String(), tt.want)
			}
		})
	}
}

func TestRunCompleteTwice(t *testing.T) {
	useTempHome(t)
	for _, args := range [][]string{{"add", "x"}, {"complete", "1"}} {
		if err := run(args, &bytes.Buffer{}); err != nil {
			t.Fatalf("run %v: %v", args, err)
		}
	}
	var out bytes.Buffer
	if err := run([]string{"complete", "1"}, &out); err != nil {
		t.Fatalf("second complete: %v", err)
	}
	if out.String() != "Completed task 1\n" {
		t.Errorf("got %q, want %q", out.String(), "Completed task 1\n")
	}
}

func TestRunErrors(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"no arguments", nil, "usage: taskcli [args]"},
		{"unknown command", []string{"fly"}, `unknown command "fly"`},
		{"add without title", []string{"add"}, `usage: taskcli add "<title>"`},
		{"add empty title", []string{"add", "   "}, "title cannot be empty"},
		{"complete without id", []string{"complete"}, "usage: taskcli complete <id>"},
		{"delete without id", []string{"delete"}, "usage: taskcli delete <id>"},
		{"complete non-number id", []string{"complete", "abc"}, `invalid task id "abc"`},
		{"delete non-number id", []string{"delete", "abc"}, `invalid task id "abc"`},
		{"complete unknown id", []string{"complete", "99"}, "complete 99: task not found"},
		{"delete unknown id", []string{"delete", "99"}, "delete 99: task not found"},
		{"unknown filter", []string{"list", "--filter=foo"}, `invalid filter "foo"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useTempHome(t)
			var out bytes.Buffer
			err := run(tt.args, &out)

			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("err = %v, want %q", err, tt.wantErr)
			}
			if out.Len() != 0 {
				t.Errorf("printed %q to stdout on error, want nothing", out.String())
			}
		})
	}
}

func TestRunBrokenFile(t *testing.T) {
	home := useTempHome(t)
	path := filepath.Join(home, fileName)
	if err := os.WriteFile(path, []byte("{oops"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := run([]string{"list"}, &bytes.Buffer{}); err == nil {
		t.Error("want an error for a broken task file, got nil")
	}
}

func TestRunSaveFails(t *testing.T) {
	home := useTempHome(t)
	path := filepath.Join(home, fileName)

	if err := run([]string{"add", "x"}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o444); err != nil {
		t.Fatal(err)
	}
	if os.Getuid() == 0 {
		t.Skip("root can write read-only files")
	}

	for _, args := range [][]string{{"add", "y"}, {"complete", "1"}, {"delete", "1"}} {
		var out bytes.Buffer
		if err := run(args, &out); err == nil {
			t.Errorf("run %v: want a save error, got nil", args)
		}
		if out.Len() != 0 {
			t.Errorf("run %v: printed %q although saving failed", args, out.String())
		}
	}
}
