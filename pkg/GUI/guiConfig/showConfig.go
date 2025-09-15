package guiConfig

import (
	g "github.com/AllenDang/giu"

	"go-file-bot/pkg/controller"
)

type showConfig struct{}

func NuevoShowConfig() *showConfig {
	return &showConfig{}
}

func (s *showConfig) Build() {

	usuario, password, carpetaDeDescarga, linkDeComienzo := controller.ObtenerCamposConfig()

	g.Align(g.AlignRight).To(
		g.Button("Cerrar").OnClick(func() {
			controller.MostrarVentanaConfig = false
		}),
	).Build()

	labelConInput("Usuario", 140, usuario).Build()
	labelConInput("Password", 140, password).Build()
	labelConInput("Carpeta de descarga", 140, carpetaDeDescarga).Build()
	labelConInput("Link de comienzo", 140, linkDeComienzo).Build()

	g.Dummy(5, 5).Build()

	g.Align(g.AlignCenter).To(
		g.Button("Actualizar").OnClick(actualizarConfig),
	).Build()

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

func actualizarConfig() {

	usuario, password, carpetaDeDescarga, linkDeComienzo := controller.ObtenerCamposConfig()

	if *usuario == "" || *password == "" || *linkDeComienzo == "" || *carpetaDeDescarga == "" {
		g.Msgbox("Info", "Campos en blanco, por favor completar todos los campos")
		return
	}

	if err := controller.ActualizarConfig(); err != nil {

		g.Msgbox("Info", "No se pudo actualizar el config")

		return
	}

	g.Msgbox("Info", "Se Actualizo el config")

}
