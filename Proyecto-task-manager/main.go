package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// HELPERS
func interger_input(r *bufio.Reader) int {
	input_string, _ := r.ReadString('\n')
	input, err := strconv.Atoi(strings.TrimSpace(input_string))
	if err != nil {
		fmt.Println("Se le asigno el valor de 0 por mala escritura de datos")
		return 0
	}
	return input
}

func main() {
	scanner := bufio.NewReader(os.Stdin)
	ultId, err := getLastId(file)
	if err != nil {
		fmt.Print("FATAL ERROR: ABORTANDO SISTEMAS, VALIDAR LA EXISTENCIA DEL JSON")
		os.Exit(0)
	}
	for {
		var opt_string string
		fmt.Println("\nQue opción desea realizar:\nA = Listar\nB = Crear Tarea\nC = Editar Tarea\nD = Eliminar Tarea\nE = Cambiar Estatus\nF = Salir del sistema")
		fmt.Print("Opcion: ")
		opt_string, e := scanner.ReadString('\n')
		if e != nil {
			fmt.Print("Error en la entrada de datos")
			break
		}
		op_p := strings.ToLower(opt_string)
		op := strings.TrimSpace(op_p)
		switch op {
		case "a":
			if err := listTasks(""); err != nil {
				fmt.Printf("Error al listar las tareas: %v\n", err)
			}
		case "b":
			var days []int //Me estoy muriendo del sueño
			var si_no int
			fmt.Print("Titulo de la tarea: ")
			t, _ := scanner.ReadString('\n')
			t = strings.TrimSpace(t)
			fmt.Print("Descripcion de la tarea: ")
			desc, _ := scanner.ReadString('\n')
			desc = strings.TrimSpace(desc)
			fmt.Println("Dia 1 = lunes / Dia 2 = martes / Dia 3 = miercoles / Dia 4 = jueves / Dia 5 = viernes / Dia 6 = sabado / Dia 7 = domingo")
			fmt.Print("Marcar con un 1 o 0 los días activos\n")
			for i := 0; i <= 6; i++ {
				fmt.Printf("Dia [%d]: ", i+1)
				si_no = interger_input(scanner)
				for si_no < 0 || si_no > 1 {
					fmt.Println("========= Ingrese una respuesta valida (0 o 1): =========")
					fmt.Printf("Dia [%d]:", i+1)
					si_no = interger_input(scanner)
				}
				days = append(days, si_no)
			}
			ultId, err = addTask(ultId+1, t, desc, days, file)
			if err != nil {
				fmt.Print("Ha ocurrido un error en la creacion de tu tarea")
			} else {
				fmt.Printf("Tarea creada con exito (ID: %d)\n", ultId)
			}
		case "c":
			fmt.Println("\n--- Tareas disponibles ---")
			if err := listTasks(""); err != nil {
				fmt.Printf("Error al listar las tareas: %v\n", err)
				break
			}

			fmt.Print("ID de la tarea a editar: ")
			id := interger_input(scanner)

			_, tareaActual, err := findTaskById(id)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				break
			}

			fmt.Printf("Editando [%d] %s\n", tareaActual.Id, tareaActual.Title)

			fmt.Print("Nuevo título (Presione enter para mantener actual): ")
			nuevoTitulo, _ := scanner.ReadString('\n')
			nuevoTitulo = strings.TrimSpace(nuevoTitulo)
			fmt.Print("Nueva descripción (Presione enter para mantener actual): ")
			nuevaDesc, _ := scanner.ReadString('\n')
			nuevaDesc = strings.TrimSpace(nuevaDesc)

			fmt.Print("¿Deseas actualizar los días? (1 = Sí / 0 = No): ")
			respDias := interger_input(scanner)
			for respDias != 0 && respDias != 1 {
				fmt.Println("========= Ingrese una respuesta valida (1 = Sí / 0 = No): =========")
				fmt.Print("¿Deseas actualizar los días? (1 = Sí / 0 = No): ")
				respDias = interger_input(scanner)
			}

			var nuevosDias []int
			if respDias == 1 {
				fmt.Println("Dia 1 = lunes / Dia 2 = martes / Dia 3 = miercoles / Dia 4 = jueves / Dia 5 = viernes / Dia 6 = sabado / Dia 7 = domingo")
				fmt.Println("Marcar con un 1 o 0 los días activos:")
				for i := 0; i <= 6; i++ {
					fmt.Printf("Dia [%d]: ", i+1)
					val := interger_input(scanner)
					for val < 0 || val > 1 {
						fmt.Println("========= Ingrese una respuesta valida (0 o 1): =========")
						fmt.Printf("Dia [%d]: ", i+1)
						val = interger_input(scanner)
					}
					nuevosDias = append(nuevosDias, val)
				}
			}

			if err := updateTask(id, nuevoTitulo, nuevaDesc, nuevosDias); err != nil {
				fmt.Printf("Error al actualizar: %v\n", err)
			} else {
				fmt.Println("Tarea actualizada con éxito.")
			}
		case "d":
			fmt.Println("\n--- Tareas disponibles ---")
			if err := listTasks(""); err != nil {
				fmt.Printf("Error al listar las tareas: %v\n", err)
				break
			}
			fmt.Print("ID de la tarea a eliminar: ")
			id := interger_input(scanner)

			_, tareaBorrar, err := findTaskById(id)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				break
			}

			fmt.Printf("Vas a eliminar: [%d] %s\n", tareaBorrar.Id, tareaBorrar.Title)
			fmt.Print("¿Confirmar eliminación? (1 = Sí / 0 = No): ")
			confirmar := interger_input(scanner)
			for confirmar != 0 && confirmar != 1 {
				fmt.Println("========= Ingrese una respuesta valida (1 = Sí / 0 = No): =========")
				fmt.Print("¿Confirmar eliminación? (1 = Sí / 0 = No): ")
				confirmar = interger_input(scanner)
			}

			if confirmar == 0 {
				fmt.Println("Eliminación cancelada.")
				break
			}

			if err := deleteTask(id); err != nil {
				fmt.Printf("Error al eliminar la tarea: %v\n", err)
			} else {
				fmt.Println("Tarea eliminada con éxito.")
			}
		case "e":
			fmt.Println("\n--- Tareas disponibles ---")
			if err := listTasks(""); err != nil {
				fmt.Printf("Error al listar las tareas: %v\n", err)
				break
			}

			fmt.Print("ID de la tarea a cambiar de estatus: ")
			id := interger_input(scanner)

			_, tareaActual, err := findTaskById(id)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				break
			}

			fmt.Printf("Tarea: [%d] %s | Estatus actual: %s\n", tareaActual.Id, tareaActual.Title, tareaActual.Status)
			fmt.Println("Seleccione el nuevo estatus:\n1 = To-do\n2 = in-progress\n3 = done")
			fmt.Print("Opción: ")
			opEstado := interger_input(scanner)

			for opEstado < 1 || opEstado > 3 {
				fmt.Println("========= Ingrese una opción válida (1, 2 o 3): =========")
				fmt.Print("Opción: ")
				opEstado = interger_input(scanner)
			}

			var nuevoEstado string
			switch opEstado {
			case 1:
				nuevoEstado = "To-do"
			case 2:
				nuevoEstado = "in-progress"
			case 3:
				nuevoEstado = "done"
			}

			if err := changeTaskStatus(id, nuevoEstado); err != nil {
				fmt.Printf("Error al cambiar el estatus: %v\n", err)
			} else {
				fmt.Printf("Estatus actualizado a '%s' con éxito.\n", nuevoEstado)
			}
		case "f":
			fmt.Print("Gracias por usar nuestro sistema buenas noches... :)")
			os.Exit(0)
		default:
			fmt.Printf("Comando desconocido: '%s'\n\n", op)
		}
	}
}


