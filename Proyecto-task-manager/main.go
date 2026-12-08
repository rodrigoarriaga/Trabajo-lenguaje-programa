package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewReader(os.Stdin);
	var file string = "tasks.json";
	ultId, err := getLastId(file);
	if err != nil{
		fmt.Print("FATAL ERROR: ABORTANDO SISTEMAS, VALIDAR LA EXISTENCIA DEL JSON");
		os.Exit(0);
	}
	for{
		var opt_string string;
		fmt.Println("Que opción desea realizar: \nA = Listar\nB = Crear Tarea\nC = Editar Tarea\nE = Eliminar Tarea");
		fmt.Print("Opcion: ")
		opt_string, e := scanner.ReadString('\n');
		if e != nil{
			fmt.Print("Error en la entrada de datos");
			break
		}
		op_p := strings.ToLower(opt_string);
		op := strings.TrimSpace(op_p);
		

		switch op {
			case "a":
				fmt.Print("Ya va hijo listar")
			case "b":
				fmt.Print("Ya va hijo crear")
			case "c":
				fmt.Println("Comando 'update' listo para implementar")
			case "d":
				fmt.Println("Comando 'delete' listo para implementar")
			case "mark-in-progress":
				fmt.Println("Comando 'mark-in-progress' listo para implementar")
			case "mark-done":
				fmt.Println("Comando 'mark-done' listo para implementar")
			default:
				fmt.Printf("Comando desconocido: '%s'\n\n", op)
		}
	}
}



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