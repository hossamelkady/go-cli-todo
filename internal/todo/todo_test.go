package todo

import (
	"path/filepath"
	"testing"
)

func TestAdd(t *testing.T) {
	var l List
	l.Add("Buy milk")
	l.Add("Write code")
	if len(l) != 2 {
		t.Fatalf("got %d tasks, want 2", len(l))
	}
	if l[0].ID != 1 || l[1].ID != 2 {
		t.Errorf("got IDs %d and %d, want 1 and 2", l[0].ID, l[1].ID)
	}
}

func TestComplete(t *testing.T) {
	var l List
	l.Add("Buy milk")
	if err := l.Complete(1); err != nil {
		t.Fatal(err)
	}
	if !l[0].Done || l[0].CompletedAt == nil {
		t.Errorf("task 1 is not marked as done: %+v", l[0])
	}
}

func TestDeleteKeepsIDs(t *testing.T) {
	var l List
	l.Add("one")
	l.Add("two")
	l.Add("three")
	if err := l.Delete(2); err != nil {
		t.Fatal(err)
	}
	item := l.Add("four")
	if item.ID != 4 {
		t.Errorf("new task got ID %d, want 4", item.ID)
	}
	if l[0].ID != 1 || l[1].ID != 3 {
		t.Errorf("got IDs %d and %d, want 1 and 3", l[0].ID, l[1].ID)
	}
}

func TestUnknownID(t *testing.T) {
	var l List
	l.Add("Buy milk")
	if err := l.Complete(7); err == nil {
		t.Error("Complete(7): want an error, got nil")
	}
	if err := l.Delete(7); err == nil {
		t.Error("Delete(7): want an error, got nil")
	}
}

func TestSaveAndLoad(t *testing.T) {
	file := filepath.Join(t.TempDir(), "todos.json")
	var l List
	l.Add("Buy milk")
	l.Complete(1)
	if err := l.Save(file); err != nil {
		t.Fatal(err)
	}

	var loaded List
	if err := loaded.Load(file); err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 1 || loaded[0].Title != "Buy milk" || !loaded[0].Done {
		t.Errorf("loaded %+v, want one done task called Buy milk", loaded)
	}
}

func TestLoadMissingFile(t *testing.T) {
	var l List
	if err := l.Load(filepath.Join(t.TempDir(), "missing.json")); err != nil {
		t.Fatalf("want no error for a missing file, got %v", err)
	}
	if len(l) != 0 {
		t.Errorf("got %d tasks, want 0", len(l))
	}
}
