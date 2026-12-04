package task

import (
	"errors"
	"slices"
	"testing"
)

func sampleList() *List {
	return &List{
		Tasks: []Task{
			{ID: 1, Title: "Learn slices", Done: true},
			{ID: 2, Title: "Finish Lab 8"},
			{ID: 3, Title: "Buy milk"},
		},
		NextID: 4,
	}
}

func ids(tasks []Task) []int {
	var out []int
	for _, t := range tasks {
		out = append(out, t.ID)
	}
	return out
}

func TestAdd(t *testing.T) {
	tests := []struct {
		name      string
		title     string
		wantTitle string
		wantErr   error
	}{
		{name: "normal title", title: "Learn slices", wantTitle: "Learn slices"},
		{name: "trims spaces", title: "  Buy milk  ", wantTitle: "Buy milk"},
		{name: "empty title", title: "", wantErr: ErrEmptyTitle},
		{name: "spaces only", title: "   ", wantErr: ErrEmptyTitle},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var l List
			got, err := l.Add(tt.title)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if len(l.Tasks) != 0 {
					t.Errorf("list has %d tasks after a failed add, want 0", len(l.Tasks))
				}
				return
			}

			if got.ID != 1 || got.Title != tt.wantTitle || got.Done || got.CreatedAt.IsZero() {
				t.Errorf("got %+v, want ID 1, title %q, not done, created_at set", got, tt.wantTitle)
			}
			if len(l.Tasks) != 1 {
				t.Errorf("list has %d tasks, want 1", len(l.Tasks))
			}
		})
	}
}

func TestAddIDsIncrease(t *testing.T) {
	var l List
	for _, title := range []string{"a", "b", "c"} {
		if _, err := l.Add(title); err != nil {
			t.Fatalf("Add(%q): %v", title, err)
		}
	}
	if got, want := ids(l.Tasks), []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("IDs = %v, want %v", got, want)
	}
	if l.NextID != 4 {
		t.Errorf("NextID = %d, want 4", l.NextID)
	}
}

func TestComplete(t *testing.T) {
	tests := []struct {
		name    string
		id      int
		wantErr error
		wantMsg string
	}{
		{name: "pending task", id: 2},
		{name: "already done task", id: 1},
		{name: "unknown id", id: 99, wantErr: ErrNotFound, wantMsg: "complete 99: task not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := sampleList()
			err := l.Complete(tt.id)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if err.Error() != tt.wantMsg {
					t.Errorf("message = %q, want %q", err.Error(), tt.wantMsg)
				}
				return
			}

			for _, task := range l.Tasks {
				if task.ID == tt.id && !task.Done {
					t.Errorf("task %d is not done after Complete", tt.id)
				}
			}
		})
	}
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name    string
		id      int
		wantIDs []int
		wantErr error
	}{
		{name: "first task", id: 1, wantIDs: []int{2, 3}},
		{name: "middle task", id: 2, wantIDs: []int{1, 3}},
		{name: "last task", id: 3, wantIDs: []int{1, 2}},
		{name: "unknown id", id: 99, wantIDs: []int{1, 2, 3}, wantErr: ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := sampleList()
			err := l.Delete(tt.id)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil && err.Error() != "delete 99: task not found" {
				t.Errorf("message = %q, want %q", err.Error(), "delete 99: task not found")
			}
			if got := ids(l.Tasks); !slices.Equal(got, tt.wantIDs) {
				t.Errorf("IDs left = %v, want %v", got, tt.wantIDs)
			}
		})
	}
}

func TestDeleteDoesNotReuseID(t *testing.T) {
	l := sampleList()
	if err := l.Delete(3); err != nil {
		t.Fatalf("Delete(3): %v", err)
	}
	got, err := l.Add("new task")
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if got.ID != 4 {
		t.Errorf("new task ID = %d, want 4 (IDs must not be reused)", got.ID)
	}
}

func TestFilter(t *testing.T) {
	tests := []struct {
		name    string
		list    *List
		filter  string
		wantIDs []int
		wantErr error
	}{
		{name: "all", list: sampleList(), filter: "all", wantIDs: []int{1, 2, 3}},
		{name: "pending", list: sampleList(), filter: "pending", wantIDs: []int{2, 3}},
		{name: "done", list: sampleList(), filter: "done", wantIDs: []int{1}},
		{name: "empty list", list: &List{}, filter: "all", wantIDs: nil},
		{name: "unknown filter", list: sampleList(), filter: "foo", wantErr: ErrInvalidFilter},
		{name: "unknown filter on empty list", list: &List{}, filter: "foo", wantErr: ErrInvalidFilter},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.list.Filter(tt.filter)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil && err.Error() != `invalid filter "foo"` {
				t.Errorf("message = %q, want %q", err.Error(), `invalid filter "foo"`)
			}
			if !slices.Equal(ids(got), tt.wantIDs) {
				t.Errorf("IDs = %v, want %v", ids(got), tt.wantIDs)
			}
		})
	}
}
