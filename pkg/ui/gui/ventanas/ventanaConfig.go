package ventanas

import (
	g "github.com/AllenDang/giu"

	"go-file-bot/pkg/configBot"
	"go-file-bot/pkg/controller"
)

type VentanaConfig struct {
	ventanaGenerica
	Control       *controller.ControllerBase
	CerrarVentana func()
}

func (vc *VentanaConfig) Esquema() {

	g.PrepareMsgbox()
	g.Window("Config").Size(600, 200).Pos(10, 10).
		Flags(g.WindowFlagsNoCollapse | g.WindowFlagsNoDocking | g.WindowFlagsNoResize).Layout(

		vc.mostrarConfig()...,
	)

}

func (vc *VentanaConfig) mostrarConfig() []g.Widget {

	usuario, password, carpetaDeDescarga := vc.obtenerCamposConfig()

	return []g.Widget{

		g.PrepareMsgbox(), //necesario para los msgBox

		g.Align(g.AlignRight).To(
			g.Button("Cerrar").OnClick(vc.CerrarVentana),
		),

		labelConInput("Usuario", 140, usuario),
		labelConInput("Password", 140, password),
		labelConInput("Carpeta de descarga", 140, carpetaDeDescarga),

		g.Dummy(5, 5),

		g.Align(g.AlignCenter).To(
			g.Button("Actualizar").OnClick(vc.actualizarConfig),
		),
	}
}

func labelConInput(txtLabel string, tamTotal int, input *string) *g.RowWidget {

	tamTexto, _ := g.CalcTextSize(txtLabel)
	tamDummy := float32(tamTotal) - tamTexto

	return g.Row(
		g.Label(txtLabel),
		g.Dummy(tamDummy, 5),
		g.InputText(input).Size(g.Auto),
	)
}

func (vc *VentanaConfig) actualizarConfig() {

	usuario, password, carpetaDeDescarga := vc.obtenerCamposConfig()

	if *usuario == "" || *password == "" || *carpetaDeDescarga == "" {
		g.Msgbox("Info", "Campos en blanco, por favor completar todos los campos")
		return
	}

	if err := configBot.GuardarConfig(vc.Control.Config); err != nil {

		g.Msgbox("Info", "No se pudo actualizar el config")

		return
	}

	g.Msgbox("Info", "Se Actualizo el config")

}

func (vc *VentanaConfig) obtenerCamposConfig() (usuario, password, carpetaDeDescarga *string) {

	return &vc.Control.Config.Usuario, &vc.Control.Config.Password, &vc.Control.Config.CarpetaDeDescarga
}
