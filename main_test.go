package main

import (
	"bytes"
	"io"
	"path/filepath"
	"testing"
)

func TestRun(t *testing.T) {
	file := filepath.Join(t.TempDir(), "todos.json")
	steps := []struct {
		args []string
		want string
	}{
		{[]string{"add", "Buy", "milk"}, "Added task 1: Buy milk\n"},
		{[]string{"add", "Write code"}, "Added task 2: Write code\n"},
		{[]string{"done", "1"}, "Completed task 1\n"},
		{[]string{"list"}, "[x] 1  Buy milk\n[ ] 2  Write code\n1 of 2 done\n"},
	}
	for _, s := range steps {
		var out bytes.Buffer
		if err := run(s.args, file, &out); err != nil {
			t.Fatalf("%v: %v", s.args, err)
		}
		if out.String() != s.want {
			t.Errorf("%v:\ngot  %q\nwant %q", s.args, out.String(), s.want)
		}
	}
}

func TestRunErrors(t *testing.T) {
	file := filepath.Join(t.TempDir(), "todos.json")
	bad := [][]string{{}, {"add"}, {"done", "abc"}, {"delete", "9"}, {"fly"}}
	for _, args := range bad {
		if err := run(args, file, io.Discard); err == nil {
			t.Errorf("%v: want an error, got nil", args)
		}
	}
}
