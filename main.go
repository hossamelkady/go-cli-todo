// Command todo is a small to-do list for the terminal.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/hossamelkady/go-cli-todo/internal/todo"
)

const usage = `usage:
  todo add <task>     add a task
  todo list           show all tasks
  todo done <id>      mark a task as done
  todo delete <id>    delete a task`

func main() {
	file := os.Getenv("TODO_FILE")
	if file == "" {
		file = "todos.json"
	}
	if err := run(os.Args[1:], file, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, file string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("no command\n" + usage)
	}

	var list todo.List
	if err := list.Load(file); err != nil {
		return err
	}

	switch args[0] {
	case "add":
		title := strings.TrimSpace(strings.Join(args[1:], " "))
		if title == "" {
			return errors.New("add needs a task")
		}
		item := list.Add(title)
		fmt.Fprintf(out, "Added task %d: %s\n", item.ID, item.Title)
	case "list":
		printList(out, list)
		return nil
	case "done":
		id, err := parseID(args)
		if err != nil {
			return err
		}
		if err := list.Complete(id); err != nil {
			return err
		}
		fmt.Fprintf(out, "Completed task %d\n", id)
	case "delete":
		id, err := parseID(args)
		if err != nil {
			return err
		}
		if err := list.Delete(id); err != nil {
			return err
		}
		fmt.Fprintf(out, "Deleted task %d\n", id)
	default:
		return fmt.Errorf("unknown command %q\n%s", args[0], usage)
	}

	return list.Save(file)
}

func parseID(args []string) (int, error) {
	if len(args) != 2 {
		return 0, fmt.Errorf("%s needs one task ID", args[0])
	}
	id, err := strconv.Atoi(args[1])
	if err != nil {
		return 0, fmt.Errorf("%q is not a task ID", args[1])
	}
	return id, nil
}

func printList(out io.Writer, list todo.List) {
	if len(list) == 0 {
		fmt.Fprintln(out, "Nothing to do. Add a task with: todo add <task>")
		return
	}
	done := 0
	for _, item := range list {
		mark := " "
		if item.Done {
			mark = "x"
			done++
		}
		fmt.Fprintf(out, "[%s] %d  %s\n", mark, item.ID, item.Title)
	}
	fmt.Fprintf(out, "%d of %d done\n", done, len(list))
}
