package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	if _, err := loadTasks(); err != nil {
		fmt.Printf("Error al inicializar el archivo de tareas: %v\n", err)
		return
	}

	command := os.Args[1]

	switch command {
	case "add":
		fmt.Println("Comando 'add' listo para implementar")
	case "list":
		fmt.Println("Comando 'list' listo para implementar")
	case "update":
		fmt.Println("Comando 'update' listo para implementar")
	case "delete":
		fmt.Println("Comando 'delete' listo para implementar")
	case "mark-in-progress":
		fmt.Println("Comando 'mark-in-progress' listo para implementar")
	case "mark-done":
		fmt.Println("Comando 'mark-done' listo para implementar")
	default:
		fmt.Printf("Comando desconocido: '%s'\n\n", command)
		printUsage()
	}
}

// printUsage muestra las instrucciones de uso si el usuario ingresa mal los argumentos
func printUsage() {
	fmt.Println("Uso: task-cli <comando> [argumentos]")
	fmt.Println("\nComandos disponibles:")
	fmt.Println("  add \"descripción\"          Agrega una nueva tarea")
	fmt.Println("  update <id> \"descripción\"  Actualiza la descripción de una tarea")
	fmt.Println("  delete <id>                Elimina una tarea")
	fmt.Println("  mark-in-progress <id>      Marca una tarea como en progreso")
	fmt.Println("  mark-done <id>             Marca una tarea como completada")
	fmt.Println("  list [todo|in-progress|done] Lista todas las tareas o filtra por estado")
}