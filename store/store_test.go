package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"taskcli/task"
)

func TestSaveThenLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	created := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	want := &task.List{
		Tasks: []task.Task{
			{ID: 1, Title: "Learn slices", Done: true, CreatedAt: created},
			{ID: 3, Title: "Buy milk", CreatedAt: created},
		},
		NextID: 4,
	}

	if err := Save(path, want); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got.NextID != want.NextID {
		t.Errorf("NextID = %d, want %d", got.NextID, want.NextID)
	}
	if len(got.Tasks) != len(want.Tasks) {
		t.Fatalf("got %d tasks, want %d", len(got.Tasks), len(want.Tasks))
	}
	for i := range want.Tasks {
		g, w := got.Tasks[i], want.Tasks[i]
		if g.ID != w.ID || g.Title != w.Title || g.Done != w.Done || !g.CreatedAt.Equal(w.CreatedAt) {
			t.Errorf("task %d = %+v, want %+v", i, g, w)
		}
	}
}

func TestSaveWritesReadableJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	l := &task.List{Tasks: []task.Task{{ID: 1, Title: "Learn slices"}}, NextID: 2}

	if err := Save(path, l); err != nil {
		t.Fatalf("Save: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}

	for _, key := range []string{`"tasks"`, `"next_id"`, `"id"`, `"title"`, `"done"`, `"created_at"`} {
		if !strings.Contains(string(data), key) {
			t.Errorf("file is missing key %s:\n%s", key, data)
		}
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o644 {
		t.Errorf("file permissions = %o, want 644", perm)
	}
}

func TestSaveBadPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "no-such-folder", "tasks.json")
	if err := Save(path, &task.List{}); err == nil {
		t.Error("Save into a missing folder: want an error, got nil")
	}
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T, path string)
		wantErr string
	}{
		{
			name:  "missing file means empty list",
			setup: func(t *testing.T, path string) {},
		},
		{
			name:    "broken JSON",
			setup:   writeFile("{oops"),
			wantErr: "parse",
		},
		{
			name:    "empty file",
			setup:   writeFile(""),
			wantErr: "parse",
		},
		{
			name: "unreadable (path is a folder)",
			setup: func(t *testing.T, path string) {
				if err := os.Mkdir(path, 0o755); err != nil {
					t.Fatal(err)
				}
			},
			wantErr: "read",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "tasks.json")
			tt.setup(t, path)

			got, err := Load(path)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Load: unexpected error %v", err)
				}
				if got == nil || len(got.Tasks) != 0 {
					t.Errorf("got %+v, want an empty list", got)
				}
				return
			}
			if err == nil || !strings.HasPrefix(err.Error(), tt.wantErr) {
				t.Errorf("err = %v, want an error starting with %q", err, tt.wantErr)
			}
		})
	}
}

func writeFile(content string) func(t *testing.T, path string) {
	return func(t *testing.T, path string) {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
