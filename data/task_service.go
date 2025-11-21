package data

import (
	"errors"
	"strings"
	"sync"
	"task_manager/models"
	"time"
)

var (
	tasks  = []models.Task{}
	mu     = &sync.Mutex{}
	nextID = 1
)

// GetAllTasks returns a copy of all tasks
func GetAllTasks() []models.Task {
	mu.Lock()
	defer mu.Unlock()
	return append([]models.Task{}, tasks...)
}

func GetTaskByID(id int) (models.Task, error) {
	mu.Lock()
	defer mu.Unlock()
	for _, t := range tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return models.Task{}, errors.New("task not found")
}

// Adds a new task to the in-memory store
func CreateTask(title, desc, due, status string) models.Task {
	mu.Lock()
	defer mu.Unlock()

	if strings.TrimSpace(status) == "" {
		status = "pending"
	}

	task := models.Task{
		ID:          nextID,
		Title:       title,
		Description: desc,
		DueDate:     due,
		Status:      status,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	nextID++
	tasks = append(tasks, task)
	return task
}


// Updates an existing task by ID
func UpdateTask(id int, updates map[string]string) (models.Task, error) {
	mu.Lock()
	defer mu.Unlock()
	for i, t := range tasks {
		if t.ID == id {
			if v, ok := updates["title"]; ok {
				tasks[i].Title = v
			}
			if v, ok := updates["description"]; ok {
				tasks[i].Description = v
			}
			if v, ok := updates["due_date"]; ok {
				tasks[i].DueDate = v
			}
			if v, ok := updates["status"]; ok {
				tasks[i].Status = v
			}
			tasks[i].UpdatedAt = time.Now()
			return tasks[i], nil
		}
	}
	return models.Task{}, errors.New("task not found")
}

// Deletes a task by ID
func DeleteTask(id int) error {
	mu.Lock()
	defer mu.Unlock()
	for i, t := range tasks {
		if t.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			return nil
		}
	}
	return errors.New("task not found")
}