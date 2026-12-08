package main

import (
	"encoding/json"
	"errors"
	"os"
	"time"
)

//Declaracion de objeto Tarea
type Task struct{
	id int `json:ID`;
	title string `json:Title`;
	description string `json:Description`;
	status string `json:Status`;
	created_at time.Time `json:Created_at`;
	updated_at time.Time `json:Updated_at`;
	days []int `json:Days`;
}
var ultimoId int;
//Helpers y métodos auxiliares
func getLastId(arch string) (int,error){
	datos, err := os.ReadFile(arch)
	if err != nil{
		if os.IsNotExist(err){
			return 0, nil;
		}
		return 0, err;
	}
	var tareas []Task;
	if err := json.Unmarshal(datos,&tareas); err != nil {
		return 0,err;
	}
	lastId := 0;
	for _, t := range tareas{
		if t.id > lastId{
			lastId = t.id;
		}
	}
	return lastId, nil;
}
//Métodos para las tareas

func addTask(id, int, title string, dias []int) (int,error){
	if title == "" {
		return 0, errors.New("El titulo de la tarea no puede estar vacía")
	}
	
	return 1, nil;
}
