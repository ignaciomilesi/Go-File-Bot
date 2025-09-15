package guiBot

import (
	g "github.com/AllenDang/giu"

	"go-file-bot/pkg/controller"
)

var (
	expediente          string
	seleccionArchivosDT = true
)

type selectorExpediente struct{}

func NuevoSelectorExpediente() *selectorExpediente {
	return &selectorExpediente{}
}

func (s *selectorExpediente) Build() {
	anchoBotonBuscar := float32(80)

	g.Style().SetDisabled(controller.MostrarVentanaConfig).To(
		g.Row(
			g.Style().
				SetFontSize(13).To(
				g.Label(" Ingrese expediente:"),
			),
			g.Style().
				SetFontSize(10).To(
				g.Label(" (Solo requiere EX-####-########, puede ser mas de 1)"),
			),
		),

		g.Row(
			g.InputText(&expediente).Size(g.Auto-anchoBotonBuscar),
			g.Button("Buscar").Size(anchoBotonBuscar, 0).OnClick(buscar),
		),

		g.Style().
			SetFontSize(13).To(
			g.Checkbox("Agregar archivos para DT", &seleccionArchivosDT),
		),
	).Build()
}

func buscar() {
	controller.ProcesarExpediente(expediente, seleccionArchivosDT)
}
