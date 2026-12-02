package main

import (
	"errors"
	"fmt"
	"time"
)

// Task representa una tarea individual en la lista.
// Los campos empiezan con mayúscula para que encoding/json pueda leerlos y escribirlos.
type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Done        bool      `json:"done"`
	CreatedAt   time.Time `json:"created_at"`
}

// TaskList es un slice de tareas al que podemos asociarle métodos.
type TaskList []Task

// Add crea una nueva tarea con ID autoincremental y la agrega a la lista.
// Usamos un receptor de puntero (*TaskList) porque append modifica el slice original.
func (tl *TaskList) Add(description string) error {
	if description == "" {
		return errors.New("la descripción de la tarea no puede estar vacía")
	}

	nextID := 1
	if len(*tl) > 0 {
		nextID = (*tl)[len(*tl)-1].ID + 1
	}

	task := Task{
		ID:          nextID,
		Description: description,
		Done:        false,
		CreatedAt:   time.Now(),
	}

	*tl = append(*tl, task)
	return nil
}

// Complete marca como completada la tarea con el ID indicado.
func (tl *TaskList) Complete(id int) error {
	for i := range *tl {
		if (*tl)[i].ID == id {
			(*tl)[i].Done = true
			return nil
		}
	}
	return fmt.Errorf("no se encontró ninguna tarea con ID %d", id)
}

// Delete elimina la tarea con el ID indicado del slice.
func (tl *TaskList) Delete(id int) error {
	for i, task := range *tl {
		if task.ID == id {
			*tl = append((*tl)[:i], (*tl)[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("no se encontró ninguna tarea con ID %d", id)
}
