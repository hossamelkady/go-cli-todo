// Package todo keeps a list of tasks and saves it to a JSON file.
package todo

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

// Item is one task on the list.
type Item struct {
	ID          int        `json:"id"`
	Title       string     `json:"title"`
	Done        bool       `json:"done"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// List is all the tasks, in the order they were added.
type List []Item

// Add puts a new task at the end of the list and returns it.
func (l *List) Add(title string) Item {
	nextID := 1
	for _, item := range *l {
		if item.ID >= nextID {
			nextID = item.ID + 1
		}
	}
	item := Item{ID: nextID, Title: title, CreatedAt: time.Now()}
	*l = append(*l, item)
	return item
}

// Complete marks the task with the given ID as done.
func (l List) Complete(id int) error {
	i, err := l.indexOf(id)
	if err != nil {
		return err
	}
	now := time.Now()
	l[i].Done = true
	l[i].CompletedAt = &now
	return nil
}

// Delete removes the task with the given ID.
func (l *List) Delete(id int) error {
	i, err := l.indexOf(id)
	if err != nil {
		return err
	}
	*l = append((*l)[:i], (*l)[i+1:]...)
	return nil
}

func (l List) indexOf(id int) (int, error) {
	for i, item := range l {
		if item.ID == id {
			return i, nil
		}
	}
	return -1, fmt.Errorf("no task with ID %d", id)
}

// Save writes the list to a file as JSON.
func (l List) Save(filename string) error {
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(filename, data, 0644)
}

// Load reads the list from a file. A missing file means an empty list.
func (l *List) Load(filename string) error {
	data, err := os.ReadFile(filename)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, l)
}
