package task

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrNotFound      = errors.New("task not found")
	ErrEmptyTitle    = errors.New("title cannot be empty")
	ErrInvalidFilter = errors.New("invalid filter")
)

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

type List struct {
	Tasks  []Task `json:"tasks"`
	NextID int    `json:"next_id"`
}

func (l *List) Add(title string) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, ErrEmptyTitle
	}

	if l.NextID == 0 {
		l.NextID = 1
	}

	t := Task{
		ID:        l.NextID,
		Title:     title,
		CreatedAt: time.Now(),
	}
	l.Tasks = append(l.Tasks, t)
	l.NextID++
	return t, nil
}

func (l *List) Complete(id int) error {
	for i := range l.Tasks {
		if l.Tasks[i].ID == id {
			l.Tasks[i].Done = true
			return nil
		}
	}
	return fmt.Errorf("complete %d: %w", id, ErrNotFound)
}

func (l *List) Delete(id int) error {
	for i := range l.Tasks {
		if l.Tasks[i].ID == id {
			l.Tasks = append(l.Tasks[:i], l.Tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("delete %d: %w", id, ErrNotFound)
}

func (l *List) Filter(f string) ([]Task, error) {
	if f != "all" && f != "pending" && f != "done" {
		return nil, fmt.Errorf("%w %q", ErrInvalidFilter, f)
	}

	var out []Task
	for _, t := range l.Tasks {
		if f == "all" || (f == "done") == t.Done {
			out = append(out, t)
		}
	}
	return out, nil
}
