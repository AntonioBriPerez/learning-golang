package main

import (
	"fmt"
	"os"
	"flag"
)

func main() {
	userFlag := flag.String("user", "", "El nombre del usuario a saludar")
	taskFlag := flag.String("task", "revisar logs", "Tarea por defecto a realiar")
	flag.Parse()
	
	usuario := *userFlag //userFlag es un puntero (*string), para leer su
	//valor usamos el *
	fmt.Println("!Empezando nuestra tool DevOps¡")
	
	if usuario == "" {
		usuario = os.Getenv("USER")
	}
	if usuario == "" {
		usuario = "invitado"
	}

	fmt.Printf("Hola, %s\n", usuario)
	fmt.Printf("Tu tarea de hoy es: %s\n", *taskFlag)
	
}