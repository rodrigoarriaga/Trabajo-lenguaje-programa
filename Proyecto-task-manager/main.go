package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"strconv"
)
//HELPERS
func interger_input(r *bufio.Reader) int{
	input_string, _ := r.ReadString('\n');
	input, err := strconv.Atoi(strings.TrimSpace(input_string))
	if err != nil {
		fmt.Println("Se le asigno el valor de 0 por mala escritura de datos")
		return 0
	}
	return input;
}

func main() {
	scanner := bufio.NewReader(os.Stdin);
	ultId, err := getLastId(file);
	if err != nil{
		fmt.Print("FATAL ERROR: ABORTANDO SISTEMAS, VALIDAR LA EXISTENCIA DEL JSON");
		os.Exit(0);
	}
	for {
		var opt_string string;
		fmt.Println("\nQue opción desea realizar: \nA = Listar\nB = Crear Tarea\nC = Editar Tarea\nE = Eliminar Tarea \nF = Salir del sistema");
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
				var days []int; //Me estoy muriendo del sueño
				var si_no int;
				fmt.Print("Titulo de la tarea: ");
				t, _ := scanner.ReadString('\n');
				t = strings.TrimSpace(t);
				fmt.Print("Descripcion de la tarea: ");
				desc, _ := scanner.ReadString('\n');
				desc = strings.TrimSpace(desc);
				fmt.Println("Dia 1 = lunes / Dia 2 = martes / Dia 3 = miercoles / Dia 4 = jueves / Dia 5 = viernes / Dia 6 = sabado / Dia 7 = domingo");
				fmt.Print("Marcar con un 1 o 0 los días activos\n");
				for i:= 0; i <= 6; i ++{
					fmt.Printf("Dia [%d]: ", i+1);
					si_no = interger_input(scanner)
					for si_no < 0 || si_no > 1 {
						fmt.Println("========= Ingrese una respuesta valida (0 o 1): =========")
						fmt.Printf("Dia [%d]:", i+1)
						si_no = interger_input(scanner)
					}
					days = append(days, si_no);
				}
				ultId,err = addTask(ultId + 1,t,desc,days,file);
				if err != nil {
					fmt.Print("Ha ocurrido un error en la creacion de tu tarea")
				} else{
					fmt.Printf("Tarea creada con exito (ID: %d)\n", ultId)
				}
			case "c":
				fmt.Println("Comando 'update' listo para implementar")
			case "d":
				fmt.Println("Comando 'delete' listo para implementar")
			case "e":
				fmt.Println("Comando 'mark-in-progress' listo para implementar")
			case "f":
				fmt.Print("Gracias por usar nuestro sistema buenas noches... :)")
				os.Exit(0);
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