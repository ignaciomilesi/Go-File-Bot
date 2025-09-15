package main

import (
	"flag"

	g "github.com/AllenDang/giu"

	"go-file-bot/pkg/GUI/guiBot"
	"go-file-bot/pkg/GUI/guiConfig"
	"go-file-bot/pkg/bot"

	"go-file-bot/pkg/controller"
)

func main() {

	// Definir el flag para manejar argumentos de línea de comandos
	showNavWin := flag.Bool("showNavWin", false, "Muestra la ventana del navegador")
	flag.Parse()

	controller.MostrarVentanaNavegador = *showNavWin

	go controller.CargarConfig()
	go controller.IniciarBot()

	controller.VentanaPrincipal = g.NewMasterWindow("Buscar expediente", 400, 120, g.MasterWindowFlagsTransparent)
	controller.VentanaPrincipal.SetPos(100, 100)

	// Seteo el apagar el bot, al cerrar la ventana
	controller.VentanaPrincipal.SetCloseCallback(func() bool {
		bot.Apagar()
		return true
	})

	controller.VentanaPrincipal.Run(manejarVentanas)
}

func manejarVentanas() {

	guiBot.Esquema()

	if controller.MostrarVentanaConfig {
		guiConfig.Esquema()
	}
}
