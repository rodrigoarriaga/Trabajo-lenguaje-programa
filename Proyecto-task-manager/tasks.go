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


func filterTasksByStatus(tasks []Task, status string) []Task {
	if status == "" {
		return tasks
	}

	filtered := []Task{}
	for _, task := range tasks {
		if task.Status == status {
			filtered = append(filtered, task)
		}
	}
	return filtered
}

func isValidStatus(status string) bool {
	return status == "todo" || status == "in-progress" || status == "done"
}

func handleListCommand(args []string) {
	statusFilter := ""
	if len(args) > 0 {
		statusFilter = args[0]
		if !isValidStatus(statusFilter) {
			fmt.Printf("Error: estado inválido '%s'. Usa: todo, in-progress o done.\n", statusFilter)
			return
		}
	}

	tasks, err := loadTasks()
	if err != nil {
		fmt.Printf("Error al leer las tareas: %v\n", err)
		return
	}

	result := filterTasksByStatus(tasks, statusFilter)
	if len(result) == 0 {
		if statusFilter == "" {
			fmt.Println("No hay tareas registradas.")
		} else {
			fmt.Printf("No hay tareas con estado '%s'.\n", statusFilter)
		}
		return
	}

	for _, t := range result {
		fmt.Printf("[%d] (%s) %s | Creada: %s | Actualizada: %s\n",
			t.ID,
			t.Status,
			t.Description,
			t.CreatedAt.Format("2006-01-02 15:04"),
			t.UpdatedAt.Format("2006-01-02 15:04"),
		)
	}
}