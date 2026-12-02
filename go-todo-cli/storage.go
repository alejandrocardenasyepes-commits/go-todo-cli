package main

import (
	"encoding/json"
	"errors"
	"os"
)

// LoadTasks lee las tareas desde un archivo JSON.
// Si el archivo aún no existe o está vacío, devuelve una lista vacía sin error.
func LoadTasks(filename string) (TaskList, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return TaskList{}, nil
		}
		return nil, err
	}

	if len(data) == 0 {
		return TaskList{}, nil
	}

	var tasks TaskList
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}

	return tasks, nil
}

// SaveTasks guarda la lista de tareas en un archivo JSON con formato legible.
func SaveTasks(filename string, tasks TaskList) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}
