package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const dataFile = "tasks.json"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	tasks, err := LoadTasks(dataFile)
	if err != nil {
		fmt.Println("Error al cargar tareas:", err)
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Error: debes indicar una descripción para la tarea.")
			printUsage()
			os.Exit(1)
		}
		description := strings.Join(os.Args[2:], " ")
		if err := tasks.Add(description); err != nil {
			fmt.Println("Error al agregar tarea:", err)
			os.Exit(1)
		}
		if err := SaveTasks(dataFile, tasks); err != nil {
			fmt.Println("Error al guardar tareas:", err)
			os.Exit(1)
		}
		fmt.Println("Tarea agregada:", description)

	case "list":
		if len(tasks) == 0 {
			fmt.Println("No hay tareas registradas.")
			return
		}
		for _, t := range tasks {
			status := "[ ]"
			if t.Done {
				status = "[x]"
			}
			fmt.Printf("%d. %s %s (creada: %s)\n",
				t.ID,
				status,
				t.Description,
				t.CreatedAt.Format("2006-01-02 15:04"),
			)
		}

	case "done":
		if len(os.Args) < 3 {
			fmt.Println("Error: debes indicar el ID de la tarea.")
			printUsage()
			os.Exit(1)
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Error: el ID debe ser un número entero.")
			os.Exit(1)
		}
		if err := tasks.Complete(id); err != nil {
			fmt.Println("Error al completar tarea:", err)
			os.Exit(1)
		}
		if err := SaveTasks(dataFile, tasks); err != nil {
			fmt.Println("Error al guardar tareas:", err)
			os.Exit(1)
		}
		fmt.Printf("Tarea #%d marcada como completada.\n", id)

	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Error: debes indicar el ID de la tarea.")
			printUsage()
			os.Exit(1)
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Error: el ID debe ser un número entero.")
			os.Exit(1)
		}
		if err := tasks.Delete(id); err != nil {
			fmt.Println("Error al eliminar tarea:", err)
			os.Exit(1)
		}
		if err := SaveTasks(dataFile, tasks); err != nil {
			fmt.Println("Error al guardar tareas:", err)
			os.Exit(1)
		}
		fmt.Printf("Tarea #%d eliminada.\n", id)

	default:
		fmt.Println("Comando no reconocido:", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Uso: go run . <comando> [argumentos]")
	fmt.Println("Comandos disponibles:")
	fmt.Println("  add <descripción>   Agrega una nueva tarea")
	fmt.Println("  list                Lista todas las tareas")
	fmt.Println("  done <id>           Marca una tarea como completada")
	fmt.Println("  delete <id>         Elimina una tarea por ID")
}
