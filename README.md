# Go Todo CLI

Aplicación de línea de comandos escrita en Go para crear y administrar tareas. Los datos se guardan en `go-todo-cli/tasks.json`.

## Requisitos

- Go instalado. La versión del módulo está indicada en [`go-todo-cli/go.mod`](go-todo-cli/go.mod).

## Uso

Desde la raíz del repositorio, entra en la carpeta del proyecto:

```powershell
cd go-todo-cli
```

Agregar una tarea:

```powershell
go run . add "Comprar leche"
```

Listar las tareas:

```powershell
go run . list
```

Marcar una tarea como completada usando su ID:

```powershell
go run . done 1
```

Eliminar una tarea usando su ID:

```powershell
go run . delete 1
```

El ID se muestra al listar las tareas. Si `tasks.json` no existe, se crea al guardar la primera tarea.
