package main

import (
	"flag"
	"fmt"
	"go-file-bot/pkg/ui/cli"
	"go-file-bot/pkg/ui/gui"
)

type buscardor interface {
	Setear()
	Ejecutar()
}

func main() {

	fmt.Println("Iniciando")

	// Definir el flag para manejar argumentos de línea de comandos
	usarGUI := flag.Bool("gui", false, "Usa la interfaz gráfica")
	flag.Parse()

	var bot buscardor

	if !*usarGUI {
		bot = &cli.ControllerCLI{}

	} else {
		bot = &gui.ControlerGUI{}
	}

	bot.Setear()

	bot.Ejecutar()

}
