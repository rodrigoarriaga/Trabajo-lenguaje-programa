package main

import (
	"encoding/json"
	"errors"
	"os"
	"time"
	"strings"
	"fmt"
)

//Declaracion de objeto Tarea
type Task struct{
	Id int `json:"id"`;
	Title string `json:"title"`;
	Description string `json:"description"`;
	Status string `json:"status"`;
	Created_at time.Time `json:"created_at"`;
	Updated_at time.Time `json:"updated_at"`;
	Days []int `json:"days"`;
}
var ultimoId int;
//Helpers y métodos auxiliares
const file string = "tasks.json";

func getLastId(arch string) (int,error){
	datos, err := os.ReadFile(arch)
	if err != nil{
		if os.IsNotExist(err){
			return 0, nil;
		}
		return 0, err;
	}
	if len(strings.TrimSpace(string(datos))) == 0 {
		return 0, nil
	}
	var tareas []Task;
	if err := json.Unmarshal(datos,&tareas); err != nil {
		return 0,err;
	}
	lastId := 0;
	for _, t := range tareas{
		if t.Id > lastId{
			lastId = t.Id;
		}
	}
	return lastId, nil;
}

func getDiasAuxiliar(t Task) string {
	n_dias := []string{"Lunes","Martes","Miercoles","Jueves","Viernes","Sabado","Domingo"}
	dias := []string{}
	for i, activo := range t.Days{
		if activo == 1 && i < len(n_dias) {
			dias = append(dias,n_dias[i])
		}
	}
	if len(dias) == 0 {
		return "Sin días asignados"
	}
	return strings.Join(dias, "/ ")
}
func (t Task) show(){
	fmt.Printf("[%d] %s (%s)\n", t.Id, t.Title, t.Status)
	fmt.Printf("    Detalle: %s\n", t.Description)
	fmt.Printf("    Días: %s | Creada: %s | Actualizada: %s\n",
		getDiasAuxiliar(t),
		t.Created_at.Format("2006-01-02 15:04"),
		t.Updated_at.Format("2006-01-02 15:04"),
	)
	fmt.Println("--------------------------------------------------")
}  
//Métodos para las tareas
func saveTask (tareas []Task) error {
	datos, er := json.MarshalIndent(tareas,"","  ")
	if er != nil{
		return er;
	}
	return  os.WriteFile(file,datos,0644);
}

func loadTasks() ([]Task ,error){
	datos, e := os.ReadFile(file);
	tasks := []Task{};
	if e != nil {
		if errors.Is(e,os.ErrNotExist){
			if saveErr := saveTask(tasks); saveErr != nil{
				return nil,saveErr;
			}
			return tasks, nil;
		}
		return nil,e
	}
	if len(strings.TrimSpace(string(datos))) == 0 {
		if saveErr := saveTask(tasks); saveErr != nil {
			return nil, saveErr
		}
		return tasks, nil
	}
	if err := json.Unmarshal(datos,&tasks); err != nil{
		return nil, err;
	}
	return tasks, nil;
}

func addTask(id int, title string, description string, daysitos []int, file string) (int,error){
	if title == "" {
		return 0, errors.New("El titulo de la tarea no puede estar vacía")
	}
	t := Task{Id: id, Title: title, Description: description, Status: "To-do", Created_at: time.Now(), Updated_at: time.Now(), Days: daysitos}
	tasks, err := loadTasks();
	if err != nil {
		return 0, err;
	}
	tasks = append(tasks, t);
	if err := saveTask(tasks); err != nil{
		return 0,err;
	}
	return t.Id, nil;
}

func listTasks()




