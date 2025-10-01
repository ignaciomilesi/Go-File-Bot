package gui

import (
	"fmt"
	"sync"

	g "github.com/AllenDang/giu"

	"go-file-bot/pkg/controller"
	"go-file-bot/pkg/ui/gui/ventanas"
)

type ControlerGUI struct {
	control controller.ControllerBase
	vp      ventanas.VentanaPrincipal
	vc      ventanas.VentanaConfig
}

func (cg *ControlerGUI) Setear() {
	var wgBotIniciado sync.WaitGroup

	wgBotIniciado.Go(cg.control.CargarConfig)
	wgBotIniciado.Go(cg.control.IniciarBot)

	cg.setVentanaPrincipal()
	cg.setVentanaConfig()

	wgBotIniciado.Wait()
}

func (cg *ControlerGUI) Ejecutar() {

	gui := g.NewMasterWindow("Buscar expediente", 400, 150, g.MasterWindowFlagsTransparent)
	gui.SetPos(100, 100)

	// Seteo el apagar el bot, al cerrar la ventana

	gui.SetCloseCallback(func() bool {
		//bot.Apagar()
		fmt.Println("chinga")
		gui.Close()
		return true
	})

	gui.Run(func() {

		if cg.vp.Visible {
			cg.vp.Esquema()
		}

		if cg.vc.Visible {
			cg.vc.Esquema()
		}
	})
}

func (cg *ControlerGUI) setVentanaPrincipal() {

	cg.vp.Activa = true
	cg.vp.Visible = true

	cg.vp.Control = &cg.control

	cg.vp.MostrarConfig = func() {
		cg.vp.Activa = false
		cg.vc.Visible = true
	}

}

func (cg *ControlerGUI) setVentanaConfig() {
	cg.vc.Activa = true
	cg.vc.Visible = false

	cg.vc.Control = &cg.control

	cg.vc.CerrarVentana = func() {

		cg.vp.Activa = true
		cg.vc.Visible = false
	}

}
