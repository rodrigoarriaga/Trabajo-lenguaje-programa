package main

import (
	"encoding/json"
	"errors"
	"os"
)


const tasksFile = "tasks.json"



func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(tasksFile, data, 0644)
}

func loadTasks() ([]Task, error) {
	data, err := os.ReadFile(tasksFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			emptyTasks := []Task{}
			if saveErr := saveTasks(emptyTasks); saveErr != nil {
				return nil, saveErr
			}
			return emptyTasks, nil
		}
		return nil, err
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}

	if tasks == nil {
		tasks = []Task{}
	}

	return tasks, nil
}