package main

import (
	"errors"
	"fmt"
	"time"
)


func nextTaskID(tasks []Task) int {
	maxID := 0
	for _, task := range tasks {
		if task.ID > maxID {
			maxID = task.ID
		}
	}
	return maxID + 1
}


func addTask(description string) (int, error) {
	if description == "" {
		return 0, errors.New("la descripción de la tarea no puede estar vacía")
	}

	tasks, err := loadTasks()
	if err != nil {
		return 0, err
	}

	now := time.Now()
	newTask := Task{
		ID:          nextTaskID(tasks),
		Description: description,
		Status:      "todo",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	tasks = append(tasks, newTask)

	if err := saveTasks(tasks); err != nil {
		return 0, err
	}

	return newTask.ID, nil
}


func handleAddCommand(args []string) {
	if len(args) < 1 {
		fmt.Println("Error: debes indicar una descripción para la tarea.")
		fmt.Println("Uso: task-cli add \"descripción\"")
		return
	}

	id, err := addTask(args[0])
	if err != nil {
		fmt.Printf("Error al agregar la tarea: %v\n", err)
		return
	}

	fmt.Printf("Task added successfully (ID: %d)\n", id)
}