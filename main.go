package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"taskcli/store"
	"taskcli/task"
)

const fileName = ".taskcli.json"

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: taskcli [args]")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find home folder: %w", err)
	}
	path := filepath.Join(home, fileName)

	list, err := store.Load(path)
	if err != nil {
		return err
	}

	cmd, rest := args[0], args[1:]
	switch cmd {
	case "add":
		return runAdd(out, path, list, rest)
	case "list":
		return runList(out, list, rest)
	case "complete":
		return runComplete(out, path, list, rest)
	case "delete":
		return runDelete(out, path, list, rest)
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
}

func runAdd(out io.Writer, path string, list *task.List, args []string) error {
	if len(args) == 0 {
		return errors.New(`usage: taskcli add "<title>"`)
	}

	t, err := list.Add(strings.Join(args, " "))
	if err != nil {
		return err
	}
	if err := store.Save(path, list); err != nil {
		return err
	}
	fmt.Fprintf(out, "Added task %d\n", t.ID)
	return nil
}

func runList(out io.Writer, list *task.List, args []string) error {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	filter := fs.String("filter", "all", "show all, pending or done tasks")
	fs.Parse(args)

	tasks, err := list.Filter(*filter)
	if err != nil {
		return err
	}
	for _, t := range tasks {
		mark := " "
		if t.Done {
			mark = "x"
		}
		fmt.Fprintf(out, "%d [%s] %s\n", t.ID, mark, t.Title)
	}
	return nil
}

func runComplete(out io.Writer, path string, list *task.List, args []string) error {
	id, err := parseID("complete", args)
	if err != nil {
		return err
	}
	if err := list.Complete(id); err != nil {
		return err
	}
	if err := store.Save(path, list); err != nil {
		return err
	}
	fmt.Fprintf(out, "Completed task %d\n", id)
	return nil
}

func runDelete(out io.Writer, path string, list *task.List, args []string) error {
	id, err := parseID("delete", args)
	if err != nil {
		return err
	}
	if err := list.Delete(id); err != nil {
		return err
	}
	if err := store.Save(path, list); err != nil {
		return err
	}
	fmt.Fprintf(out, "Deleted task %d\n", id)
	return nil
}

func parseID(cmd string, args []string) (int, error) {
	if len(args) == 0 {
		return 0, fmt.Errorf("usage: taskcli %s <id>", cmd)
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return 0, fmt.Errorf("invalid task id %q", args[0])
	}
	return id, nil
}
