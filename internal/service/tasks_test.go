package service

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/tlavu2004/today-tasks/internal/repository"
)

func TestCreate(t *testing.T) {
	store, err := repository.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	tasks := Tasks{Tasks: store}
	if _, err := tasks.Create("  "); !errors.Is(err, ErrInvalid) {
		t.Fatalf("blank title returned %v, want ErrInvalid", err)
	}
	task, err := tasks.Create("  Learn Go  ")
	if err != nil {
		t.Fatal(err)
	}
	if task.Title != "Learn Go" || task.Completed {
		t.Fatalf("unexpected task: %+v", task)
	}
}

func TestTaskPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.db")
	store, err := repository.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	task, createErr := store.Create("Learn Go")
	closeErr := store.Close()
	if createErr != nil {
		t.Fatal(createErr)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	reopened, err := repository.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	tasks, err := reopened.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0] != task {
		t.Fatalf("after reopening got %+v, want %+v", tasks, task)
	}
}
